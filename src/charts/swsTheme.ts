export const sws = {
  fontFamily: '"Inter", Helvetica, Arial, sans-serif',
  axisLabel: {
    color: "rgba(255,255,255,0.5)",
    fontSize: 12,
    fontFamily: '"Inter", sans-serif',
  },
  axisLabelX: {
    color: "rgba(255,255,255,0.3)",
    fontSize: 12,
    fontFamily: '"Inter", sans-serif',
  },
  splitLine: { lineStyle: { color: "rgba(255,255,255,0.10)", width: 1 } },
  axisLine: { lineStyle: { color: "rgba(255,255,255,0.30)", width: 1 } },
  series: ["#2495e0", "#6fe7d5", "#bc4988", "#e5b061", "#a44bec", "#e75f76"],
  good: "#2dc87d",
  bad: "#e64141",
  neutralLine: "#848a92",
  tooltipBg: "#292929",
};

export function seriesColor(index: number): string {
  return sws.series[index % sws.series.length];
}

export function formatBRL(value: number): string {
  return new Intl.NumberFormat("pt-BR", {
    style: "currency",
    currency: "BRL",
  }).format(Number.isFinite(value) ? value : 0);
}

export function formatBRLCompact(value: number): string {
  return new Intl.NumberFormat("pt-BR", {
    style: "currency",
    currency: "BRL",
    notation: "compact",
  }).format(Number.isFinite(value) ? value : 0);
}

export function accumulateSeries(
  values: Array<number | string | null | undefined>,
): number[] {
  let total = 0;
  return values.map((value) => {
    const parsed = Number(value);
    total += Number.isFinite(parsed) ? parsed : 0;
    return Math.round(total * 100) / 100;
  });
}

export function areaFade(cor: string) {
  return {
    color: {
      type: "linear" as const,
      x: 0,
      y: 0,
      x2: 0,
      y2: 1,
      colorStops: [
        { offset: 0, color: `${cor}55` },
        { offset: 1, color: `${cor}00` },
      ],
    },
  };
}

export function linhaSWS(
  nome: string,
  dados: number[],
  cor: string,
  comArea = false,
) {
  return {
    name: nome,
    type: "line" as const,
    data: dados,
    smooth: false,
    showSymbol: dados.length <= 1,
    symbol: "circle",
    symbolSize: 8,
    lineStyle: { width: 2, color: cor, cap: "round" as const },
    itemStyle: { color: cor },
    areaStyle: comArea ? areaFade(cor) : undefined,
    endLabel: {
      show: dados.length > 0,
      color: cor,
      fontSize: 12,
      fontFamily: sws.fontFamily,
      formatter: (p: { value?: number | string | null }) =>
        formatBRLCompact(Number(p.value ?? 0)),
    },
  };
}

export function swsTooltipAxis() {
  return {
    trigger: "axis" as const,
    backgroundColor: sws.tooltipBg,
    borderColor: "rgba(255,255,255,0.08)",
    textStyle: {
      color: "#ffffff",
      fontFamily: sws.fontFamily,
      fontSize: 12,
    },
  };
}

export function swsTooltipItem() {
  return {
    trigger: "item" as const,
    backgroundColor: sws.tooltipBg,
    borderColor: "rgba(255,255,255,0.08)",
    textStyle: {
      color: "#ffffff",
      fontFamily: sws.fontFamily,
      fontSize: 12,
    },
  };
}

export function swsYAxis() {
  return {
    type: "value" as const,
    position: "left" as const,
    axisLine: { show: false },
    axisTick: { show: false },
    splitLine: sws.splitLine,
    axisLabel: {
      ...sws.axisLabel,
      inside: true,
      margin: 4,
      formatter: (v: number) => formatBRLCompact(v),
    },
  };
}

export function swsXAxis(data: string[]) {
  return {
    type: "category" as const,
    data,
    axisTick: { show: false },
    axisLine: sws.axisLine,
    axisLabel: sws.axisLabelX,
  };
}

export const swsGrid = {
  left: 8,
  right: 56,
  top: 16,
  bottom: 24,
  containLabel: false,
};
