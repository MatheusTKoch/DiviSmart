import { describe, expect, it } from "vitest";
import { mesAnoCompetencia, rotuloTaxa, subtituloTaxa } from "../../src/scripts/utils/marketLabels";

describe("rotuloTaxa", () => {
  it("cobre os quatro indexadores", () => {
    expect(rotuloTaxa("selic", 0.04)).toBe("Selic + 0,04 p.p.");
    expect(rotuloTaxa("prefixado", 13.57)).toBe("13,57% a.a.");
    expect(rotuloTaxa("ipca", 7.82)).toBe("IPCA + 7,82% a.a.");
    expect(rotuloTaxa("igpm", 7.61)).toBe("IGPM + 7,61% a.a.");
  });
});

describe("subtituloTaxa", () => {
  it("cobre os quatro indexadores", () => {
    expect(subtituloTaxa("selic")).toBe("Acréscimo sobre a Selic, em ponto percentual");
    expect(subtituloTaxa("prefixado")).toBe("Taxa nominal ao ano");
    expect(subtituloTaxa("ipca")).toBe("Acréscimo sobre o IPCA ao ano");
    expect(subtituloTaxa("igpm")).toBe("Acréscimo sobre o IGP-M ao ano");
  });
});

describe("mesAnoCompetencia", () => {
  it("lê o mês dos dez primeiros caracteres, sem fuso", () => {
    expect(mesAnoCompetencia("2026-10-01")).toBe("10/2026");
    expect(mesAnoCompetencia("2026-10-01T00:00:00.000Z")).toBe("10/2026");
  });
});
