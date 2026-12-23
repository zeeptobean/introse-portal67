import { DAY_NAMES } from "../register/registration";
import { sectionEntries } from "../schedule/schedule";
import type { Section } from "./lecturer";

type Assignment = Pick<Section, "term" | "course" | "section_code">;

// Compare the full timetable so filtering out the other section keeps its warning visible.
export function teachingConflicts(sections: Section[]) {
  const warnings = new Map<string, string[]>();
  for (const termId of new Set(sections.map((s) => s.term.id))) {
    const entries = sectionEntries(sections, termId, false);
    const meetings = new Map(entries.map((entry) => [entry.id, entry]));
    for (const entry of entries) {
      for (const id of entry.conflicts_with) {
        const other = meetings.get(id);
        if (!other || other.section_id === entry.section_id) continue;
        const start = Math.max(entry.start_period, other.start_period);
        const end = Math.min(entry.end_period, other.end_period);
        const periods = start === end ? `period ${start}` : `periods ${start}–${end}`;
        const messages = warnings.get(entry.id) ?? [];
        messages.push(
          `Conflicts with ${other.course_code} section ${other.section_code} on ${DAY_NAMES[entry.day_of_week]}, ${periods}.`,
        );
        warnings.set(entry.id, messages);
      }
    }
  }
  return warnings;
}

export function teachingGroups<T extends Assignment>(
  sections: T[],
  semester: string,
  course: string,
  query: string,
) {
  const groups = new Map<string, { term: T["term"]; course: T["course"]; sections: T[] }>();
  const text = query.trim().toLowerCase();
  for (const row of sections) {
    if (semester && row.term.id !== semester) continue;
    if (course && row.course.id !== course) continue;
    if (!row.section_code.toLowerCase().includes(text)) continue;
    const key = row.term.id + "/" + row.course.id;
    const group = groups.get(key) ?? { term: row.term, course: row.course, sections: [] as T[] };
    group.sections.push(row);
    groups.set(key, group);
  }
  for (const group of groups.values()) {
    group.sections.sort((a, b) =>
      a.section_code.localeCompare(b.section_code, "en", { numeric: true }),
    );
  }
  return [...groups.values()].sort(
    (a, b) =>
      b.term.starts_on.localeCompare(a.term.starts_on) ||
      a.course.code.localeCompare(b.course.code),
  );
}
