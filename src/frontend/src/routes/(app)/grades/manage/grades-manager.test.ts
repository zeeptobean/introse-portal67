import { expect, it } from "vite-plus/test";
import { enrollmentRows, isCompleteSummary } from "./grades-manager";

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
