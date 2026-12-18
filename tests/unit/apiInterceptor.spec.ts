import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { apiErrorMessage, type ApiError } from "../../src/api/main";

function jsonResponse(status: number, body: string, contentType: string) {
  return new Response(body, {
    status,
    headers: { "content-type": contentType },
  });
}

describe("apiErrorMessage", () => {
  it("devolve texto puro ou o campo message", () => {
    expect(apiErrorMessage("Token de redefinição inválido ou expirado.")).toBe(
      "Token de redefinição inválido ou expirado.",
    );
    expect(apiErrorMessage({ message: "Informe um e-mail válido." })).toBe(
      "Informe um e-mail válido.",
    );
    expect(apiErrorMessage({ outro: true })).toBe("");
    expect(apiErrorMessage(null)).toBe("");
  });
});

describe("api client", () => {
  beforeEach(() => {
    localStorage.clear();
    localStorage.setItem("auth_token", "token-fake");
    vi.resetModules();
    vi.stubGlobal("fetch", vi.fn());
    vi.spyOn(AbortSignal, "timeout").mockImplementation(
      () => new AbortController().signal,
    );
  });

  afterEach(() => {
    localStorage.clear();
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
  });

  it("remove auth_token em 401 quando a requisição enviou Bearer", async () => {
    vi.mocked(fetch).mockResolvedValue(
      jsonResponse(401, "Usuário não autenticado", "text/html; charset=utf-8"),
    );
    const api = (await import("../../src/api/main")).default;

    await expect(api.get("/profile_load")).rejects.toMatchObject({
      response: { status: 401, data: "Usuário não autenticado" },
    } satisfies Partial<ApiError>);
    expect(localStorage.getItem("auth_token")).toBeNull();
  });

  it("não apaga auth_token em 401 sem Authorization", async () => {
    localStorage.removeItem("auth_token");
    const remove = vi.spyOn(Storage.prototype, "removeItem");
    vi.mocked(fetch).mockResolvedValue(
      jsonResponse(401, "Credenciais inválidas", "text/plain"),
    );
    const api = (await import("../../src/api/main")).default;

    await expect(
      api.post("/users_login", { email: "a@b.c", senha: "errada" }),
    ).rejects.toMatchObject({
      response: { status: 401, data: "Credenciais inválidas" },
    });
    expect(remove).not.toHaveBeenCalledWith("auth_token");
    const [, init] = vi.mocked(fetch).mock.calls[0];
    expect(new Headers(init?.headers).get("Authorization")).toBeNull();
  });

  it("não remove auth_token em outros status", async () => {
    vi.mocked(fetch).mockResolvedValue(
      jsonResponse(500, "Erro interno no servidor", "text/html; charset=utf-8"),
    );
    const api = (await import("../../src/api/main")).default;

    await expect(api.get("/profile_load")).rejects.toMatchObject({
      response: { status: 500 },
    });
    expect(localStorage.getItem("auth_token")).toBe("token-fake");
  });

  it("envia o Bearer guardado no localStorage, com prazo e sem credentials", async () => {
    vi.mocked(fetch).mockResolvedValue(
      jsonResponse(200, '{"authenticated":true}', "application/json"),
    );
    const api = (await import("../../src/api/main")).default;
    await api.get("/verify_session");

    const [, init] = vi.mocked(fetch).mock.calls[0];
    const headers = new Headers(init?.headers);
    expect(headers.get("Authorization")).toBe("Bearer token-fake");
    expect(init?.credentials).toBeUndefined();
    expect(AbortSignal.timeout).toHaveBeenCalledWith(20000);
    expect(init?.signal).toBeInstanceOf(AbortSignal);
  });

  it.each(["TimeoutError", "AbortError"])(
    "lança ApiError quando o fetch termina com %s",
    async (name) => {
      vi.mocked(fetch).mockRejectedValue(
        new DOMException("The operation was aborted.", name),
      );
      const api = (await import("../../src/api/main")).default;

      await expect(api.get("/profile_load")).rejects.toMatchObject({
        name: "ApiError",
        message: "Tempo esgotado ao falar com a API",
      });
      expect(localStorage.getItem("auth_token")).toBe("token-fake");
    },
  );
});
