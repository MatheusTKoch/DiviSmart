<script setup lang="ts">
import { ref, onMounted, onBeforeUnmount, watch, nextTick } from "vue";
import * as echarts from "echarts/core";
import { CanvasRenderer } from "echarts/renderers";
import { LineChart } from "echarts/charts";
import {
  GridComponent,
  TooltipComponent,
  LegendComponent,
  TitleComponent,
  ToolboxComponent,
} from "echarts/components";
import { UniversalTransition } from "echarts/features";
import {
  accumulateSeries,
  formatBRL,
  linhaSWS,
  seriesColor,
  sws,
  swsGrid,
  swsTooltipAxis,
  swsXAxis,
  swsYAxis,
} from "../../charts/swsTheme";

echarts.use([
  CanvasRenderer,
  LineChart,
  GridComponent,
  TooltipComponent,
  LegendComponent,
  TitleComponent,
  ToolboxComponent,
  UniversalTransition,
]);

const props = defineProps<{
  categories: string[];
  series: { name: string; data: number[] }[];
  height?: number | string;
}>();

const chartRef = ref<HTMLElement | null>(null);
let chart: echarts.ECharts | null = null;

function buildOption() {
  const series = props.series.map((s, index) => {
    const acumulado = accumulateSeries(s.data.map((v) => Number(Number(v).toFixed(2))));
    return linhaSWS(s.name, acumulado, seriesColor(index), true);
  });

  return {
    backgroundColor: "transparent",
    color: sws.series,
    textStyle: { fontFamily: sws.fontFamily },
    title: {
      text: "Proventos acumulados",
      left: "center",
      textStyle: {
        color: "#f8fafc",
        fontFamily: sws.fontFamily,
        fontSize: 14,
        fontWeight: 500,
      },
    },
    tooltip: {
      ...swsTooltipAxis(),
      formatter: (items: unknown) => {
        if (!Array.isArray(items)) return "";
        return items
          .map((it: { seriesName?: string; data?: number }) => {
            return `${it.seriesName}: ${formatBRL(Number(it.data ?? 0))}`;
          })
          .join("<br/>");
      },
    },
    legend: {
      data: props.series.map((s) => s.name),
      top: 28,
      textStyle: {
        color: "rgba(255,255,255,0.7)",
        fontFamily: sws.fontFamily,
        fontSize: 13,
      },
    },
    grid: { ...swsGrid, top: 72, bottom: 28 },
    xAxis: swsXAxis(props.categories),
    yAxis: swsYAxis(),
    toolbox: {
      feature: { saveAsImage: {} },
      iconStyle: { borderColor: "rgba(255,255,255,0.5)" },
    },
    series,
  };
}

function resizeHandler() {
  if (chart) chart.resize();
}

function initChart() {
  if (!chartRef.value) return;
  chart = echarts.init(chartRef.value as HTMLElement, undefined, { renderer: "canvas" });
  chart.setOption(buildOption());
  window.addEventListener("resize", resizeHandler);
}

onMounted(() => {
  nextTick(initChart);
});

watch(
  () => [props.categories, props.series],
  () => {
    if (chart) {
      chart.setOption(buildOption(), true);
    }
  },
  { deep: true }
);

onBeforeUnmount(() => {
  if (chart) {
    window.removeEventListener("resize", resizeHandler);
    chart.dispose();
    chart = null;
  }
});
</script>

<template>
  <div ref="chartRef" :style="{ height: props.height ? (typeof props.height === 'number' ? props.height + 'px' : props.height) : '360px', width: '100%' }"></div>
</template>

<style scoped>
/* Opcional: ajustes locais de estilo se necessário */
</style>
