import dotenv from "dotenv";
import path from "path";
import crypto from "crypto";
import bcrypt from "bcrypt";
import { Pool } from "pg";
import {
  CAPITAL_DEMO,
  PERFIS_DEMO,
  catalogoInsuficiente,
  montarCarteira,
} from "./demoAllocation.js";

dotenv.config({ path: path.resolve(process.cwd(), ".env") });

const demoEmail = (
  process.env.DEMO_USER_EMAIL || "demo@divismart.com"
).trim().toLowerCase();

const moeda = new Intl.NumberFormat("pt-BR", {
  style: "currency",
  currency: "BRL",
});

function exigirAmbiente() {
  const faltando = ["POSTGRES_DB", "POSTGRES_USER", "POSTGRES_PASSWORD"].filter(
    (nome) => !process.env[nome],
  );

  if (faltando.length > 0) {
    throw new Error(
      `Variáveis ausentes no .env: ${faltando.join(", ")}. Copie .env.example e preencha o banco antes de rodar npm run demo.`,
    );
  }
}

async function carregarCatalogo(client) {
  const acoes = await client.query(
    `SELECT acaoid, ticker, descricao, precoatual, dividendyield, beta
     FROM acoes
     ORDER BY ticker`,
  );
  const fiis = await client.query(
    `SELECT fundoimobiliarioid, ticker, segmento, precoatual, dividendyield
     FROM fundo_imobiliario
     ORDER BY ticker`,
  );
  const tesouros = await client.query(
    `SELECT tesouroid, descricao, investimentominimo, vencimento
     FROM tesouro_direto
     ORDER BY descricao`,
  );

  return {
    acoes: acoes.rows,
    fiis: fiis.rows,
    tesouros: tesouros.rows,
  };
}

async function garantirUsuario(client) {
  const existentes = await client.query(
    `SELECT userid, nome, email
     FROM users
     WHERE lower(email) = $1
     ORDER BY userid ASC`,
    [demoEmail],
  );

  if (existentes.rows.length > 1) {
    console.warn(
      `Há ${existentes.rows.length} usuários com o e-mail ${demoEmail}. A demonstração usa o de menor id.`,
    );
  }

  if (existentes.rows.length > 0) {
    const usuario = existentes.rows[0];
    await client.query(
      `UPDATE users
       SET is_demo = TRUE, can_logout = FALSE
       WHERE userid = $1`,
      [usuario.userid],
    );
    console.log(
      `Usuário demo já existia (id ${usuario.userid}). Marcado como demonstração, sem logout.`,
    );
    return usuario.userid;
  }

  const senhaAleatoria = crypto.randomBytes(32).toString("hex");
  const senhaHash = await bcrypt.hash(senhaAleatoria, 10);
  const criado = await client.query(
    `INSERT INTO users (email, nome, sobrenome, password, is_demo, can_logout)
     VALUES ($1, $2, $3, $4, TRUE, FALSE)
     RETURNING userid`,
    [demoEmail, "Demonstração", "DiviSmart", senhaHash],
  );

  const userid = criado.rows[0].userid;
  console.log(
    `Usuário demo criado (id ${userid}, ${demoEmail}). O acesso é pelo botão de demonstração, sem senha.`,
  );
  return userid;
}

async function garantirCarteira(client, userid, nome) {
  const existente = await client.query(
    `SELECT carteiraid
     FROM carteiras
     WHERE userid = $1 AND nome = $2 AND deletedat IS NULL
     ORDER BY carteiraid ASC
     LIMIT 1`,
    [userid, nome],
  );

  if (existente.rows.length > 0) return existente.rows[0].carteiraid;

  const criada = await client.query(
    `INSERT INTO carteiras (nome, userid)
     VALUES ($1, $2)
     RETURNING carteiraid`,
    [nome, userid],
  );
  return criada.rows[0].carteiraid;
}

async function substituirPosicoes(client, carteiraid, carteira) {
  await client.query(
    `UPDATE ativos_acoes SET deletedat = NOW()
     WHERE carteiraid = $1 AND deletedat IS NULL`,
    [carteiraid],
  );
  await client.query(
    `UPDATE ativos_fii SET deletedat = NOW()
     WHERE carteiraid = $1 AND deletedat IS NULL`,
    [carteiraid],
  );
  await client.query(
    `UPDATE ativos_tesouro SET deletedat = NOW()
     WHERE carteiraid = $1 AND deletedat IS NULL`,
    [carteiraid],
  );

  for (const acao of carteira.acoes) {
    await client.query(
      `INSERT INTO ativos_acoes (quantidade, valorinvestido, datacadastro, carteiraid, acaoid)
       VALUES ($1, $2, date_trunc('year', NOW()), $3, $4)`,
      [acao.quantidade, acao.valorinvestido, carteiraid, acao.acaoid],
    );
  }

  for (const fii of carteira.fii) {
    await client.query(
      `INSERT INTO ativos_fii (quantidade, valorinvestido, datacadastro, carteiraid, fiid)
       VALUES ($1, $2, date_trunc('year', NOW()), $3, $4)`,
      [fii.quantidade, fii.valorinvestido, carteiraid, fii.fiid],
    );
  }

  for (const titulo of carteira.tesouro) {
    await client.query(
      `INSERT INTO ativos_tesouro (quantidade, valorinvestido, datacadastro, carteiraid, tesouroid)
       VALUES ($1, $2, date_trunc('year', NOW()), $3, $4)`,
      [titulo.quantidade, titulo.valorinvestido, carteiraid, titulo.tesouroid],
    );
  }
}

function fatia(valor, total) {
  if (!total) return "0";
  return ((valor / total) * 100).toFixed(0);
}

function imprimirCarteira(carteira) {
  const total = [...carteira.tesouro, ...carteira.fii, ...carteira.acoes]
    .reduce((soma, item) => soma + item.valorinvestido, 0);

  console.log(`\n${carteira.nome} — ${moeda.format(total)}`);
  console.log(
    `  Renda fixa ${fatia(carteira.valores.tesouro, total)}%: ${carteira.tesouro
      .map((item) => item.descricao)
      .join(", ")}`,
  );
  console.log(
    `  FIIs ${fatia(carteira.valores.fii, total)}%: ${carteira.fii
      .map((item) => item.ticker)
      .join(", ")}`,
  );
  console.log(
    `  Ações ${fatia(carteira.valores.acoes, total)}%: ${carteira.acoes
      .map((item) => item.ticker)
      .join(", ")}`,
  );
}

async function seedDemo() {
  exigirAmbiente();

  const db = new Pool({
    database: process.env.POSTGRES_DB,
    user: process.env.POSTGRES_USER,
    password: process.env.POSTGRES_PASSWORD,
    host: process.env.POSTGRES_HOST_DB || "db",
    port: process.env.POSTGRES_PORT || 5432,
  });

  let client;

  try {
    client = await db.connect();
    const catalogo = await carregarCatalogo(client);
    const faltando = catalogoInsuficiente(catalogo);
    if (faltando.length > 0) {
      throw new Error(
        `O banco ainda não tem ${faltando.join(", ")}. Rode os scrapers antes de npm run demo.`,
      );
    }

    const carteiras = PERFIS_DEMO.map((perfil) =>
      montarCarteira(perfil, catalogo, CAPITAL_DEMO),
    );

    await client.query("BEGIN");
    const userid = await garantirUsuario(client);

    for (const carteira of carteiras) {
      const carteiraid = await garantirCarteira(client, userid, carteira.nome);
      await substituirPosicoes(client, carteiraid, carteira);
      imprimirCarteira(carteira);
    }

    await client.query("COMMIT");
    console.log(
      "\nDemonstração pronta. Entre por /demo. Rodar de novo substitui as posições dessas três carteiras.",
    );
  } catch (err) {
    if (client) await client.query("ROLLBACK").catch(() => {});
    throw err;
  } finally {
    if (client) client.release();
    await db.end();
  }
}

seedDemo().catch((err) => {
  console.error("Falha ao criar a demonstração:", err.message);
  process.exit(1);
});
