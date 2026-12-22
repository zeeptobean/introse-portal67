import { expect, it } from "vite-plus/test";
import { applySectionSelection, groupForSection, toggleCourseSelection } from "./planner";
import type { CourseGroup, Section } from "./registration";

function makePicked(count: number): Set<string> {
  return new Set(Array.from({ length: count }, (_, i) => String(i + 1)));
}

it("rejects applying 2 sections when 49 are already selected without partial update", () => {
  const picked = makePicked(49);
  const result = applySectionSelection(picked, ["100", "101"], ["100", "101"]);
  expect(result.ok).toBe(false);
  if (!result.ok) {
    expect(result.total).toBe(51);
    expect(result.limit).toBe(50);
  }
  expect(picked.size).toBe(49);
});

it("rejects selecting all sections of a course when 49 + 2 exceeds the limit", () => {
  const picked = makePicked(49);
  const result = toggleCourseSelection(picked, ["100", "101"], true);
  expect(result.ok).toBe(false);
  expect(picked.size).toBe(49);
});

it("allows selecting 1 section when 49 are already selected and allows unchecking", () => {
  const picked = makePicked(49);
  const added = applySectionSelection(picked, ["100", "101"], ["100"]);
  expect(added.ok).toBe(true);
  if (added.ok) {
    expect(added.next.size).toBe(50);
    expect(added.next.has("100")).toBe(true);
    const removed = toggleCourseSelection(added.next, ["100"], false);
    expect(removed.ok).toBe(true);
    if (removed.ok) expect(removed.next.size).toBe(49);
  }
});

it("targets only the clicked section when registering from a draft row", () => {
  const sectionA = { id: "10", section_code: "01" } as Section;
  const sectionB = { id: "20", section_code: "02" } as Section;
  const groups = [
    {
      key: "c1",
      code: "CSC13002",
      name: "Software Engineering",
      credits: 4,
      kind: "REQUIRED",
      sections: [sectionA, sectionB],
      practice: [],
      seatsAvailable: 10,
      capacity: 60,
      registered: false,
    } as unknown as CourseGroup,
  ];
  const target = groupForSection(groups, "CSC13002", "20");
  expect(target?.sections.map((s) => s.id)).toEqual(["20"]);
});
