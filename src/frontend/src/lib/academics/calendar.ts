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

// Interpret datetime-local fields as campus wall time, including on devices abroad.
export function campusInterval(opens: string, closes: string) {
  const start = Date.parse(opens + "+07:00");
  const end = Date.parse(closes + "+07:00");
  if (!(start < end)) throw new Error("Closing time must be after opening time.");
  return { opens_at: new Date(start).toISOString(), closes_at: new Date(end).toISOString() };
}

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

// Period boundaries from db/services/00016_section_schedules.sql, in campus time.
export const periods = [
  ["07:30", "08:20"],
  ["08:20", "09:10"],
  ["09:10", "10:00"],
  ["10:00", "10:50"],
  ["10:50", "11:40"],
  ["13:30", "14:20"],
  ["14:20", "15:10"],
  ["15:10", "16:00"],
  ["16:00", "16:50"],
  ["16:50", "17:40"],
  ["17:50", "18:40"],
  ["18:40", "19:30"],
];
