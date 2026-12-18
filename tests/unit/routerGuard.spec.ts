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

  it("deixa passar o menu quando há token", async () => {
    localStorage.setItem("auth_token", "token-fake");
    await router.push("/menu/carteira");
    expect(router.currentRoute.value.name).toBe("carteira");
  });

  it.each(["home", "login", "register", "forgot-password", "reset-password", "demo", "notFound"])(
    "deixa a rota pública %s sem token",
    async (name) => {
      await router.push({ name });
      expect(router.currentRoute.value.name).toBe(name);
    },
  );
});
