import { campusZone, dateKey } from "#lib/academics/calendar";
import type { components } from "#lib/api";
export type Exam = components["schemas"]["ExamEntry"];
const clock = new Intl.DateTimeFormat("en-GB", {
  timeZone: campusZone,
  hour: "2-digit",
  minute: "2-digit",
});
const label = new Intl.DateTimeFormat("en-GB", {
  timeZone: campusZone,
  weekday: "long",
  day: "numeric",
  month: "long",
  year: "numeric",
});
export const examDay = (iso: string) => label.format(new Date(iso));
export const roomLabel = (room: string | null) => room?.trim() || "Room to be announced";
export function examTime(start: string, end: string) {
  const a = new Date(start),
    b = new Date(end);
  const next = dateKey(a) === dateKey(b) ? "" : examDay(end) + " ";
  return clock.format(a) + " – " + next + clock.format(b);
}
export function byDay<T extends Pick<Exam, "starts_at">>(entries: T[]) {
  const groups = new Map<string, T[]>();
  for (const exam of [...entries].sort(
    (a, b) => Date.parse(a.starts_at) - Date.parse(b.starts_at),
  )) {
    const key = dateKey(new Date(exam.starts_at));
    const items = groups.get(key) ?? [];
    items.push(exam);
    groups.set(key, items);
  }
  return [...groups.values()];
}
export function conflictNames(
  entry: Pick<Exam, "conflicts_with">,
  exams: Pick<Exam, "id" | "course_code" | "label">[],
) {
  return (entry.conflicts_with ?? []).map((id) => {
    const exam = exams.find((e) => e.id === id);
    return exam ? exam.course_code + " · " + exam.label : "another exam";
  });
}

export function examGroup(label: string) {
  const name = label.normalize("NFD").replace(/\p{M}/gu, "").toLowerCase();
  if (/defer|retake|re[- ]?sit|make[- ]?up|thi lai|hoan thi|thi bu/.test(name))
    return "Deferred and retake";
  if (/mid[- ]?term|giua k[yì]/.test(name)) return "Midterm";
  if (/final|cuoi k[yì]/.test(name)) return "Final";
  return "Other";
}
export function examFields(
  entry: Pick<Exam, "course_code" | "section_code" | "label" | "starts_at">,
) {
  return {
    exam: entry.course_code + " · " + entry.label + " · " + entry.section_code,
    exam_date: dateKey(new Date(entry.starts_at)),
  };
}
export function postpone(entry: Exam) {
  const query = new URLSearchParams({ type: "EXAM_POSTPONEMENT", ...examFields(entry) });
  return "/requests?" + query.toString();
}
