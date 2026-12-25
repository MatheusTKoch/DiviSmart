<script setup lang="ts">
import api from "../../api/main";
import { computed, nextTick, onMounted, ref, watch } from "vue";
import { useRouter } from "vue-router";
import Cotacoes from "./Cotacoes.vue";
import Spinner from "../UI/Spinner.vue";
import NumberTicker from "../UI/NumberTicker.vue";
import DividendosChart from "../UI/DividendosChart.vue";
import {
  currentMonthLabel,
  currentMonthRange,
  formatAgendaDay,
  groupDividendosByDay,
  isTesouroItem,
  lastTwelveMonthKeys,
  lastTwelveMonthsRange,
  monthChartLabel,
  normalizeAgenda,
  somaPorMes,
  avatarLabel,
  statusLabel,
} from "../../scripts/utils/dashboardAgenda";

type Carteira = {
  CarteiraID: number;
  Nome: string;
};

const router = useRouter();

const nome = ref("");
const horario = ref("");
const loading = ref(true);
const carteiras = ref<Carteira[]>([]);
const selectedCarteira = ref<number | string>("");
const totalInvestido = ref(0);
const dadosAgenda = ref<unknown>([]);

const mesAtual = currentMonthLabel();
const itensAgenda = computed(() => normalizeAgenda(dadosAgenda.value));
const pagamentos = computed(() => {
  const { dataInicial, dataFinal } = currentMonthRange();
  return itensAgenda.value.filter(
    (item) =>
      !isTesouroItem(item) && item.dataPagamento >= dataInicial && item.dataPagamento <= dataFinal,
  );
});
const agendaPorDia = computed(() => groupDividendosByDay(pagamentos.value));
const totalProventos = computed(() =>
  pagamentos.value.reduce((soma, item) => soma + item.valorTotal, 0),
);
const mesesGrafico = computed(() => lastTwelveMonthKeys());
const chartCategories = computed(() => mesesGrafico.value.map((mes) => monthChartLabel(mes)));
const chartSeries = computed(() => {
  const itens = itensAgenda.value.filter((item) => !isTesouroItem(item));
  return [
    {
      name: "Ações",
      data: mesesGrafico.value.map((mes) => Number(somaPorMes(itens, "acao", mes).toFixed(2))),
    },
    {
      name: "FIIs",
      data: mesesGrafico.value.map((mes) => Number(somaPorMes(itens, "fii", mes).toFixed(2))),
    },
  ];
});

async function getUserName() {
  try {
    const res = await api.get("/get_user_name");
    if (res.status === 200) {
      nextTick(() => {
        nome.value = res.data.Nome;
      });
    }
  } catch (err) {
    console.error("Erro ao carregar nome do usuário:", err);
    router.push("/");
  }
}

function loadHorario() {
  const hora = new Date().getHours();

  if (hora < 12) {
    horario.value = "bom dia";
  } else if (hora >= 12 && hora < 18) {
    horario.value = "boa tarde";
  } else {
    horario.value = "boa noite";
  }
}

async function loadCarteiras() {
  try {
    const res = await api.post("/carteira_load");
    carteiras.value = Array.isArray(res.data) ? res.data : [];

    if (carteiras.value.length > 0 && !selectedCarteira.value) {
      selectedCarteira.value = carteiras.value[0].CarteiraID;
    }
  } catch (err) {
    console.error("Erro ao carregar carteiras:", err);
    carteiras.value = [];
  }
}

async function loadResumoCarteira() {
  if (!selectedCarteira.value) {
    totalInvestido.value = 0;
    return;
  }

  try {
    const res = await api.post("/carteira_dados", {
      cID: selectedCarteira.value,
    });
    totalInvestido.value = Number(res.data?.valores || 0);
  } catch (err) {
    console.error("Erro ao carregar resumo da carteira:", err);
    totalInvestido.value = 0;
  }
}

async function loadDividendosMes() {
  if (!selectedCarteira.value) {
    dadosAgenda.value = [];
    return;
  }

  const { dataInicial, dataFinal } = lastTwelveMonthsRange();

  try {
    const res = await api.post("/dividendos_agenda", {
      cID: selectedCarteira.value,
      dataInicial,
      dataFinal,
    });
    dadosAgenda.value = Array.isArray(res.data) ? res.data : [];
  } catch (err) {
    console.error("Erro ao carregar dividendos do mês:", err);
    dadosAgenda.value = [];
  }
}

async function loadDadosCarteira() {
  await Promise.all([loadResumoCarteira(), loadDividendosMes()]);
}

watch(selectedCarteira, async () => {
  if (loading.value) return;
  await loadDadosCarteira();
});

onMounted(async () => {
  try {
    loadHorario();
    await Promise.all([getUserName(), loadCarteiras()]);
    await loadDadosCarteira();
  } catch (error) {
    console.error(error);
  } finally {
    loading.value = false;
  }
});
</script>

<template>
  <div v-if="loading" class="menu-state">
    <Spinner />
  </div>
  <div v-else class="dashboard">
    <section class="dash-section dash-hero">
      <div class="dash-inner">
        <div class="hero-top">
          <div class="greeting-section">
            <h1 class="dashboard-greeting">Olá {{ nome }}, {{ horario }}!</h1>
            <p class="text">
              Inicie sua carteira para fazer o acompanhamento clicando no botão
              abaixo, e após tenha acesso a relatórios personalizados!
            </p>
            <button class="button-primary carteira" @click="router.push('/menu/carteira')">
              Criar/Acompanhar Carteira
            </button>
          </div>

          <div v-if="carteiras.length" class="field-group carteira-select">
            <label class="field-label" for="dashboard-carteira">Carteira</label>
            <select id="dashboard-carteira" v-model="selectedCarteira" class="field-input">
              <option v-for="cart in carteiras" :key="cart.CarteiraID" :value="cart.CarteiraID">
                {{ cart.Nome }}
              </option>
            </select>
          </div>
        </div>

        <div class="hero-cards">
          <article class="summary-tile">
            <span class="summary-label">Total investido</span>
            <strong class="kpi-value">
              <NumberTicker :value="totalInvestido" />
            </strong>
          </article>
          <article class="summary-tile">
            <span class="summary-label">Proventos do mês</span>
            <strong class="kpi-value">
              <NumberTicker :value="totalProventos" :delay="150" />
            </strong>
            <span class="helper-text">Estimado pela quantidade atual da posição.</span>
          </article>
        </div>
      </div>
    </section>

    <section class="dash-section dash-elevated">
      <div class="dash-inner">
        <div class="section-heading">
          <div>
            <p class="eyebrow">Agenda</p>
            <h2 class="section-title-lg">Agenda de dividendos por dia</h2>
            <p class="helper-text month-label">{{ mesAtual }}</p>
          </div>
          <div class="month-total">
            <span class="summary-label">Total do mês</span>
            <strong class="kpi-value">
              <NumberTicker :value="totalProventos" />
            </strong>
          </div>
        </div>

        <p class="helper-text estimate-note">
          Valores estimados com base na quantidade atual da posição.
        </p>

        <div v-if="agendaPorDia.length" class="agenda-days">
          <article v-for="grupo in agendaPorDia" :key="grupo.dia" class="agenda-day">
            <header class="agenda-day-header">
              <h3>{{ formatAgendaDay(grupo.dia) }}</h3>
              <span>{{ grupo.itens.length }} pagamento(s)</span>
            </header>
            <ul class="agenda-list">
              <li v-for="(item, index) in grupo.itens" :key="`${grupo.dia}-${item.ticker}-${index}`">
                <div class="agenda-asset">
                  <span class="asset-avatar" aria-hidden="true">{{ avatarLabel(item.ticker, item.nome) }}</span>
                  <div>
                    <strong>{{ item.ticker || item.nome }}</strong>
                    <span>{{ item.nome }}<template v-if="item.tipoProvento"> · {{ item.tipoProvento }}</template><template v-if="item.status"> · {{ statusLabel(item.status) }}</template></span>
                  </div>
                </div>
                <strong class="agenda-value">
                  {{ item.valorTotal.toLocaleString("pt-BR", { style: "currency", currency: "BRL" }) }}
                </strong>
              </li>
            </ul>
          </article>
        </div>
        <p v-else class="empty-state">Nenhum pagamento de dividendos neste mês.</p>
      </div>
    </section>

    <section class="dash-section dash-highlight">
      <div class="dash-inner">
        <p class="eyebrow">Proventos</p>
        <h2 class="section-title-lg">Gráfico de proventos por mês</h2>
        <p class="helper-text highlight-note">
          Proventos acumulados dos últimos 12 meses, estimados pela quantidade atual da posição.
        </p>
        <div class="chart-panel">
          <DividendosChart :categories="chartCategories" :series="chartSeries" />
        </div>
      </div>
    </section>

    <section class="dash-section dash-quotes">
      <div class="dash-inner">
        <p class="eyebrow">Mercado</p>
        <h2 class="section-title-lg">Cotações</h2>
        <Cotacoes />
      </div>
    </section>
  </div>
</template>

<style scoped>
.dashboard {
  margin: -2rem;
  min-width: 0;
}

.dash-section {
  padding: 3.5rem 2rem;
}

.dash-inner {
  width: min(100%, 1100px);
  margin: 0 auto;
}

.dash-hero {
  background: #020617;
}

.dash-elevated {
  background: #0f172a;
}

.dash-highlight {
  background: linear-gradient(135deg, #3b82f6, #1e40af);
  color: #f8fafc;
}

.dash-quotes {
  background: rgba(30, 41, 59, 0.55);
}

.hero-top {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: 1.5rem;
}

.greeting-section {
  flex: 1;
  min-width: 0;
}

.dashboard-greeting {
  margin: 0 0 0.75rem;
  font-size: 60px;
  font-weight: 800;
  line-height: 60px;
  letter-spacing: -1.5px;
  background: var(--gradient-accent);
  -webkit-background-clip: text;
  background-clip: text;
  color: transparent;
}

.text {
  color: var(--text-muted);
  font-size: 16px;
  font-weight: 400;
  margin: 0 0 1.5rem;
  line-height: 24px;
  padding-top: 0;
}

.carteira-select {
  min-width: 240px;
}

.hero-cards {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 1.25rem;
  margin-top: 2.5rem;
}

.summary-tile {
  display: flex;
  flex-direction: column;
  gap: 0.45rem;
  padding: 1.35rem 1.4rem;
  background: var(--bg-surface-strong);
  border: 1px solid var(--border-subtle);
  border-radius: var(--radius-lg);
}

.summary-label {
  color: var(--text-muted);
  font-size: 14px;
  font-weight: 400;
  line-height: 20px;
}

.section-heading {
  display: flex;
  justify-content: space-between;
  align-items: flex-end;
  gap: 1.5rem;
  margin-bottom: 1rem;
}

.section-title-lg {
  margin: 0.35rem 0 0;
  font-size: 36px;
  font-weight: 800;
  line-height: 40px;
  letter-spacing: -0.9px;
}

.month-label {
  margin: 0.4rem 0 0;
  text-transform: capitalize;
}

.month-total {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 0.35rem;
}

.estimate-note,
.highlight-note {
  margin: 0 0 1.5rem;
}

.dash-highlight .helper-text,
.dash-highlight .eyebrow {
  color: #dbeafe;
}

.agenda-days {
  display: flex;
  flex-direction: column;
  gap: 1rem;
}

.agenda-day {
  background: rgba(2, 6, 23, 0.45);
  border: 1px solid var(--border-subtle);
  border-radius: var(--radius-lg);
  overflow: hidden;
}

.agenda-day-header {
  display: flex;
  justify-content: space-between;
  gap: 1rem;
  padding: 0.9rem 1.15rem;
  border-bottom: 1px solid var(--border-subtle);
}

.agenda-day-header h3 {
  margin: 0;
  font-size: 18px;
  font-weight: 500;
  line-height: 24px;
  text-transform: capitalize;
}

.agenda-day-header span {
  color: var(--text-muted);
  font-size: 14px;
  line-height: 20px;
}

.agenda-list {
  list-style: none;
  margin: 0;
  padding: 0;
}

.agenda-list li {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 1rem;
  padding: 0.95rem 1.15rem;
  border-bottom: 1px solid rgba(255, 255, 255, 0.05);
}

.agenda-list li:last-child {
  border-bottom: none;
}

.agenda-asset {
  display: flex;
  align-items: center;
  gap: 0.85rem;
  min-width: 0;
}

.agenda-asset strong,
.agenda-value {
  font-size: 16px;
  font-weight: 600;
  line-height: 24px;
}

.agenda-asset span:not(.asset-avatar) {
  display: block;
  color: var(--text-muted);
  font-size: 14px;
  font-weight: 400;
  line-height: 20px;
}

.asset-avatar {
  width: 40px;
  height: 40px;
  border-radius: 999px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  background: rgba(59, 130, 246, 0.18);
  color: #93c5fd;
  font-size: 12px;
  font-weight: 700;
  letter-spacing: 0.02em;
}

.agenda-value {
  flex-shrink: 0;
  font-variant-numeric: tabular-nums;
}

.empty-state {
  margin: 0;
  padding: 1.5rem;
  color: var(--text-muted);
  background: rgba(2, 6, 23, 0.45);
  border: 1px solid var(--border-subtle);
  border-radius: var(--radius-lg);
}

.chart-panel {
  background: rgba(2, 6, 23, 0.42);
  border: 1px solid rgba(255, 255, 255, 0.16);
  border-radius: var(--radius-lg);
  padding: 1rem;
}

.dash-quotes :deep(.cotacoes-card) {
  width: min(100%, 420px);
  margin: 1.25rem 0 0;
}

@media (max-width: 768px) {
  .dashboard {
    margin: -1.25rem;
  }

  .dash-section {
    padding: 2.5rem 1.25rem;
  }

  .hero-top,
  .section-heading {
    flex-direction: column;
    align-items: stretch;
  }

  .carteira-select,
  .month-total {
    min-width: 0;
    width: 100%;
    align-items: flex-start;
  }

  .hero-cards {
    grid-template-columns: 1fr;
  }

  .dashboard-greeting {
    font-size: 60px;
    line-height: 60px;
    letter-spacing: -1.5px;
  }

  .carteira {
    width: 100%;
  }
}

@media (max-width: 480px) {
  .dashboard-greeting {
    font-size: 60px;
    line-height: 60px;
    letter-spacing: -1.5px;
  }
}
</style>
