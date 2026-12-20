import createClient from "openapi-fetch";
import { goto } from "$app/navigation";
import type { paths } from "./schema";
import { BACKEND_URL } from "$app/env/public";

const AUTH_PATHS = ["/api/auth/login", "/api/auth/refresh"];

function getPath(input: RequestInfo | URL): string {
  if (typeof input === "string") return input;
  if (input instanceof URL) return input.pathname;
  return new URL(input.url).pathname;
}

function isExpired(iso: string | null): boolean {
  if (!iso) return true;
  const ms = Date.parse(iso);
  return Number.isNaN(ms) || ms <= Date.now();
}

let refreshPromise: Promise<boolean> | null = null;

function refreshAccessToken(baseFetch: typeof globalThis.fetch): Promise<boolean> {
  if (refreshPromise) return refreshPromise;

  refreshPromise = (async () => {
    const refreshToken = localStorage.getItem("refresh_token");
    const refreshTokenExpiry = localStorage.getItem("refresh_token_expiry");
    if (!refreshToken || isExpired(refreshTokenExpiry)) return false;

    try {
      const res = await baseFetch("/api/auth/refresh", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ refresh_token: refreshToken }),
      });
      if (!res.ok) return false;

      const data = await res.json();
      localStorage.setItem("access_token", data.access_token);
      localStorage.setItem(
        "access_token_expiry",
        new Date(Date.now() + data.expires_in * 1000).toISOString(),
      );
      localStorage.setItem("refresh_token", data.refresh_token);
      localStorage.setItem(
        "refresh_token_expiry",
        new Date(Date.now() + (data.refresh_expires_in ?? 0) * 1000).toISOString(),
      );
      return true;
    } catch {
      return false;
    } finally {
      refreshPromise = null;
    }
  })();

  return refreshPromise;
}

// Factory: wraps ANY underlying fetch with auth + 401 retry.
export function withAuth(baseFetch: typeof globalThis.fetch = globalThis.fetch) {
  return async function authFetch(
    input: RequestInfo | URL,
    init: RequestInit = {},
  ): Promise<Response> {
    const send = () => {
      const token = localStorage.getItem("access_token");
      const headers = new Headers(
        init.headers ?? (input instanceof Request ? input.headers : undefined),
      );
      if (token) headers.set("Authorization", `Bearer ${token}`);
      return baseFetch(input, { ...init, headers });
    };

    let response = await send();

    if (response.status === 401 && !AUTH_PATHS.includes(getPath(input))) {
      const refreshed = await refreshAccessToken(baseFetch);
      if (refreshed) {
        response = await send();
      } else {
        await goto("/login", { replace: true });
      }
    }

    return response;
  };
}

export const api = createClient<paths>({
  baseUrl: BACKEND_URL,
  credentials: "include",
  fetch: withAuth(), // defaults to global fetch
});
