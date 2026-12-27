# Changelog

Histórico do DiviSmart separado por versão. A versão atual está em [`src/version.ts`](src/version.ts).

## 2.1.0 — 27/12/2026

Changelog público, cadastro na home e leitura de instrumentos em Latin-1.

- Página de changelog com o histórico separado por versão.
- Botão Registrar ao lado de Ver Demonstração, com o aviso de conta gratuita sem cartão.
- Parsing de instrumentos com suporte a Latin-1 e melhor tratamento de erro.

## 2.0.0 — 25/12/2026

Salto da 1.0.0: Dashboard, calendário de dividendos, backend Go e ingestão de arquivos oficiais. A sidebar permaneceu em 1.0.0 até esta data.

### 10/01/2026

- Login com melhor tratamento de erro.
- Scraper de dividendos com retry.
- Novos endpoints de carteira.

### 31/01/2026

- Cotações passam a carregar da API.

### 01/02/2026

- Ativos por carteira.
- Menu com layout único; header e sidebar saem das views internas.

### 06/02/2026

- Relatórios com validação e carregamento mais claros.

### 07/02/2026

- Gráfico de dividendos com ECharts.
- Cadastro de FII e Tesouro.

### 15/02/2026

- Sessão com Redis, depois substituída pelo token HMAC.

### 17/02/2026 a 19/02/2026

- Autenticação por sessão, nome do usuário, toasts e cliente de API centralizado.

### 20/02/2026 a 21/02/2026

- Redefinição de senha por e-mail.
- Senha com bcrypt.
- Setup Docker e Postgres.

### 22/02/2026

- Agregação de dados para o gráfico de dividendos.

### 04/07/2026 a 05/07/2026

- Menu de perfil no header.

### 11/07/2026 a 12/07/2026

- Editar perfil.
- Acompanhamento com gráfico.
- Relatórios em PDF.
- Scrapers diário e frequente.

### 21/07/2026

- Modal de carteira e toasts de feedback.

### 01/08/2026 a 04/08/2026

- Análise de Ativos.
- Campos fundamentalistas.
- Scrapers de dividendos.

### 16/08/2026

- Publicação no GitHub Pages, CORS, helmet e página 404.

### 06/09/2026

- Notícias via RSS.

### 10/09/2026

- Cálculo de beta das ações.

### 25/09/2026

- Login de demonstração.
- Beta na análise de ativos.

### 27/09/2026

- E-mail de redefinição de senha e toggle de visibilidade.

### 28/09/2026 a 29/09/2026

- Estados de loading.
- Modo demo na carteira.
- Tesouro Direto na carteira.

### 03/10/2026

- Demo somente leitura.
- Token de autenticação.
- Quantidade fracionária.
- Atributos de Tesouro.

### 11/10/2026 a 12/10/2026

- Redesign visual.
- Sidebar e menu no modo demo.

### 18/10/2026

- Testes com Vitest.
- Scrapers sem Axios.

### 12/12/2026

- Home de apresentação, página de login e seed da demo.

### 13/12/2026

- Backend Go no lugar da API Express, sem Redis.

### 17/12/2026 a 18/12/2026

- Ingestão de arquivos oficiais de mercado no lugar dos scrapers HTML.
- Ajustes de deploy e da VPS.

### 25/12/2026

- Dashboard com agenda e totais.
- Calendário de dividendos.
- Página de notícias.
- Landing com módulos.
- Ingestão de proventos e cupons de Tesouro.

## 1.0.0 — 10/01/2026

Primeira versão marcada na sidebar: login, cadastro, carteira, dividendos, relatórios e cotações.

- Login e cadastro.
- Carteira, dividendos e relatórios.
- Cotações no menu.
- API Express, Postgres e scrapers HTML.
