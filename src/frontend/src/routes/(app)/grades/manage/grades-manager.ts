import type { components, operations } from "#lib/api";

export type GradeSheet = components["schemas"]["GradeSheet"];
export type GradeComponent = components["schemas"]["GradeComponent"];
export type ComponentScore = components["schemas"]["ComponentScore"];
export type GradeSheetState = components["schemas"]["GradeSheetState"];
export type GradeAppeal = components["schemas"]["GradeAppeal"];
export type AppealWindow = components["schemas"]["AppealWindow"];

export type SheetStatus = GradeSheetState["status"];
export type GradeAppealState = components["schemas"]["GradeAppealState"];
export type AppealStatus = components["schemas"]["GradeAppealState"]["status"];

/** Item of `GET /api/grades/sheets/submitted` — inline in the spec, not a named schema. */
type QueueItem =
  operations["submittedSheets"]["responses"][200]["content"]["application/json"][number];
export type SubmittedSheetSummary = Required<QueueItem>;

export function isCompleteSummary(row: QueueItem): row is SubmittedSheetSummary {
  return !!(
    row.section_id &&
    row.term_id &&
    row.section_code &&
    row.course_code &&
    row.primary_lecturer &&
    row.submitted_at &&
    row.version != null &&
    row.student_count != null
  );
}

export function enrollmentRows(sheet: GradeSheet) {
  const groups = new Map<string, ComponentScore[]>();
  for (const score of sheet.scores) {
    const scores = groups.get(score.enrollment_id) ?? [];
    scores.push(score);
    groups.set(score.enrollment_id, scores);
  }
  return Array.from(groups, ([id, scores]) => ({
    id,
    scores: sheet.components.map((c) => scores.find((s) => s.component === c.name)?.score),
    total: weightedTotal(sheet.components, scores),
  }));
}

export const SHEET_STATUS_LABELS: Record<SheetStatus, string> = {
  DRAFT: "Draft",
  SUBMITTED: "Submitted",
  FINALIZED: "Finalized",
};

export const APPEAL_STATUSES: readonly AppealStatus[] = [
  "SUBMITTED",
  "UNDER_REVIEW",
  "APPROVED",
  "REJECTED",
  "COMPLETED",
];

export const APPEAL_STATUS_LABELS: Record<AppealStatus, string> = {
  SUBMITTED: "Submitted",
  UNDER_REVIEW: "Under review",
  APPROVED: "Approved",
  REJECTED: "Rejected",
  COMPLETED: "Completed",
};

/** Statuses the reviewer may set on an appeal (GradeAppealReview). */
export const APPEAL_REVIEW_STATUSES = ["UNDER_REVIEW", "APPROVED", "REJECTED"] as const;

export type Tone = "neutral" | "info" | "warn" | "good" | "bad";

export const APPEAL_TONES: Record<AppealStatus, Tone> = {
  SUBMITTED: "info",
  UNDER_REVIEW: "warn",
  APPROVED: "good",
  REJECTED: "bad",
  COMPLETED: "neutral",
};

/** Weighted 0–10 total honouring weight_basis_points. Null if any component lacks a score. */
export function weightedTotal(
  components: GradeComponent[],
  scores: ComponentScore[],
): number | null {
  if (components.length === 0) return null;
  let weight = 0;
  let sum = 0;
  for (const component of components) {
    const score = scores.find((s) => s.component === component.name)?.score;
    if (score == null) return null;
    weight += component.weight_basis_points;
    sum += score * component.weight_basis_points;
  }
  return weight > 0 ? sum / weight : null;
}

export function reviewRows(sheet: GradeSheet) {
  const roster = new Map(sheet.students?.map((s) => [s.enrollment_id, s]));
  const scores = new Map(enrollmentRows(sheet).map((r) => [r.id, r]));
  const ids = new Set([...roster.keys(), ...scores.keys()]);
  return [...ids].map((id) => {
    const row = scores.get(id);
    // The backend rounds the weighted total to tenths before applying the term's scale.
    const total = row?.total == null ? null : Math.round((row.total + 1e-10) * 10) / 10;
    return {
      id,
      student: roster.get(id),
      scores: row?.scores ?? sheet.components.map(() => undefined),
      total,
      band: sheet.bands?.find((b) => total !== null && total >= b.minimum),
    };
  });
}
