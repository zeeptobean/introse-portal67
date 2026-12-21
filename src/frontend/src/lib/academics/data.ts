import { api } from "#lib/api/client";
import type { Term } from "./calendar";

export function unwrap<T>(result: { response: Response; data?: T }): T {
  if (!result.response.ok || result.data == null)
    throw new Error(result.response.status === 403 ? "forbidden" : "unavailable");
  return result.data;
}
export async function terms() {
  return unwrap(await api.GET("/api/academic/terms"));
}
export async function timetable(term: Term) {
  return unwrap(
    await api.GET("/api/registration/me/timetable", {
      params: { query: { term_id: Number(term.id) } },
    }),
  );
}
export async function exams(term: Term) {
  return unwrap(
    await api.GET("/api/registration/me/exams", {
      params: { query: { term_id: Number(term.id) } },
    }),
  );
}
export async function results() {
  return unwrap(await api.GET("/api/grades/me/results"));
}
