import { expect, it } from "vite-plus/test";
import { submissionProblem } from "./lecturer";

const roster = [{ enrollment_id: "1", full_name: "An" }];
const sheet = {
  components: [{ name: "Exam", weight_basis_points: 10000 }],
  scores: [{ enrollment_id: "1", component: "Exam", score: 0 }],
};

it("accepts a saved zero on a complete grade sheet", () => {
  expect(submissionProblem(sheet, roster, { "1": { Exam: "0" } })).toBe("");
});

it("guards against an empty roster and an incomplete rubric", () => {
  expect(submissionProblem(sheet, [], {})).toContain("no students");
  expect(
    submissionProblem(
      { ...sheet, components: [{ name: "Exam", weight_basis_points: 9999 }] },
      roster,
      {},
    ),
  ).toContain("100%");
});

it.each([undefined, "", 11, -1, 8.55, "NaN"])("refuses invalid score %s", (score) => {
  expect(submissionProblem(sheet, roster, { "1": { Exam: score } })).toContain("An (Exam)");
});

it("requires every score to be saved for the correct enrollment", () => {
  expect(submissionProblem(sheet, roster, { "1": { Exam: 8 } })).toContain("Save");
  expect(
    submissionProblem(sheet, [...roster, { enrollment_id: "2", full_name: "Binh" }], {
      "1": { Exam: 0 },
      "2": { Exam: 0 },
    }),
  ).toContain("Save");
});
