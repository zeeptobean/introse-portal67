import { expect, it } from "vite-plus/test";
import { activeWeek, dateKey, selectTerm, shiftDay, weeks } from "./calendar";
const term = { id: "1", code: "S1", name: "First", starts_on: "2026-12-30", ends_on: "2027-01-11" };
const next = { ...term, id: "2", starts_on: "2027-02-01", ends_on: "2027-05-31" };
it("uses the campus day across a UTC midnight boundary", () => {
  expect(dateKey(new Date("2026-12-31T17:00Z"))).toBe("2027-01-01");
});
it("chooses the current term, then the nearest future or most recent past term", () => {
  expect(selectTerm([next, term], term.ends_on)).toBe(term);
  expect(selectTerm([term, next], "2027-01-12")).toBe(next);
  expect(selectTerm([next, term], "2028-01-01")).toBe(next);
  expect(selectTerm([])).toBeUndefined();
});
it("includes partial weeks at both ends of the semester", () => {
  expect(weeks(term)).toEqual(["2026-12-28", "2027-01-04", "2027-01-11"]);
  expect(shiftDay("2026-12-28", 6)).toBe("2027-01-03");
});
it("clamps navigation to the first and last weeks", () => {
  expect(activeWeek(weeks(term), "2026-01-01")).toBe(0);
  expect(activeWeek(weeks(term), "2027-01-04")).toBe(1);
  expect(activeWeek(weeks(term), "2028-01-01")).toBe(2);
});
