<script setup lang="ts">
import Header from "../UI/Header.vue";
import Sidebar from "../UI/Sidebar.vue";
import api from "../../api/main";
import { onMounted, ref } from "vue";
import { useRouter } from "vue-router";

const router = useRouter();

const canLogout = ref(true);
const isDemo = ref(false);

async function verifyUser() {
  try {
    const res = await api.get("/verify_session");
    if (res.status === 200 && res.data.authenticated) {
      canLogout.value = res.data.canLogout !== false;
      isDemo.value = res.data.isDemo === true;
      await getUserName();
    } else {
      router.push("/");
    }
  } catch (err) {
    console.error("Erro na verificação de sessão:", err);
    router.push("/");
  }
}

async function getUserName() {
  try {
    const res = await api.get("/get_user_name");
    if (res.status !== 200) {
      router.push("/");
    }
  } catch (err) {
    console.error("Erro ao carregar nome do usuário:", err);
    router.push("/");
  }
}

onMounted(async () => {
  try {
    await verifyUser();
  } catch (error) {
    console.error(error);
  }
});
</script>

<template>
  <div class="menu-shell">
    <Header :showPerfil="true" :showLogout="canLogout" />
    <div class="menu-layout">
      <Sidebar :is-demo="isDemo" />
      <main class="menu-main">
        <RouterView />
      </main>
    </div>
  </div>
</template>
