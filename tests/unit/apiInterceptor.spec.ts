import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { ApiError } from "../../src/api/main";

function jsonResponse(status: number, body: string, contentType: string) {
  return new Response(body, {
    status,
    headers: { "content-type": contentType },
  });
}

describe("api client", () => {
  beforeEach(() => {
    localStorage.clear();
    localStorage.setItem("auth_token", "token-fake");
    vi.resetModules();
    vi.stubGlobal("fetch", vi.fn());
  });

  afterEach(() => {
    localStorage.clear();
    vi.unstubAllGlobals();
  });

  it("remove auth_token do localStorage em resposta 401", async () => {
    vi.mocked(fetch).mockResolvedValue(
      jsonResponse(401, "Usuário não autenticado", "text/html; charset=utf-8"),
    );
    const api = (await import("../../src/api/main")).default;

    await expect(api.get("/profile_load")).rejects.toMatchObject({
      response: { status: 401, data: "Usuário não autenticado" },
    } satisfies Partial<ApiError>);
    expect(localStorage.getItem("auth_token")).toBeNull();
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

  it("envia o Bearer guardado no localStorage", async () => {
    vi.mocked(fetch).mockResolvedValue(
      jsonResponse(200, '{"authenticated":true}', "application/json"),
    );
    const api = (await import("../../src/api/main")).default;
    await api.get("/verify_session");

    const [, init] = vi.mocked(fetch).mock.calls[0];
    const headers = new Headers(init?.headers);
    expect(headers.get("Authorization")).toBe("Bearer token-fake");
  });
});
