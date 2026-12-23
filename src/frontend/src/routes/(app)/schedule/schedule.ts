import { shiftDay, type Term } from "#lib/academics/calendar";
import { DAYS, overlaps, type Section, type TimetableEntry } from "../register/registration";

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

export type ClassEntry = Omit<TimetableEntry, "enrollment_id"> & {
  publication_status?: Section["publication_status"];
  teaching_role?: Section["teaching_role"];
  lecturer_id?: string;
};

// Only share a warning when both cards describe the same, fully visible conflict.
// Staff filters can hide other clashes, and concurrent sections can be independent.
export function pairOverlap(entries: ClassEntry[]) {
  if (entries.length !== 2) return null;
  const [a, b] = entries;
  if (
    a.conflicts_with?.length !== 1 ||
    a.conflicts_with[0] !== b.id ||
    b.conflicts_with?.length !== 1 ||
    b.conflicts_with[0] !== a.id
  )
    return null;
  const start = Math.max(a.start_period, b.start_period);
  const end = Math.min(a.end_period, b.end_period);
  return start === end ? `P${start}` : `P${start}–${end}`;
}

export function sectionEntries(sections: Section[], termId: string, staff: boolean): ClassEntry[] {
  const entries: ClassEntry[] = [];
  for (const section of sections) {
    if (section.term.id !== termId) continue;
    for (const meeting of section.schedules) {
      const entry: ClassEntry = {
        ...meeting,
        section_id: section.id,
        section_code: section.section_code,
        term: section.term,
        course_code: section.course.code,
        course_name: section.course.name,
        lecturer_id: section.lecturer.id,
        lecturer_name: section.lecturer.full_name,
        publication_status: section.publication_status,
        teaching_role: section.teaching_role,
        conflicts_with: [],
      };
      // All lecturer assignments share the current teacher. Parallel classes
      // in the staff catalog only clash if they share a room or primary lecturer.
      for (const other of entries) {
        if (entry.publication_status === "CLOSED" || other.publication_status === "CLOSED")
          continue;
        if (
          staff &&
          other.classroom.id !== entry.classroom.id &&
          other.lecturer_id !== entry.lecturer_id
        )
          continue;
        if (!overlaps(entry, other)) continue;
        other.conflicts_with.push(entry.id);
        entry.conflicts_with.push(other.id);
      }
      entries.push(entry);
    }
  }
  return entries;
}
