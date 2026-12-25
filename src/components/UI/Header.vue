<script setup lang="ts">
import api from "../../api/main";
import { ref } from "vue";
import { useRouter } from "vue-router";

const router = useRouter();
const logoUrl = `${import.meta.env.BASE_URL}favicon.svg`;

const dropdownOpen = ref(false);

function toggleDropdown() {
  dropdownOpen.value = !dropdownOpen.value;
}

defineProps({
  showLogin: Boolean,
  showRegister: Boolean,
  showPerfil: Boolean,
  showLogout: {
    type: Boolean,
    default: true,
  },
});

async function clearUser() {
  try {
    await api.post("/logout");
  } catch (err) {
    console.log(err);
  } finally {
    localStorage.removeItem("auth_token");
    await router.push({ name: "home" });
  }
}
</script>

<template>
  <header class="header-container">
    <nav class="nav-content">
      <div class="logo">
        <RouterLink class="logo-link brand-lockup" to="/">
          <img :src="logoUrl" alt="" class="brand-mark" width="32" height="32" />
          <span>DiviSmart</span>
        </RouterLink>
      </div>

      <div class="actions">
        <button
          v-if="showLogin"
          class="btn-action"
          @click="router.push('/login')"
        >
          Login
        </button>
        <button
          v-if="showRegister"
          class="btn-register"
          @click="router.push('/register')"
        >
          Registrar
        </button>

                <div v-if="showPerfil && showLogout" class="profile-dropdown-container">
          <button class="profile-button" @click="toggleDropdown">
            <span>Perfil</span>
            <svg
              class="dropdown-icon"
              xmlns="http://www.w3.org/2000/svg"
              height="20"
              viewBox="0 -960 960 960"
              width="20"
              fill="currentColor"
            >
              <path d="M480-344 240-584l56-56 184 184 184-184 56 56-240 240Z" />
            </svg>
          </button>
          <div v-if="dropdownOpen" class="dropdown-menu">
            <button class="dropdown-item" @click="router.push('/menu/edit-profile'); dropdownOpen = false;">
              Editar Perfil
            </button>
            <button class="dropdown-item" @click="router.push('/forgot-password'); dropdownOpen = false;">
              Esqueci minha senha
            </button>
            <button class="dropdown-item btn-logout" @click="clearUser">
              <span>Sair</span>
              <svg
                class="logout-icon"
                xmlns="http://www.w3.org/2000/svg"
                height="20"
                viewBox="0 -960 960 960"
                width="20"
                fill="currentColor"
              >
                <path
                  d="M200-120q-33 0-56.5-23.5T120-200v-560q0-33 23.5-56.5T200-840h280v80H200v560h280v80H200Zm440-160-55-58 102-102H360v-80h327L585-622l55-58 200 200-200 200Z"
                />
              </svg>
            </button>
          </div>
        </div>

      </div>
    </nav>
    <div class="header-border"></div>
  </header>
</template>

<style scoped>
.header-container {
  width: 100%;
  background: transparent;
  padding: 0 5%;
  padding-top: 20px;
}

.nav-content {
  max-width: 1200px;
  margin: 0 auto;
  display: flex;
  justify-content: space-between;
  align-items: center;
  height: 60px;
}

.actions {
  display: flex;
  align-items: center;
  gap: 0.75rem;
}

.logo-link {
  text-decoration: none;
  color: var(--text-main);
  font-size: 18px;
  font-weight: 700;
  line-height: 24px;
  letter-spacing: -0.4px;
  transition: opacity 0.3s;
}

.logo-link:hover {
  opacity: 0.85;
}

.logo-link .brand-mark {
  width: 32px;
  height: 32px;
  border-radius: 8px;
}

.btn-action,
.btn-logout {
  background: rgba(30, 41, 59, 0.5);
  border: 1px solid rgba(255, 255, 255, 0.1);
  color: #f8fafc;
  padding: 8px 20px;
  border-radius: 10px;
  font-size: 14px;
  font-weight: 600;
  line-height: 20px;
  cursor: pointer;
  display: flex;
  align-items: center;
  gap: 8px;
  transition: all 0.3s ease;
}

.btn-action:hover,
.btn-logout:hover {
  background: #f8fafc;
  color: #020617;
  border-color: #f8fafc;
}

.btn-register {
  background: var(--gradient-accent);
  border: none;
  color: #fff;
  padding: 8px 20px;
  border-radius: 10px;
  font-size: 14px;
  font-weight: 600;
  line-height: 20px;
  cursor: pointer;
  transition: filter 0.3s ease, transform 0.3s ease;
}

.btn-register:hover {
  filter: brightness(1.08);
}

.logout-icon {
  transition: transform 0.3s ease;
}

.btn-logout:hover .logout-icon {
  transform: translateX(3px);
}

.header-border {
  width: 100%;
  height: 1px;
  background: linear-gradient(
    90deg,
    transparent,
    rgba(255, 255, 255, 0.1),
    transparent
  );
  margin-top: 10px;
}

.profile-dropdown-container {
  position: relative;
}

.profile-button {
  background: rgba(30, 41, 59, 0.5);
  border: 1px solid rgba(255, 255, 255, 0.1);
  color: #f8fafc;
  padding: 8px 20px;
  border-radius: 10px;
  font-size: 14px;
  font-weight: 600;
  line-height: 20px;
  cursor: pointer;
  display: flex;
  align-items: center;
  gap: 8px;
  transition: all 0.3s ease;
}

.profile-button:hover {
  background: #f8fafc;
  color: #020617;
  border-color: #f8fafc;
}

.dropdown-icon {
  transition: transform 0.3s ease;
}

.profile-button:hover .dropdown-icon {
  transform: rotate(180deg);
}

.dropdown-menu {
  position: absolute;
  top: 100%;
  right: 0;
  background: var(--bg-surface-strong);
  border: 1px solid var(--border-subtle);
  border-radius: 10px;
  box-shadow: var(--shadow-soft);
  min-width: 180px;
  z-index: 1000;
  padding: 10px 0;
  margin-top: 10px;
}

.dropdown-item {
  display: block;
  width: 100%;
  padding: 10px 20px;
  color: #f8fafc;
  text-align: left;
  background: none;
  border: none;
  cursor: pointer;
  font-size: 14px;
  font-weight: 500;
  line-height: 20px;
  transition: background 0.3s ease;
}

.dropdown-item:hover {
  background: rgba(255, 255, 255, 0.1);
}

.dropdown-item.btn-logout {
  color: #f8fafc;
  display: flex;
  align-items: center;
  gap: 8px;
  justify-content: flex-start;
}

.dropdown-item.btn-logout:hover {
  background: rgba(255, 255, 255, 0.1);
}

.dropdown-item.btn-logout .logout-icon {
  transition: transform 0.3s ease;
}

.dropdown-item.btn-logout:hover .logout-icon {
  transform: translateX(3px);
}

@media screen and (max-width: 480px) {
  .header-container {
    padding: 15px 20px 0;
  }

  .logo-link {
    font-size: 16px;
    line-height: 24px;
    gap: 0.45rem;
  }

  .logo-link .brand-mark {
    width: 28px;
    height: 28px;
  }

  .profile-button {
    padding: 6px 12px;
    font-size: 14px;
    line-height: 20px;
  }

  .dropdown-menu {
    min-width: 160px;
  }

  .btn-action,
  .btn-register,
  .btn-logout {
    padding: 6px 14px;
    font-size: 14px;
    line-height: 20px;
  }

  .actions {
    gap: 0.5rem;
  }
}
</style>
