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
