import type { components } from "#lib/api";

export type Term = components["schemas"]["TermSummary"];
export const campusZone = "Asia/Ho_Chi_Minh";
const campusDate = new Intl.DateTimeFormat("en-CA", {
  timeZone: campusZone,
  year: "numeric",
  month: "2-digit",
  day: "2-digit",
});
export const dateKey = (date: Date) => campusDate.format(date);

export function selectTerm(terms: Term[], today = dateKey(new Date())) {
  const sorted = [...terms].sort((a, b) => a.starts_on.localeCompare(b.starts_on));
  return (
    sorted.find((t) => t.starts_on <= today && today <= t.ends_on) ??
    sorted.find((t) => t.starts_on > today) ??
    sorted.at(-1)
  );
}

export function shiftDay(iso: string, count: number) {
  const date = new Date(iso + "T00:00:00Z");
  date.setUTCDate(date.getUTCDate() + count);
  return date.toISOString().slice(0, 10);
}

export function weeks(term: Term) {
  const offset = (new Date(term.starts_on).getUTCDay() + 6) % 7;
  const result: string[] = [];
  for (let day = shiftDay(term.starts_on, -offset); day <= term.ends_on; day = shiftDay(day, 7))
    result.push(day);
  return result;
}

export function activeWeek(mondays: string[], today: string) {
  const i = mondays.findIndex((day) => shiftDay(day, 6) >= today);
  return i < 0 ? Math.max(0, mondays.length - 1) : i;
}
