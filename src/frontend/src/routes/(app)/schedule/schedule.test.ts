import { it, expect } from "vite-plus/test";
import { daysForWeek, blocks, sortEntries, formatShortDate } from "./schedule";
const term = { id: "1", name: "Fall", code: "1", starts_on: "2026-09-02", ends_on: "2026-09-06" };
it("excludes weekdays outside the semester including a partial first week", () => {
  expect(daysForWeek(term, "2026-08-31", 0).map((d) => d.day)).toEqual([4, 5, 6, 7, 8]);
});
it("maps Sunday to day 8 and filters on the selected day", () => {
  expect(daysForWeek(term, "2026-08-31", 8)).toEqual([{ day: 8, date: "2026-09-06" }]);
});
const slot = (start_period: number, end_period: number) => ({ start_period, end_period });
it("keeps adjacent periods in separate blocks", () => {
  expect(blocks([slot(1, 2), slot(3, 4)])).toHaveLength(2);
});
it("keeps every class in a chain of overlapping inclusive periods", () => {
  const entries = [slot(4, 6), slot(1, 2), slot(2, 4)];
  expect(blocks(entries)).toEqual([
    { start: 1, end: 6, entries: [entries[1], entries[2], entries[0]] },
  ]);
});
it("sorts course list entries by day, period, course code, and section code", () => {
  const sorted = sortEntries([
    { day_of_week: 4, start_period: 1, end_period: 3, course_code: "CSC10002", section_code: "01" },
    { day_of_week: 2, start_period: 6, end_period: 8, course_code: "CSC10001", section_code: "01" },
    { day_of_week: 2, start_period: 1, end_period: 5, course_code: "CSC13002", section_code: "02" },
    { day_of_week: 2, start_period: 1, end_period: 5, course_code: "CSC13002", section_code: "01" },
  ]);
  expect(sorted.map((e) => `${e.day_of_week}-${e.start_period}-${e.course_code}-${e.section_code}`)).toEqual([
    "2-1-CSC13002-01",
    "2-1-CSC13002-02",
    "2-6-CSC10001-01",
    "4-1-CSC10002-01",
  ]);
});
it("formats ISO dates as DD/MM/YYYY", () => {
  expect(formatShortDate("2026-09-07")).toBe("07/09/2026");
  expect(formatShortDate("2026-12-26T00:00:00Z")).toBe("26/12/2026");
});
