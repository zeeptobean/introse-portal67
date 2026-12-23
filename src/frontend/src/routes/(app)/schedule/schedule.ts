import { shiftDay, type Term } from "#lib/academics/calendar";
import { DAYS, type TimetableEntry } from "../register/registration";

export function daysForWeek(term: Term, monday: string, filter: number) {
  return DAYS.map((day) => ({ day, date: shiftDay(monday, day - 2) })).filter(
    ({ day, date }) =>
      (!filter || day === filter) && date >= term.starts_on && date <= term.ends_on,
  );
}

// Group connected overlaps into a single table cell so no class hides another.
export function blocks<T extends Pick<TimetableEntry, "start_period" | "end_period">>(
  entries: T[],
) {
  const groups: { start: number; end: number; entries: T[] }[] = [];
  for (const entry of [...entries].sort((a, b) => a.start_period - b.start_period)) {
    const last = groups.at(-1);
    if (last && entry.start_period <= last.end) {
      last.end = Math.max(last.end, entry.end_period);
      last.entries.push(entry);
    } else groups.push({ start: entry.start_period, end: entry.end_period, entries: [entry] });
  }
  return groups;
}

export function sortEntries<
  T extends Pick<
    TimetableEntry,
    "day_of_week" | "start_period" | "end_period" | "course_code" | "section_code"
  >,
>(entries: T[]) {
  return [...entries].sort(
    (a, b) =>
      a.day_of_week - b.day_of_week ||
      a.start_period - b.start_period ||
      a.end_period - b.end_period ||
      a.course_code.localeCompare(b.course_code) ||
      a.section_code.localeCompare(b.section_code),
  );
}

export function formatShortDate(iso: string) {
  const [year, month, day] = iso.slice(0, 10).split("-");
  return year && month && day ? `${day}/${month}/${year}` : iso;
}
