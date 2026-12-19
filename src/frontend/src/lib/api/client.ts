import createClient from "openapi-fetch";
import { goto } from "$app/navigation";
import type { paths } from "./schema";

// client only: .svelte files, +page.ts, +page.svelte, and +layout.svelte

export const api = createClient<paths>({
  baseUrl: "",            // same origin, Vite proxies /api to :8080
  credentials: "include", // always send the session cookie
});

// any 401 (except a failed login) -> back to login
api.use({
  onResponse({ response }) {
    const path = new URL(response.url).pathname;
    if (response.status === 401 && path !== "/api/auth/login") goto("/login");
  },
});