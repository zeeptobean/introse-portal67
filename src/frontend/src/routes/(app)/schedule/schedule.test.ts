import { it, expect } from "vite-plus/test";
import type { Section } from "../register/registration";
import {
  daysForWeek,
  blocks,
  formatShortDate,
  pairOverlap,
  sectionEntries,
  sortEntries,
} from "./schedule";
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
  expect(
    sorted.map((e) => `${e.day_of_week}-${e.start_period}-${e.course_code}-${e.section_code}`),
  ).toEqual(["2-1-CSC13002-01", "2-1-CSC13002-02", "2-6-CSC10001-01", "4-1-CSC10002-01"]);
});
it("formats ISO dates as DD/MM/YYYY", () => {
  expect(formatShortDate("2026-09-07")).toBe("07/09/2026");
  expect(formatShortDate("2026-12-26T00:00:00Z")).toBe("26/12/2026");
});

function section(id: string, lecturer: string, room: string): Section {
  return {
    id,
    section_code: "01",
    lecturer: { id: lecturer, full_name: lecturer },
    term: { ...term, registration_opens_at: "", registration_closes_at: "", grading_closes_at: "" },
    course: { id, code: "CSC" + id, name: "Course " + id, credits: 3, kind: "course" },
    capacity: 20,
    enrolled_count: 1,
    seats_available: 19,
    schedules: [
      {
        id,
        session_type: "THEORY",
        day_of_week: 4,
        start_period: 1,
        end_period: 3,
        classroom: { id: room, room_code: room, building: "E", campus: "CS1_NV_CU" },
      },
    ],
  };
}

it("limits staff clashes to shared rooms or primary lecturers within the semester", () => {
  const previous = section("5", "A", "1");
  previous.term.id = "2";
  const rows = sectionEntries(
    [
      section("1", "A", "1"),
      section("2", "B", "2"),
      section("3", "A", "3"),
      section("4", "C", "1"),
      previous,
    ],
    term.id,
    true,
  );
  expect(rows.map((e) => e.conflicts_with)).toEqual([["3", "4"], [], ["1"], ["1"]]);
});

it("flags simultaneous teaching assignments even when primary lecturers differ", () => {
  const assistant = section("2", "B", "2");
  assistant.teaching_role = "TA";
  const rows = sectionEntries([section("1", "A", "1"), assistant], term.id, false);
  expect(rows[1]).toMatchObject({ teaching_role: "TA", conflicts_with: ["1"] });
  expect(rows[0].conflicts_with).toEqual(["2"]);
});

it("keeps closed sections visible without marking their rooms as booked", () => {
  const closed = section("1", "A", "1");
  closed.publication_status = "CLOSED";
  const entries = sectionEntries([closed, section("2", "A", "1")], term.id, true);
  expect(entries.map((e) => e.conflicts_with)).toEqual([[], []]);
});

it("labels the exact shared periods of a pair in either order", () => {
  const first = section("13002", "A", "F102");
  const second = section("10003", "A", "E203");
  first.schedules[0].end_period = 5;
  second.schedules[0].start_period = 3;
  second.schedules[0].end_period = 5;
  const pair = sectionEntries([first, second], term.id, false);
  expect(pairOverlap(pair)).toBe("P3–5");
  expect(pairOverlap([pair[1], pair[0]])).toBe("P3–5");
  first.schedules[0].end_period = 3;
  expect(pairOverlap(sectionEntries([first, second], term.id, false))).toBe("P3");
});

it("keeps individual warnings for filtered and multi-class conflicts", () => {
  const rows = sectionEntries(
    [section("1", "A", "1"), section("2", "A", "2"), section("3", "B", "2")],
    term.id,
    true,
  );
  expect(pairOverlap(rows)).toBeNull();
  expect(pairOverlap(rows.slice(0, 2))).toBeNull();
  expect(pairOverlap([rows[0]])).toBeNull();
});

it("does not label unrelated parallel classes as conflicts", () => {
  const rows = sectionEntries([section("1", "A", "1"), section("2", "B", "2")], term.id, true);
  expect(pairOverlap(rows)).toBeNull();
});
