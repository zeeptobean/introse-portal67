import { expect, it } from "vite-plus/test";
import { enrollmentRows, isCompleteSummary, reviewRows } from "./grades-manager";

it("keeps zero scores and never combines components from different students", () => {
  const rows = enrollmentRows({
    section_id: "3",
    status: "SUBMITTED",
    version: 2,
    components: [
      { name: "Lab", weight_basis_points: 2000 },
      { name: "Final", weight_basis_points: 8000 },
    ],
    scores: [
      { enrollment_id: "1", component: "Lab", score: 0 },
      { enrollment_id: "2", component: "Final", score: 10 },
      { enrollment_id: "1", component: "Final", score: 5 },
    ],
  });
  expect(rows).toEqual([
    { id: "1", scores: [0, 5], total: 4 },
    { id: "2", scores: [undefined, 10], total: null },
  ]);
});

it("does not offer an incomplete grade sheet for review", () => {
  expect(isCompleteSummary({ section_id: "3" })).toBe(false);
});

it("maps names by enrollment and applies the semester scale after rounding", () => {
  const rows = reviewRows({
    section_id: "2",
    status: "SUBMITTED",
    version: 2,
    components: [
      { name: "A", weight_basis_points: 5000 },
      { name: "B", weight_basis_points: 5000 },
    ],
    scores: [
      { enrollment_id: "2", component: "A", score: 7.9 },
      { enrollment_id: "2", component: "B", score: 8 },
    ],
    students: [
      { enrollment_id: "1", full_name: "Binh", institutional_id: null },
      { enrollment_id: "2", full_name: "Anh", institutional_id: "009" },
    ],
    bands: [
      { minimum: 8, points: 3.5, letter: "A" },
      { minimum: 0, points: 0, letter: "F" },
    ],
  });
  expect(rows[0]).toMatchObject({ student: { full_name: "Binh" }, total: null });
  expect(rows[1]).toMatchObject({ student: { full_name: "Anh" }, total: 8, band: { letter: "A" } });
});
