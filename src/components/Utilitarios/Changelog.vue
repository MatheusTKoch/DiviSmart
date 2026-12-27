<script setup lang="ts">
import Header from "../UI/Header.vue";
import Footer from "../UI/Footer.vue";
import { changelog } from "../../data/changelog";
import { APP_VERSION } from "../../version";
</script>

<template>
  <div class="app-shell changelog-shell">
    <Header :show-login="true" :show-register="true" />

    <main class="changelog-page">
      <header class="changelog-hero">
        <h1 class="page-title">Changelog</h1>
        <p class="page-subtitle">
          Histórico do DiviSmart separado por versão. Versão atual: {{ APP_VERSION }}.
        </p>
      </header>

      <article
        v-for="release in changelog"
        :key="release.version"
        class="release-card"
      >
        <div class="release-head">
          <h2>Versão {{ release.version }}</h2>
          <time>{{ release.date }}</time>
        </div>
        <p class="release-summary">{{ release.summary }}</p>

        <ul v-if="release.items" class="release-items">
          <li v-for="item in release.items" :key="item">{{ item }}</li>
        </ul>

        <section
          v-for="day in release.days"
          :key="`${release.version}-${day.date}`"
          class="release-day"
        >
          <h3>{{ day.date }}</h3>
          <ul class="release-items">
            <li v-for="item in day.items" :key="item">{{ item }}</li>
          </ul>
        </section>
      </article>
    </main>

    <Footer />
  </div>
</template>

<style scoped>
.changelog-shell {
  display: flex;
  flex-direction: column;
  min-height: 100vh;
}

.changelog-page {
  width: min(100%, 880px);
  margin: 0 auto;
  padding: 2rem 5% 3rem;
  flex: 1;
}

.changelog-hero {
  margin-bottom: 1.75rem;
}

.changelog-hero .page-title {
  text-align: left;
}

.changelog-hero .page-subtitle {
  margin: 0;
  font-size: 16px;
  line-height: 24px;
}

.release-card {
  background: var(--bg-surface);
  border: 1px solid var(--border-subtle);
  border-radius: var(--radius-xl);
  padding: 1.5rem;
  box-shadow: var(--shadow-soft);
  margin-bottom: 1.25rem;
}

.release-head {
  display: flex;
  justify-content: space-between;
  align-items: baseline;
  gap: 1rem;
  margin-bottom: 0.6rem;
}

.release-head h2 {
  margin: 0;
  font-size: 22px;
  font-weight: 700;
  line-height: 28px;
  color: var(--text-main);
}

.release-head time {
  color: var(--text-muted);
  font-size: 14px;
  line-height: 20px;
  white-space: nowrap;
}

.release-summary {
  margin: 0 0 1rem;
  color: var(--text-soft);
  font-size: 16px;
  line-height: 24px;
}

.release-day {
  margin-top: 1.1rem;
  padding-top: 1.1rem;
  border-top: 1px solid var(--border-subtle);
}

.release-day h3 {
  margin: 0 0 0.5rem;
  font-size: 14px;
  font-weight: 600;
  line-height: 20px;
  color: var(--accent-soft);
}

.release-items {
  margin: 0;
  padding-left: 1.15rem;
  color: var(--text-muted);
}

.release-items li {
  margin: 0.25rem 0;
  font-size: 16px;
  line-height: 24px;
}

@media (max-width: 640px) {
  .changelog-page {
    padding: 1.5rem 1rem 2rem;
  }

  .release-head {
    flex-direction: column;
    gap: 0.25rem;
  }
}
</style>
