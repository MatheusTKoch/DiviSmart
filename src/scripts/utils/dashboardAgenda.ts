export type TipoAtivoAgenda = "acao" | "fii" | "tesouro";
export type FiltroAtivoAgenda = "todos" | "acao" | "fii";
export type ModoDataAgenda = "pagamento" | "datacom";
export type VisaoAgenda = "dias" | "lista";

export const DIVIDENDOS_VIEW_STORAGE_KEY = "divismart.dividendos.view";
export const CALENDAR_DAY_PREVIEW_LIMIT = 3;

export interface DividendoLoadItem {
  DataPagamento?: string | null;
  DataCom?: string | null;
  dataCom?: string | null;
  datacom?: string | null;
  ValorPagamento?: number | string | null;
  Quantidade?: number | string | null;
  Ticker?: string | null;
  Descricao?: string | null;
  TipoProvento?: string | null;
  tipoProvento?: string | null;
  tipoprovento?: string | null;
  Status?: string | null;
  status?: string | null;
}

export interface DividendoAgendaRow {
  tipoAtivo?: string | null;
  ticker?: string | null;
  nome?: string | null;
  dataPagamento?: string | null;
  dataCom?: string | null;
  tipoProvento?: string | null;
  status?: string | null;
  valorPorCota?: number | string | null;
  quantidade?: number | string | null;
  valorTotal?: number | string | null;
}

export interface DividendoAgendaItem {
  ticker: string;
  nome: string;
  dia: string;
  valorTotal: number;
  tipoAtivo: TipoAtivoAgenda;
  dataPagamento: string;
  dataCom: string;
  valorPorCota: number;
  quantidade: number;
  tipoProvento: string;
  status: string;
}

export interface AgendaDia {
  dia: string;
  itens: DividendoAgendaItem[];
  total: number;
}

export interface CalendarCell {
  date: string;
  day: number;
  inMonth: boolean;
}

export function asDividendList(value: unknown): DividendoLoadItem[] {
  return Array.isArray(value) ? (value as DividendoLoadItem[]) : [];
}

export function pad2(value: number): string {
  return String(value).padStart(2, "0");
}

export function monthRange(year: number, monthIndex: number): { dataInicial: string; dataFinal: string } {
  const lastDay = new Date(year, monthIndex + 1, 0).getDate();
  return {
    dataInicial: `${year}-${pad2(monthIndex + 1)}-01`,
    dataFinal: `${year}-${pad2(monthIndex + 1)}-${pad2(lastDay)}`,
  };
}

export function currentMonthRange(now = new Date()): { dataInicial: string; dataFinal: string } {
  return monthRange(now.getFullYear(), now.getMonth());
}

export function lastTwelveMonthsRange(now = new Date()): { dataInicial: string; dataFinal: string } {
  const start = shiftMonth(now.getFullYear(), now.getMonth(), -11);
  return {
    dataInicial: monthRange(start.year, start.monthIndex).dataInicial,
    dataFinal: currentMonthRange(now).dataFinal,
  };
}

export function lastTwelveMonthKeys(now = new Date()): string[] {
  const keys: string[] = [];
  for (let delta = -11; delta <= 0; delta += 1) {
    const point = shiftMonth(now.getFullYear(), now.getMonth(), delta);
    keys.push(`${point.year}-${pad2(point.monthIndex + 1)}`);
  }
  return keys;
}

export function monthChartLabel(monthKey: string): string {
  const [year, month] = monthKey.split("-").map(Number);
  if (!year || !month) return monthKey;
  const label = new Date(year, month - 1, 1).toLocaleDateString("pt-BR", { month: "short" });
  return `${label.replace(".", "")}/${year}`;
}

export function monthKeyFromDay(day: string): string {
  return day.slice(0, 7);
}

export function somaPorMes(
  itens: DividendoAgendaItem[],
  tipoAtivo: TipoAtivoAgenda,
  monthKey: string,
): number {
  return itens
    .filter((item) => item.tipoAtivo === tipoAtivo && monthKeyFromDay(item.dataPagamento) === monthKey)
    .reduce((soma, item) => soma + item.valorTotal, 0);
}

export function todayKey(now = new Date()): string {
  return `${now.getFullYear()}-${pad2(now.getMonth() + 1)}-${pad2(now.getDate())}`;
}

export function agendaLoadRange(
  year: number,
  monthIndex: number,
): { dataInicial: string; dataFinal: string } {
  // A API ainda filtra por datapagamento. A carga inicial precisa de uma janela
  // maior que o mês exibido para descobrir linhas com Data Com cujo pagamento cai depois.
  const start = shiftMonth(year, monthIndex, -1);
  const end = shiftMonth(year, monthIndex, 3);
  return {
    dataInicial: monthRange(start.year, start.monthIndex).dataInicial,
    dataFinal: monthRange(end.year, end.monthIndex).dataFinal,
  };
}

export function currentMonthLabel(now = new Date()): string {
  return now.toLocaleDateString("pt-BR", { month: "long", year: "numeric" });
}

export function monthNavLabel(year: number, monthIndex: number): string {
  const month = new Date(year, monthIndex, 1).toLocaleDateString("pt-BR", { month: "long" });
  return `${month} ${year}`;
}

export function dayKey(dataPagamento: unknown): string {
  if (typeof dataPagamento !== "string" || dataPagamento.length < 10) return "";
  return dataPagamento.slice(0, 10);
}

export function dataComKey(item: DividendoLoadItem): string {
  return dayKey(item.DataCom ?? item.dataCom ?? item.datacom);
}

export function tipoProventoOf(item: DividendoLoadItem): string {
  return String(item.TipoProvento ?? item.tipoProvento ?? item.tipoprovento ?? "").trim();
}

export function statusOf(item: DividendoLoadItem): string {
  return String(item.Status ?? item.status ?? "").trim().toLowerCase();
}

export function valorProvento(item: DividendoLoadItem): number {
  const valor = Number(item.ValorPagamento || 0) * Number(item.Quantidade || 0);
  return Number.isFinite(valor) ? valor : 0;
}

export function avatarLabel(ticker?: string | null, nome?: string | null): string {
  const codigo = String(ticker || "").trim();
  if (codigo) return codigo.slice(0, 4).toUpperCase();
  const descricao = String(nome || "").trim();
  if (descricao) return descricao.slice(0, 2).toUpperCase();
  return "?";
}

function mapAgendaItem(item: DividendoLoadItem, tipoAtivo: TipoAtivoAgenda): DividendoAgendaItem | null {
  const dataPagamento = dayKey(item.DataPagamento);
  if (!dataPagamento) return null;
  const ticker = String(item.Ticker || "").trim();
  const nome = String(item.Descricao || ticker || "Ativo").trim();
  const quantidade = Number(item.Quantidade || 0);
  const valorPorCota = Number(item.ValorPagamento || 0);
  return {
    ticker,
    nome,
    dia: dataPagamento,
    valorTotal: valorProvento(item),
    tipoAtivo,
    dataPagamento,
    dataCom: dataComKey(item),
    valorPorCota: Number.isFinite(valorPorCota) ? valorPorCota : 0,
    quantidade: Number.isFinite(quantidade) ? quantidade : 0,
    tipoProvento: tipoProventoOf(item),
    status: statusOf(item),
  };
}

export function normalizeDividendos(
  acoes: unknown,
  fiis: unknown,
  tesouro?: unknown,
): DividendoAgendaItem[] {
  return [
    ...asDividendList(acoes).map((item) => mapAgendaItem(item, "acao")),
    ...asDividendList(fiis).map((item) => mapAgendaItem(item, "fii")),
    ...asDividendList(tesouro).map((item) => mapAgendaItem(item, "tesouro")),
  ].filter((item): item is DividendoAgendaItem => item !== null);
}

function tipoAtivoAgenda(value: unknown): TipoAtivoAgenda | null {
  const tipo = String(value || "").trim().toLowerCase();
  if (tipo === "acao" || tipo === "fii" || tipo === "tesouro") return tipo;
  return null;
}

export function normalizeAgenda(rows: unknown): DividendoAgendaItem[] {
  if (!Array.isArray(rows)) return [];
  return rows
    .map((raw) => {
      const item = raw as DividendoAgendaRow;
      const tipoAtivo = tipoAtivoAgenda(item.tipoAtivo);
      const dataPagamento = dayKey(item.dataPagamento);
      if (!tipoAtivo || !dataPagamento) return null;
      const ticker = String(item.ticker || "").trim();
      const nome = String(item.nome || ticker || "Ativo").trim();
      const quantidade = Number(item.quantidade || 0);
      const valorPorCota = Number(item.valorPorCota || 0);
      const valorTotalInformado = Number(item.valorTotal);
      const valorTotal = Number.isFinite(valorTotalInformado)
        ? valorTotalInformado
        : valorPorCota * quantidade;
      return {
        ticker,
        nome,
        dia: dataPagamento,
        valorTotal: Number.isFinite(valorTotal) ? valorTotal : 0,
        tipoAtivo,
        dataPagamento,
        dataCom: dayKey(item.dataCom),
        valorPorCota: Number.isFinite(valorPorCota) ? valorPorCota : 0,
        quantidade: Number.isFinite(quantidade) ? quantidade : 0,
        tipoProvento: String(item.tipoProvento || "").trim(),
        status: String(item.status || "").trim().toLowerCase(),
      } satisfies DividendoAgendaItem;
    })
    .filter((item): item is DividendoAgendaItem => item !== null);
}

export function isTesouroItem(item: DividendoAgendaItem): boolean {
  return item.tipoAtivo === "tesouro";
}

export function calendarAgendaItems(itens: DividendoAgendaItem[]): DividendoAgendaItem[] {
  return itens.filter((item) => !isTesouroItem(item));
}

export function isPaidAgendaItem(item: DividendoAgendaItem, now = new Date()): boolean {
  if (item.status === "pago") return true;
  if (item.status) return false;
  return Boolean(item.dataPagamento) && item.dataPagamento <= todayKey(now);
}

export function isPaidLoadItem(item: DividendoLoadItem, now = new Date()): boolean {
  const status = statusOf(item);
  if (status === "pago") return true;
  if (status) return false;
  const pagamento = dayKey(item.DataPagamento);
  return Boolean(pagamento) && pagamento <= todayKey(now);
}

export function paidTesouroLoadItems(rows: unknown, now = new Date()): DividendoLoadItem[] {
  return asDividendList(rows).filter((item) => isPaidLoadItem(item, now));
}

export function paidHistoryItems(
  itens: DividendoAgendaItem[],
  now = new Date(),
  year?: number,
  monthIndex?: number,
): DividendoAgendaItem[] {
  const prefix =
    year !== undefined && monthIndex !== undefined ? `${year}-${pad2(monthIndex + 1)}` : "";
  return itens.filter((item) => {
    if (!isTesouroItem(item) || !isPaidAgendaItem(item, now)) return false;
    return prefix ? item.dataPagamento.startsWith(prefix) : true;
  });
}

export function rowsHaveDataCom(itens: DividendoAgendaItem[]): boolean {
  return itens.some((item) => item.dataCom.length >= 10);
}

export function rowsHaveTipoProvento(itens: DividendoAgendaItem[]): boolean {
  return itens.some((item) => item.tipoProvento.length > 0);
}

export function rowsHaveStatus(itens: DividendoAgendaItem[]): boolean {
  return itens.some((item) => item.status.length > 0);
}

export function statusLabel(status: string): string {
  if (status === "pago") return "Pago";
  if (status === "previsto") return "Previsto";
  return status || "—";
}

export function activeAgendaDate(item: DividendoAgendaItem, modo: ModoDataAgenda): string {
  if (modo === "datacom" && item.dataCom) return item.dataCom;
  return item.dataPagamento;
}

export function filterCalendarItems(
  itens: DividendoAgendaItem[],
  filtro: FiltroAtivoAgenda,
  modo: ModoDataAgenda,
  year: number,
  monthIndex: number,
): DividendoAgendaItem[] {
  const prefix = `${year}-${pad2(monthIndex + 1)}`;
  return calendarAgendaItems(itens).filter((item) => {
    if (filtro !== "todos" && item.tipoAtivo !== filtro) return false;
    return activeAgendaDate(item, modo).startsWith(prefix);
  });
}

export function sortByActiveDate(
  itens: DividendoAgendaItem[],
  modo: ModoDataAgenda,
): DividendoAgendaItem[] {
  return [...itens].sort((a, b) => {
    const dateCmp = activeAgendaDate(a, modo).localeCompare(activeAgendaDate(b, modo));
    if (dateCmp !== 0) return dateCmp;
    return (a.ticker || a.nome).localeCompare(b.ticker || b.nome);
  });
}

export function groupDividendosByDay(
  itens: DividendoAgendaItem[],
  modo: ModoDataAgenda = "pagamento",
): AgendaDia[] {
  const grupos = new Map<string, DividendoAgendaItem[]>();

  for (const item of itens) {
    const dia = activeAgendaDate(item, modo) || item.dia;
    const lista = grupos.get(dia);
    if (lista) lista.push(item);
    else grupos.set(dia, [item]);
  }

  return Array.from(grupos.entries())
    .sort(([diaA], [diaB]) => diaA.localeCompare(diaB))
    .map(([dia, itensDoDia]) => ({
      dia,
      itens: itensDoDia,
      total: itensDoDia.reduce((soma, item) => soma + item.valorTotal, 0),
    }));
}

export function itemsByDayMap(
  itens: DividendoAgendaItem[],
  modo: ModoDataAgenda,
): Map<string, DividendoAgendaItem[]> {
  const grupos = new Map<string, DividendoAgendaItem[]>();
  for (const item of itens) {
    const dia = activeAgendaDate(item, modo);
    if (!dia) continue;
    const lista = grupos.get(dia);
    if (lista) lista.push(item);
    else grupos.set(dia, [item]);
  }
  return grupos;
}

export function buildMonthGrid(year: number, monthIndex: number): CalendarCell[] {
  const firstWeekday = new Date(year, monthIndex, 1).getDay();
  const daysInMonth = new Date(year, monthIndex + 1, 0).getDate();
  const cells: CalendarCell[] = [];

  const prevMonthLastDay = new Date(year, monthIndex, 0).getDate();
  const prevMonthIndex = monthIndex === 0 ? 11 : monthIndex - 1;
  const prevYear = monthIndex === 0 ? year - 1 : year;
  for (let i = firstWeekday - 1; i >= 0; i -= 1) {
    const day = prevMonthLastDay - i;
    cells.push({
      date: `${prevYear}-${pad2(prevMonthIndex + 1)}-${pad2(day)}`,
      day,
      inMonth: false,
    });
  }

  for (let day = 1; day <= daysInMonth; day += 1) {
    cells.push({
      date: `${year}-${pad2(monthIndex + 1)}-${pad2(day)}`,
      day,
      inMonth: true,
    });
  }

  const nextMonthIndex = monthIndex === 11 ? 0 : monthIndex + 1;
  const nextYear = monthIndex === 11 ? year + 1 : year;
  let nextDay = 1;
  while (cells.length % 7 !== 0) {
    cells.push({
      date: `${nextYear}-${pad2(nextMonthIndex + 1)}-${pad2(nextDay)}`,
      day: nextDay,
      inMonth: false,
    });
    nextDay += 1;
  }

  return cells;
}

export function formatAgendaDay(dia: string): string {
  const [year, month, day] = dia.split("-").map(Number);
  if (!year || !month || !day) return dia;
  return new Date(year, month - 1, day).toLocaleDateString("pt-BR", {
    weekday: "long",
    day: "2-digit",
    month: "long",
  });
}

export function formatIsoDateBr(dia: string): string {
  const [year, month, day] = dia.split("-");
  if (!year || !month || !day) return dia;
  return `${day}/${month}/${year}`;
}

export function formatCurrencyBrl(value: number): string {
  return value.toLocaleString("pt-BR", { style: "currency", currency: "BRL" });
}

export function tipoAtivoLabel(tipoAtivo: TipoAtivoAgenda): string {
  if (tipoAtivo === "acao") return "Ação";
  if (tipoAtivo === "fii") return "FII";
  return "Tesouro";
}

export function somaAgenda(itens: DividendoAgendaItem[]): number {
  return itens.reduce((soma, item) => soma + item.valorTotal, 0);
}

export function somaPorTipo(itens: DividendoAgendaItem[], tipoAtivo: "acao" | "fii"): number {
  return itens
    .filter((item) => item.tipoAtivo === tipoAtivo)
    .reduce((soma, item) => soma + item.valorTotal, 0);
}

export function readStoredAgendaView(): VisaoAgenda {
  if (typeof localStorage === "undefined") return "dias";
  return localStorage.getItem(DIVIDENDOS_VIEW_STORAGE_KEY) === "lista" ? "lista" : "dias";
}

export function storeAgendaView(view: VisaoAgenda): void {
  if (typeof localStorage === "undefined") return;
  localStorage.setItem(DIVIDENDOS_VIEW_STORAGE_KEY, view);
}

export function shiftMonth(year: number, monthIndex: number, delta: number): { year: number; monthIndex: number } {
  const date = new Date(year, monthIndex + delta, 1);
  return { year: date.getFullYear(), monthIndex: date.getMonth() };
}
