import { expect, it } from "vite-plus/test";
import { applySingleSectionSelection, groupForSection, toggleCourseSingle } from "./planner";
import type { CourseGroup, Section } from "./registration";

function makePicked(count: number): Set<string> {
  return new Set(Array.from({ length: count }, (_, i) => String(i + 1)));
}

it("replaces the previously selected section of the same course with the new one", () => {
  const picked = new Set(["10", "99"]);
  const result = applySingleSectionSelection(picked, ["10", "20"], "20");
  expect(result.ok).toBe(true);
  if (result.ok) {
    expect([...result.next].sort()).toEqual(["20", "99"]);
  }
});

it("rejects adding a new course when already at the 50-section limit without modifying picked", () => {
  const picked = makePicked(50);
  const result = toggleCourseSingle(picked, ["100", "101"], true);
  expect(result.ok).toBe(false);
  if (!result.ok) {
    expect(result.total).toBe(51);
    expect(result.limit).toBe(50);
  }
  expect(picked.size).toBe(50);
});

it("allows replacing a section of an already picked course when at the 50-section limit", () => {
  const picked = makePicked(50);
  const result = applySingleSectionSelection(picked, ["50", "100"], "100");
  expect(result.ok).toBe(true);
  if (result.ok) {
    expect(result.next.size).toBe(50);
    expect(result.next.has("50")).toBe(false);
    expect(result.next.has("100")).toBe(true);
  }
});

it("picks only the first section when toggling a course on and clears it when toggling off", () => {
  const added = toggleCourseSingle(new Set(), ["10", "20"], true);
  expect(added.ok).toBe(true);
  if (added.ok) {
    expect([...added.next]).toEqual(["10"]);
    const removed = toggleCourseSingle(added.next, ["10", "20"], false);
    expect(removed.ok).toBe(true);
    if (removed.ok) expect(removed.next.size).toBe(0);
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
