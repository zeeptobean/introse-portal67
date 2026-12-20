import type { components } from "#lib/api";
type Enrollment = components["schemas"]["Enrollment"];
export function sectionFor(enrollmentId: string, rows: Pick<Enrollment, "id" | "section_id">[]) {
  return rows.find((e) => e.id === enrollmentId)?.section_id;
}
export const scoreText = (score: number | null) =>
  score == null ? "Not graded" : score.toFixed(1);
export function gpaText(value: number | null, missing = false) {
  if (missing) return "Unavailable";
  return value == null ? "Not graded" : value.toFixed(2);
}
export const weightText = (basisPoints: number) => String(basisPoints / 100) + "%";
