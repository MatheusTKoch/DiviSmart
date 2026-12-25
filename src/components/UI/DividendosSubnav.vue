<script setup lang="ts">
import { useRoute } from "vue-router";

const route = useRoute();
</script>

<template>
  <nav class="dividendos-subnav" aria-label="Seções de dividendos">
    <RouterLink
      to="/menu/dividendos/calendario"
      class="subnav-link"
      :class="{ active: route.path === '/menu/dividendos/calendario' }"
    >
      Calendário de Pagamentos
    </RouterLink>
    <RouterLink
      to="/menu/dividendos/relatorios"
      class="subnav-link"
      :class="{ active: route.path === '/menu/dividendos/relatorios' }"
    >
      Relatórios
    </RouterLink>
  </nav>
</template>

<style scoped>
.dividendos-subnav {
  display: flex;
  justify-content: center;
  gap: 0.5rem;
  margin: 0 auto 1.5rem;
  width: min(100%, 1100px);
}

.subnav-link {
  text-decoration: none;
  color: var(--text-muted);
  padding: 0.6rem 1rem;
  border-radius: var(--radius-md);
  border: 1px solid var(--border-subtle);
  background: var(--bg-surface);
  font-size: 14px;
  font-weight: 500;
  line-height: 20px;
}

.subnav-link:hover {
  color: var(--text-main);
  background: rgba(255, 255, 255, 0.03);
}

.subnav-link.active {
  color: var(--text-main);
  background: rgba(59, 130, 246, 0.12);
  font-weight: 600;
  border-color: rgba(59, 130, 246, 0.35);
}

@media (max-width: 768px) {
  .dividendos-subnav {
    flex-direction: column;
  }

  .subnav-link {
    text-align: center;
  }
}
</style>
