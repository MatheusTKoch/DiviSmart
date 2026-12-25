import { describe, expect, it } from "vitest";
import {
  agendaLoadRange,
  asDividendList,
  avatarLabel,
  buildMonthGrid,
  calendarAgendaItems,
  currentMonthRange,
  filterCalendarItems,
  lastTwelveMonthKeys,
  lastTwelveMonthsRange,
  paidTesouroLoadItems,
  groupDividendosByDay,
  monthNavLabel,
  monthRange,
  normalizeAgenda,
  normalizeDividendos,
  paidHistoryItems,
  rowsHaveDataCom,
  sortByActiveDate,
} from "../../src/scripts/utils/dashboardAgenda";

describe("dashboardAgenda", () => {
  it("trata tabelas vazias ou inválidas sem quebrar", () => {
    expect(asDividendList(null)).toEqual([]);
    expect(asDividendList(undefined)).toEqual([]);
    expect(asDividendList({})).toEqual([]);
    expect(normalizeDividendos(null, undefined)).toEqual([]);
    expect(groupDividendosByDay([])).toEqual([]);
  });

  it("agrupa ações e FIIs pelo dia de DataPagamento", () => {
    const itens = normalizeDividendos(
      [
        {
          DataPagamento: "2026-12-23T00:00:00.000Z",
          ValorPagamento: "1.21",
          Quantidade: 100,
          Ticker: "PETR4",
          Descricao: "Petrobras",
        },
      ],
      [
        {
          DataPagamento: "2026-12-15T00:00:00.000Z",
          ValorPagamento: "0.90",
          Quantidade: 10,
          Ticker: "HGLG11",
          Descricao: "Logística",
        },
        {
          DataPagamento: "2026-12-23T03:00:00.000Z",
          ValorPagamento: "1.00",
          Quantidade: 5,
          Ticker: "MXRF11",
          Descricao: "Maxi Renda",
        },
      ],
    );

    const grupos = groupDividendosByDay(itens);
    expect(grupos.map((grupo) => grupo.dia)).toEqual(["2026-12-15", "2026-12-23"]);
    expect(grupos[1].itens).toHaveLength(2);
    expect(grupos[1].total).toBeCloseTo(126);
    expect(avatarLabel("PETR4", "Petrobras")).toBe("PETR");
  });

  it("usa o primeiro e o último dia do mês corrente", () => {
    expect(currentMonthRange(new Date(2026, 11, 25))).toEqual({
      dataInicial: "2026-12-01",
      dataFinal: "2026-12-31",
    });
    expect(monthRange(2026, 1)).toEqual({
      dataInicial: "2026-02-01",
      dataFinal: "2026-02-28",
    });
    expect(monthNavLabel(2026, 11).toLowerCase()).toContain("dezembro");
    expect(monthNavLabel(2026, 11)).toContain("2026");
  });

  it("exclui Tesouro do calendário e mantém no histórico de pagos", () => {
    const itens = normalizeDividendos(
      [
        {
          DataPagamento: "2026-12-10T00:00:00.000Z",
          ValorPagamento: "1.00",
          Quantidade: 10,
          Ticker: "PETR4",
          Descricao: "Petrobras",
        },
      ],
      [],
      [
        {
          DataPagamento: "2026-12-12T00:00:00.000Z",
          ValorPagamento: "20.00",
          Quantidade: 2,
          Ticker: "",
          Descricao: "Tesouro IPCA+ 2035",
        },
      ],
    );

    expect(calendarAgendaItems(itens).map((item) => item.ticker)).toEqual(["PETR4"]);
    expect(paidHistoryItems(itens, new Date(2026, 11, 25))).toHaveLength(1);
    expect(paidHistoryItems(itens, new Date(2026, 11, 25))[0].nome).toBe("Tesouro IPCA+ 2035");
    expect(filterCalendarItems(itens, "todos", "pagamento", 2026, 11)).toHaveLength(1);
  });

  it("lista no histórico só Tesouro pago e ignora previsto ou pagamento futuro", () => {
    const itens = normalizeDividendos(
      [],
      [],
      [
        {
          DataPagamento: "2026-12-12T00:00:00.000Z",
          ValorPagamento: "20.00",
          Quantidade: 1,
          Descricao: "Tesouro pago sem status",
        },
        {
          DataPagamento: "2026-12-12T00:00:00.000Z",
          Status: "previsto",
          ValorPagamento: "20.00",
          Quantidade: 1,
          Descricao: "Tesouro previsto",
        },
        {
          DataPagamento: "2026-12-30T00:00:00.000Z",
          ValorPagamento: "20.00",
          Quantidade: 1,
          Descricao: "Tesouro futuro",
        },
        {
          DataPagamento: "2027-01-10T00:00:00.000Z",
          Status: "pago",
          ValorPagamento: "20.00",
          Quantidade: 1,
          Descricao: "Tesouro pago com status",
        },
      ],
    );

    const pagos = paidHistoryItems(itens, new Date(2026, 11, 25));
    expect(pagos.map((item) => item.nome)).toEqual([
      "Tesouro pago sem status",
      "Tesouro pago com status",
    ]);
    expect(paidHistoryItems(itens, new Date(2026, 11, 25), 2026, 11).map((item) => item.nome)).toEqual([
      "Tesouro pago sem status",
    ]);
    expect(calendarAgendaItems(itens)).toEqual([]);
  });

  it("carrega uma janela de pagamento maior que o mês exibido", () => {
    expect(agendaLoadRange(2026, 11)).toEqual({
      dataInicial: "2026-11-01",
      dataFinal: "2027-03-31",
    });
  });

  it("mantém no mês de Data Com a linha paga no mês seguinte", () => {
    const itens = normalizeDividendos(
      [
        {
          DataPagamento: "2027-01-15T00:00:00.000Z",
          DataCom: "2026-12-20",
          ValorPagamento: "1.00",
          Quantidade: 10,
          Ticker: "PETR4",
          Descricao: "Petrobras",
        },
      ],
      [],
    );

    expect(filterCalendarItems(itens, "todos", "datacom", 2026, 11).map((item) => item.ticker)).toEqual([
      "PETR4",
    ]);
    expect(filterCalendarItems(itens, "todos", "datacom", 2027, 0)).toEqual([]);
    expect(filterCalendarItems(itens, "todos", "pagamento", 2026, 11)).toEqual([]);
    expect(filterCalendarItems(itens, "todos", "pagamento", 2027, 0).map((item) => item.ticker)).toEqual([
      "PETR4",
    ]);
  });

  it("detecta Data Com e ordena a lista pela data ativa", () => {
    const itens = normalizeDividendos(
      [
        {
          DataPagamento: "2026-12-20T00:00:00.000Z",
          DataCom: "2026-12-05",
          ValorPagamento: "0.50",
          Quantidade: 4,
          Ticker: "VALE3",
          Descricao: "Vale",
        },
        {
          DataPagamento: "2026-12-08T00:00:00.000Z",
          ValorPagamento: "0.20",
          Quantidade: 2,
          Ticker: "ITUB4",
          Descricao: "Itaú",
        },
      ],
      [],
    );

    expect(rowsHaveDataCom(itens)).toBe(true);
    expect(sortByActiveDate(itens, "pagamento").map((item) => item.ticker)).toEqual(["ITUB4", "VALE3"]);
    expect(sortByActiveDate(itens, "datacom").map((item) => item.ticker)).toEqual(["VALE3", "ITUB4"]);
  });

  it("normaliza o payload de /dividendos_agenda com datacom, tipo e status", () => {
    const itens = normalizeAgenda([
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
    ]);
    expect(itens).toHaveLength(1);
    expect(itens[0].dataCom).toBe("2026-12-07");
    expect(itens[0].tipoProvento).toBe("Dividendo");
    expect(itens[0].status).toBe("pago");
    expect(itens[0].valorTotal).toBeCloseTo(121);
  });

  it("monta a grade mensal começando no domingo", () => {
    const cells = buildMonthGrid(2026, 11);
    expect(cells.length % 7).toBe(0);
    expect(cells[0].inMonth).toBe(false);
    expect(cells.find((cell) => cell.date === "2026-12-01")?.day).toBe(1);
    expect(cells.filter((cell) => cell.inMonth)).toHaveLength(31);
  });

  it("monta a janela e as chaves dos últimos 12 meses", () => {
    const now = new Date(2026, 11, 25);
    expect(lastTwelveMonthsRange(now)).toEqual({
      dataInicial: "2026-01-01",
      dataFinal: "2026-12-31",
    });
    expect(lastTwelveMonthKeys(now)).toEqual([
      "2026-01",
      "2026-02",
      "2026-03",
      "2026-04",
      "2026-05",
      "2026-06",
      "2026-07",
      "2026-08",
      "2026-09",
      "2026-10",
      "2026-11",
      "2026-12",
    ]);
  });

  it("mantém só cupons pagos do Tesouro na lista de relatórios", () => {
    const pagos = paidTesouroLoadItems(
      [
        {
          DataPagamento: "2026-12-10T00:00:00.000Z",
          Status: "pago",
          Descricao: "Tesouro pago",
        },
        {
          DataPagamento: "2026-12-20T00:00:00.000Z",
          Status: "previsto",
          Descricao: "Tesouro previsto",
        },
      ],
      new Date(2026, 11, 25),
    );
    expect(pagos.map((item) => item.Descricao)).toEqual(["Tesouro pago"]);
  });
});
