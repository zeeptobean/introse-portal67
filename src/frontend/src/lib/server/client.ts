import { z } from "zod";
import type { Cookies } from "@sveltejs/kit";
import { userSchema } from "#lib/schemas/shared.ts";

export class ApiError extends Error {
  constructor(
    message: string,
    public status: number,
    public uncertain = false,
  ) {
    super(message);
  }
}

// The backend issues a short-lived JWT access token and a refresh token
// (ADR-003). The BFF keeps both in HttpOnly cookies scoped to the frontend
// host and sends the access token as a Bearer header; page data never sees
// either token.
export const ACCESS_COOKIE = "portal67-access";
export const REFRESH_COOKIE = "portal67-refresh";
export const tokenPairSchema = z.object({
  access_token: z.string().min(1),
  token_type: z.literal("Bearer"),
  expires_in: z.number().int().positive(),
  refresh_token: z.string().min(1),
  refresh_expires_in: z.number().int().nonnegative(),
  user: userSchema,
});
export type TokenPair = z.infer<typeof tokenPairSchema>;
type TokenCookies = Pick<Cookies, "get" | "set" | "delete">;
const cookieOptions = { path: "/", httpOnly: true, secure: true, sameSite: "strict" } as const;
// Responses to these paths carry a new token pair.
const tokenPaths = new Set(["/auth/login", "/auth/refresh"]);

export function saveTokens(cookies: TokenCookies, pair: TokenPair) {
  cookies.set(ACCESS_COOKIE, pair.access_token, { ...cookieOptions, maxAge: pair.expires_in });
  cookies.set(REFRESH_COOKIE, pair.refresh_token, {
    ...cookieOptions,
    maxAge: pair.refresh_expires_in,
  });
}
export function clearTokens(cookies: TokenCookies) {
  cookies.delete(ACCESS_COOKIE, { path: "/" });
  cookies.delete(REFRESH_COOKIE, { path: "/" });
}
export const hasTokens = (cookies: Pick<Cookies, "get">) =>
  Boolean(cookies.get(ACCESS_COOKIE) || cookies.get(REFRESH_COOKIE));

export function createClient(
  origin: string,
  cookies: TokenCookies,
  fetcher: typeof fetch = fetch,
  clientAddress?: string,
) {
  const trusted = new URL(origin);
  const send = (url: URL, method: string, body: unknown) => {
    const headers = new Headers({ Accept: "application/json" });
    const access = cookies.get(ACCESS_COOKIE);
    if (access) headers.set("Authorization", `Bearer ${access}`);
    if (clientAddress) headers.set("X-Forwarded-For", clientAddress);
    if (body !== undefined) headers.set("Content-Type", "application/json");
    return fetcher(url, {
      method,
      headers,
      body: body === undefined ? undefined : JSON.stringify(body),
      signal: AbortSignal.timeout(20_000),
      redirect: "manual",
      cache: "no-store",
    });
  };
  // One refresh per request, shared by its parallel backend calls. A refresh
  // token works once, so a second refresh would end the login.
  let refreshing: Promise<boolean> | undefined;
  const refresh = () =>
    (refreshing ??= (async () => {
      const token = cookies.get(REFRESH_COOKIE);
      if (!token) return false;
      const response = await send(new URL("/api/auth/refresh", trusted), "POST", {
        refresh_token: token,
      });
      const pair = response.ok ? tokenPairSchema.safeParse(await response.json()) : undefined;
      if (pair?.success) {
        saveTokens(cookies, pair.data);
        return true;
      }
      if (response.status === 401 || response.status === 400) clearTokens(cookies);
      else throw new Error("refresh failed");
      return false;
    })());

  return async <S extends z.ZodType>(
    path: string,
    schema: S,
    method = "GET",
    body?: unknown,
  ): Promise<z.output<S>> => {
    const url = new URL(`/api${path}`, trusted);
    if (url.origin !== trusted.origin || !path.startsWith("/") || path.startsWith("//"))
      throw new Error("Invalid backend path.");
    const writing = method !== "GET";
    // Logging out ends this login's refresh token too.
    if (path === "/auth/logout" && body === undefined) {
      const token = cookies.get(REFRESH_COOKIE);
      if (token) body = { refresh_token: token };
    }
    let response: Response;
    let json: unknown;
    try {
      response = await send(url, method, body);
      // An expired access token is refused before the request is processed,
      // so retrying after a refresh cannot apply a write twice.
      if (response.status === 401 && !tokenPaths.has(path) && (await refresh()))
        response = await send(url, method, body);
      json = await response.json();
    } catch {
      throw new ApiError(
        writing
          ? "We couldn't confirm whether this was saved. Check current records before trying again."
          : "Could not reach Portal67. Try again.",
        0,
        writing,
      );
    }
    if (!response.ok) {
      const problem = z.object({ error: z.string() }).safeParse(json);
      throw new ApiError(
        problem.success ? problem.data.error : "Portal67 could not complete this request.",
        response.status,
        writing && response.status >= 500,
      );
    }
    if (tokenPaths.has(path)) {
      const pair = tokenPairSchema.safeParse(json);
      if (pair.success) saveTokens(cookies, pair.data);
    }
    const parsed = schema.safeParse(json);
    if (!parsed.success) {
      console.error("Backend response contract failed", {
        path,
        issues: parsed.error.issues.map((issue) => ({ path: issue.path, code: issue.code })),
      });
      throw new ApiError(
        "The service returned an unexpected record. Refresh before continuing.",
        502,
        writing,
      );
    }
    return parsed.data;
  };
}
export type Client = ReturnType<typeof createClient>;
export const query = (values: Record<string, string | undefined>) => {
  const params = new URLSearchParams();
  for (const [key, value] of Object.entries(values)) if (value) params.set(key, value);
  return params.size ? `?${params}` : "";
};
