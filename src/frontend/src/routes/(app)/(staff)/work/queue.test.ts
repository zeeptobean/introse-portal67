import { expect, it, vi } from "vite-plus/test";
import { getQueue, windowCard } from "./queue";
const get = vi.hoisted(() => vi.fn());
vi.mock("#lib/api/client", () => ({ api: { GET: get } }));
const ok = (data: unknown) => Promise.resolve({ data, response: { ok: true } });
const first = "2026-11-02T01:00:00Z",
  second = "2026-11-02T02:00:00Z";
it("loads only student requests for affairs staff and links oldest first", async () => {
  get.mockReset();
  get.mockReturnValue(
    ok(
      [second, first].map((submitted_at, i) => ({
        id: String(i),
        student: { full_name: "An" },
        submitted_at,
        request_type_code: "ENGLISH_CERTIFICATE",
        status: "SUBMITTED",
      })),
    ),
  );
  const queue = await getQueue(false);
  expect(get.mock.calls).toEqual([["/api/affairs/requests/queue"]]);
  expect(queue.items.map((i) => i.href)).toEqual([
    "/requests/manage?review=1",
    "/requests/manage?review=0",
  ]);
});
it("keeps submitted petitions and sheets actionable during a partial outage", async () => {
  get.mockReset();
  get.mockImplementation((url: string) => {
    if (url === "/api/registration/petitions")
      return ok(
        ["APPROVED", "REJECTED", "SUBMITTED"].map((status) => ({
          status,
          section_id: "3",
          student_id: "9",
          submitted_at: first,
        })),
      );
    if (url === "/api/grades/sheets/submitted")
      return ok([
        {
          section_id: "4",
          course_code: "CSC",
          section_code: "A",
          term_id: "1",
          version: 1,
          primary_lecturer: "Mai",
          student_count: 20,
          submitted_at: second,
        },
      ]);
    return Promise.reject(new Error("Unavailable"));
  });
  const queue = await getQueue(true);
  expect(get).not.toHaveBeenCalledWith("/api/affairs/requests/queue");
  expect(queue.items).toHaveLength(2);
  expect(queue.items[0].petition?.status).toBe("SUBMITTED");
  expect(queue.items[1].href).toBe("/grades/manage?review=4");
  expect(queue.warnings).toHaveLength(2);
});
it("counts active registration windows until the exclusive close time", () => {
  const period = {
    program_track: "STANDARD",
    cohort_year: 2025,
    term_id: "1",
    status: "OPEN",
    opens_at: first,
    closes_at: second,
    drop_deadline: second,
  } as const;
  expect(windowCard([period, { ...period, status: "SUSPENDED" }], Date.parse(first)).value).toBe(
    "1 open",
  );
  expect(windowCard([period], Date.parse(second)).value).toBe("None open");
});
