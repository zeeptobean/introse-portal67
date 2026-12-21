// src/lib/lecturer.ts
import type { components } from "#lib/api";

export type Section = components["schemas"]["Section"];
export type Schedule = components["schemas"]["Schedule"];
export type RosterEntry = components["schemas"]["RosterEntry"];
export type GradeSheet = components["schemas"]["GradeSheet"];
export type GradeComponent = components["schemas"]["GradeComponent"];
export type GradeRevision = components["schemas"]["GradeRevision"];
export type TeachingRole = components["schemas"]["TeachingRole"];
export type GradeInput = components["schemas"]["GradeInput"];

export const TEACHING_ROLE_LABELS: Record<TeachingRole, string> = {
  PRIMARY: "Primary lecturer",
  CO_LECTURER: "Co-lecturer",
  TA: "Teaching assistant",
};

const DAY_NAMES: Record<number, string> = {
  2: "Mon",
  3: "Tue",
  4: "Wed",
  5: "Thu",
  6: "Fri",
  7: "Sat",
  8: "Sun",
};

export function formatSchedule(schedule: Schedule): string {
  const day = DAY_NAMES[schedule.day_of_week] ?? `Day ${schedule.day_of_week}`;
  return `${day} periods ${schedule.start_period}-${schedule.end_period} · ${schedule.classroom.room_code} · ${schedule.session_type.toLowerCase()}`;
}

/** Parses a 0–10 score and snaps it to 0.1 precision, as required by BR-09. */
export function parseScore(input: string): number | null {
  const value = Number(input);
  if (String(input).trim() === "" || !Number.isFinite(value) || value < 0 || value > 10)
    return null;
  return Math.round(value * 10) / 10;
}

export type DraftScores = Record<string, Record<string, string | number | undefined>>;

export function submissionProblem(
  sheet: Pick<GradeSheet, "components" | "scores">,
  roster: Pick<RosterEntry, "enrollment_id" | "full_name">[],
  draft: DraftScores,
): string {
  if (!roster.length) return "There are no students on this roster.";
  if (sheet.components.reduce((sum, c) => sum + c.weight_basis_points, 0) !== 10000)
    return "Component weights must total 100% before submission.";
  const saved = new Map(
    sheet.scores.map((cell) => [cell.enrollment_id + ":" + cell.component, cell.score]),
  );
  for (const { enrollment_id, full_name } of roster) {
    for (const { name } of sheet.components) {
      const raw = draft[enrollment_id]?.[name];
      const score = parseScore(String(raw ?? ""));
      if (score === null || score !== Number(raw))
        return (
          "Enter a score between 0 and 10 with at most one decimal place for " +
          full_name +
          " (" +
          name +
          ")."
        );
      if (saved.get(enrollment_id + ":" + name) !== score)
        return "Save your score changes before submitting this sheet.";
    }
  }
  return "";
}
