import type { components } from "#lib/api";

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
export type SubmittedSheetSummary = {
  section_id: string;
  term_id: string;
  section_code: string;
  course_code: string;
  primary_lecturer: string;
  submitted_at: string;
  version: number;
  student_count: number;
};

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
