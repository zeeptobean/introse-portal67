import createClient from "openapi-fetch";
import type { paths } from "./schema";

// for server only: .server.ts files, endpoints, and tests

export const api = createClient<paths>({
  baseUrl: import.meta.env.BACKEND_URL ?? "http://127.0.0.1:8080",
  // no `credentials` — Node has no cookie jar
});

export function withSession(session: string | undefined) {
  return session ? { headers: { cookie: `session=${session}` } } : {};
}