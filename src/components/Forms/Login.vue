<script setup lang="ts">
import { onMounted, ref } from "vue";
import { useRouter } from "vue-router";
import { Motion } from "@motionone/vue";
import api from "../../api/main";
import Header from "../UI/Header.vue";
import Toast from "../UI/Toast.vue";

const router = useRouter();

const email = ref("");
const senha = ref("");
const showPassword = ref(false);

const showToast = ref(false);
const toastMsg = ref("");
const toastSucesso = ref(false);

function triggerToast(message: string, success: boolean = false) {
  toastMsg.value = message;
  toastSucesso.value = success;
  showToast.value = true;
  setTimeout(() => {
    showToast.value = false;
  }, 3000);
}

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

function togglePassword() {
  showPassword.value = !showPassword.value;
}

async function login() {
  if (email.value === "" || senha.value === "") {
    triggerToast("Preencha todos os campos!");
    return;
  }

  try {
    const res = await api.post("/users_login", {
      email: email.value,
      senha: senha.value,
    });

    if (res.status === 200) {
      localStorage.setItem("auth_token", res.data.token);
      router.push({ name: "menuHome" });
    }
  } catch (err: any) {
    const msg = err.response?.data || "Erro ao conectar ao servidor";
    triggerToast(msg);
  }
}
</script>

<template>
  <div class="app-shell auth-layout">
    <Header :show-register="true" />

    <div class="page-center auth-body">
      <Toast v-if="showToast" :sucesso="toastSucesso" position="center">
        {{ toastMsg }}
      </Toast>

      <Motion
        tag="div"
        class="auth-card centered-card"
        :initial="{ opacity: 0, y: 20 }"
        :animate="{ opacity: 1, y: 0 }"
        :transition="{ duration: 0.6 }"
      >
        <div class="card-header">
          <h1 class="titulo">Bem-vindo de volta</h1>
          <p class="subtitulo">Acesse sua conta DiviSmart</p>
        </div>

        <form class="stack" @submit.prevent="login">
          <div class="field-group">
            <label for="email" class="field-label">E-mail</label>
            <input
              type="email"
              id="email"
              v-model="email"
              placeholder="seu@email.com.br"
              class="field-input"
              required
            />
          </div>

          <div class="field-group">
            <label for="password" class="field-label">Senha</label>
            <div class="password-wrapper">
              <input
                :type="showPassword ? 'text' : 'password'"
                id="password"
                v-model="senha"
                placeholder="••••••••"
                class="field-input"
                required
              />
            </div>
          </div>

          <div class="pass-options">
            <label class="checkbox-container">
              <input type="checkbox" @change="togglePassword" />
              <span class="checkmark"></span>
              Mostrar Senha
            </label>
            <RouterLink to="/forgot-password" class="forgot-link"
              >Esqueceu a senha?</RouterLink
            >
          </div>

          <button class="btn-login" type="submit">
            Entrar
            <svg
              class="login_icon"
              xmlns="http://www.w3.org/2000/svg"
              height="20"
              viewBox="0 -960 960 960"
              width="20"
              fill="currentColor"
            >
              <path
                d="M480-120v-80h280v-560H480v-80h280q33 0 56.5 23.5T840-760v560q0 33-23.5 56.5T760-120H480Zm-80-160-55-58 102-102H120v-80h327L345-622l55-58 200 200-200 200Z"
              />
            </svg>
          </button>
        </form>

        <p class="footer-text">
          Não é cadastrado?
          <RouterLink to="/register" class="signup-link">Crie sua conta</RouterLink>
        </p>
      </Motion>
    </div>
  </div>
</template>

<style scoped>
.auth-layout {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
}

.auth-body {
  flex: 1;
  min-height: 0;
  width: 100%;
}

.card-header {
  text-align: center;
}

.card-header .titulo {
  font-size: 36px;
  font-weight: 800;
  line-height: 40px;
  letter-spacing: -0.9px;
  margin-bottom: 6px;
}

.card-header .subtitulo {
  font-size: 14px;
  font-weight: 400;
  line-height: 20px;
  margin-bottom: 1.5rem;
}

.pass-options {
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-size: 14px;
  line-height: 20px;
  width: 100%;
  gap: 0.75rem;
}

.checkbox-container {
  display: flex;
  align-items: center;
  gap: 10px;
  cursor: pointer;
  color: var(--text-muted);
  user-select: none;
}

.forgot-link {
  color: var(--accent-soft);
  text-decoration: none;
  font-weight: 500;
  white-space: nowrap;
}

.forgot-link:hover {
  color: var(--accent);
  text-decoration: underline;
}

.btn-login {
  width: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 10px;
  background: var(--gradient-accent);
  color: white;
  border: none;
  padding: 0.85rem 1.2rem;
  border-radius: var(--radius-md);
  font-weight: 700;
  cursor: pointer;
  box-shadow: 0 4px 12px rgba(59, 130, 246, 0.28);
  transition:
    transform 0.2s ease,
    box-shadow 0.2s ease;
}

.btn-login:hover {
  transform: translateY(-2px);
  box-shadow: 0 8px 18px rgba(59, 130, 246, 0.35);
}

.footer-text {
  margin-top: 1.25rem;
  font-size: 14px;
  font-weight: 400;
  line-height: 20px;
  color: var(--text-muted);
  text-align: center;
}

.signup-link {
  color: var(--accent-soft);
  font-weight: 600;
  text-decoration: none;
}

.signup-link:hover {
  color: var(--accent);
  text-decoration: underline;
}

@media (max-width: 640px) {
  .pass-options {
    align-items: flex-start;
    flex-wrap: wrap;
  }
}
</style>
