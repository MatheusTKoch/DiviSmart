#!/usr/bin/env bash
# Envia o contexto do backend por SSH, compila a imagem na VPS e sobe o stack.
# Uso: npm run deploy
#      npm run deploy -- <sha>
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

if [[ -f "$ROOT/deploy.env" ]]; then
  set -a
  # shellcheck disable=SC1091
  source "$ROOT/deploy.env"
  set +a
fi

if [[ -z "${DEPLOY_SSH_TARGET:-}" || -z "${DEPLOY_PATH:-}" ]]; then
  echo "Defina DEPLOY_SSH_TARGET e DEPLOY_PATH em deploy.env (veja deploy.env.example)." >&2
  exit 1
fi

if [[ "$DEPLOY_PATH" != /* || "$DEPLOY_PATH" == "/" || "$DEPLOY_PATH" == *..* ]]; then
  echo "DEPLOY_PATH deve ser um caminho absoluto, sem '..'." >&2
  exit 1
fi

if [[ $# -gt 1 ]]; then
  echo "Uso: npm run deploy -- [sha]" >&2
  exit 1
fi

SHA="$(git rev-parse --verify "${1:-HEAD}^{commit}")"
if [[ ! "$SHA" =~ ^[0-9a-f]{40}$ ]]; then
  echo "O revision não é um commit: ${SHA}" >&2
  exit 1
fi

ARCHIVE_PATHS=(
  Dockerfile
  docker/entrypoint.sh
  backend
  docker-compose.prod.yml
)

dirty="$(git status --porcelain -- "${ARCHIVE_PATHS[@]}")"
if [[ -n "$dirty" ]]; then
  echo "Há alterações não commitadas nos arquivos do deploy. Faça commit antes." >&2
  printf '%s\n' "$dirty" >&2
  exit 1
fi

for path in "${ARCHIVE_PATHS[@]}"; do
  if ! git cat-file -e "${SHA}:${path}" 2>/dev/null; then
    echo "O commit ${SHA} não contém ${path}." >&2
    exit 1
  fi
done

SSH_OPTS=(-o BatchMode=yes -o ConnectTimeout=15)
REMOTE_TMP="/tmp/divismart-${SHA}"
q_tmp="$(printf '%q' "$REMOTE_TMP")"

cleanup_remote() {
  ssh "${SSH_OPTS[@]}" "$DEPLOY_SSH_TARGET" "rm -rf -- ${q_tmp}" || true
}
trap cleanup_remote EXIT

echo "Enviando ${SHA} para ${DEPLOY_SSH_TARGET}:${DEPLOY_PATH}"

git archive --format=tar "$SHA" -- "${ARCHIVE_PATHS[@]}" \
  | ssh "${SSH_OPTS[@]}" "$DEPLOY_SSH_TARGET" \
      "mkdir -p -- ${q_tmp} && chmod 700 ${q_tmp} && tar -xf - -C ${q_tmp}"

ssh "${SSH_OPTS[@]}" "$DEPLOY_SSH_TARGET" bash -s -- "$SHA" "$DEPLOY_PATH" <<'REMOTE'
set -euo pipefail

SHA="$1"
DEPLOY_PATH="$2"
REMOTE_TMP="/tmp/divismart-${SHA}"
IMAGE="divismart-backend:${SHA}"

cleanup() {
  rm -rf -- "$REMOTE_TMP"
}
trap cleanup EXIT

if [[ ! -f "$DEPLOY_PATH/.env" ]]; then
  echo "Arquivo ${DEPLOY_PATH}/.env não encontrado." >&2
  exit 1
fi

if ! command -v docker >/dev/null 2>&1; then
  echo "docker não está no PATH deste usuário na VPS." >&2
  exit 1
fi

mkdir -p -- "$DEPLOY_PATH/state"

copy_lock() {
  local name="$1"
  local source="$DEPLOY_PATH/src/scripts/${name}"
  local dest="$DEPLOY_PATH/state/${name}"
  if [[ -f "$source" && ! -f "$dest" ]]; then
    cp -a -- "$source" "$dest"
  fi
}

copy_lock ".database_initialized.lock"
copy_lock ".scraper_daily_last_run.lock"

docker build -f "$REMOTE_TMP/Dockerfile" -t "$IMAGE" "$REMOTE_TMP"

cp -a -- "$REMOTE_TMP/docker-compose.prod.yml" "$DEPLOY_PATH/docker-compose.yml"
printf 'DIVISMART_TAG=%s\n' "$SHA" > "$DEPLOY_PATH/.release"
chmod 644 "$DEPLOY_PATH/.release" "$DEPLOY_PATH/docker-compose.yml"

export DIVISMART_TAG="$SHA"
compose() {
  docker compose --project-directory "$DEPLOY_PATH" -f "$DEPLOY_PATH/docker-compose.yml" "$@"
}

# db-setup termina com código 0. `up --wait` no projeto
# inteiro trata essa saída como falha, então cada etapa espera só o que fica no ar.
# A ingestão não é esperada: falha dela não falha o deploy.
compose up -d --no-build --wait db
compose up -d --no-build --no-deps db-setup
setup_status="$(docker wait db_setup)"
if [[ "$setup_status" != "0" ]]; then
  echo "db-setup terminou com código ${setup_status}." >&2
  docker logs --tail 80 db_setup >&2 || true
  exit 1
fi
compose up -d --no-build --no-deps --wait app
docker rm -f scraper_daily scraper_frequent >/dev/null 2>&1 || true
compose up -d --no-build --no-deps ingest

docker image prune -f

if [[ -d "$DEPLOY_PATH/.git" ]]; then
  rm -rf -- "$DEPLOY_PATH/.git" "$DEPLOY_PATH/src" "$DEPLOY_PATH/node_modules"
fi

echo "Deploy ${SHA} concluído."
REMOTE
