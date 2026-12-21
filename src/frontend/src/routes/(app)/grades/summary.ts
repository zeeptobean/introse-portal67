import type { components } from "#lib/api";
type TermResults = components["schemas"]["TermResults"];
type CourseResult = components["schemas"]["CourseResult"];

export const bands = [
  { min: 9, label: "Xuất sắc", description: "Excellent" },
  { min: 8, label: "Giỏi", description: "Very good" },
  { min: 7, label: "Khá", description: "Good" },
  { min: 6, label: "Trung bình khá", description: "Fairly good" },
  { min: 5, label: "Trung bình", description: "Average" },
  { min: 4, label: "Yếu", description: "Below standard" },
];

export function classification(score: number | null) {
  return bands.find((b) => score !== null && score >= b.min);
}

function weighted(rows: Iterable<CourseResult>, field: "score" | "grade_points") {
  let total = 0,
    credits = 0;
  for (const row of rows) {
    if (row.score == null) continue;
    const value = row[field];
    if (value == null) return null;
    credits += row.course.credits;
    total += row.course.credits * value;
  }
  return credits ? total / credits : null;
}

// Mirror academics.summarizeResults. Pick the highest raw score first,
// even when the course has no four-point conversion.
export function summarize(terms: TermResults[]) {
  const best = new Map<string, CourseResult>();
  return [...terms]
    .sort((a, b) => a.term.starts_on.localeCompare(b.term.starts_on))
    .map((semester) => {
      const average = weighted(semester.courses, "score");
      for (const row of semester.courses) {
        if (row.score != null && row.score > (best.get(row.course.id)?.score ?? -1))
          best.set(row.course.id, row);
      }
      return {
        semester,
        average,
        cumulative: average === null ? null : weighted(best.values(), "score"),
        converted: average === null ? null : weighted(best.values(), "grade_points"),
        band: classification(average),
      };
    });
}

export type SemesterSummary = ReturnType<typeof summarize>[number];
export type PublishedSummary = SemesterSummary & { average: number; cumulative: number };
export function isPublished(row: SemesterSummary): row is PublishedSummary {
  return row.average !== null && row.cumulative !== null;
}
