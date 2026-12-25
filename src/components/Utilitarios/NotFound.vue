<script setup lang="ts">
import Header from "../UI/Header.vue";
import { useRouter } from "vue-router";

const router = useRouter();

function voltarInicio() {
  router.push({ name: "home" });
}

</script>

<template>
  <Header></Header>
  <div class="page-empty">
    <div class="page-panel centered-card aviso">
    <div class="titulo">Ooops!</div>
    <div class="subtitulo">404 - Página não Encontrada</div>
    <p class="mensagem">
      Por favor, retorne para a <a href="#" @click.prevent="voltarInicio">página inicial</a>
    </p>
    </div>
  </div>
</template>

<style scoped>
div.titulo {
  font-size: 36px;
  font-weight: 800;
  line-height: 40px;
  letter-spacing: -0.9px;
  margin-bottom: 0.4rem;
}

div.subtitulo {
  font-size: 14px;
  font-weight: 400;
  line-height: 20px;
  color: #94a3b8;
  margin-bottom: 0.75rem;
}

div.mensagem {
  font-size: 16px;
  font-weight: 400;
  line-height: 24px;
  color: #cbd5e1;
}
</style>
