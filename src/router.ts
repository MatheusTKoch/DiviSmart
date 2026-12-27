import { createWebHistory, createRouter } from "vue-router";

import HomeView from "./components/Home.vue";
import NotFoundView from "./components/Utilitarios/NotFound.vue";
import LoginView from "./components/Forms/Login.vue";
import RegisterView from "./components/Forms/Register.vue";
import ForgotPasswordView from "./components/Forms/ForgotPassword.vue";
import ResetPasswordView from "./components/Forms/ResetPassword.vue";
import EditProfileView from "./components/Forms/EditProfile.vue";
import MenuView from "./components/Utilitarios/Menu.vue";
import DashboardView from "./components/Utilitarios/Dashboard.vue";
import NoticiasView from "./components/Utilitarios/Noticias.vue";
import CarteiraView from "./components/Utilitarios/Carteira.vue";
import DividendosLayoutView from "./components/Utilitarios/DividendosLayout.vue";
import DividendosCalendarioView from "./components/Utilitarios/DividendosCalendario.vue";
import DividendosView from "./components/Utilitarios/Dividendos.vue";
import RelatoriosView from "./components/Utilitarios/Relatorios.vue";
import AcompanhamentoView from "./components/Utilitarios/Acompanhamento.vue";
import AnaliseAtivosView from "./components/Utilitarios/AnaliseAtivos.vue";
import DemoLoginView from "./components/Utilitarios/DemoLogin.vue";
import ChangelogView from "./components/Utilitarios/Changelog.vue";

const routes = [
  { path: "/", name: "home", component: HomeView },
  { path: "/login", name: "login", component: LoginView },
  { path: "/demo", name: "demo", component: DemoLoginView},
  { path: "/register", name: "register", component: RegisterView },
  { path: "/forgot-password", name: "forgot-password", component: ForgotPasswordView },
  { path: "/reset-password", name: "reset-password", component: ResetPasswordView },
  { path: "/changelog", name: "changelog", component: ChangelogView },
  {
    path: "/menu",
    name: "menu",
    component: MenuView,
    children: [
      { path: "", name: "menuHome", component: DashboardView },
      { path: "edit-profile", name: "editProfile", component: EditProfileView },
      { path: "carteira", name: "carteira", component: CarteiraView },
      { path: "carteira/:cID", name: "carteiraAtivos", component: CarteiraView, props: true },
      { path: "analiseativos", name: "analiseAtivos", component: AnaliseAtivosView},
      { path: "noticias", name: "noticias", component: NoticiasView },
      {
        path: "dividendos",
        component: DividendosLayoutView,
        children: [
          { path: "", name: "dividendos", redirect: { name: "dividendosCalendario" } },
          { path: "calendario", name: "dividendosCalendario", component: DividendosCalendarioView },
          { path: "relatorios", name: "dividendosRelatorios", component: DividendosView },
        ],
      },
      { path: "relatorios", name: "relatorios", component: RelatoriosView },
      { path: "acompanhamento", name: "acompanhamento", component: AcompanhamentoView}
    ],
  },
  { path: "/not-found", name: "notFound", component: NotFoundView },
  { path: "/:catchAll(.*)*", redirect: "/not-found" },
];

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes
});

router.beforeEach((to) => {
  const menu = to.path === "/menu" || to.path.startsWith("/menu/");
  if (menu && !localStorage.getItem("auth_token")) {
    return { name: "login" };
  }
});

export default router;
