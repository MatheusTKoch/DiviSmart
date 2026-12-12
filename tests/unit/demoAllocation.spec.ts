import { describe, expect, it } from "vitest";
import {
  CAPITAL_DEMO,
  PERFIS_DEMO,
  catalogoInsuficiente,
  classificarTesouro,
  dividirValor,
  escolherAcoes,
  escolherTesouros,
  montarCarteira,
  quantidadeTesouro,
  valoresPorClasse,
} from "../../src/scripts/demoAllocation.js";

const acoes = [
  { acaoid: 1, ticker: "AAAA3", dividendyield: 12, beta: 0.4, precoatual: 10 },
  { acaoid: 2, ticker: "BBBB3", dividendyield: 8, beta: 0.8, precoatual: 20 },
  { acaoid: 3, ticker: "CCCC3", dividendyield: 4, beta: 1.1, precoatual: 30 },
  { acaoid: 4, ticker: "DDDD3", dividendyield: 1, beta: 1.8, precoatual: 40 },
];

const fiis = [
  { fundoimobiliarioid: 1, ticker: "AAAA11", dividendyield: 13, precoatual: 100 },
  { fundoimobiliarioid: 2, ticker: "BBBB11", dividendyield: 9, precoatual: 90 },
  { fundoimobiliarioid: 3, ticker: "CCCC11", dividendyield: 6, precoatual: 80 },
  { fundoimobiliarioid: 4, ticker: "DDDD11", dividendyield: 2, precoatual: 70 },
];

const tesouros = [
  {
    tesouroid: 1,
    descricao: "Tesouro Selic 2028",
    investimentominimo: 180.48,
    vencimento: "2028-03-01",
  },
  {
    tesouroid: 2,
    descricao: "Tesouro IPCA+ 2040",
    investimentominimo: 16.71,
    vencimento: "2040-08-15",
  },
  {
    tesouroid: 3,
    descricao: "Tesouro Prefixado 2032",
    investimentominimo: 4.62,
    vencimento: "2032-01-01",
  },
];

const catalogo = { acoes, fiis, tesouros };

describe("classificarTesouro", () => {
  it("identifica Selic, IPCA e prefixado pelo nome", () => {
    expect(classificarTesouro("Tesouro Selic 2028")).toBe("selic");
    expect(classificarTesouro("Tesouro IPCA+ 2040")).toBe("ipca");
    expect(classificarTesouro("Tesouro Prefixado 2032")).toBe("prefixado");
    expect(classificarTesouro("Tesouro Renda+")).toBe("outro");
  });
});

describe("dividirValor", () => {
  it("reparte o valor em centavos sem perder resto", () => {
    expect(dividirValor(100, 3)).toEqual([33.34, 33.33, 33.33]);
    expect(dividirValor(100, 3).reduce((a, b) => a + b, 0)).toBeCloseTo(100, 2);
  });
});

describe("alocação por perfil", () => {
  it("soma 100% do capital em cada perfil", () => {
    for (const perfil of PERFIS_DEMO) {
      const valores = valoresPorClasse(CAPITAL_DEMO, perfil);
      const total = valores.tesouro + valores.fii + valores.acoes;
      expect(total).toBe(CAPITAL_DEMO);
      expect(valores.tesouro / CAPITAL_DEMO).toBeCloseTo(perfil.tesouro / 100, 5);
    }
  });

  it("prioriza Selic na conservadora e prefixado na arrojada", () => {
    expect(
      escolherTesouros(tesouros, "conservadora", 2).map((item) => item.descricao),
    ).toEqual(["Tesouro Selic 2028", "Tesouro IPCA+ 2040"]);
    expect(
      escolherTesouros(tesouros, "arrojada", 1).map((item) => item.descricao),
    ).toEqual(["Tesouro Prefixado 2032"]);
  });

  it("escolhe ações de dividendos na conservadora e beta alto na arrojada", () => {
    expect(escolherAcoes(acoes, "conservadora", 2).map((item) => item.ticker)).toEqual([
      "AAAA3",
      "BBBB3",
    ]);
    expect(escolherAcoes(acoes, "arrojada", 2).map((item) => item.ticker)).toEqual([
      "DDDD3",
      "CCCC3",
    ]);
  });

  it("monta a conservadora com 70/20/10 e quantidade de Tesouro pela fração de 0,01", () => {
    const conservadora = PERFIS_DEMO[0];
    const carteira = montarCarteira(conservadora, catalogo);

    expect(carteira.valores).toEqual({ tesouro: 7000, fii: 2000, acoes: 1000 });
    expect(carteira.tesouro.map((item) => item.descricao)).toEqual([
      "Tesouro Selic 2028",
      "Tesouro IPCA+ 2040",
    ]);
    expect(quantidadeTesouro(3500, 180.48)).toBeCloseTo(0.194, 3);
    expect(carteira.acoes.reduce((soma, item) => soma + item.valorinvestido, 0)).toBe(
      1000,
    );
  });

  it("recusa catálogo vazio", () => {
    expect(catalogoInsuficiente({ acoes: [], fiis: [{}], tesouros: [{}] })).toEqual([
      "ações",
    ]);
    expect(() => montarCarteira(PERFIS_DEMO[0], { acoes: [], fiis: [], tesouros: [] })).toThrow(
      /ações/,
    );
  });
});
