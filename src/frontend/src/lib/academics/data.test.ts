import { beforeEach, expect, it, vi } from "vite-plus/test";
import { api } from "#lib/api/client";
import { terms, results, timetable, exams, unwrap } from "./data";
const get = vi.hoisted(() => vi.fn());
vi.mock("#lib/api/client", () => ({ api: { GET: get } }));
const term = { id: "42", name: "Fall", code: "F", starts_on: "2026-09-01", ends_on: "2026-12-31" };
beforeEach(() => {
  get.mockReset().mockResolvedValue({ response: new Response(), data: [] });
});
it("requests the semester list from the academic service", async () => {
  await terms();
  expect(api.GET).toHaveBeenCalledWith("/api/academic/terms");
});
it("restricts the timetable to the selected semester", async () => {
  await timetable(term);
  expect(api.GET).toHaveBeenCalledWith("/api/registration/me/timetable", {
    params: { query: { term_id: 42 } },
  });
});
it("requests exam slots for the selected semester", async () => {
  await exams(term);
  expect(api.GET).toHaveBeenCalledWith("/api/registration/me/exams", {
    params: { query: { term_id: 42 } },
  });
});
it("loads all attempts for the signed-in student's grade report", async () => {
  await results();
  expect(api.GET).toHaveBeenCalledWith("/api/grades/me/results");
});
it("preserves an empty result as a successful response", () => {
  expect(unwrap({ response: new Response(), data: [] })).toEqual([]);
});
it("separates forbidden access from a failed service", () => {
  expect(() => unwrap({ response: new Response(null, { status: 403 }) })).toThrow("forbidden");
  expect(() => unwrap({ response: new Response(null, { status: 500 }) })).toThrow("unavailable");
});
