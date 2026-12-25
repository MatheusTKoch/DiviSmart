import { flushPromises, mount } from "@vue/test-utils";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { createMemoryHistory, createRouter } from "vue-router";
import Dashboard from "../../src/components/Utilitarios/Dashboard.vue";
import api from "../../src/api/main";
import { lastTwelveMonthsRange } from "../../src/scripts/utils/dashboardAgenda";

vi.mock("../../src/api/main", () => ({
  default: {
    get: vi.fn(),
    post: vi.fn(),
  },
}));

vi.mock("../../src/components/UI/DividendosChart.vue", () => ({
  default: { template: "<div class='chart-stub' />" },
}));

vi.mock("../../src/components/Utilitarios/Cotacoes.vue", () => ({
  default: { template: "<div class='cotacoes-stub'>Cotações</div>" },
}));

describe("Dashboard", () => {
  beforeEach(() => {
    vi.mocked(api.get).mockReset();
    vi.mocked(api.post).mockReset();
    vi.stubGlobal(
      "matchMedia",
      vi.fn().mockReturnValue({ matches: true, addEventListener: vi.fn(), removeEventListener: vi.fn() }),
    );
  });

  async function montarDashboard() {
    const router = createRouter({
      history: createMemoryHistory(),
      routes: [
        { path: "/", name: "home", component: { template: "<div />" } },
        { path: "/menu", name: "menuHome", component: Dashboard },
        { path: "/menu/carteira", name: "carteira", component: { template: "<div />" } },
      ],
    });
    await router.push("/menu");
    await router.isReady();
    const wrapper = mount(Dashboard, { global: { plugins: [router] } });
    await flushPromises();
    return wrapper;
  }

  it("monta as seções, escolhe a primeira carteira e não quebra com dividendos vazios", async () => {
    vi.mocked(api.get).mockResolvedValue({
      data: { Nome: "Matheus" },
      status: 200,
      headers: {},
    });
    vi.mocked(api.post).mockImplementation(async (url: string) => {
      if (url === "/carteira_load") {
        return { data: [{ CarteiraID: 7, Nome: "Principal" }], status: 200, headers: {} };
      }
      if (url === "/carteira_dados") {
        return { data: { valores: 1500 }, status: 200, headers: {} };
      }
      if (url === "/dividendos_agenda") {
        return { data: [], status: 200, headers: {} };
      }
      return { data: {}, status: 200, headers: {} };
    });

    const wrapper = await montarDashboard();

    expect(wrapper.text()).toContain("Olá Matheus");
    expect(wrapper.text()).toContain("Criar/Acompanhar Carteira");
    expect(wrapper.text()).toContain("Total investido");
    expect(wrapper.text()).toContain("Proventos do mês");
    expect(wrapper.text()).toContain("Agenda de dividendos por dia");
    expect(wrapper.text()).toContain("Nenhum pagamento de dividendos neste mês.");
    expect(wrapper.text()).toContain("Valores estimados com base na quantidade atual da posição.");
    expect(wrapper.text()).toContain("Gráfico de proventos por mês");
    expect(wrapper.find(".cotacoes-stub").exists()).toBe(true);
    expect(wrapper.text()).not.toContain("Notícias");
    expect(wrapper.findAll("section")).toHaveLength(4);

    const dividendosCall = vi.mocked(api.post).mock.calls.find((call) => call[0] === "/dividendos_agenda");
    expect(dividendosCall?.[1]).toMatchObject({ cID: 7, ...lastTwelveMonthsRange() });
    expect(wrapper.text()).toContain("últimos 12 meses");
  });

  it("agrupa pagamentos do mês por dia", async () => {
    vi.mocked(api.get).mockResolvedValue({
      data: { Nome: "Ana" },
      status: 200,
      headers: {},
    });
    vi.mocked(api.post).mockImplementation(async (url: string) => {
      if (url === "/carteira_load") {
        return { data: [{ CarteiraID: 3, Nome: "Renda" }], status: 200, headers: {} };
      }
      if (url === "/carteira_dados") {
        return { data: { valores: 800 }, status: 200, headers: {} };
      }
      if (url === "/dividendos_agenda") {
        return {
          data: [
            {
              tipoAtivo: "acao",
              ticker: "PETR4",
              nome: "Petrobras",
              dataPagamento: "2026-12-23T00:00:00.000Z",
              dataCom: "2026-12-07T00:00:00.000Z",
              tipoProvento: "Dividendo",
              status: "pago",
              valorPorCota: "1.21",
              quantidade: 100,
              valorTotal: "121.00",
            },
            {
              tipoAtivo: "tesouro",
              ticker: "",
              nome: "Tesouro IPCA+ 2035",
              dataPagamento: "2026-12-15T00:00:00.000Z",
              dataCom: null,
              tipoProvento: "Cupom",
              status: "pago",
              valorPorCota: "12.00",
              quantidade: "1.000",
              valorTotal: "12.00",
            },
          ],
          status: 200,
          headers: {},
        };
      }
      return { data: {}, status: 200, headers: {} };
    });

    const wrapper = await montarDashboard();
    expect(wrapper.text()).toContain("PETR4");
    expect(wrapper.text()).toContain("Petrobras");
    expect(wrapper.text()).toContain("Dividendo");
    expect(wrapper.text()).toContain("Pago");
    expect(wrapper.text()).not.toContain("Tesouro IPCA+ 2035");
    expect(wrapper.text()).not.toContain("Cupom");
    expect(wrapper.text()).toContain("R$");
    expect(wrapper.findAll(".asset-avatar").map((node) => node.text())).toContain("PETR");
  });
});
