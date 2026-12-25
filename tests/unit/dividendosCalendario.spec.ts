import { flushPromises, mount } from "@vue/test-utils";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { createMemoryHistory, createRouter } from "vue-router";
import DividendosCalendario from "../../src/components/Utilitarios/DividendosCalendario.vue";
import api from "../../src/api/main";
import { agendaLoadRange, monthRange } from "../../src/scripts/utils/dashboardAgenda";

vi.mock("../../src/api/main", () => ({
  default: {
    get: vi.fn(),
    post: vi.fn(),
  },
}));

const DIVIDENDOS_VIEW_STORAGE_KEY = "divismart.dividendos.view";

describe("DividendosCalendario", () => {
  beforeEach(() => {
    localStorage.clear();
    vi.mocked(api.get).mockReset();
    vi.mocked(api.post).mockReset();
    vi.stubGlobal(
      "matchMedia",
      vi.fn().mockReturnValue({ matches: true, addEventListener: vi.fn(), removeEventListener: vi.fn() }),
    );
    vi.mocked(api.get).mockResolvedValue({ data: { authenticated: true }, status: 200, headers: {} });
  });

  async function montarCalendario() {
    const router = createRouter({
      history: createMemoryHistory(),
      routes: [
        { path: "/", name: "home", component: { template: "<div />" } },
        { path: "/menu/dividendos/calendario", name: "dividendosCalendario", component: DividendosCalendario },
        { path: "/menu/dividendos/relatorios", name: "dividendosRelatorios", component: { template: "<div />" } },
      ],
    });
    await router.push("/menu/dividendos/calendario");
    await router.isReady();
    const wrapper = mount(DividendosCalendario, { global: { plugins: [router] } });
    await flushPromises();
    return wrapper;
  }

  function asAgendaRows(payload: { acao?: unknown; fii?: unknown; tesouro?: unknown }) {
    const mapRows = (rows: unknown, tipoAtivo: string) =>
      (Array.isArray(rows) ? rows : []).map((raw) => {
        const item = raw as Record<string, unknown>;
        const quantidade = Number(item.Quantidade || 0);
        const valorPorCota = Number(item.ValorPagamento || 0);
        return {
          tipoAtivo,
          ticker: item.Ticker ?? "",
          nome: item.Descricao ?? item.Ticker ?? "Ativo",
          dataPagamento: item.DataPagamento,
          dataCom: item.DataCom ?? item.datacom ?? null,
          tipoProvento: item.TipoProvento ?? item.tipoProvento ?? null,
          status: item.Status ?? item.status ?? null,
          valorPorCota: item.ValorPagamento,
          quantidade: item.Quantidade,
          valorTotal: (valorPorCota * quantidade).toFixed(2),
        };
      });
    return [...mapRows(payload.acao, "acao"), ...mapRows(payload.fii, "fii"), ...mapRows(payload.tesouro, "tesouro")];
  }

  function mockAgenda(payload: { acao?: unknown; fii?: unknown; tesouro?: unknown }) {
    vi.mocked(api.post).mockImplementation(async (url: string) => {
      if (url === "/carteira_load") {
        return {
          data: [
            { CarteiraID: 7, Nome: "Principal" },
            { CarteiraID: 9, Nome: "Reserva" },
          ],
          status: 200,
          headers: {},
        };
      }
      if (url === "/dividendos_agenda") {
        return {
          data: asAgendaRows(payload),
          status: 200,
          headers: {},
        };
      }
      return { data: {}, status: 200, headers: {} };
    });
  }

  it("carrega a carteira escolhida, mostra Dias/Lista e o subnav", async () => {
    mockAgenda({});
    const wrapper = await montarCalendario();

    expect(wrapper.text()).toContain("Calendário de Pagamentos");
    expect(wrapper.text()).toContain("Calendário de Pagamentos");
    expect(wrapper.find('a[href="/menu/dividendos/relatorios"]').exists() || wrapper.text().includes("Relatórios")).toBe(true);
    expect(wrapper.find('[role="tablist"]').exists()).toBe(true);
    expect(wrapper.find('[role="tab"][aria-selected="true"]').text()).toBe("Dias");
    expect(wrapper.text()).toContain("Hoje");
    expect(wrapper.text()).toContain("Todos");
    expect(wrapper.text()).toContain("Ações");
    expect(wrapper.text()).toContain("FIIs");
    expect(wrapper.text()).toContain("quantidade atual da posição");
    expect(wrapper.text()).toContain("Nenhum provento encontrado neste mês.");
    expect(wrapper.find("#calendario-carteira").exists()).toBe(true);
    expect((wrapper.find("#calendario-carteira").element as HTMLSelectElement).value).toBe("7");

    const dividendosCall = vi.mocked(api.post).mock.calls.find((call) => call[0] === "/dividendos_agenda");
    expect(dividendosCall?.[1]).toMatchObject({ cID: 7 });
    expect(wrapper.text()).not.toContain("Data Com");
  });

  it("mostra a lista vazia com o texto combinado e persiste a visão", async () => {
    mockAgenda({});
    const wrapper = await montarCalendario();

    const listaTab = wrapper.findAll('[role="tab"]').find((tab) => tab.text() === "Lista");
    await listaTab!.trigger("click");
    await flushPromises();

    expect(wrapper.text()).toContain("Nenhum provento encontrado neste mês.");
    expect(localStorage.getItem(DIVIDENDOS_VIEW_STORAGE_KEY)).toBe("lista");
  });

  it("lista pagamentos, filtra FIIs e deixa Tesouro só no histórico de pagos", async () => {
    const now = new Date();
    const year = now.getFullYear();
    const month = String(now.getMonth() + 1).padStart(2, "0");
    mockAgenda({
      acao: [
        {
          DataPagamento: `${year}-${month}-10T00:00:00.000Z`,
          ValorPagamento: "1.21",
          Quantidade: 100,
          Ticker: "PETR4",
          Descricao: "Petrobras",
          TipoProvento: "Dividendo",
          Status: "pago",
        },
      ],
      fii: [
        {
          DataPagamento: `${year}-${month}-15T00:00:00.000Z`,
          ValorPagamento: "0.90",
          Quantidade: 10,
          Ticker: "HGLG11",
          Descricao: "Logística",
          TipoProvento: "Rendimento",
          Status: "pago",
        },
      ],
      tesouro: [
        {
          DataPagamento: `${year}-${month}-18T00:00:00.000Z`,
          Status: "pago",
          ValorPagamento: "12.00",
          Quantidade: 1,
          Ticker: "",
          Descricao: "Tesouro Selic 2029",
        },
      ],
    });

    const wrapper = await montarCalendario();
    expect(wrapper.text()).toContain("PETR4");
    expect(wrapper.text()).toContain("HGLG11");
    expect(wrapper.find(".month-grid").text()).not.toContain("Tesouro Selic 2029");
    expect(wrapper.find(".paid-history").text()).toContain("Tesouro Selic 2029");

    const acoesBtn = wrapper.findAll("button").find((btn) => btn.text() === "Ações");
    await acoesBtn!.trigger("click");
    expect(wrapper.find(".month-grid").text()).toContain("PETR4");
    expect(wrapper.find(".month-grid").text()).not.toContain("HGLG11");

    const listaTab = wrapper.findAll('[role="tab"]').find((tab) => tab.text() === "Lista");
    await listaTab!.trigger("click");
    expect(wrapper.text()).toContain("Petrobras");
    expect(wrapper.text()).toContain("Valor por cota");
    expect(wrapper.text()).toContain("Quantidade");
    expect(wrapper.text()).toContain("Dividendo");
    expect(wrapper.text()).toContain("Pago");
    expect(wrapper.find(".paid-history").text()).toContain("Tesouro Selic 2029");
  });

  it("mostra o alternador Data Com quando a linha traz datacom", async () => {
    const now = new Date();
    const year = now.getFullYear();
    const month = String(now.getMonth() + 1).padStart(2, "0");
    mockAgenda({
      acao: [
        {
          DataPagamento: `${year}-${month}-20T00:00:00.000Z`,
          DataCom: `${year}-${month}-04`,
          ValorPagamento: "0.40",
          Quantidade: 8,
          Ticker: "WEGE3",
          Descricao: "WEG",
        },
      ],
    });

    const wrapper = await montarCalendario();
    expect(wrapper.text()).toContain("Data Com");
    expect(wrapper.text()).toContain("Data Pagamento");
  });

  it("mostra mais quando o dia tem mais de três pagamentos", async () => {
    const now = new Date();
    const year = now.getFullYear();
    const month = String(now.getMonth() + 1).padStart(2, "0");
    mockAgenda({
      acao: [1, 2, 3, 4].map((n) => ({
        DataPagamento: `${year}-${month}-11T00:00:00.000Z`,
        ValorPagamento: "1.00",
        Quantidade: n,
        Ticker: `ACAO${n}`,
        Descricao: `Ação ${n}`,
      })),
    });

    const wrapper = await montarCalendario();
    expect(wrapper.text()).toContain("mais");
    expect(wrapper.find(".month-grid").text()).not.toContain("ACAO4");
    await wrapper.find(".mais-btn").trigger("click");
    expect(wrapper.find(".month-grid").text()).toContain("ACAO4");
  });

  it("não lista Tesouro previsto no histórico de pagos", async () => {
    const now = new Date();
    const year = now.getFullYear();
    const month = String(now.getMonth() + 1).padStart(2, "0");
    mockAgenda({
      tesouro: [
        {
          DataPagamento: `${year}-${month}-10T00:00:00.000Z`,
          Status: "pago",
          ValorPagamento: "12.00",
          Quantidade: 1,
          Descricao: "Tesouro pago",
        },
        {
          DataPagamento: `${year}-${month}-10T00:00:00.000Z`,
          Status: "previsto",
          ValorPagamento: "8.00",
          Quantidade: 1,
          Descricao: "Tesouro previsto",
        },
      ],
    });

    const wrapper = await montarCalendario();
    expect(wrapper.find(".month-grid").text()).not.toContain("Tesouro pago");
    expect(wrapper.find(".month-grid").text()).not.toContain("Tesouro previsto");
    expect(wrapper.find(".paid-history").text()).toContain("Tesouro pago");
    expect(wrapper.find(".paid-history").text()).not.toContain("Tesouro previsto");
  });

  it("recarrega a janela de pagamento ao ativar Data Com e mostra a linha do mês seguinte", async () => {
    const now = new Date();
    const year = now.getFullYear();
    const monthIndex = now.getMonth();
    const month = String(monthIndex + 1).padStart(2, "0");
    const next = new Date(year, monthIndex + 1, 15);
    const nextYear = next.getFullYear();
    const nextMonth = String(next.getMonth() + 1).padStart(2, "0");
    const discoveryRange = agendaLoadRange(year, monthIndex);

    vi.mocked(api.post).mockImplementation(async (url: string, body?: { dataInicial?: string; dataFinal?: string }) => {
      if (url === "/carteira_load") {
        return { data: [{ CarteiraID: 7, Nome: "Principal" }], status: 200, headers: {} };
      }
      if (url === "/dividendos_agenda") {
        const incluiPagamentoSeguinte =
          Boolean(body?.dataFinal) && String(body?.dataFinal) >= `${nextYear}-${nextMonth}-15`;
        return {
          data: asAgendaRows({
            acao: [
              {
                DataPagamento: `${year}-${month}-20T00:00:00.000Z`,
                DataCom: `${year}-${month}-04`,
                ValorPagamento: "0.40",
                Quantidade: 8,
                Ticker: "WEGE3",
                Descricao: "WEG",
              },
              ...(incluiPagamentoSeguinte
                ? [
                    {
                      DataPagamento: `${nextYear}-${nextMonth}-15T00:00:00.000Z`,
                      DataCom: `${year}-${month}-20`,
                      ValorPagamento: "1.10",
                      Quantidade: 10,
                      Ticker: "PETR4",
                      Descricao: "Petrobras",
                    },
                  ]
                : []),
            ],
          }),
          status: 200,
          headers: {},
        };
      }
      return { data: {}, status: 200, headers: {} };
    });

    const wrapper = await montarCalendario();
    const firstLoad = vi.mocked(api.post).mock.calls.find((call) => call[0] === "/dividendos_agenda");
    expect(firstLoad?.[1]).toMatchObject({ cID: 7, ...discoveryRange });
    expect(wrapper.find(".month-grid").text()).toContain("WEGE3");
    expect(wrapper.find(".month-grid").text()).not.toContain("PETR4");

    const dataComBtn = wrapper.findAll("button").find((btn) => btn.text() === "Data Com");
    await dataComBtn!.trigger("click");
    await flushPromises();

    expect(wrapper.find(".month-grid").text()).toContain("PETR4");
    expect(wrapper.find(".month-grid").text()).toContain("WEGE3");
  });

  it("mostra o toggle e a linha de Data Com quando o mês não tem pagamento, mas há pagamento posterior", async () => {
    const now = new Date();
    const year = now.getFullYear();
    const monthIndex = now.getMonth();
    const month = String(monthIndex + 1).padStart(2, "0");
    const next = new Date(year, monthIndex + 1, 15);
    const nextYear = next.getFullYear();
    const nextMonth = String(next.getMonth() + 1).padStart(2, "0");
    const discoveryRange = agendaLoadRange(year, monthIndex);
    const displayedMonth = monthRange(year, monthIndex);

    vi.mocked(api.post).mockImplementation(async (url: string, body?: { dataInicial?: string; dataFinal?: string }) => {
      if (url === "/carteira_load") {
        return { data: [{ CarteiraID: 7, Nome: "Principal" }], status: 200, headers: {} };
      }
      if (url === "/dividendos_agenda") {
        const janelaMaiorQueOMes =
          String(body?.dataInicial || "") < displayedMonth.dataInicial ||
          String(body?.dataFinal || "") > displayedMonth.dataFinal;
        return {
          data: asAgendaRows({
            acao: janelaMaiorQueOMes
              ? [
                  {
                    DataPagamento: `${nextYear}-${nextMonth}-15T00:00:00.000Z`,
                    DataCom: `${year}-${month}-20`,
                    ValorPagamento: "1.10",
                    Quantidade: 10,
                    Ticker: "PETR4",
                    Descricao: "Petrobras",
                  },
                ]
              : [],
          }),
          status: 200,
          headers: {},
        };
      }
      return { data: {}, status: 200, headers: {} };
    });

    const wrapper = await montarCalendario();
    const firstLoad = vi.mocked(api.post).mock.calls.find((call) => call[0] === "/dividendos_agenda");
    expect(firstLoad?.[1]).toMatchObject({ cID: 7, ...discoveryRange });
    expect(wrapper.find(".month-grid").text()).not.toContain("PETR4");
    expect(wrapper.text()).toContain("Data Com");
    expect(wrapper.text()).toContain("Data Pagamento");

    const dataComBtn = wrapper.findAll("button").find((btn) => btn.text() === "Data Com");
    await dataComBtn!.trigger("click");
    await flushPromises();

    expect(wrapper.find(".month-grid").text()).toContain("PETR4");
  });
});
