import { expect, it } from "vite-plus/test";
import { teachingConflicts, teachingGroups } from "./sections";
import type { Section } from "./lecturer";

function assignment(id: string, term: string, course: string, section_code: string) {
  return {
    id,
    section_code,
    term: {
      id: term,
      name: term,
      code: term,
      starts_on: term + "-01-01",
      ends_on: term + "-05-01",
      registration_opens_at: "",
      registration_closes_at: "",
      grading_closes_at: "",
    },
    course: { id: course, code: course, name: "Software Engineering", credits: 4, kind: "course" },
  } satisfies Pick<Section, "id" | "section_code" | "term" | "course">;
}
const sections = [
  assignment("1", "2025", "CSC1", "02"),
  assignment("2", "2026", "CSC1", "10"),
  assignment("3", "2026", "CSC1", "02"),
  assignment("4", "2026", "CSC2", "24CTT1"),
];

it("keeps each gradebook distinct when one lecturer teaches several classes of one course", () => {
  const groups = teachingGroups(sections, "", "", "");
  expect(groups.map((g) => g.sections.map((s) => s.id))).toEqual([["3", "2"], ["4"], ["1"]]);
});

it("combines semester, course and case-insensitive section filters", () => {
  expect(teachingGroups(sections, "2026", "CSC1", "02")[0].sections).toEqual([sections[2]]);
  expect(teachingGroups(sections, "", "", " ctt ")[0].sections).toEqual([sections[3]]);
  expect(teachingGroups(sections, "2025", "CSC2", "")).toEqual([]);
});

function scheduled(id: string, start: number, end: number, day = 2, term = "2026"): Section {
  return {
    ...assignment(id, term, "CSC" + id, "01"),
    lecturer: { id, full_name: id },
    capacity: 20,
    enrolled_count: 0,
    seats_available: 20,
    schedules: [
      {
        id: "meeting-" + id,
        session_type: "THEORY",
        day_of_week: day,
        start_period: start,
        end_period: end,
        classroom: { id, room_code: id, building: "E", campus: "CS1_NV_CU" },
      },
    ],
  };
}

it("names both conflicting sections and only the periods they share", () => {
  const warnings = teachingConflicts([scheduled("13002", 1, 5), scheduled("10003", 3, 5)]);
  expect(warnings.get("meeting-13002")).toEqual([
    "Conflicts with CSC10003 section 01 on Mon, periods 3–5.",
  ]);
  expect(warnings.get("meeting-10003")).toEqual([
    "Conflicts with CSC13002 section 01 on Mon, periods 3–5.",
  ]);
});

it("reports inclusive overlaps between different sections of the same course", () => {
  const first = scheduled("1", 1, 3);
  const second = scheduled("2", 3, 5);
  second.course = first.course;
  second.section_code = "02";
  expect(teachingConflicts([first, second]).get("meeting-1")).toEqual([
    "Conflicts with CSC1 section 02 on Mon, period 3.",
  ]);
});

it("ignores adjacent, closed, other-day, other-term and same-section meetings", () => {
  const first = scheduled("1", 1, 3);
  first.schedules.push(...scheduled("practice", 2, 3).schedules);
  expect(
    teachingConflicts([
      first,
      scheduled("2", 4, 5),
      scheduled("3", 1, 3, 3),
      scheduled("4", 1, 3, 2, "2025"),
      { ...scheduled("5", 1, 3), publication_status: "CLOSED" },
    ]).size,
  ).toBe(0);
});
