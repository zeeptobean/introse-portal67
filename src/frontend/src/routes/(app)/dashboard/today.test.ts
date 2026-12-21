import { expect, it } from "vite-plus/test";
import { dailyClasses, pendingRequests, openWindows, upcoming } from "./today";
const monday = {
  term: { starts_on: "2026-09-07", ends_on: "2026-09-13" },
  day_of_week: 2,
  start_period: 1,
  end_period: 3,
};
it("includes Monday after midnight in Vietnam while UTC is Sunday", () => {
  expect(dailyClasses([monday], new Date("2026-09-06T17:00Z"))[0].status).toBe("Up next");
});
it("includes Sunday on the last day of term", () => {
  const sunday = { ...monday, day_of_week: 8 };
  expect(dailyClasses([monday, sunday], new Date("2026-09-13T02:00Z")).map((x) => x.entry)).toEqual(
    [sunday],
  );
});
it("excludes past and future semesters with the same weekday", () => {
  for (const day of ["2026-08-31", "2026-09-14"])
    expect(dailyClasses([monday], new Date(day))).toEqual([]);
});
it("marks the start inclusive and the end exclusive", () => {
  expect(dailyClasses([monday], new Date("2026-09-07T00:30Z"))[0].status).toBe("In class");
  expect(dailyClasses([monday], new Date("2026-09-07T03:00Z"))[0].status).toBe("Finished");
});
it("orders classes, marks only the next one and respects the evening break", () => {
  const evening = { ...monday, start_period: 11, end_period: 12 };
  const rows = dailyClasses([evening, monday], new Date("2026-09-07T00:00Z"));
  expect(rows.map((r) => r.status)).toEqual(["Up next", ""]);
  expect(rows[1]).toMatchObject({ start: "17:50", end: "19:30" });
});
it("puts requests requiring student action first and excludes resolved items", () => {
  const rows = (
    [
      "SUBMITTED",
      "COMPLETED",
      "REJECTED",
      "REQUIRES_INFORMATION",
      "APPROVED",
      "UNDER_REVIEW",
    ] as const
  ).map((status, i) => ({ status, updated_at: "2026-09-0" + (i + 1) }));
  expect(pendingRequests(rows).map((r) => r.status)).toEqual([
    "REQUIRES_INFORMATION",
    "UNDER_REVIEW",
    "SUBMITTED",
  ]);
});

it("keeps the drop-only period visible until its deadline and ignores suspended windows", () => {
  const period = {
    term_id: "2",
    cohort_year: 2024,
    program_track: "STANDARD",
    status: "OPEN",
    opens_at: "2026-12-01T00:00Z",
    closes_at: "2026-12-03T00:00Z",
    drop_deadline: "2026-12-04T00:00Z",
  } as const;
  const now = new Date(period.closes_at);
  expect(openWindows([period, { ...period, status: "SUSPENDED" }], now)).toEqual([period]);
  expect(upcoming([period], [], now).map((e) => e.name)).toEqual(["Drop deadline"]);
  expect(openWindows([period], new Date(period.drop_deadline))).toEqual([]);
});
