# Configuração da VPS

Este guia sobe a API Go, o Postgres 17 e a ingestão numa VPS Ubuntu. O site continua no GitHub Pages. A VPS não publica o frontend.

Todos os valores abaixo são placeholders. Troque `<USUARIO_DEPLOY>`, `<USUARIO_GITHUB>`, `api.seu-dominio.exemplo.com`, `acme@seu-dominio.exemplo.com`, `<HOSTNAME_PUBLICO>` e `<CAMINHO_DA_CHAVE>` pelos seus. Não cole IP, domínio, usuário, senha, token ou chave reais neste arquivo.

## 1. O que esta VPS executa

A VPS executa a API, o Postgres e a ingestão. O frontend permanece no GitHub Pages.

Portas abertas no mundo: 22, 80 e 443. O Postgres não publica porta. A API escuta em `127.0.0.1:3001`. O Caddy no host recebe 80/443 e faz proxy para esse endereço.

O Docker publica em `0.0.0.0` uma porta mapeada sem endereço, e isso fura o UFW. Por isso o compose de produção amarra a API em `127.0.0.1`.

## 2. Hardening

Parta de um Ubuntu atual. Crie um usuário de deploy, entre por chave, desligue root e senha no SSH, ligue o UFW e o fail2ban, e aplique atualização de segurança sem reboot automático. O fuso é `America/Sao_Paulo`, porque o timer da ingestão usa o relógio do host.

Os blocos com `sudo` ficam na conta admin inicial, a que já administra a VPS. `<USUARIO_DEPLOY>` não entra no grupo `sudo` e não roda `sudo`: no Ubuntu esse grupo pede senha, e esta conta é criada sem senha. O deploy, o Compose e o timer usam só o grupo `docker`.

```bash
sudo apt-get update
sudo apt-get upgrade -y
sudo apt-get install -y ca-certificates curl ufw fail2ban unattended-upgrades
sudo timedatectl set-timezone America/Sao_Paulo

sudo adduser --disabled-password --gecos "" <USUARIO_DEPLOY>
sudo install -d -m 700 /home/<USUARIO_DEPLOY>/.ssh
sudo cp ~/.ssh/authorized_keys /home/<USUARIO_DEPLOY>/.ssh/authorized_keys
sudo chown -R <USUARIO_DEPLOY>:<USUARIO_DEPLOY> /home/<USUARIO_DEPLOY>/.ssh
sudo chmod 600 /home/<USUARIO_DEPLOY>/.ssh/authorized_keys
```

Antes de recarregar o SSH, abra um segundo terminal e entre como `<USUARIO_DEPLOY>` com a chave, só para confirmar o login. Não espere `sudo` nessa conta. Os blocos seguintes continuam na conta admin.

O `sshd` fica com a primeira ocorrência de cada diretiva. Numa VPS Ubuntu de nuvem, `/etc/ssh/sshd_config.d/50-cloud-init.conf` costuma trazer `PasswordAuthentication yes` e é lido antes de um arquivo `99-`. O arquivo abaixo começa com `00-` para valer primeiro.

```bash
sudo tee /etc/ssh/sshd_config.d/00-divismart.conf >/dev/null <<'EOF'
PermitRootLogin no
PasswordAuthentication no
KbdInteractiveAuthentication no
PubkeyAuthentication yes
EOF
sudo sshd -t
sudo sshd -T | grep -E '^(passwordauthentication|kbdinteractiveauthentication|permitrootlogin|pubkeyauthentication) '
```

Só recarregue se essas quatro linhas forem `passwordauthentication no`, `kbdinteractiveauthentication no`, `permitrootlogin no` e `pubkeyauthentication yes`. Se a senha ainda aparecer como `yes`, pare: o arquivo da nuvem ganhou e o `no` não está valendo.

```bash
sudo systemctl reload ssh

sudo ufw default deny incoming
sudo ufw default allow outgoing
sudo ufw allow OpenSSH
sudo ufw allow 80/tcp
sudo ufw allow 443/tcp
sudo ufw --force enable
sudo ufw status verbose
```

```bash
sudo tee /etc/fail2ban/jail.d/sshd.local >/dev/null <<'EOF'
[sshd]
enabled = true
maxretry = 5
findtime = 10m
bantime = 1h
EOF
sudo systemctl enable --now fail2ban

sudo tee /etc/apt/apt.conf.d/20auto-upgrades >/dev/null <<'EOF'
APT::Periodic::Update-Package-Lists "1";
APT::Periodic::Unattended-Upgrade "1";
EOF
sudo tee /etc/apt/apt.conf.d/52divismart-unattended >/dev/null <<'EOF'
Unattended-Upgrade::Automatic-Reboot "false";
EOF
sudo systemctl enable --now unattended-upgrades
```

O reboot fica manual, quando existir `/var/run/reboot-required`.

## 3. Docker Engine e o plugin Compose

Use o repositório apt da Docker. Pacotes: `docker-ce`, `docker-ce-cli`, `containerd.io`, `docker-buildx-plugin`, `docker-compose-plugin`. Não use o script `get.docker.com`.

```bash
sudo install -m 0755 -d /etc/apt/keyrings
sudo curl -fsSL https://download.docker.com/linux/ubuntu/gpg -o /etc/apt/keyrings/docker.asc
sudo chmod a+r /etc/apt/keyrings/docker.asc
echo "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/docker.asc] https://download.docker.com/linux/ubuntu $(. /etc/os-release && echo "$VERSION_CODENAME") stable" | sudo tee /etc/apt/sources.list.d/docker.list >/dev/null
sudo apt-get update
sudo apt-get install -y docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin
sudo systemctl enable --now docker
sudo usermod -aG docker <USUARIO_DEPLOY>
docker compose version
```

Saia e entre de novo como `<USUARIO_DEPLOY>` para o grupo `docker` valer. O grupo `docker` administra o host; mesmo assim essa conta não recebe `sudo`. Apt, UFW, Caddy e systemd continuam na conta admin. A chave desse usuário é a chave de deploy. O `deploy.env` não guarda chave privada: o exemplo do repositório já deixa a chave no `IdentityFile` ou no ssh-agent.

## 4. Caddy

O DNS de `api.seu-dominio.exemplo.com` aponta para o IP público da VPS antes de subir o Caddy. Um registro A, ou AAAA. Os comandos abaixo continuam na conta admin.

```bash
sudo apt-get install -y debian-keyring debian-archive-keyring apt-transport-https
curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/gpg.key' | sudo gpg --dearmor -o /usr/share/keyrings/caddy-stable-archive-keyring.gpg
curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/debian.deb.txt' | sudo tee /etc/apt/sources.list.d/caddy-stable.list
sudo apt-get update
sudo apt-get install -y caddy

sudo tee /etc/caddy/Caddyfile >/dev/null <<'EOF'
{
    email acme@seu-dominio.exemplo.com
}

api.seu-dominio.exemplo.com {
    reverse_proxy 127.0.0.1:3001
}
EOF
sudo caddy validate --config /etc/caddy/Caddyfile
sudo systemctl enable --now caddy
sudo systemctl reload caddy
```

## 5. Diretório e `.env`

O caminho abaixo é o de `deploy.env.example` (`/var/www/divismart`). Quem mudar o diretório muda `DEPLOY_PATH` junto. Ainda na conta admin. O `.env` é criado já com dono `<USUARIO_DEPLOY>`. Um `cat` da conta admin nesse diretório `755` não grava, e um `.env` com dono errado faz o `chmod 600` do `deploy.sh` (SSH como `<USUARIO_DEPLOY>`) recusar. O timer, que roda como esse usuário, também não leria o `env_file`.

```bash
sudo install -d -o <USUARIO_DEPLOY> -g <USUARIO_DEPLOY> -m 755 /var/www/divismart
sudo install -d -o <USUARIO_DEPLOY> -g <USUARIO_DEPLOY> -m 755 /var/www/divismart/state
POSTGRES_PASSWORD="$(openssl rand -base64 32)"
SESSION_SECRET="$(openssl rand -hex 32)"
sudo -u <USUARIO_DEPLOY> tee /var/www/divismart/.env >/dev/null <<EOF
POSTGRES_DB=divismart
POSTGRES_USER=divismart
POSTGRES_PASSWORD=${POSTGRES_PASSWORD}
POSTGRES_HOST_DB=db
PORT=3001
POSTGRES_PORT=5432
SESSION_SECRET=${SESSION_SECRET}
V_PORT=3001
ALLOWED_ORIGINS=https://<USUARIO_GITHUB>.github.io
FRONTEND_URL=https://<USUARIO_GITHUB>.github.io/DiviSmart
DEMO_USER_EMAIL=demo@divismart.com
SMTP_HOST=
SMTP_PORT=587
SMTP_SECURE=false
SMTP_USER=
SMTP_PASSWORD=
SMTP_FROM=
EOF
sudo chown <USUARIO_DEPLOY>:<USUARIO_DEPLOY> /var/www/divismart/.env
sudo chmod 600 /var/www/divismart/.env
unset POSTGRES_PASSWORD SESSION_SECRET
```

`SESSION_SECRET` precisa de pelo menos 32 bytes. `openssl rand -hex 32` gera 64 caracteres hexadecimais, o que passa nessa barra. A API recusa subir com um segredo mais curto.

`ALLOWED_ORIGINS` é só a origem, sem path e sem barra final. `FRONTEND_URL` leva o base `/DiviSmart` e não leva barra final. SMTP vazio deixa o “esqueci a senha” sem e-mail. Preencha depois como `<USUARIO_DEPLOY>`, dono do arquivo, mantendo o modo `600`, sem commit. As sete variáveis `B3_*`, `TESOURO_*`, `CVM_*` e `INGEST_*` ficam de fora: o código já tem default.

Na máquina de desenvolvimento, `deploy.env` (também `chmod 600`, fora do Git):

```bash
DEPLOY_SSH_TARGET=divismart
DEPLOY_PATH=/var/www/divismart
```

`~/.ssh/config`:

```
Host divismart
  HostName <HOSTNAME_PUBLICO>
  User <USUARIO_DEPLOY>
  IdentityFile <CAMINHO_DA_CHAVE>
```

A chave não entra no `deploy.env`.

## 6. Primeiro deploy, daily, backfill, seed, timer

Da máquina de desenvolvimento, com o commit já no remoto:

```bash
npm run deploy
```

Isso envia o backend, constrói a imagem na VPS, recria o `db-setup` e sobe a API. Não sobe a ingestão residente. O deploy grava o compose de produção em `/var/www/divismart/docker-compose.yml` e o SHA em `.release`. O `.env` remoto fica em modo `600`. O script não imprime o conteúdo.

Na VPS, entre como `<USUARIO_DEPLOY>` e vá a `/var/www/divismart`. Estes três comandos não usam `sudo`:

```bash
set -a
. ./.release
set +a
docker compose run --rm --no-deps ingest divismart ingest --mode=daily
docker compose run --rm ingest divismart ingest --mode=backfill
docker compose run --rm --no-deps app divismart seed
```

O backfill é longo. O default de `INGEST_BACKFILL_TIMEOUT` é 5 minutos por arquivo anual. Daily e backfill disputam o mesmo lock: a segunda execução sai com código 0 se a primeira ainda estiver no meio. O seed exige catálogo. Rodar de novo substitui as posições das três carteiras demo. A carteira arrojada usa o beta depois do backfill.

Timer, fora do container. Volte à conta admin para gravar a unit:

```bash
sudo tee /etc/systemd/system/divismart-ingest.service >/dev/null <<'EOF'
[Unit]
Description=DiviSmart ingestao diaria
After=docker.service
Requires=docker.service

[Service]
Type=oneshot
User=<USUARIO_DEPLOY>
WorkingDirectory=/var/www/divismart
ExecStart=/bin/bash -c 'set -a; . /var/www/divismart/.release; set +a; exec docker compose --project-directory /var/www/divismart -f /var/www/divismart/docker-compose.yml run --rm --no-deps ingest divismart ingest --mode=daily'
TimeoutStartSec=30min
EOF

sudo tee /etc/systemd/system/divismart-ingest.timer >/dev/null <<'EOF'
[Unit]
Description=Agenda diaria da ingestao DiviSmart

[Timer]
OnCalendar=*-*-* 07:30:00
Persistent=true
RandomizedDelaySec=20min
AccuracySec=1min
Unit=divismart-ingest.service

[Install]
WantedBy=timers.target
EOF

sudo systemctl daemon-reload
sudo systemctl enable --now divismart-ingest.timer
systemctl list-timers divismart-ingest.timer
```

Um disparo por dia, 07:30 no fuso do host, com até 20 minutos de atraso. Sem cron extra e sem `restart` no container de ingestão. `Persistent=true` recupera um dia perdido uma vez só.

O secret `API_URL` do GitHub Actions é `https://api.seu-dominio.exemplo.com`, sem path e sem barra final. O workflow de Pages falha o build se ele estiver vazio, e não imprime o valor.

## 7. Verificação

Como `<USUARIO_DEPLOY>`, no diretório da aplicação:

```bash
curl -fsS --max-time 5 http://127.0.0.1:3001/health
curl -fsS --max-time 10 https://api.seu-dominio.exemplo.com/health
docker compose ps
docker logs --tail 80 divismart_api
ss -lnt | awk 'NR==1 || /:22|:80|:443|:3001|:5432/'
docker port postgres_db
```

Na conta admin:

```bash
sudo ufw status
```

`/health` responde `ok`. `ss` mostra 3001 só em `127.0.0.1`. `docker port postgres_db` não lista porta. Da máquina de desenvolvimento, conexão em `<HOSTNAME_PUBLICO>:5432` e `:3001` falha; `:443` responde.

De outro host, o browser em `https://<USUARIO_GITHUB>.github.io/DiviSmart/` faz login, abre `/demo` e uma rota funda (`/menu/carteira`) recarregada continua no app, via `404.html`.

## 8. Checklist de segurança do próprio guia

- Placeholders: `<USUARIO_DEPLOY>`, `<USUARIO_GITHUB>`, `api.seu-dominio.exemplo.com`, `acme@seu-dominio.exemplo.com`, `<HOSTNAME_PUBLICO>`, `<CAMINHO_DA_CHAVE>`.
- O segredo só nasce no servidor, via `openssl`, dentro da substituição do shell, e o `unset` vem em seguida. O guia não ecoa a variável.
- `<USUARIO_DEPLOY>` não está no grupo `sudo`. A administração da VPS fica na conta admin. O `.env` nasce com esse dono e modo `600`. `.release` só tem o SHA da imagem. A unit do systemd não contém senha; o Compose lê o `env_file`.
- Nenhum IP público, bloco CIDR interno, token, chave ou senha de exemplo. Os únicos endereços numéricos são `127.0.0.1` (loopback do proxy e do `/health`) e `0.0.0.0` (o padrão do Docker que este guia manda não usar).
- Antes do commit, o arquivo não casa com bloco PEM, prefixo de token do GitHub, prefixo de chave de acesso da AWS, chave pública SSH ou URL de conexão do Postgres.
