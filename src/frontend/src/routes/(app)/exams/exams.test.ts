import { it, expect } from "vite-plus/test";
import { byDay, examFields, examTime, roomLabel, conflictNames } from "./exams";
it("sorts instants and groups by the campus date", () => {
  const a = { starts_at: "2026-01-01T16:59Z" },
    b = { starts_at: "2026-01-01T17:00Z" },
    c = { starts_at: "2026-01-02T08:00+07:00" };
  expect(byDay([c, b, a])).toEqual([[a], [b, c]]);
  expect(byDay([])).toEqual([]);
});
it("shows campus time including the end date for overnight exams", () => {
  expect(examTime("2026-01-01T01:00Z", "2026-01-01T03:00Z")).toBe("08:00 – 10:00");
  expect(examTime("2026-01-01T16:00Z", "2026-01-01T18:00Z")).toContain("2 January 2026");
});
it("handles unassigned rooms", () => {
  expect(roomLabel(null)).toBe("Room to be announced");
  expect(roomLabel(" C32 ")).toBe("C32");
});
it("resolves conflicting exam IDs without inferring conflicts between adjacent slots", () => {
  const exams = [{ id: "5", course_code: "CSC", label: "Final" }];
  expect(conflictNames({ conflicts_with: ["5"] }, exams)).toEqual(["CSC · Final"]);
  expect(conflictNames({ conflicts_with: [] }, exams)).toEqual([]);
});

import { examGroup } from "./exams";
it("prioritizes retakes, supports Vietnamese labels and keeps unknown exams visible", () => {
  expect(examGroup("Deferred final")).toBe("Deferred and retake");
  expect(examGroup("Thi lại")).toBe("Deferred and retake");
  expect(examGroup("Retake final")).toBe("Deferred and retake");
  expect(examGroup("Thi giữa kỳ")).toBe("Midterm");
  expect(examGroup("Final exam")).toBe("Final");
  expect(examGroup("Viva")).toBe("Other");
});

it("pairs the selected exam with its date at the university", () => {
  expect(
    examFields({
      course_code: "CSC1",
      section_code: "01",
      label: "Midterm",
      starts_at: "2026-11-15T17:15:00Z",
    }),
  ).toEqual({ exam: "CSC1 · Midterm · 01", exam_date: "2026-11-16" });
});
