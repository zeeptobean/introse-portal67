import { afterEach, describe, expect, it, vi } from "vite-plus/test";
import { z } from "zod";
import { ACCESS_COOKIE, REFRESH_COOKIE, createClient } from "#lib/server/client.ts";
import { idSchema, list } from "#lib/schemas/shared.ts";
const session = (access: string | undefined = "token", refresh?: string) => {
  const jar = new Map<string, string>();
  if (access) jar.set(ACCESS_COOKIE, access);
  if (refresh) jar.set(REFRESH_COOKIE, refresh);
  return {
    jar,
    get: vi.fn((name: string) => jar.get(name)),
    set: vi.fn((name: string, value: string) => void jar.set(name, value)),
    delete: vi.fn((name: string) => void jar.delete(name)),
  };
};
const user = {
  id: "7",
  full_name: "Nguyen Van An",
  email: "student1@portal67.test",
  institutional_id: "24120001",
  role: "STUDENT",
  is_active: true,
};
const pair = (access: string, refresh: string) =>
  JSON.stringify({
    access_token: access,
    token_type: "Bearer",
    expires_in: 900,
    refresh_token: refresh,
    refresh_expires_in: 604800,
    user,
  });
const unauthorized = () => new Response('{"error":"not logged in"}', { status: 401 });
afterEach(() => vi.restoreAllMocks());
describe("server API boundary", () => {
  it("sends only the access token to the private origin and overwrites the client address", async () => {
    const fetcher = vi.fn().mockResolvedValue(new Response('{"id":"9007199254740993"}'));
    const cookies = session();
    const api = createClient("http://127.0.0.1:8080", cookies, fetcher, "203.0.113.9");
    expect(await api("/me", z.object({ id: idSchema }))).toEqual({ id: "9007199254740993" });
    const [url, init] = fetcher.mock.calls[0];
    expect(url.origin).toBe("http://127.0.0.1:8080");
    expect(init.headers.get("Authorization")).toBe("Bearer token");
    expect(init.headers.get("Cookie")).toBeNull();
    expect(init.headers.get("X-Forwarded-For")).toBe("203.0.113.9");
    expect(init.redirect).toBe("manual");
    expect(init.cache).toBe("no-store");
  });
  it("stores the tokens of a login in HttpOnly cookies", async () => {
    const cookies = session(undefined);
    const api = createClient(
      "http://localhost:8080",
      cookies,
      vi.fn().mockResolvedValue(new Response(pair("access-1", "refresh-1"))),
    );
    await api("/auth/login", z.object({}), "POST", {});
    const options = expect.objectContaining({
      path: "/",
      httpOnly: true,
      secure: true,
      sameSite: "strict",
    });
    expect(cookies.set).toHaveBeenCalledWith(ACCESS_COOKIE, "access-1", options);
    expect(cookies.set).toHaveBeenCalledWith(
      ACCESS_COOKIE,
      "access-1",
      expect.objectContaining({ maxAge: 900 }),
    );
    expect(cookies.set).toHaveBeenCalledWith(
      REFRESH_COOKIE,
      "refresh-1",
      expect.objectContaining({ maxAge: 604800 }),
    );
  });
  it("refreshes an expired access token once and retries", async () => {
    const cookies = session("old", "refresh-1");
    const fetcher = vi.fn().mockImplementation(async (url: URL, init: RequestInit) => {
      if (url.pathname === "/api/auth/refresh") return new Response(pair("new", "refresh-2"));
      const auth = new Headers(init.headers).get("Authorization");
      return auth === "Bearer new" ? new Response("{}") : unauthorized();
    });
    const api = createClient("http://localhost:8080", cookies, fetcher);
    await Promise.all([api("/me", z.object({})), api("/terms", z.object({}))]);
    const refreshes = fetcher.mock.calls.filter(([url]) => url.pathname === "/api/auth/refresh");
    expect(refreshes).toHaveLength(1);
    expect(JSON.parse(refreshes[0][1].body)).toEqual({ refresh_token: "refresh-1" });
    expect(cookies.jar.get(ACCESS_COOKIE)).toBe("new");
    expect(cookies.jar.get(REFRESH_COOKIE)).toBe("refresh-2");
  });
  it("clears the tokens when the refresh token is refused", async () => {
    const cookies = session("old", "refresh-1");
    const fetcher = vi.fn().mockImplementation(async () => unauthorized());
    await expect(
      createClient("http://localhost:8080", cookies, fetcher)("/me", z.object({})),
    ).rejects.toMatchObject({ status: 401 });
    expect(fetcher).toHaveBeenCalledTimes(2);
    expect(cookies.jar.size).toBe(0);
  });
  it("revokes the refresh token on logout", async () => {
    const cookies = session("access", "refresh-1");
    const fetcher = vi.fn().mockResolvedValue(new Response('{"status":"logged out"}'));
    await createClient("http://localhost:8080", cookies, fetcher)(
      "/auth/logout",
      z.object({}),
      "POST",
    );
    expect(JSON.parse(fetcher.mock.calls[0][1].body)).toEqual({ refresh_token: "refresh-1" });
  });
  it("does not follow upstream redirects with the session", async () => {
    const fetcher = vi
      .fn()
      .mockResolvedValue(
        new Response("{}", { status: 302, headers: { Location: "https://untrusted.test/" } }),
      );
    await expect(
      createClient("http://localhost:8080", session(), fetcher)("/me", z.object({})),
    ).rejects.toMatchObject({ status: 302 });
    expect(fetcher).toHaveBeenCalledTimes(1);
  });
  it("marks a lost write uncertain without replaying it", async () => {
    const fetcher = vi.fn().mockRejectedValue(new TypeError("network"));
    await expect(
      createClient("http://localhost:8080", session(), fetcher)(
        "/document-requests",
        z.object({}),
        "POST",
        {},
      ),
    ).rejects.toMatchObject({ status: 0, uncertain: true });
    expect(fetcher).toHaveBeenCalledTimes(1);
  });
  it("treats unavailable reads and explicit domain conflicts differently from unknown writes", async () => {
    const read = createClient(
      "http://localhost:8080",
      session(),
      vi.fn().mockRejectedValue(new TypeError("network")),
    );
    await expect(read("/terms", z.object({}))).rejects.toMatchObject({ uncertain: false });
    const conflict = createClient(
      "http://localhost:8080",
      session(),
      vi.fn().mockResolvedValue(new Response('{"error":"section is full"}', { status: 409 })),
    );
    await expect(conflict("/enrollments", z.object({}), "POST", {})).rejects.toMatchObject({
      message: "section is full",
      status: 409,
      uncertain: false,
    });
  });
  it("rejects a successful response with the wrong contract and preserves uncertainty after a write", async () => {
    const log = vi.spyOn(console, "error").mockImplementation(() => {});
    const api = createClient(
      "http://localhost:8080",
      session(),
      vi.fn().mockResolvedValue(new Response('{"id":123,"secret":"do not log"}')),
    );
    await expect(api("/enrollments", z.object({ id: idSchema }), "POST", {})).rejects.toMatchObject(
      { status: 502, uncertain: true },
    );
    expect(JSON.stringify(log.mock.calls)).not.toContain("do not log");
  });
  it("keeps concurrent request tokens separate", async () => {
    const seen: string[] = [];
    const fetcher = vi.fn().mockImplementation(async (_url, init) => {
      seen.push(init.headers.get("Authorization"));
      return new Response("{}");
    });
    await Promise.all([
      createClient("http://localhost:8080", session("a"), fetcher)("/me", z.object({})),
      createClient("http://localhost:8080", session("b"), fetcher)("/me", z.object({})),
    ]);
    expect(seen).toEqual(["Bearer a", "Bearer b"]);
  });
  it("normalizes nil and omitted collections without accepting malformed records", () => {
    expect(list(z.object({ id: idSchema })).parse(null)).toEqual([]);
    expect(z.object({ history: list(idSchema) }).parse({})).toEqual({ history: [] });
    expect(list(z.object({ id: idSchema })).safeParse([{ id: 123 }]).success).toBe(false);
  });
});
