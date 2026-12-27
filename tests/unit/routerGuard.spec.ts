import { beforeEach, describe, expect, it } from "vitest";
import router from "../../src/router";

describe("guard do menu", () => {
  beforeEach(async () => {
    localStorage.clear();
    await router.push("/");
    await router.isReady();
  });

  it("manda /menu para o login quando não há auth_token", async () => {
    await router.push("/menu");
    expect(router.currentRoute.value.name).toBe("login");
  });

  it("manda uma rota funda do menu para o login sem token", async () => {
    await router.push("/menu/carteira/12");
    expect(router.currentRoute.value.name).toBe("login");
  });

  it("manda /menu/noticias para o login quando não há auth_token", async () => {
    await router.push("/menu/noticias");
    expect(router.currentRoute.value.name).toBe("login");
  });

  it.each(["/menu/dividendos", "/menu/dividendos/calendario", "/menu/dividendos/relatorios"])(
    "manda %s para o login quando não há auth_token",
    async (path) => {
      await router.push(path);
      expect(router.currentRoute.value.name).toBe("login");
    },
  );

  it("deixa passar o menu quando há token", async () => {
    localStorage.setItem("auth_token", "token-fake");
    await router.push("/menu/carteira");
    expect(router.currentRoute.value.name).toBe("carteira");
  });

  it("abre o dashboard em /menu quando há token", async () => {
    localStorage.setItem("auth_token", "token-fake");
    await router.push("/menu");
    expect(router.currentRoute.value.name).toBe("menuHome");
  });

  it("abre /menu/noticias quando há token", async () => {
    localStorage.setItem("auth_token", "token-fake");
    await router.push("/menu/noticias");
    expect(router.currentRoute.value.name).toBe("noticias");
  });

  it("redireciona /menu/dividendos para o calendário quando há token", async () => {
    localStorage.setItem("auth_token", "token-fake");
    await router.push("/menu/dividendos");
    expect(router.currentRoute.value.path).toBe("/menu/dividendos/calendario");
    expect(router.currentRoute.value.name).toBe("dividendosCalendario");
  });

  it("abre /menu/dividendos/relatorios quando há token", async () => {
    localStorage.setItem("auth_token", "token-fake");
    await router.push("/menu/dividendos/relatorios");
    expect(router.currentRoute.value.name).toBe("dividendosRelatorios");
  });

  it.each(["home", "login", "register", "forgot-password", "reset-password", "demo", "changelog", "notFound"])(
    "deixa a rota pública %s sem token",
    async (name) => {
      await router.push({ name });
      expect(router.currentRoute.value.name).toBe(name);
    },
  );
});
