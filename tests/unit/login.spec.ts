import { flushPromises, mount } from "@vue/test-utils";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { createMemoryHistory, createRouter } from "vue-router";
import Login from "../../src/components/Forms/Login.vue";
import api from "../../src/api/main";

vi.mock("../../src/api/main", () => ({
  default: {
    get: vi.fn(),
    post: vi.fn(),
    put: vi.fn(),
  },
}));

describe("Login", () => {
  beforeEach(() => {
    localStorage.clear();
    vi.mocked(api.get).mockRejectedValue(new Error("sem sessão"));
    vi.mocked(api.post).mockReset();
  });

  it("grava auth_token e só então abre o menu", async () => {
    vi.mocked(api.post).mockResolvedValue({
      data: { message: "Login successful", token: "token-login" },
      status: 200,
      headers: {},
    });

    const router = createRouter({
      history: createMemoryHistory(),
      routes: [
        { path: "/", name: "home", component: { template: "<div />" } },
        { path: "/login", name: "login", component: Login },
        {
          path: "/menu",
          component: { template: "<div><RouterView /></div>" },
          children: [{ path: "", name: "menuHome", component: { template: "<div />" } }],
        },
      ],
    });
    await router.push("/login");
    await router.isReady();
    const wrapper = mount(Login, { global: { plugins: [router] } });
    await flushPromises();

    const events: string[] = [];
    const original = Storage.prototype.setItem;
    Storage.prototype.setItem = function (key: string, value: string) {
      events.push(String(key));
      return original.call(this, key, value);
    };
    const push = router.push.bind(router);
    const spy = vi.spyOn(router, "push").mockImplementation(async (to) => {
      events.push("push");
      return push(to);
    });

    try {
      await wrapper.get("#email").setValue("ana@example.com");
      await wrapper.get("#password").setValue("segredo");
      await wrapper.get("form").trigger("submit");
      await flushPromises();

      expect(localStorage.getItem("auth_token")).toBe("token-login");
      expect(router.currentRoute.value.name).toBe("menuHome");
      expect(events).toEqual(["auth_token", "push"]);
    } finally {
      Storage.prototype.setItem = original;
      spy.mockRestore();
    }
  });
});
