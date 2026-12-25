import { describe, expect, it } from "vitest";
import { accumulateSeries, formatBRLCompact, seriesColor, sws } from "../../src/charts/swsTheme";

describe("accumulateSeries", () => {
  it("acumula os valores em ordem", () => {
    expect(accumulateSeries([10, 5.5, 2])).toEqual([10, 15.5, 17.5]);
  });

  it("trata lista vazia", () => {
    expect(accumulateSeries([])).toEqual([]);
  });

  it("trata valores inválidos como zero e arredonda em centavos", () => {
    expect(accumulateSeries([1.006, "2.1", null, undefined, "x"])).toEqual([
      1.01, 3.11, 3.11, 3.11, 3.11,
    ]);
  });
});

describe("sws theme tokens", () => {
  it("expõe a paleta e a fonte Inter", () => {
    expect(sws.fontFamily).toContain("Inter");
    expect(sws.series).toEqual([
      "#2495e0",
      "#6fe7d5",
      "#bc4988",
      "#e5b061",
      "#a44bec",
      "#e75f76",
    ]);
    expect(seriesColor(6)).toBe("#2495e0");
    expect(formatBRLCompact(1200)).toMatch(/R\$/);
  });
});
