import createClient from "openapi-fetch";
import type { paths } from "./schema.js";

/**
 * Typed client for the Portal67 gateway API.
 *
 * The gateway authenticates with an HttpOnly `session` cookie set by
 * `POST /api/auth/login`, so the browser client sends credentials on every
 * request. For server-side (SSR) calls, forward the incoming cookie header
 * via `createApi({ baseUrl, cookie })`.
 */
export interface ApiClientOptions {
  /** Gateway origin. Defaults to `PUBLIC_BACKEND_URL`, then same-origin. */
  baseUrl?: string;
  /** Raw `Cookie` header value, for server-side requests. */
  cookie?: string;
  /** Called when the gateway answers 401 (`not logged in`). */
  onUnauthorized?: () => void;
}

/**
 * Base URL for API calls. In the browser this stays empty (same-origin):
 * the Vite dev server proxies `/api` to the gateway (see `vite.config.ts`),
 * so no CORS preflight is triggered. Set `PUBLIC_BACKEND_URL` only for
 * server-side (SSR) calls that must reach the gateway directly.
 */
export function backendBaseUrl(): string {
  return import.meta.env.SSR ? (import.meta.env.PUBLIC_BACKEND_URL ?? "http://127.0.0.1:8080/") : "http://127.0.0.1:8080/";
}

export function createApi(options: ApiClientOptions = {}) {
  const client = createClient<paths>({
    baseUrl: options.baseUrl ?? backendBaseUrl(),
    credentials: "include",
  });

  client.use({
    onRequest({ request }) {
      if (options.cookie) {
        request.headers.set("Cookie", options.cookie);
      }
    },
    onResponse({ response }) {
      if (response.status === 401) {
        options.onUnauthorized?.();
      }
    },
  });

  return client;
}

/** Default browser client (session cookie auth against the gateway). */
export const api = createApi();

export type ApiClient = ReturnType<typeof createApi>;