import type { HandleClientError } from "@sveltejs/kit/hooks";
import { api } from "#lib/api/client";
import type { components } from "#lib/api";

type Error = components["schemas"]["Error"];

function isExpired(isoOrDateStr: string | null): boolean {
  if (!isoOrDateStr) return true;
  const expiryMs = Date.parse(isoOrDateStr);
  return Number.isNaN(expiryMs) || expiryMs <= Date.now();
}

async function redirectToLogin(): Promise<void> {
  if (window.location.pathname !== "/login") {
    // Use hard navigation instead of svelte goto:
    // 1. router hasn't existed in init so goto will fail
    // 2. this is the shortest way to ensure login in all endpoint, hooks always run first,
    // instead of auth check every base page/layout
    window.location.replace("/login");
  }
}

export async function ensureValidTokens(): Promise<boolean> {
  const accessToken = localStorage.getItem("access_token");
  const accessTokenExpiry = localStorage.getItem("access_token_expiry");
  const refreshToken = localStorage.getItem("refresh_token");
  const refreshTokenExpiry = localStorage.getItem("refresh_token_expiry");

  if (!refreshToken || isExpired(refreshTokenExpiry)) {
    await redirectToLogin();
    return false;
  }

  if (!accessToken || isExpired(accessTokenExpiry)) {
    const { data, response } = await api.POST("/api/auth/refresh", {
      headers: { "Content-Type": "application/json" },
      body: { refresh_token: refreshToken },
    });

    if (!response.ok || response.status !== 200 || !data) {
      await redirectToLogin();
      return false;
    }

    localStorage.setItem("access_token", data.access_token);
    localStorage.setItem(
      "access_token_expiry",
      new Date(Date.now() + data.expires_in * 1000).toISOString(),
    );
    localStorage.setItem("refresh_token", data.refresh_token);
    localStorage.setItem(
      "refresh_token_expiry",
      new Date(Date.now() + data.refresh_expires_in * 1000).toISOString(),
    );
  }

  return true;
}

export const init = async () => {
  await ensureValidTokens();
};
