import { expect, it } from "vite-plus/test";
import { teachingGroups } from "./sections";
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
