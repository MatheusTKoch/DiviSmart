export const CAPITAL_DEMO = 10_000;

export const PERFIS_DEMO = [
  {
    chave: "conservadora",
    nome: "Carteira Conservadora",
    tesouro: 70,
    fii: 20,
    acoes: 10,
    limites: { tesouro: 2, fii: 2, acoes: 2 },
  },
  {
    chave: "moderada",
    nome: "Carteira Moderada",
    tesouro: 40,
    fii: 30,
    acoes: 30,
    limites: { tesouro: 2, fii: 3, acoes: 3 },
  },
  {
    chave: "arrojada",
    nome: "Carteira Arrojada",
    tesouro: 10,
    fii: 20,
    acoes: 70,
    limites: { tesouro: 1, fii: 2, acoes: 4 },
  },
];

const PREFERENCIA_TESOURO = {
  conservadora: ["selic", "ipca", "prefixado", "outro"],
  moderada: ["ipca", "prefixado", "selic", "outro"],
  arrojada: ["prefixado", "ipca", "selic", "outro"],
};

export function classificarTesouro(descricao) {
  const texto = String(descricao || "").toLowerCase();
  if (texto.includes("selic")) return "selic";
  if (texto.includes("ipca")) return "ipca";
  if (texto.includes("prefix")) return "prefixado";
  return "outro";
}

export function catalogoInsuficiente(catalogo) {
  const faltando = [];
  if (!catalogo?.acoes?.length) faltando.push("ações");
  if (!catalogo?.fiis?.length) faltando.push("FIIs");
  if (!catalogo?.tesouros?.length) faltando.push("Tesouro Direto");
  return faltando;
}

export function dividirValor(total, partes) {
  const quantidade = Number(partes);
  if (!Number.isInteger(quantidade) || quantidade <= 0) return [];

  const centavos = Math.round(Number(total) * 100);
  const base = Math.floor(centavos / quantidade);
  let resto = centavos - base * quantidade;

  return Array.from({ length: quantidade }, () => {
    const extra = resto > 0 ? 1 : 0;
    if (resto > 0) resto -= 1;
    return (base + extra) / 100;
  });
}

export function valoresPorClasse(capital, perfil) {
  const classes = ["tesouro", "fii", "acoes"];
  const centavos = Math.round(Number(capital) * 100);
  const partes = classes.map((classe) =>
    Math.round((centavos * perfil[classe]) / 100),
  );
  const ajuste = centavos - partes.reduce((soma, valor) => soma + valor, 0);
  partes[partes.length - 1] += ajuste;

  return Object.fromEntries(
    classes.map((classe, indice) => [classe, partes[indice] / 100]),
  );
}

function numero(valor) {
  const n = Number(valor);
  return Number.isFinite(n) ? n : null;
}

function compararAsc(a, b) {
  if (a == null && b == null) return 0;
  if (a == null) return 1;
  if (b == null) return -1;
  return a - b;
}

function compararDesc(a, b) {
  if (a == null && b == null) return 0;
  if (a == null) return 1;
  if (b == null) return -1;
  return b - a;
}

function escolherDoMeio(lista, limite, valorFn, rotuloFn) {
  const ordenada = [...lista].sort((a, b) => {
    const va = valorFn(a);
    const vb = valorFn(b);
    if (va == null && vb == null) return rotuloFn(a).localeCompare(rotuloFn(b));
    if (va == null) return 1;
    if (vb == null) return -1;
    return va - vb || rotuloFn(a).localeCompare(rotuloFn(b));
  });

  if (ordenada.length <= limite) return ordenada;
  const inicio = Math.floor((ordenada.length - limite) / 2);
  return ordenada.slice(inicio, inicio + limite);
}

export function quantidadePorPreco(valor, preco, { inteiro = true } = {}) {
  const precoNum = Number(preco);
  const valorNum = Number(valor);
  if (!Number.isFinite(precoNum) || precoNum <= 0) {
    return inteiro ? 1 : 0.001;
  }

  if (inteiro) return Math.max(1, Math.round(valorNum / precoNum));

  const quantidade = Math.round((valorNum / precoNum) * 1000) / 1000;
  return Math.max(0.001, quantidade);
}

// O Tesouro Direto vende frações de 0,01 do título. O investimento mínimo
// gravado no banco fica em torno de 1% do preço unitário.
export function quantidadeTesouro(valor, investimentoMinimo) {
  const minimo = Number(investimentoMinimo);
  const precoUnitario =
    Number.isFinite(minimo) && minimo > 0 ? minimo * 100 : null;
  return quantidadePorPreco(valor, precoUnitario, { inteiro: false });
}

export function escolherTesouros(tesouros, chave, limite) {
  const ordem = PREFERENCIA_TESOURO[chave] || PREFERENCIA_TESOURO.moderada;
  const prazoLongo = chave === "arrojada";

  return [...tesouros]
    .sort((a, b) => {
      const ia = ordem.indexOf(classificarTesouro(a.descricao));
      const ib = ordem.indexOf(classificarTesouro(b.descricao));
      if (ia !== ib) return ia - ib;

      const va = a.vencimento ? new Date(a.vencimento).getTime() : 0;
      const vb = b.vencimento ? new Date(b.vencimento).getTime() : 0;
      if (va !== vb) return prazoLongo ? vb - va : va - vb;
      return String(a.descricao).localeCompare(String(b.descricao), "pt-BR");
    })
    .slice(0, limite);
}

export function escolherAcoes(acoes, chave, limite) {
  if (chave === "moderada") {
    return escolherDoMeio(
      acoes,
      limite,
      (item) => numero(item.dividendyield),
      (item) => String(item.ticker),
    );
  }

  return [...acoes]
    .sort((a, b) => {
      const criterio =
        chave === "conservadora"
          ? compararDesc(numero(a.dividendyield), numero(b.dividendyield)) ||
            compararAsc(numero(a.beta), numero(b.beta))
          : compararDesc(numero(a.beta), numero(b.beta)) ||
            compararAsc(numero(a.dividendyield), numero(b.dividendyield));
      return criterio || String(a.ticker).localeCompare(String(b.ticker));
    })
    .slice(0, limite);
}

export function escolherFiis(fiis, chave, limite) {
  if (chave === "moderada") {
    return escolherDoMeio(
      fiis,
      limite,
      (item) => numero(item.dividendyield),
      (item) => String(item.ticker),
    );
  }

  return [...fiis]
    .sort((a, b) => {
      const criterio =
        chave === "conservadora"
          ? compararDesc(numero(a.dividendyield), numero(b.dividendyield))
          : compararAsc(numero(a.dividendyield), numero(b.dividendyield));
      return criterio || String(a.ticker).localeCompare(String(b.ticker));
    })
    .slice(0, limite);
}

function atribuir(itens, total, mapear) {
  const valores = dividirValor(total, itens.length);
  return itens.map((item, indice) => mapear(item, valores[indice]));
}

export function montarCarteira(perfil, catalogo, capital = CAPITAL_DEMO) {
  const faltando = catalogoInsuficiente(catalogo);
  if (faltando.length > 0) {
    throw new Error(
      `Catálogo incompleto para a demonstração: ${faltando.join(", ")}.`,
    );
  }

  const valores = valoresPorClasse(capital, perfil);
  const tesouros = escolherTesouros(
    catalogo.tesouros,
    perfil.chave,
    perfil.limites.tesouro,
  );
  const fiis = escolherFiis(catalogo.fiis, perfil.chave, perfil.limites.fii);
  const acoes = escolherAcoes(
    catalogo.acoes,
    perfil.chave,
    perfil.limites.acoes,
  );

  return {
    nome: perfil.nome,
    chave: perfil.chave,
    valores,
    tesouro: atribuir(tesouros, valores.tesouro, (item, valor) => ({
      tesouroid: item.tesouroid,
      descricao: item.descricao,
      valorinvestido: valor,
      quantidade: quantidadeTesouro(valor, item.investimentominimo),
    })),
    fii: atribuir(fiis, valores.fii, (item, valor) => ({
      fiid: item.fundoimobiliarioid,
      ticker: item.ticker,
      valorinvestido: valor,
      quantidade: quantidadePorPreco(valor, item.precoatual, { inteiro: true }),
    })),
    acoes: atribuir(acoes, valores.acoes, (item, valor) => ({
      acaoid: item.acaoid,
      ticker: item.ticker,
      valorinvestido: valor,
      quantidade: quantidadePorPreco(valor, item.precoatual, { inteiro: true }),
    })),
  };
}
