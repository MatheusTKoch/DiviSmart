const baseURL = import.meta.env.VITE_API_URL || "http://localhost:3001";

export interface ApiResponse<T = any> {
  data: T;
  status: number;
  headers: Record<string, string>;
}

export class ApiError extends Error {
  response?: { status: number; data: unknown };

  constructor(message: string) {
    super(message);
    this.name = "ApiError";
  }
}

export function apiErrorMessage(data: unknown): string {
  if (typeof data === "string") {
    return data;
  }
  if (data !== null && typeof data === "object" && "message" in data) {
    const message = (data as { message: unknown }).message;
    if (typeof message === "string") {
      return message;
    }
  }
  return "";
}

type RequestConfig = {
  responseType?: "blob" | "json";
};

function headerMap(response: Response): Record<string, string> {
  const headers: Record<string, string> = {};
  response.headers.forEach((value, key) => {
    headers[key.toLowerCase()] = value;
  });
  return headers;
}

async function parseBody(response: Response, asBlob: boolean): Promise<unknown> {
  if (asBlob) {
    return response.blob();
  }
  const contentType = response.headers.get("content-type") || "";
  if (contentType.includes("application/json")) {
    return response.json();
  }
  return response.text();
}

async function request<T = any>(
  method: string,
  url: string,
  data?: unknown,
  config?: RequestConfig,
): Promise<ApiResponse<T>> {
  const headers: Record<string, string> = {};
  const token = localStorage.getItem("auth_token");
  if (token) {
    headers.Authorization = `Bearer ${token}`;
  }

  let body: string | undefined;
  if (data !== undefined) {
    headers["Content-Type"] = "application/json";
    body = JSON.stringify(data);
  }

  const sentAuthorization = headers.Authorization !== undefined;
  let response: Response;
  try {
    response = await fetch(`${baseURL}${url}`, {
      method,
      headers,
      body,
      signal: AbortSignal.timeout(20000),
    });
  } catch (err) {
    if (isTimeout(err)) {
      throw new ApiError("Tempo esgotado ao falar com a API");
    }
    throw err;
  }

  const parsed = await parseBody(response, config?.responseType === "blob");
  if (!response.ok) {
    if (response.status === 401 && sentAuthorization) {
      localStorage.removeItem("auth_token");
    }
    const error = new ApiError(response.statusText || "Request failed");
    error.response = { status: response.status, data: parsed };
    throw error;
  }

  return {
    data: parsed as T,
    status: response.status,
    headers: headerMap(response),
  };
}

function isTimeout(err: unknown): boolean {
  if (typeof err !== "object" || err === null || !("name" in err)) {
    return false;
  }
  const name = (err as { name: unknown }).name;
  return name === "AbortError" || name === "TimeoutError";
}

const api = {
  get: <T = any>(url: string, config?: RequestConfig) =>
    request<T>("GET", url, undefined, config),
  post: <T = any>(url: string, data?: unknown, config?: RequestConfig) =>
    request<T>("POST", url, data, config),
  put: <T = any>(url: string, data?: unknown, config?: RequestConfig) =>
    request<T>("PUT", url, data, config),
};

export default api;
