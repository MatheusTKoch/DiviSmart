export type ChangelogDay = {
  date: string;
  items: string[];
};

export type ChangelogRelease = {
  version: string;
  date: string;
  summary: string;
  items?: string[];
  days?: ChangelogDay[];
};

export const changelog: ChangelogRelease[] = [
  {
    version: "2.1.0",
    date: "27/12/2026",
    summary: "Changelog público, cadastro na home e leitura de instrumentos em Latin-1.",
    items: [
      "Página de changelog com o histórico separado por versão.",
      "Botão Registrar ao lado de Ver Demonstração, com o aviso de conta gratuita sem cartão.",
      "Parsing de instrumentos com suporte a Latin-1 e melhor tratamento de erro.",
    ],
  },
  {
    version: "2.0.0",
    date: "25/12/2026",
    summary:
      "Salto da 1.0.0: Dashboard, calendário de dividendos, backend Go e ingestão de arquivos oficiais.",
    days: [
      {
        date: "10/01/2026",
        items: [
          "Login com melhor tratamento de erro.",
          "Scraper de dividendos com retry.",
          "Novos endpoints de carteira.",
        ],
      },
      {
        date: "31/01/2026",
        items: ["Cotações passam a carregar da API."],
      },
      {
        date: "01/02/2026",
        items: [
          "Ativos por carteira.",
          "Menu com layout único; header e sidebar saem das views internas.",
        ],
      },
      {
        date: "06/02/2026",
        items: ["Relatórios com validação e carregamento mais claros."],
      },
      {
        date: "07/02/2026",
        items: [
          "Gráfico de dividendos com ECharts.",
          "Cadastro de FII e Tesouro.",
        ],
      },
      {
        date: "15/02/2026",
        items: ["Sessão com Redis, depois substituída pelo token HMAC."],
      },
      {
        date: "17/02/2026 a 19/02/2026",
        items: [
          "Autenticação por sessão, nome do usuário, toasts e cliente de API centralizado.",
        ],
      },
      {
        date: "20/02/2026 a 21/02/2026",
        items: [
          "Redefinição de senha por e-mail.",
          "Senha com bcrypt.",
          "Setup Docker e Postgres.",
        ],
      },
      {
        date: "22/02/2026",
        items: ["Agregação de dados para o gráfico de dividendos."],
      },
      {
        date: "04/07/2026 a 05/07/2026",
        items: ["Menu de perfil no header."],
      },
      {
        date: "11/07/2026 a 12/07/2026",
        items: [
          "Editar perfil.",
          "Acompanhamento com gráfico.",
          "Relatórios em PDF.",
          "Scrapers diário e frequente.",
        ],
      },
      {
        date: "21/07/2026",
        items: ["Modal de carteira e toasts de feedback."],
      },
      {
        date: "01/08/2026 a 04/08/2026",
        items: [
          "Análise de Ativos.",
          "Campos fundamentalistas.",
          "Scrapers de dividendos.",
        ],
      },
      {
        date: "16/08/2026",
        items: ["Publicação no GitHub Pages, CORS, helmet e página 404."],
      },
      {
        date: "06/09/2026",
        items: ["Notícias via RSS."],
      },
      {
        date: "10/09/2026",
        items: ["Cálculo de beta das ações."],
      },
      {
        date: "25/09/2026",
        items: ["Login de demonstração.", "Beta na análise de ativos."],
      },
      {
        date: "27/09/2026",
        items: ["E-mail de redefinição de senha e toggle de visibilidade."],
      },
      {
        date: "28/09/2026 a 29/09/2026",
        items: [
          "Estados de loading.",
          "Modo demo na carteira.",
          "Tesouro Direto na carteira.",
        ],
      },
      {
        date: "03/10/2026",
        items: [
          "Demo somente leitura.",
          "Token de autenticação.",
          "Quantidade fracionária.",
          "Atributos de Tesouro.",
        ],
      },
      {
        date: "11/10/2026 a 12/10/2026",
        items: ["Redesign visual.", "Sidebar e menu no modo demo."],
      },
      {
        date: "18/10/2026",
        items: ["Testes com Vitest.", "Scrapers sem Axios."],
      },
      {
        date: "12/12/2026",
        items: ["Home de apresentação, página de login e seed da demo."],
      },
      {
        date: "13/12/2026",
        items: ["Backend Go no lugar da API Express, sem Redis."],
      },
      {
        date: "17/12/2026 a 18/12/2026",
        items: [
          "Ingestão de arquivos oficiais de mercado no lugar dos scrapers HTML.",
          "Ajustes de deploy e da VPS.",
        ],
      },
      {
        date: "25/12/2026",
        items: [
          "Dashboard com agenda e totais.",
          "Calendário de dividendos.",
          "Página de notícias.",
          "Landing com módulos.",
          "Ingestão de proventos e cupons de Tesouro.",
        ],
      },
    ],
  },
  {
    version: "1.0.0",
    date: "10/01/2026",
    summary:
      "Primeira versão marcada na sidebar: login, cadastro, carteira, dividendos, relatórios e cotações.",
    items: [
      "Login e cadastro.",
      "Carteira, dividendos e relatórios.",
      "Cotações no menu.",
      "API Express, Postgres e scrapers HTML.",
    ],
  },
];
