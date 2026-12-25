<script setup lang="ts">
import api from "../../api/main";
import { computed, onMounted, ref } from "vue";
import Spinner from "../UI/Spinner.vue";

interface Noticia {
  noticiaid: number;
  titulo: string;
  resumo: string;
  fonte: string;
  link: string;
  dataatualizacao: string;
}

const noticias = ref<Noticia[]>([]);
const carregandoNoticias = ref(true);

const noticiasExibidas = computed(() => noticias.value.slice(0, 10));

async function fetchNoticias() {
  try {
    carregandoNoticias.value = true;
    const res = await api.get("/noticias");
    if (res.status === 200) {
      noticias.value = Array.isArray(res.data) ? res.data : [];
    }
  } catch (err) {
    console.error("Erro ao carregar notícias:", err);
    noticias.value = [];
  } finally {
    carregandoNoticias.value = false;
  }
}

function formatarData(dataStr: string) {
  if (!dataStr) return "";
  const date = new Date(dataStr);
  return (
    date.toLocaleDateString("pt-BR", {
      day: "2-digit",
      month: "2-digit",
      year: "numeric",
    }) +
    " às " +
    date.toLocaleTimeString("pt-BR", { hour: "2-digit", minute: "2-digit" })
  );
}

onMounted(() => {
  void fetchNoticias();
});
</script>

<template>
  <div class="conteudo page-panel noticias-page">
    <div class="header-section">
      <div class="titulo">Notícias</div>
      <div class="descricao">Notícias do Mercado (B3)</div>
    </div>

    <div v-if="carregandoNoticias" class="news-loading">
      <Spinner />
    </div>

    <div v-else-if="noticiasExibidas.length > 0" class="news-grid">
      <article
        v-for="noticia in noticiasExibidas"
        :key="noticia.noticiaid"
        class="news-card"
      >
        <div class="news-content">
          <h4>
            <a :href="noticia.link" target="_blank" rel="noopener noreferrer">
              {{ noticia.titulo }}
            </a>
          </h4>
          <p>{{ noticia.resumo }}</p>
          <div class="news-footer">
            <span class="news-source">Fonte: {{ noticia.fonte }}</span>
            <span class="news-date">
              Atualizado em: {{ formatarData(noticia.dataatualizacao) }}
            </span>
          </div>
        </div>
      </article>
    </div>

    <div v-else class="news-empty">
      Nenhuma notícia encontrada para hoje.
    </div>
  </div>
</template>

<style scoped>
.noticias-page {
  width: min(100%, 1100px);
  margin: 0 auto;
}

.header-section {
  text-align: center;
  margin-bottom: 2rem;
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
  margin-bottom: 0.5rem;
}

.descricao {
  font-size: 14px;
  font-weight: 400;
  line-height: 20px;
  color: var(--text-muted);
}

.news-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 1rem;
}

.news-card {
  background: var(--bg-surface-strong);
  border-radius: var(--radius-md);
  padding: 1.2rem;
  border: 1px solid var(--border-subtle);
}

.news-content h4 {
  margin: 0;
  font-size: 18px;
  font-weight: 500;
  line-height: 24px;
}

.news-content h4 a {
  color: var(--accent-soft);
  text-decoration: none;
}

.news-content h4 a:hover {
  text-decoration: underline;
}

.news-content p {
  color: var(--text-muted);
  font-size: 16px;
  font-weight: 400;
  line-height: 24px;
  margin: 0.5rem 0 1rem 0;
  overflow-wrap: anywhere;
}

.news-footer {
  display: flex;
  justify-content: space-between;
  font-size: 14px;
  font-weight: 400;
  line-height: 20px;
  color: #64748b;
  gap: 0.5rem;
}

.news-loading,
.news-empty {
  color: #64748b;
  font-size: 14px;
  font-weight: 400;
  line-height: 20px;
  padding: 1rem 0;
  text-align: center;
}

@media (max-width: 768px) {
  .news-grid {
    grid-template-columns: 1fr;
  }

  .news-footer {
    flex-direction: column;
    gap: 0.35rem;
  }
}
</style>
