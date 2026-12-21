import { expect, it } from "vite-plus/test";
import { classification, summarize } from "./summary";
import type { components } from "#lib/api";
type Result = components["schemas"]["CourseResult"];
function attempt(
  id: string,
  credits: number,
  score: number | null,
  grade_points: number | null,
): Result {
  return {
    course: { id, code: id, name: id, credits, kind: "course" },
    section_code: "A",
    enrollment_id: id,
    score,
    grade_points,
    letter_grade: null,
  };
}
function term(id: string, ...courses: Result[]): components["schemas"]["TermResults"] {
  const start = id + "-01-01";
  return {
    term: {
      id,
      code: id,
      name: id,
      starts_on: start,
      ends_on: start,
      registration_opens_at: start,
      registration_closes_at: start,
      grading_closes_at: start,
    },
    courses,
    graded_credits: 0,
    earned_credits: 0,
    gpa: null,
  };
}
it("weights credits chronologically, counting zero scores but excluding ungraded courses", () => {
  const first = term(
    "2025",
    attempt("1", 3, 8, 3.5),
    attempt("2", 1, 0, 0),
    attempt("3", 5, null, null),
  );
  const second = term("2026", attempt("1", 3, 7, 3), attempt("2", 1, 10, 4));
  const [before, after] = summarize([second, first]);
  expect(before).toMatchObject({ average: 6, cumulative: 6, converted: 2.625 });
  expect(after).toMatchObject({ average: 7.75, cumulative: 8.5, converted: 3.625 });
});
it("withholds missing conversions on the highest attempt and leaves unpublished terms blank", () => {
  const rows = summarize([
    term("2024", attempt("1", 3, 7, 3)),
    term("2025", attempt("1", 3, 9, null)),
    term("2026", attempt("2", 4, null, null)),
  ]);
  expect(rows[1]).toMatchObject({ average: 9, cumulative: 9, converted: null });
  expect(rows[2]).toMatchObject({ average: null, cumulative: null, converted: null });
});
it("classifies raw averages without rounding up across bands", () => {
  expect(classification(7.999)?.label).toBe("Khá");
  expect(classification(8)?.label).toBe("Giỏi");
  expect(classification(9)?.label).toBe("Xuất sắc");
  expect(classification(null)).toBeUndefined();
  expect(classification(0)).toBeUndefined();
});
