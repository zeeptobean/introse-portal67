import type { Section } from "./lecturer";

type Assignment = Pick<Section, "term" | "course" | "section_code">;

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
