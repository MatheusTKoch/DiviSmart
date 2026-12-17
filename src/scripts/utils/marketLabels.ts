export function rotuloTaxa(
  indexador: string | null | undefined,
  taxa: number | string | null | undefined,
): string {
  const fmt = new Intl.NumberFormat("pt-BR", {
    minimumFractionDigits: 2,
    maximumFractionDigits: 4,
  }).format(Number(taxa));
  switch ((indexador || "").toLowerCase()) {
    case "selic":
      return `Selic + ${fmt} p.p.`;
    case "prefixado":
      return `${fmt}% a.a.`;
    case "ipca":
      return `IPCA + ${fmt}% a.a.`;
    case "igpm":
      return `IGPM + ${fmt}% a.a.`;
    default:
      return fmt;
  }
}

export function subtituloTaxa(indexador: string | null | undefined): string {
  switch ((indexador || "").toLowerCase()) {
    case "selic":
      return "Acréscimo sobre a Selic, em ponto percentual";
    case "prefixado":
      return "Taxa nominal ao ano";
    case "ipca":
      return "Acréscimo sobre o IPCA ao ano";
    case "igpm":
      return "Acréscimo sobre o IGP-M ao ano";
    default:
      return "";
  }
}

export function mesAnoCompetencia(data: string | null | undefined): string {
  if (!data || data.length < 10) return "";
  const [ano, mes] = data.slice(0, 10).split("-");
  if (!ano || !mes) return "";
  return `${mes}/${ano}`;
}
