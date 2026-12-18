# DiviSmart

DiviSmart é uma aplicação web desenvolvida para gestão e análise de ativos financeiros, construída com uma stack de tecnologia moderna. Ela oferece uma interface responsiva para rastrear investimentos, ingerir arquivos oficiais de mercado e gerar relatórios de desempenho.

## Table of Contents

- [Visão Geral](#visão-geral)
- [Arquitetura](#arquitetura)
- [Recursos](#recursos)
- [Tecnologias](#tecnologias)
- [Pré-requisitos](#pré-requisitos)
- [Configuração de Ambiente](#configuração-de-ambiente)
- [Instalação e Execução](#instalação-e-execução)
- [Screenshots](#screenshots)
- [Próximos Passos](#próximos-passos)

## Visão Geral

DiviSmart oferece uma interface moderna e responsiva para:

- **Cadastro e Gestão de Ativos:** Controle de ações, fundos imobiliários, tesouro direto e dividendos.
- **Ingestão:** Coleta de preços, Tesouro e informes a partir de arquivos oficiais.
- **Relatórios de Valorização:** Geração de relatórios detalhados para análise do desempenho dos ativos.
- **Conta demonstrativa:** Acesse uma demonstração somente leitura em https://matheustkoch.github.io/DiviSmart/demo.

## Arquitetura

A arquitetura do projeto foi definida para separar claramente interface, regras de negócio e persistência:

- **Front-end SPA:** a interface é construída em Vue 3, com roteamento cliente a cliente via Vue Router. O Node permanece só como ferramenta de build (Vite).
- **Back-end HTTP:** um binário Go (`divismart api`) concentra autenticação, recuperação de senha e acesso aos dados. A porta continua 3001.
- **Persistência principal:** PostgreSQL armazena usuários, carteiras, ativos, dividendos e demais registros do domínio.
- **Autenticação:** token HMAC no header `Authorization: Bearer`, compatível com os tokens já emitidos. Não há sessão em Redis.
- **Atualização de dados externos:** o mesmo binário executa `dbsetup`, `ingest` e `seed`.
- **Execução em containers:** Docker Compose sobe Postgres, o setup do banco e a API (`divismart_api`). O serviço `ingest` existe para `docker compose run`; em produção o daily fica no timer do host, descrito em [docs/VPS_SETUP.md](docs/VPS_SETUP.md).
- **Segurança de credenciais:** senhas são armazenadas com hash bcrypt e o fluxo de recuperação usa token temporário com expiração.

## Recursos

- **Interface VueJS:** Front-end dinâmico e responsivo.
- **Banco de Dados PostgreSQL:** Armazenamento dos dados de domínio.
- **Ingestão:** preços da B3, taxas do Tesouro Transparente e informes mensais de FII da CVM. As taxas do Tesouro Transparente estão sob a licença ODbL; a fonte é o Tesouro Nacional.
- **Relatórios Financeiros:** Visualização de valorização e desempenho dos ativos.

## Tecnologias

- **Front-end:** Vue 3, Vite, Vue Router
- **Back-end:** Go
- **Banco de Dados:** PostgreSQL
- **Autenticação:** token HMAC e bcrypt
- **Containerização:** Docker, Docker Compose

## Pré-requisitos

Para executar o DiviSmart, você precisará ter instalado:

- [Node.js](https://nodejs.org/) 22 e [npm](https://www.npmjs.com/), para o frontend
- [Go](https://go.dev/) 1.27, para rodar a API fora do Docker
- [Docker](https://www.docker.com/) e Docker Compose (recomendado), ou [PostgreSQL](https://www.postgresql.org/) 17 local

## Configuração de Ambiente

Crie um arquivo `.env` na raiz do projeto, baseado no `.env.example`, e preencha as variáveis de ambiente:

Use [.env.example](.env.example) como base. O arquivo completo lista Postgres, `PORT` (porta HTTP da API, padrão 3001), `V_PORT` (porta publicada no host, só em `127.0.0.1`), `SESSION_SECRET` (assinatura do token, pelo menos 32 bytes), origens CORS e `SMTP_*` para o e-mail de redefinição de senha. As sete variáveis da ingestão (`B3_ARQUIVOS_BASE`, `B3_COTAHIST_BASE`, `TESOURO_CKAN_URL`, `CVM_FII_MENSAL_URL`, `INGEST_MIN_INTERVAL`, `INGEST_HTTP_TIMEOUT`, `INGEST_BACKFILL_TIMEOUT`) são opcionais: valor vazio cai no default do código.

`ALLOWED_ORIGINS` é só a origem, sem path e sem barra no fim: `http://localhost:5173` e a origem do GitHub Pages. `FRONTEND_URL` leva o base `/DiviSmart` e não leva barra no fim: `http://localhost:5173/DiviSmart` no dev server e `https://<usuario>.github.io/DiviSmart` no Pages.

A VPS (API, Postgres, Caddy e o timer da ingestão) está em [docs/VPS_SETUP.md](docs/VPS_SETUP.md). O site continua no GitHub Pages.

## Instalação e Execução

### 1. Clone o Repositório

```bash
git clone https://github.com/MatheusTKoch/DiviSmart.git
cd DiviSmart
```

### 2. Instale as Dependências

Instale as dependências do projeto:

```bash
npm install
```

### 3. Suba a infraestrutura com Docker Compose (Recomendado)

```bash
docker compose up --build
```

Isso inicia PostgreSQL, o setup do banco, a ingestão (`ingest`) e a API Go no container `divismart_api`. Na VPS, `npm run deploy` sobe o banco, recria o `db-setup` e a API, e não deixa o `ingest` residente. O backfill do histórico roda à parte:

```bash
docker compose run --rm ingest divismart ingest --mode=backfill
```

O seed não entra no deploy. Na próxima execução manual do seed, com dividend yield nulo, conservadora, moderada e FIIs desempatam por ticker; a arrojada usa o beta depois do backfill. Quantidades já gravadas não são recalculadas.

Para subir só o Postgres no Docker, aplicar o schema e rodar a API Go no host (os containers param ao sair):

```bash
npm start
```

### 4. Execução local (Alternativa sem Docker Compose)

Na raiz do repositório, com o `.env` apontando o Postgres. O módulo Go fica em `backend/`:

```bash
go run -C backend ./cmd/divismart dbsetup
go run -C backend ./cmd/divismart ingest --mode=daily
go run -C backend ./cmd/divismart api
```

A conta demonstrativa, depois que o catálogo existir:

```bash
go run -C backend ./cmd/divismart seed
```

#### Iniciar o Frontend (Vue.js)

```bash
npm run dev
```

O aplicativo fica em `http://localhost:5173/DiviSmart/`. A API padrão do cliente é `http://localhost:3001`, ou `VITE_API_URL`.

## Próximos Passos

- **Finalizar a seção de relatórios:** ampliar a visualização dos dados com gráficos e exportação.
- **Aprimorar a UX/UI:** refinar responsividade, animações e feedbacks visuais.
- **Evoluir a camada de API:** expandir regras de negócio e validações de domínio.