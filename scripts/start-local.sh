#!/usr/bin/env bash
# Sobe Docker e o Postgres 17, roda a API Go no host e desliga tudo ao sair.
# Dentro de container o mesmo arquivo não é usado: a imagem chama `divismart api`.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

if [[ -f /.dockerenv || "${DIVISMART_IN_CONTAINER:-}" == "1" ]]; then
  exec divismart api
fi

if [[ ! -f .env ]]; then
  echo "Falta o arquivo .env na raiz do projeto. Copie .env.example e preencha o Postgres." >&2
  exit 1
fi

if ! command -v go >/dev/null 2>&1; then
  echo "O comando go não está no PATH. Instale o Go para rodar a API no host." >&2
  exit 1
fi

if [[ "${DIVISMART_DOCKER_GROUP:-}" != "1" ]] && ! id -nG | grep -qw docker; then
  if getent group docker | grep -Eq "(^|:|,)${USER}(,|$)"; then
    exec sg docker -c "DIVISMART_DOCKER_GROUP=1 $(printf '%q' "$0")"
  fi
  echo "Seu usuário não está no grupo docker. Abra um terminal novo depois de entrar no grupo." >&2
  exit 1
fi

cleanup_ran=0
server_pid=""

stop_docker_if_idle() {
  local running
  running="$(docker ps -q --filter status=running 2>/dev/null || true)"
  if [[ -n "$running" ]]; then
    echo "Outros containers ainda estão rodando. O Docker continua no ar."
    return
  fi
  echo "Nenhum container no ar. Parando o Docker."
  sudo -n systemctl stop docker.socket || true
  sudo -n systemctl stop docker.service || true
  sudo -n systemctl stop containerd.service || true
}

cleanup() {
  local status=$?
  trap - EXIT INT TERM
  if [[ "$cleanup_ran" == "1" ]]; then
    exit "$status"
  fi
  cleanup_ran=1

  if [[ -n "$server_pid" ]] && kill -0 "$server_pid" 2>/dev/null; then
    kill -TERM "$server_pid" 2>/dev/null || true
    wait "$server_pid" 2>/dev/null || true
  fi

  if docker info >/dev/null 2>&1; then
    echo "Parando os containers do DiviSmart..."
    # restart: always volta a subir o container quando o daemon inicia, mesmo parado.
    docker update --restart no \
      postgres_db divismart_api db_setup divismart_ingest ingest \
      scraper_daily scraper_frequent scraper-daily scraper-frequent \
      redis_cache express_server \
      >/dev/null 2>&1 || true
    docker compose stop >/dev/null 2>&1 || true
    stop_docker_if_idle
  fi

  exit "$status"
}

trap cleanup EXIT INT TERM

if ! docker info >/dev/null 2>&1; then
  echo "Iniciando o Docker..."
  if ! sudo -n systemctl start docker.service; then
    echo "Não consegui iniciar o Docker sem senha. O arquivo /etc/sudoers.d/divismart-docker precisa permitir systemctl start docker.service." >&2
    exit 1
  fi
  ready=0
  for _ in $(seq 1 40); do
    if docker info >/dev/null 2>&1; then
      ready=1
      break
    fi
    sleep 0.25
  done
  if [[ "$ready" != "1" ]]; then
    echo "O Docker não respondeu depois de iniciado." >&2
    exit 1
  fi
fi

docker update --restart no \
  postgres_db divismart_api db_setup divismart_ingest ingest \
  scraper_daily scraper_frequent scraper-daily scraper-frequent \
  redis_cache express_server \
  >/dev/null 2>&1 || true
docker compose stop app db-setup ingest >/dev/null 2>&1 || true
docker compose stop app db-setup ingest divismart_ingest \
  scraper_daily scraper_frequent scraper-daily scraper-frequent \
  >/dev/null 2>&1 || true

echo "Subindo Postgres 17..."
docker compose up -d --wait --wait-timeout 300 --no-deps db

echo "Conferindo o banco..."
DIVISMART_STATE_DIR="$ROOT" POSTGRES_HOST_DB=127.0.0.1 \
  go run -C "$ROOT/backend" ./cmd/divismart dbsetup

port="$(awk -F= '/^PORT=/{gsub(/["[:space:]]/, "", $2); print $2; exit}' .env)"
port="${port:-3001}"
echo "API em http://127.0.0.1:${port}  (Ctrl+C encerra o servidor, os containers e o Docker)"

DIVISMART_STATE_DIR="$ROOT" POSTGRES_HOST_DB=127.0.0.1 \
  go run -C "$ROOT/backend" ./cmd/divismart api &
server_pid=$!
wait "$server_pid"
