import createClient from "openapi-fetch";
import { goto } from "$app/navigation";
import type { components, paths } from "./schema";
import { BACKEND_URL } from "$app/env/public";

type TokenPair = components["schemas"]["TokenPair"];

// A late 401 from a parallel request may arrive after rotation has completed.
let rotation: { previous: string; current: string } | undefined;

export function saveSession(pair: TokenPair) {
  rotation = undefined;
  localStorage.setItem("access_token", pair.access_token);
  localStorage.setItem("refresh_token", pair.refresh_token);
  localStorage.setItem(
    "refresh_token_expiry",
    new Date(Date.now() + pair.refresh_expires_in * 1000).toISOString(),
  );
}

export function clearSession() {
  rotation = undefined;
  for (const key of [
    "access_token",
    "refresh_token",
    "access_token_expiry",
    "refresh_token_expiry",
  ]) {
    localStorage.removeItem(key);
  }
}

let refreshing: { token: string; promise: Promise<boolean> } | undefined;

async function refresh(baseFetch: typeof fetch, token: string): Promise<boolean> {
  // Older sessions have no stored expiry. Let the identity service validate them.
  const expiry = localStorage.getItem("refresh_token_expiry");
  if (expiry && Date.parse(expiry) <= Date.now()) return false;
  try {
    const response = await baseFetch(`${BACKEND_URL}/api/auth/refresh`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ refresh_token: token }),
    });
    if (!response.ok) return false;
    const pair: TokenPair = await response.json();
    if (localStorage.getItem("refresh_token") !== token) return false;
    saveSession(pair);
    rotation = { previous: token, current: pair.refresh_token };
    return true;
  } catch {
    return false;
  }
}

function refreshOnce(baseFetch: typeof fetch, token: string) {
  if (refreshing?.token === token) return refreshing.promise;
  const promise = refresh(baseFetch, token).finally(() => {
    if (refreshing?.promise === promise) refreshing = undefined;
  });
  refreshing = { token, promise };
  return promise;
}

export function withAuth(baseFetch: typeof fetch = globalThis.fetch) {
  return async function authFetch(input: RequestInfo | URL, init?: RequestInit): Promise<Response> {
    const request = new Request(input, init);
    const path = new URL(request.url).pathname;
    if (path === "/api/auth/login" || path === "/api/auth/refresh") return baseFetch(request);

    const token = localStorage.getItem("access_token");
    const refreshToken = localStorage.getItem("refresh_token");
    if (token) request.headers.set("Authorization", `Bearer ${token}`);
    // Fetch consumes the body. Keep the original for one retry of JSON writes.
    const response = await baseFetch(request.clone());
    if (response.status !== 401) return response;

    const current = localStorage.getItem("refresh_token");
    const rotated = rotation?.previous === refreshToken && rotation?.current === current;
    if (
      rotated ||
      (refreshToken && current === refreshToken && (await refreshOnce(baseFetch, refreshToken)))
    ) {
      request.headers.set("Authorization", `Bearer ${localStorage.getItem("access_token")}`);
      return baseFetch(request);
    }
    if (localStorage.getItem("refresh_token") === refreshToken) {
      clearSession();
      await goto("/login", { replace: true });
    }
    return response;
  };
}

export const api = createClient<paths>({
  baseUrl: BACKEND_URL,
  credentials: "include",
  fetch: withAuth(),
});
