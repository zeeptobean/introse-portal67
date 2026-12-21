import { afterEach, beforeEach, expect, it, vi } from "vite-plus/test";
import { saveSession, withAuth } from "./client";
import type { components } from "./schema";

const goto = vi.hoisted(() => vi.fn());
vi.mock("$app/navigation", () => ({ goto }));
vi.mock("$app/env/public", () => ({ BACKEND_URL: "http://localhost:8080" }));

const url = "http://localhost:8080/api/affairs/requests";
const pair = (id: string, expiry = 600) =>
  ({
    access_token: "access-" + id,
    refresh_token: "refresh-" + id,
    refresh_expires_in: expiry,
    token_type: "Bearer",
    expires_in: 60,
    user: {},
  }) as components["schemas"]["TokenPair"];

beforeEach(() => {
  const storage = new Map<string, string>();
  vi.stubGlobal("localStorage", {
    getItem: (key: string) => storage.get(key) ?? null,
    setItem: (key: string, value: string) => storage.set(key, value),
    removeItem: (key: string) => storage.delete(key),
  });
  goto.mockClear();
  saveSession(pair("old"));
});

afterEach(() => vi.unstubAllGlobals());

it("rotates both tokens and sends the same write body and idempotency key on retry", async () => {
  const bodies: string[] = [];
  const tokens: (string | null)[] = [];
  const send = withAuth(async (input, init) => {
    const req = new Request(input, init);
    if (req.url.endsWith("/refresh")) {
      expect(await req.json()).toEqual({ refresh_token: "refresh-old" });
      return Response.json(pair("new", 120));
    }
    tokens.push(req.headers.get("Authorization"));
    expect(req.headers.get("Idempotency-Key")).toBe("key");
    bodies.push(await req.text());
    return new Response(null, { status: bodies.length === 1 ? 401 : 201 });
  });
  const before = Date.now();
  const result = await send(
    new Request(url, { method: "POST", body: "payload", headers: { "Idempotency-Key": "key" } }),
  );
  expect(result.status).toBe(201);
  expect(tokens).toEqual(["Bearer access-old", "Bearer access-new"]);
  expect(bodies).toEqual(["payload", "payload"]);
  expect(localStorage.getItem("refresh_token")).toBe("refresh-new");
  expect(Date.parse(localStorage.getItem("refresh_token_expiry")!)).toBeGreaterThanOrEqual(
    before + 120000,
  );
  expect(goto).not.toHaveBeenCalled();
});

it("shares a refresh across simultaneous 401 responses including older sessions", async () => {
  localStorage.removeItem("refresh_token_expiry");
  let refreshes = 0;
  const send = withAuth(async (input, init) => {
    const req = new Request(input, init);
    if (req.url.endsWith("/refresh")) {
      refreshes++;
      return Response.json(pair("new"));
    }
    return new Response(null, {
      status: req.headers.get("Authorization") === "Bearer access-new" ? 200 : 401,
    });
  });
  const responses = await Promise.all([send(url), send(url)]);
  expect(responses.map((r) => r.status)).toEqual([200, 200]);
  expect(refreshes).toBe(1);
});

it("clears expired credentials without poisoning the next login", async () => {
  saveSession(pair("expired", -1));
  const fetcher = vi.fn(async (input: RequestInfo | URL) => {
    if (typeof input === "string" && input.endsWith("/refresh")) return Response.json(pair("new"));
    return new Response(null, {
      status:
        input instanceof Request && input.headers.get("Authorization") === "Bearer access-new"
          ? 200
          : 401,
    });
  });
  const send = withAuth(fetcher);
  await send(url);
  expect(fetcher).toHaveBeenCalledTimes(1);
  expect(goto).toHaveBeenCalledWith("/login", { replace: true });
  expect(localStorage.getItem("refresh_token")).toBeNull();
  saveSession(pair("old"));
  expect((await send(url)).status).toBe(200);
});

it("does not reuse a rotated refresh token when a late 401 arrives", async () => {
  let release!: () => void;
  const blocked = new Promise<void>((resolve) => {
    release = resolve;
  });
  let refreshes = 0;
  const send = withAuth(async (input, init) => {
    const req = new Request(input, init);
    if (req.url.endsWith("/refresh")) {
      refreshes++;
      return Response.json(pair("new"));
    }
    if (req.headers.get("Authorization") === "Bearer access-new") return new Response(null);
    if (req.url.endsWith("/late")) await blocked;
    return new Response(null, { status: 401 });
  });
  const late = send(url + "/late");
  expect((await send(url)).status).toBe(200);
  release();
  expect((await late).status).toBe(200);
  expect(refreshes).toBe(1);
});
