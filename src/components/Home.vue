<script setup lang="ts">
import { Motion } from "@motionone/vue";
import Header from "./UI/Header.vue";
import Footer from "./UI/Footer.vue";
import { onMounted } from "vue";
import api from "../api/main";
import { useRouter } from "vue-router";

const router = useRouter();

const fadeInViewOptions = { once: true, amount: 0.35 };

const modules = [
  {
    title: "Dashboard",
    text: "Cotações, notícias da B3 e um atalho para a carteira.",
    icon: "M120-240v-80h720v80H120Zm0-200v-80h720v80H120Zm0-200v-80h720v80H120Z",
  },
  {
    title: "Carteira",
    text: "Crie e organize as carteiras que você acompanha.",
    icon: "M200-200v-560 560Zm0 80q-33 0-56.5-23.5T120-200v-560q0-33 23.5-56.5T200-840h560q33 0 56.5 23.5T840-760v100h-80v-100H200v560h560v-100h80v100q0 33-23.5 56.5T760-120H200Zm320-160q-33 0-56.5-23.5T440-360v-240q0-33 23.5-56.5T520-680h280q33 0 56.5 23.5T880-600v240q0 33-23.5 56.5T800-280H520Zm280-80v-240H520v240h280Zm-160-60q25 0 42.5-17.5T700-480q0-25-17.5-42.5T640-540q-25 0-42.5 17.5T580-480q0 25 17.5 42.5T640-420Z",
  },
  {
    title: "Acompanhamento",
    text: "Veja a divisão entre renda fixa, ações e FIIs.",
    icon: "M480-80q-83 0-156-31.5T197-197q-54-54-85.5-127T80-480q0-83 31.5-156T197-763q54-54 127-85.5T480-880q83 0 156 31.5T763-763q54 54 85.5 127T880-480H480v400Zm0-80v-320h320q0 66-24.5 123t-67 100.5q-42.5 43.5-99 68.5T480-160Zm0-400v-320q66 0 123 24.5t99.5 68.5q42.5 44 67 100.5T794-560H480Z",
  },
  {
    title: "Dividendos",
    text: "Proventos da carteira por período, com gráfico e detalhamento.",
    icon: "M444-200h70v-50q50-9 86-39t36-89q0-42-24-77t-96-61q-60-20-83-35t-23-41q0-26 18.5-41t53.5-15q32 0 50 15.5t26 38.5l64-26q-11-35-40.5-61T516-710v-50h-70v50q-50 11-78 44t-28 74q0 47 27.5 76t86.5 50q63 23 87.5 41t24.5 47q0 33-23.5 48.5T486-314q-33 0-58.5-20.5T390-396l-66 26q14 48 43.5 77.5T444-252v52Zm36 120q-83 0-156-31.5T197-197q-54-54-85.5-127T80-480q0-83 31.5-156T197-763q54-54 127-85.5T480-880q83 0 156 31.5T763-763q54 54 85.5 127T880-480q0 83-31.5 156T763-197q-54 54-127 85.5T480-80Zm0-80q134 0 227-93t93-227q0-134-93-227t-227-93q-134 0-227 93t-93 227q0 134 93 227t227 93Zm0-320Z",
  },
  {
    title: "Análise de Ativos",
    text: "Ativos da carteira e indicadores fundamentalistas.",
    icon: "M280-280h80v-200h-80v200Zm160 0h80v-400h-80v400Zm160 0h80v-320h-80v320ZM200-120q-33 0-56.5-23.5T120-200v-560q0-33 23.5-56.5T200-840h560q33 0 56.5 23.5T840-760v560q0 33-23.5 56.5T760-120H200Zm0-80h560v-560H200v560Zm0-560v560-560Z",
  },
  {
    title: "Relatórios",
    text: "PDF e gráficos por carteira e período.",
    icon: "M120-120v-80l80-80v160h-80Zm160 0v-240l80-80v320h-80Zm160 0v-320l80 81v239h-80Zm160 0v-239l80-80v319h-80Zm160 0v-400l80-80v480h-80ZM120-327v-113l280-280 160 160 280-280v113L560-447 400-607 120-327Z",
  },
];

onMounted(() => {
  verifyUser();
});

async function verifyUser() {
  try {
    const res = await api.get("/verify_session");
    if (res.status === 200) {
      if (res.data.token) {
        localStorage.setItem("auth_token", res.data.token);
      }
      router.push({ name: "menuHome" });
    }
  } catch {
    localStorage.removeItem("user_name");
  }
}

function openDemo() {
  router.push("/demo");
}

function openRegister() {
  router.push("/register");
}
</script>

<template>
  <div class="app-shell">
    <Header :show-login="true" :show-register="true" />

    <main class="landing">
      <section class="hero">
        <Motion
          class="hero-copy"
          :initial="{ opacity: 0, x: -40 }"
          :animate="{ opacity: 1, x: 0 }"
          :transition="{ duration: 0.8, easing: 'ease-out' }"
        >
          <h1 class="main-title">
            Seu Guia Inteligente de <br />
            <span class="gradient-text">Dividendos e Investimentos</span>
          </h1>
          <p class="description">
            Acompanhe seus ganhos, visualize dividendos e maximize o retorno dos
            seus investimentos – tudo em um só lugar.
          </p>
          <div class="actions">
            <button class="btn-secondary" type="button" @click="openDemo">
              Ver Demonstração
            </button>
            <button class="btn-register" type="button" @click="openRegister">
              Registrar
            </button>
          </div>
          <p class="description account-note">
            Faça sua Conta Gratuita. Não é necessário informar cartão.
          </p>
        </Motion>

        <div class="hero-visual">
          <Motion
            class="glass-card"
            :initial="{ opacity: 0, scale: 0.9 }"
            :animate="{
              opacity: 1,
              scale: 0.8,
              y: [0, -20, 0],
            }"
            :transition="{
              opacity: { duration: 1 },
              scale: { duration: 1 },
              y: { duration: 5, repeat: Infinity, easing: 'ease-in-out' },
            }"
          >
            <img
              src="../assets/graph.png"
              alt="Análise de Dividendos"
              class="main-chart"
            />
            <div class="glow-effect"></div>
          </Motion>
        </div>
      </section>

      <section class="modules" aria-label="O que o DiviSmart faz">
        <Motion
          v-for="(mod, index) in modules"
          :key="mod.title"
          class="module-card"
          :initial="{ opacity: 0, x: -40 }"
          :in-view="{ opacity: 1, x: 0 }"
          :in-view-options="fadeInViewOptions"
          :transition="{
            duration: 0.6,
            easing: 'ease-out',
            delay: index * 0.08,
          }"
        >
          <svg
            class="module-icon"
            xmlns="http://www.w3.org/2000/svg"
            height="28"
            viewBox="0 -960 960 960"
            width="28"
            fill="currentColor"
            aria-hidden="true"
          >
            <path :d="mod.icon" />
          </svg>
          <h2>{{ mod.title }}</h2>
          <p>{{ mod.text }}</p>
        </Motion>
      </section>

      <section class="final-band">
        <Motion
          tag="div"
          class="final-cta"
          :initial="{ opacity: 0, x: -40 }"
          :in-view="{ opacity: 1, x: 0 }"
          :in-view-options="fadeInViewOptions"
          :transition="{ duration: 0.6, easing: 'ease-out' }"
        >
          <p>
            Percorra carteira, dividendos e relatórios com dados de demonstração.
          </p>
          <button class="btn-secondary" type="button" @click="openDemo">
            Ver Demonstração
          </button>
        </Motion>
      </section>
    </main>

    <Footer />
  </div>
</template>

<style scoped>
.landing {
  width: 100%;
}

.hero {
  display: grid;
  grid-template-columns: 1.1fr 0.9fr;
  align-items: center;
  padding: 2rem 5% 3rem;
  gap: 2rem;
  max-width: 1400px;
  margin: 0 auto;
  width: 100%;
}

.main-title {
  font-size: 36px;
  line-height: 40px;
  font-weight: 800;
  letter-spacing: -0.9px;
  margin-bottom: 0.8rem;
  color: var(--text-main);
}

.gradient-text {
  background: var(--gradient-brand);
  -webkit-background-clip: text;
  background-clip: text;
  color: transparent;
}

.description {
  font-size: 16px;
  font-weight: 400;
  color: var(--text-muted);
  margin-bottom: 1.5rem;
  line-height: 24px;
  max-width: 480px;
}

.actions {
  display: flex;
  gap: 1rem;
  flex-wrap: wrap;
}

.btn-secondary {
  background: rgba(255, 255, 255, 0.04);
  border: 1px solid rgba(255, 255, 255, 0.1);
  color: var(--text-main);
  padding: 0.9rem 1.8rem;
  border-radius: var(--radius-md);
  font-weight: 600;
  cursor: pointer;
  transition: background 0.3s, border-color 0.3s;
}

.btn-secondary:hover {
  background: rgba(255, 255, 255, 0.08);
  border-color: rgba(255, 255, 255, 0.16);
}

.btn-register {
  background: var(--gradient-accent);
  border: none;
  color: #fff;
  padding: 0.9rem 1.8rem;
  border-radius: var(--radius-md);
  font-weight: 600;
  cursor: pointer;
  transition: filter 0.3s ease;
}

.btn-register:hover {
  filter: brightness(1.08);
}

.account-note {
  margin-top: 0.9rem;
  margin-bottom: 0;
}

.hero-visual {
  display: flex;
  justify-content: center;
  position: relative;
}

.glass-card {
  background: rgba(255, 255, 255, 0.02);
  border: 1px solid var(--border-subtle);
  border-radius: var(--radius-xl);
  padding: 8px;
  backdrop-filter: blur(8px);
  position: relative;
  z-index: 2;
  box-shadow: var(--shadow-soft);
}

.main-chart {
  max-width: 320px;
  height: auto;
}

.glow-effect {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  width: 110%;
  height: 110%;
  background: radial-gradient(
    circle,
    rgba(59, 130, 246, 0.12) 0%,
    transparent 70%
  );
  z-index: -1;
  pointer-events: none;
}

.modules {
  max-width: 1400px;
  margin: 0 auto;
  padding: 0.5rem 5% 2.5rem;
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 1.25rem;
}

.module-card {
  background: var(--bg-surface);
  border: 1px solid var(--border-subtle);
  border-radius: var(--radius-xl);
  padding: 1.5rem;
  backdrop-filter: blur(14px);
  box-shadow: var(--shadow-soft);
}

.module-icon {
  color: var(--accent-soft);
  margin-bottom: 0.85rem;
}

.module-card h2 {
  font-size: 18px;
  font-weight: 500;
  line-height: 24px;
  margin: 0 0 0.45rem;
  color: var(--text-main);
}

.module-card p {
  margin: 0;
  color: var(--text-muted);
  line-height: 24px;
  font-size: 16px;
  font-weight: 400;
}

.final-band {
  max-width: 1400px;
  margin: 0 auto 2.5rem;
  padding: 0 5%;
  width: 100%;
}

.final-cta {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1.5rem;
  padding: 1.75rem 1.5rem;
  background: var(--bg-surface);
  border: 1px solid var(--border-subtle);
  border-radius: var(--radius-xl);
  box-shadow: var(--shadow-soft);
}

.final-cta p {
  margin: 0;
  color: var(--text-soft);
  font-size: 16px;
  font-weight: 400;
  line-height: 24px;
  max-width: 36rem;
}

@media (max-width: 1024px) {
  .modules {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 640px) {
  .hero {
    grid-template-columns: 1fr;
    padding: 1.5rem 1rem 2rem;
    gap: 1.75rem;
  }

  .hero-visual {
    order: -1;
  }

  .main-chart {
    max-width: min(240px, 70vw);
  }

  .main-title {
    font-size: 36px;
    line-height: 40px;
    letter-spacing: -0.9px;
  }

  .actions,
  .btn-secondary,
  .btn-register {
    width: 100%;
  }

  .modules {
    grid-template-columns: 1fr;
    padding: 0.5rem 1rem 2rem;
  }

  .final-band {
    padding: 0 1rem;
  }

  .final-cta {
    flex-direction: column;
    align-items: stretch;
    padding: 1.5rem 1.25rem;
  }
}
</style>
