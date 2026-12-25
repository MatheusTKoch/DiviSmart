<script setup lang="ts">
import api from "../../api/main";
import { computed, onMounted, ref, watch } from "vue";
import { useRouter } from "vue-router";
import DividendosSubnav from "../UI/DividendosSubnav.vue";
import NumberTicker from "../UI/NumberTicker.vue";
import Spinner from "../UI/Spinner.vue";
import ViewToggle from "../UI/ViewToggle.vue";
import {
  CALENDAR_DAY_PREVIEW_LIMIT,
  avatarLabel,
  buildMonthGrid,
  calendarAgendaItems,
  filterCalendarItems,
  formatCurrencyBrl,
  formatIsoDateBr,
  itemsByDayMap,
  monthNavLabel,
  agendaLoadRange,
  normalizeAgenda,
  paidHistoryItems,
  readStoredAgendaView,
  rowsHaveDataCom,
  rowsHaveStatus,
  rowsHaveTipoProvento,
  statusLabel,
  shiftMonth,
  somaAgenda,
  sortByActiveDate,
  storeAgendaView,
  tipoAtivoLabel,
  type DividendoAgendaItem,
  type FiltroAtivoAgenda,
  type ModoDataAgenda,
  type VisaoAgenda,
} from "../../scripts/utils/dashboardAgenda";

type Carteira = {
  CarteiraID: number;
  Nome: string;
};

const WEEKDAYS = ["Dom", "Seg", "Ter", "Qua", "Qui", "Sex", "Sáb"];

const router = useRouter();
const loading = ref(true);
const loadingAgenda = ref(false);
const carteiras = ref<Carteira[]>([]);
const selectedCarteira = ref<number | string>("");
const dadosAgenda = ref<unknown>([]);
const year = ref(new Date().getFullYear());
const monthIndex = ref(new Date().getMonth());
const filtro = ref<FiltroAtivoAgenda>("todos");
const modoData = ref<ModoDataAgenda>("pagamento");
const visao = ref<VisaoAgenda>(readStoredAgendaView());
const expandedDays = ref<string[]>([]);

const todayKey = computed(() => {
  const now = new Date();
  return `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, "0")}-${String(now.getDate()).padStart(2, "0")}`;
});
const monthLabel = computed(() => monthNavLabel(year.value, monthIndex.value));
const listaColspan = computed(() => {
  let cols = 5;
  if (showDataComToggle.value && modoData.value === "pagamento") cols += 1;
  if (showTipoProvento.value) cols += 1;
  if (showStatus.value) cols += 1;
  return cols;
});
const agendaItens = computed(() => normalizeAgenda(dadosAgenda.value));
const showDataComToggle = computed(() => rowsHaveDataCom(calendarAgendaItems(agendaItens.value)));
const showTipoProvento = computed(() => rowsHaveTipoProvento(calendarAgendaItems(agendaItens.value)));
const showStatus = computed(() => rowsHaveStatus(calendarAgendaItems(agendaItens.value)));
const itensCalendario = computed(() =>
  filterCalendarItems(agendaItens.value, filtro.value, modoData.value, year.value, monthIndex.value),
);
const itensLista = computed(() => sortByActiveDate(itensCalendario.value, modoData.value));
const itensPorDia = computed(() => itemsByDayMap(itensCalendario.value, modoData.value));
const totalMes = computed(() => somaAgenda(itensCalendario.value));
const monthGrid = computed(() => buildMonthGrid(year.value, monthIndex.value));
const historicoPagos = computed(() =>
  sortByActiveDate(
    paidHistoryItems(agendaItens.value, new Date(), year.value, monthIndex.value),
    "pagamento",
  ),
);
const dataAtivaLabel = computed(() => (modoData.value === "datacom" ? "Data Com" : "Data Pagamento"));

watch(visao, (nova) => {
  storeAgendaView(nova);
});

watch(showDataComToggle, (disponivel) => {
  if (!disponivel) modoData.value = "pagamento";
});

watch([selectedCarteira, year, monthIndex], async () => {
  if (loading.value) return;
  expandedDays.value = [];
  await loadDividendosMes();
});

onMounted(async () => {
  try {
    await Promise.all([verifyUser(), loadCarteiras()]);
    await loadDividendosMes();
  } catch (error) {
    console.error(error);
  } finally {
    loading.value = false;
  }
});

async function verifyUser() {
  try {
    await api.get("/verify_session");
  } catch (err) {
    console.error(err);
    localStorage.removeItem("exp");
    localStorage.removeItem("sID");
    router.push("/");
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
    console.error(err);
    carteiras.value = [];
  }
}

async function loadDividendosMes() {
  if (!selectedCarteira.value) {
    dadosAgenda.value = [];
    return;
  }

  const { dataInicial, dataFinal } = agendaLoadRange(year.value, monthIndex.value);
  loadingAgenda.value = true;
  try {
    const res = await api.post("/dividendos_agenda", {
      cID: selectedCarteira.value,
      dataInicial,
      dataFinal,
    });
    dadosAgenda.value = Array.isArray(res.data) ? res.data : [];
  } catch (err) {
    console.error(err);
    dadosAgenda.value = [];
  } finally {
    loadingAgenda.value = false;
  }
}

function goPrevMonth() {
  const next = shiftMonth(year.value, monthIndex.value, -1);
  year.value = next.year;
  monthIndex.value = next.monthIndex;
}

function goNextMonth() {
  const next = shiftMonth(year.value, monthIndex.value, 1);
  year.value = next.year;
  monthIndex.value = next.monthIndex;
}

function goToday() {
  const now = new Date();
  year.value = now.getFullYear();
  monthIndex.value = now.getMonth();
}

function dayItems(date: string): DividendoAgendaItem[] {
  return itensPorDia.value.get(date) ?? [];
}

function visibleDayItems(date: string): DividendoAgendaItem[] {
  const itens = dayItems(date);
  if (expandedDays.value.includes(date)) return itens;
  return itens.slice(0, CALENDAR_DAY_PREVIEW_LIMIT);
}

function hiddenDayCount(date: string): number {
  const extra = dayItems(date).length - CALENDAR_DAY_PREVIEW_LIMIT;
  return extra > 0 ? extra : 0;
}

function toggleDay(date: string) {
  if (expandedDays.value.includes(date)) {
    expandedDays.value = expandedDays.value.filter((item) => item !== date);
    return;
  }
  expandedDays.value = [...expandedDays.value, date];
}

function itemKey(item: DividendoAgendaItem, index: number): string {
  return `${item.tipoAtivo}-${item.ticker}-${item.dataPagamento}-${item.tipoProvento}-${index}`;
}
</script>

<template>
  <div v-if="loading">
    <DividendosSubnav />
    <Spinner />
  </div>
  <div v-else class="conteudo page-panel calendario-page">
    <DividendosSubnav />
    <div class="header-section">
      <div class="titulo">Calendário de Pagamentos</div>
      <p class="descricao">
        Acompanhe os proventos do mês. Totais estimados com base na quantidade atual da posição.
      </p>
    </div>

    <div class="toolbar">
      <div class="field-group carteira-select">
        <label class="field-label" for="calendario-carteira">Carteira</label>
        <select id="calendario-carteira" v-model="selectedCarteira" class="field-input">
          <option v-if="!carteiras.length" value="">Nenhuma carteira</option>
          <option v-for="cart in carteiras" :key="cart.CarteiraID" :value="cart.CarteiraID">
            {{ cart.Nome }}
          </option>
        </select>
      </div>

      <div class="month-nav" aria-label="Navegação mensal">
        <button type="button" class="nav-btn" aria-label="Mês anterior" @click="goPrevMonth">‹</button>
        <strong class="month-label">{{ monthLabel }}</strong>
        <button type="button" class="nav-btn" aria-label="Próximo mês" @click="goNextMonth">›</button>
        <button type="button" class="today-btn" @click="goToday">Hoje</button>
      </div>

      <div class="filter-group" role="group" aria-label="Filtro por tipo de ativo">
        <button type="button" :class="{ active: filtro === 'todos' }" @click="filtro = 'todos'">Todos</button>
        <button type="button" :class="{ active: filtro === 'acao' }" @click="filtro = 'acao'">Ações</button>
        <button type="button" :class="{ active: filtro === 'fii' }" @click="filtro = 'fii'">FIIs</button>
      </div>

      <div v-if="showDataComToggle" class="filter-group" role="group" aria-label="Data de referência">
        <button
          type="button"
          :class="{ active: modoData === 'datacom' }"
          @click="modoData = 'datacom'"
        >
          Data Com
        </button>
        <button
          type="button"
          :class="{ active: modoData === 'pagamento' }"
          @click="modoData = 'pagamento'"
        >
          Data Pagamento
        </button>
      </div>
      <p v-else class="helper-text date-mode-fixed">Data Pagamento</p>

      <ViewToggle v-model="visao" />
    </div>

    <div class="month-total-bar">
      <div>
        <span class="summary-label">Total do mês</span>
        <strong class="kpi-value">
          <NumberTicker :value="totalMes" />
        </strong>
      </div>
      <p class="helper-text">Valores estimados com base na quantidade atual da posição.</p>
    </div>

    <p v-if="loadingAgenda" class="helper-text">Carregando proventos...</p>

    <div v-if="visao === 'dias'" class="calendar-wrap">
      <p v-if="!itensCalendario.length" class="empty-state">Nenhum provento encontrado neste mês.</p>
      <div class="weekday-row">
        <span v-for="dia in WEEKDAYS" :key="dia">{{ dia }}</span>
      </div>
      <div class="month-grid">
        <article
          v-for="cell in monthGrid"
          :key="cell.date"
          class="day-cell"
          :class="{ muted: !cell.inMonth, today: cell.date === todayKey }"
        >
          <header class="day-number">{{ cell.day }}</header>
          <ul v-if="cell.inMonth && dayItems(cell.date).length" class="day-items">
            <li v-for="(item, index) in visibleDayItems(cell.date)" :key="itemKey(item, index)">
              <div class="day-asset">
                <span class="asset-avatar" aria-hidden="true">{{ avatarLabel(item.ticker, item.nome) }}</span>
                <span class="day-name">{{ item.ticker || item.nome }}</span>
              </div>
              <strong class="day-value">{{ formatCurrencyBrl(item.valorTotal) }}</strong>
            </li>
          </ul>
          <button
            v-if="cell.inMonth && hiddenDayCount(cell.date) && !expandedDays.includes(cell.date)"
            type="button"
            class="mais-btn"
            @click="toggleDay(cell.date)"
          >
            mais
          </button>
          <button
            v-else-if="cell.inMonth && expandedDays.includes(cell.date) && hiddenDayCount(cell.date)"
            type="button"
            class="mais-btn"
            @click="toggleDay(cell.date)"
          >
            menos
          </button>
        </article>
      </div>
    </div>

    <div v-else class="list-wrap">
      <p v-if="!itensLista.length" class="empty-state">Nenhum provento encontrado neste mês.</p>
      <div v-else class="table-scroll">
        <table class="agenda-table">
          <thead>
            <tr>
              <th>Ativo</th>
              <th>{{ dataAtivaLabel }}</th>
              <th v-if="showDataComToggle && modoData === 'pagamento'">Data Com</th>
              <th v-if="showTipoProvento">Tipo</th>
              <th v-if="showStatus">Status</th>
              <th>Tipo de ativo</th>
              <th>Valor por cota</th>
              <th>Quantidade</th>
              <th>Total</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="(item, index) in itensLista" :key="itemKey(item, index)">
              <td>
                <div class="list-asset">
                  <span class="asset-avatar" aria-hidden="true">{{ avatarLabel(item.ticker, item.nome) }}</span>
                  <div>
                    <strong>{{ item.ticker || item.nome }}</strong>
                    <span>{{ item.nome }}</span>
                  </div>
                </div>
              </td>
              <td>{{ formatIsoDateBr(modoData === "datacom" ? item.dataCom || item.dataPagamento : item.dataPagamento) }}</td>
              <td v-if="showDataComToggle && modoData === 'pagamento'">
                {{ item.dataCom ? formatIsoDateBr(item.dataCom) : "—" }}
              </td>
              <td v-if="showTipoProvento">{{ item.tipoProvento || "—" }}</td>
              <td v-if="showStatus">{{ statusLabel(item.status) }}</td>
              <td>{{ tipoAtivoLabel(item.tipoAtivo) }}</td>
              <td>{{ formatCurrencyBrl(item.valorPorCota) }}</td>
              <td>{{ item.quantidade }}</td>
              <td class="total-cell">{{ formatCurrencyBrl(item.valorTotal) }}</td>
            </tr>
          </tbody>
          <tfoot>
            <tr>
              <td :colspan="listaColspan">Total do mês</td>
              <td class="total-cell">{{ formatCurrencyBrl(totalMes) }}</td>
            </tr>
          </tfoot>
        </table>
      </div>
    </div>

    <section class="paid-history" aria-label="Histórico de pagos">
      <h2>Histórico de pagos</h2>
      <p class="helper-text">
        Cupons pagos do Tesouro entram nesta lista e nos Relatórios, fora do calendário de previstos.
      </p>
      <p v-if="!historicoPagos.length" class="helper-text">Nenhum cupom do Tesouro neste mês.</p>
      <ul v-else class="paid-list">
        <li v-for="(item, index) in historicoPagos" :key="itemKey(item, index)">
          <div class="list-asset">
            <span class="asset-avatar" aria-hidden="true">{{ avatarLabel(item.ticker, item.nome) }}</span>
            <div>
              <strong>{{ item.ticker || item.nome }}</strong>
              <span>{{ item.nome }} · {{ formatIsoDateBr(item.dataPagamento) }}<template v-if="item.tipoProvento"> · {{ item.tipoProvento }}</template><template v-if="item.status"> · {{ statusLabel(item.status) }}</template></span>
            </div>
          </div>
          <strong>{{ formatCurrencyBrl(item.valorTotal) }}</strong>
        </li>
      </ul>
    </section>
  </div>
</template>

<style scoped>
.calendario-page {
  width: min(100%, 1100px);
  margin: 0 auto;
}

.header-section {
  text-align: center;
  margin-bottom: 1.5rem;
}

.titulo {
  font-size: 36px;
  font-weight: 800;
  line-height: 40px;
  letter-spacing: -0.9px;
  background: var(--gradient-accent);
  -webkit-background-clip: text;
  background-clip: text;
  color: transparent;
}

.descricao {
  margin: 0.5rem 0 0;
  font-size: 14px;
  line-height: 20px;
  color: var(--text-muted);
}

.toolbar {
  display: flex;
  flex-wrap: wrap;
  gap: 0.85rem;
  align-items: flex-end;
  margin-bottom: 1.25rem;
}

.carteira-select {
  min-width: 220px;
}

.month-nav {
  display: flex;
  align-items: center;
  gap: 0.5rem;
}

.month-label {
  min-width: 160px;
  text-align: center;
  text-transform: capitalize;
  font-size: 18px;
  font-weight: 600;
  line-height: 24px;
}

.nav-btn,
.today-btn,
.filter-group button {
  border: 1px solid var(--border-subtle);
  background: var(--bg-surface);
  color: var(--text-main);
  border-radius: var(--radius-md);
  cursor: pointer;
}

.nav-btn {
  width: 36px;
  height: 36px;
  font-size: 20px;
  line-height: 1;
}

.today-btn,
.filter-group button {
  padding: 0.45rem 0.85rem;
  font-size: 14px;
  font-weight: 600;
  line-height: 20px;
}

.filter-group {
  display: inline-flex;
  gap: 0.35rem;
}

.filter-group button.active {
  background: rgba(59, 130, 246, 0.18);
  border-color: rgba(59, 130, 246, 0.35);
}

.date-mode-fixed {
  margin: 0 0 0.45rem;
  color: var(--text-muted);
}

.month-total-bar {
  display: flex;
  justify-content: space-between;
  align-items: flex-end;
  gap: 1rem;
  margin-bottom: 1.25rem;
}

.summary-label {
  display: block;
  color: var(--text-muted);
  font-size: 14px;
  line-height: 20px;
}

.calendar-wrap {
  overflow-x: auto;
}

.weekday-row,
.month-grid {
  display: grid;
  grid-template-columns: repeat(7, minmax(120px, 1fr));
  gap: 0.45rem;
}

.weekday-row {
  margin-bottom: 0.45rem;
  color: var(--text-muted);
  font-size: 12px;
  font-weight: 600;
  text-align: center;
}

.day-cell {
  min-height: 132px;
  padding: 0.5rem;
  background: rgba(2, 6, 23, 0.45);
  border: 1px solid var(--border-subtle);
  border-radius: 12px;
}

.day-cell.muted {
  opacity: 0.4;
}

.day-cell.today {
  border-color: rgba(59, 130, 246, 0.55);
}

.day-number {
  font-size: 14px;
  font-weight: 600;
  margin-bottom: 0.35rem;
}

.day-items {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 0.3rem;
}

.day-items li {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 0.35rem;
}

.day-asset,
.list-asset {
  display: flex;
  align-items: center;
  gap: 0.45rem;
  min-width: 0;
}

.day-name {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 12px;
  font-weight: 600;
}

.day-value,
.total-cell {
  flex-shrink: 0;
  font-size: 12px;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
}

.asset-avatar {
  width: 28px;
  height: 28px;
  border-radius: 999px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  background: rgba(59, 130, 246, 0.18);
  color: #93c5fd;
  font-size: 10px;
  font-weight: 700;
}

.mais-btn {
  margin-top: 0.35rem;
  border: none;
  background: transparent;
  color: #93c5fd;
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
  padding: 0;
}

.list-wrap,
.paid-history {
  margin-top: 0.5rem;
}

.empty-state {
  margin: 0;
  padding: 1.5rem;
  color: var(--text-muted);
  background: rgba(2, 6, 23, 0.45);
  border: 1px solid var(--border-subtle);
  border-radius: var(--radius-lg);
}

.table-scroll {
  overflow-x: auto;
}

.agenda-table {
  width: 100%;
  border-collapse: collapse;
}

.agenda-table th,
.agenda-table td {
  padding: 0.75rem 0.6rem;
  border-bottom: 1px solid var(--border-subtle);
  text-align: left;
  font-size: 14px;
  line-height: 20px;
}

.agenda-table th {
  color: var(--text-muted);
  font-weight: 600;
}

.list-asset strong {
  display: block;
  font-size: 14px;
}

.list-asset span:not(.asset-avatar) {
  display: block;
  color: var(--text-muted);
  font-size: 12px;
}

.agenda-table tfoot td {
  font-weight: 700;
}

.paid-history {
  margin-top: 2rem;
  padding-top: 1.25rem;
  border-top: 1px solid var(--border-subtle);
}

.paid-history h2 {
  margin: 0 0 0.4rem;
  font-size: 18px;
  font-weight: 500;
  line-height: 24px;
}

.paid-list {
  list-style: none;
  margin: 0.75rem 0 0;
  padding: 0;
}

.paid-list li {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 1rem;
  padding: 0.75rem 0;
  border-bottom: 1px solid rgba(255, 255, 255, 0.05);
}

@media (max-width: 768px) {
  .toolbar,
  .month-total-bar {
    flex-direction: column;
    align-items: stretch;
  }

  .month-nav {
    justify-content: space-between;
  }

  .carteira-select {
    min-width: 0;
    width: 100%;
  }
}
</style>
