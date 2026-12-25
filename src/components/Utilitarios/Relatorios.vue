<script setup lang="ts">
import api from "../../api/main";
import { nextTick, onMounted, onBeforeUnmount, ref, watch } from "vue";
import { useRouter } from "vue-router";
import Spinner from "../UI/Spinner.vue";
import * as echarts from "echarts";
import type { ECharts } from "echarts";
import {
  generateClientPdf,
  type DividendReportItem,
} from "../../scripts/utils/reportGenerator";
import { paidTesouroLoadItems } from "../../scripts/utils/dashboardAgenda";
import Toast from "../UI/Toast.vue";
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

const router = useRouter();
let idCarteira = ref("");
let carteiras = ref<any[]>([]);
let dataInicial = ref("");
let dataFinal = ref("");
let tipoRelatorio = ref("");
let loading = ref(true);
let showPdfReport = ref(false);
let pdfReportUrl = ref<string | undefined>();

let chartInstance: ECharts | null = null;
const chartDom = ref<HTMLElement | null>(null);
const showToast = ref(false);
const toastMsg = ref("");
const toastSucesso = ref(false);

onMounted(async () => {
  try {
    await Promise.all([loadCarteira(), verifyUser()]);
    window.addEventListener("resize", resizeChart);
  } catch (error) {
    console.error(error);
  } finally {
    loading.value = false;
  }
});

onBeforeUnmount(() => {
  if (chartInstance) chartInstance.dispose();
  window.removeEventListener("resize", resizeChart);
  if (pdfReportUrl.value) URL.revokeObjectURL(pdfReportUrl.value);
});

const resizeChart = () => {
  if (chartInstance) chartInstance.resize();
};

watch(tipoRelatorio, async (newVal, oldVal) => {
  if (oldVal?.startsWith("chart_") && !newVal?.startsWith("chart_")) {
    if (chartInstance) {
      chartInstance.clear();
      chartInstance.dispose();
      chartInstance = null;
    }
    showPdfReport.value = false;
  }
});

async function verifyUser() {
  try {
    await api.get("/verify_session");
  } catch (err: any) {
    localStorage.removeItem("exp");
    localStorage.removeItem("sID");
    router.push("/");
  }
}

async function loadCarteira() {
  try {
    const res = await api.post("/carteira_load");
    nextTick(() => {
      carteiras.value = res.data;
    });
  } catch (err) {
    console.log(err);
  }
}

function ensureChartInitialized() {
  if (!chartInstance && chartDom.value) {
    chartInstance = echarts.init(chartDom.value);
    chartInstance.setOption({
      backgroundColor: "transparent",
      color: sws.series,
      textStyle: { fontFamily: sws.fontFamily },
      title: {
        text: "Selecione um tipo de gráfico",
        left: "center",
        textStyle: { color: "#f8fafc", fontFamily: sws.fontFamily, fontSize: 14, fontWeight: 500 },
      },
      tooltip: swsTooltipAxis(),
      xAxis: swsXAxis([]),
      yAxis: swsYAxis(),
      series: [],
      grid: { ...swsGrid, top: 48 },
    });
  }
}

async function updateChart() {
  if (!chartInstance) return;
  chartInstance.showLoading();

  let chartTitle = "Gráfico";
  let xAxisData: string[] = [];
  let seriesData: number[] = [];

  try {
    if (tipoRelatorio.value === "chart_cotacoes") {
      chartInstance.setOption({
        backgroundColor: "transparent",
        textStyle: { fontFamily: sws.fontFamily },
        title: {
          text: "Desculpe, dados históricos de cotações não estão disponíveis.",
          left: "center",
          textStyle: { color: "#f8fafc", fontFamily: sws.fontFamily, fontSize: 14, fontWeight: 500 },
        },
        xAxis: swsXAxis([]),
        yAxis: swsYAxis(),
        series: [],
        grid: { ...swsGrid, top: 48 },
      }, true);
      chartInstance.hideLoading();
      return;
    } 
    
    if (tipoRelatorio.value === "chart_dividendos") {
      chartTitle = "Proventos acumulados";
      const res = await api.post("/chart_dividendos", {
        cID: idCarteira.value,
        dataInicial: dataInicial.value,
        dataFinal: dataFinal.value,
      });
      const rows = Array.isArray(res.data) ? res.data : [];
      xAxisData = rows.map((item: any) => item.data);
      seriesData = accumulateSeries(rows.map((item: any) => item.valor));
    }

    chartInstance.setOption({
      backgroundColor: "transparent",
      color: sws.series,
      textStyle: { fontFamily: sws.fontFamily },
      title: {
        text: chartTitle,
        left: "center",
        textStyle: { color: "#f8fafc", fontFamily: sws.fontFamily, fontSize: 14, fontWeight: 500 },
      },
      tooltip: {
        ...swsTooltipAxis(),
        formatter: (items: unknown) => {
          if (!Array.isArray(items) || items.length === 0) return "";
          const first = items[0] as { axisValue?: string };
          const linhas = items.map((it: { seriesName?: string; data?: number }) => {
            return `${it.seriesName}: ${formatBRL(Number(it.data ?? 0))}`;
          });
          return first.axisValue ? `${first.axisValue}<br/>${linhas.join("<br/>")}` : linhas.join("<br/>");
        },
      },
      xAxis: swsXAxis(xAxisData),
      yAxis: swsYAxis(),
      series: [linhaSWS(chartTitle, seriesData, seriesColor(0), true)],
      grid: { ...swsGrid, top: 48 },
    }, true);
  } catch (error) {
    console.error("Erro ao carregar dados do gráfico:", error);
    chartInstance.setOption({
      backgroundColor: "transparent",
      textStyle: { fontFamily: sws.fontFamily },
      title: {
        text: "Erro ao carregar dados",
        left: "center",
        textStyle: { color: "#f8fafc", fontFamily: sws.fontFamily, fontSize: 14, fontWeight: 500 },
      },
      xAxis: swsXAxis([]),
      yAxis: swsYAxis(),
      series: [],
    }, true);
  } finally {
    chartInstance.hideLoading();
  }
}

async function generateReport() {
  if (!idCarteira.value || !dataInicial.value || !dataFinal.value || !tipoRelatorio.value) {
    triggerToast("Preencha todos os campos antes de pesquisar.");
    return;
  }
  if (dataInicial.value > dataFinal.value) {
    triggerToast("Data inicial maior que a final, verifique os dados!");
    return;
  }

  if (tipoRelatorio.value.startsWith("chart_")) {
    showPdfReport.value = false;
    await nextTick();
    ensureChartInitialized();
    await updateChart();

    const carteiraSelecionada = carteiras.value.find((c) => c.CarteiraID === idCarteira.value);
    let dividendosAcoes: DividendReportItem[] = [];
    let dividendosFii: DividendReportItem[] = [];
    let dividendosTesouro: DividendReportItem[] = [];
    if (tipoRelatorio.value === "chart_dividendos") {
      const dividendosRes = await api.post("/dividendos_load", {
        cID: idCarteira.value,
        dataInicial: dataInicial.value,
        dataFinal: dataFinal.value,
      });
      dividendosAcoes = dividendosRes.data.acao || [];
      dividendosFii = dividendosRes.data.fii || [];
      dividendosTesouro = paidTesouroLoadItems(dividendosRes.data.tesouro) as DividendReportItem[];
    }

    if (pdfReportUrl.value) URL.revokeObjectURL(pdfReportUrl.value);
    pdfReportUrl.value = generateClientPdf({
      carteiraNome: carteiraSelecionada?.Nome || "Não identificada",
      tipo: tipoRelatorio.value,
      dataInicial: dataInicial.value,
      dataFinal: dataFinal.value,
      chartInstance: chartInstance,
      dividendosAcoes,
      dividendosFii,
      dividendosTesouro,
    });
    showPdfReport.value = true;
    return;
  }

  try {
    const res = await api.post(
      "/relatorios_load",
      {
        cID: idCarteira.value,
        tipo: tipoRelatorio.value,
        dataInicial: dataInicial.value,
        dataFinal: dataFinal.value,
      },
      { responseType: "blob" }
    );

    const contentType = String(res.headers["content-type"] || "");
    if (pdfReportUrl.value) URL.revokeObjectURL(pdfReportUrl.value);

    if (contentType.includes("application/json")) {
      const json = await new Response(res.data).json();
      triggerToast(json.message || "Resposta recebida do servidor.");
      showPdfReport.value = false;
      pdfReportUrl.value = undefined;
    } else {
      const blob = new Blob([res.data], { type: contentType || "application/pdf" });
      pdfReportUrl.value = URL.createObjectURL(blob);
      showPdfReport.value = true;
      window.open(pdfReportUrl.value, "_blank");
    }
  } catch (err) {
    console.error(err);
    triggerToast("Erro ao carregar relatório do servidor.");
  }
}

function triggerToast(message: string, success: boolean = false) {
  toastMsg.value = message;
  toastSucesso.value = success;
  showToast.value = true;
  setTimeout(() => {
    showToast.value = false;
  }, 3000);
}
</script>

<template>
  <div v-if="loading">
    <Spinner></Spinner>
  </div>
  <div v-else class="conteudo page-panel">
    <div class="header-section">
      <div class="titulo">Relatórios</div>
      <div class="descricao">Visualize os relatórios de acordo com o período desejado:</div>
    </div>

    <div class="form-section">
      <div class="form-group">
        <label for="carteira">Carteira:</label>
        <select id="carteira" v-model="idCarteira" class="input-field">
          <option value="" disabled>-- Selecione --</option>
          <option v-for="cart in carteiras" :key="cart.CarteiraID" :value="cart.CarteiraID">
            {{ cart.Nome }}
          </option>
        </select>
      </div>

      <div class="form-group">
        <label for="relatorio">Tipo de Relatório:</label>
        <select id="relatorio" v-model="tipoRelatorio" class="input-field">
          <option value="" disabled>-- Selecione --</option>
          <option value="pdf_resumo">PDF Resumo</option>
          <option value="pdf_detalhado">PDF Detalhado</option>
          <option value="pdf_fluxo">PDF Fluxo</option>
          <option value="chart_cotacoes">Gráfico de Cotações</option>
          <option value="chart_dividendos">Gráfico de Dividendos</option>
        </select>
      </div>

      <div class="form-group">
        <label for="data_inicial">Data Inicial:</label>
        <input id="data_inicial" type="date" v-model="dataInicial" class="input-field" />
      </div>

      <div class="form-group">
        <label for="data_final">Data Final:</label>
        <input id="data_final" type="date" v-model="dataFinal" class="input-field" />
      </div>

      <button class="btn-search" @click="generateReport()">Pesquisar</button>
    </div>

    <div v-if="showPdfReport" class="result-section">
      <a :href="pdfReportUrl" target="_blank" class="btn-search">Abrir Relatório</a>
      <a :href="pdfReportUrl" :download="'relatorio.pdf'" class="btn-search" style="margin-left: 1rem">Baixar</a>
    </div>

    <div v-if="tipoRelatorio.startsWith('chart_')" class="chart-section">
      <div v-if="tipoRelatorio === 'chart_cotacoes'" class="chart-message">
        Desculpe, dados históricos de cotações não estão disponíveis no momento.
      </div>
      <div v-else ref="chartDom" id="echarts-container" class="echarts-container"></div>
    </div>
  </div>
  <Toast v-if="showToast" :sucesso="toastSucesso">
      {{ toastMsg }}
  </Toast>
</template>

<style scoped>
.input-field {
  background: var(--bg-surface-strong);
  color: var(--text-main);
  color-scheme: dark;
}

select.input-field,
.input-field option {
  background-color: #020617;
  color: #f8fafc;
}

.chart-section {
  margin-top: 2rem;
}

.echarts-container {
  width: 100%;
  height: 400px;
}

.result-section {
  flex-wrap: wrap;
}

.result-section .btn-search {
  margin-left: 0;
}

@media (max-width: 768px) {
  .form-group {
    min-width: 0;
    width: 100%;
  }

  .echarts-container {
    height: 280px;
  }

  .result-section {
    flex-direction: column;
    align-items: stretch;
  }

  .result-section .btn-search {
    width: 100%;
    text-align: center;
  }
}

@media (max-width: 480px) {
  .echarts-container {
    height: 240px;
  }
}
</style>