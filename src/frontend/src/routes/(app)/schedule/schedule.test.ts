import { it, expect } from "vite-plus/test";
import { daysForWeek, blocks } from "./schedule";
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
