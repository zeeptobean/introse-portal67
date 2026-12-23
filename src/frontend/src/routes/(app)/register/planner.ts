import type { CourseGroup } from "./registration";

export const MAX_PLAN_SECTIONS = 50;

export type SelectionResult =
  | { ok: true; next: Set<string> }
  | { ok: false; total: number; limit: number; message: string };

export function applySingleSectionSelection(
  picked: Set<string>,
  groupSectionIds: string[],
  chosenSectionId: string | null,
  limit = MAX_PLAN_SECTIONS,
): SelectionResult {
  const next = new Set(picked);
  for (const id of groupSectionIds) next.delete(String(id));
  if (chosenSectionId !== null) next.add(String(chosenSectionId));
  if (next.size > limit) {
    return {
      ok: false,
      total: next.size,
      limit,
      message: `Plans are limited to ${limit} sections (${next.size} would be selected). Uncheck another course first.`,
    };
  }
  return { ok: true, next };
}

export function toggleCourseSingle(
  picked: Set<string>,
  groupSectionIds: string[],
  checked: boolean,
  limit = MAX_PLAN_SECTIONS,
): SelectionResult {
  const target = checked ? (groupSectionIds[0] ?? null) : null;
  return applySingleSectionSelection(picked, groupSectionIds, target, limit);
}

export function groupForSection(
  groups: CourseGroup[],
  courseCode: string,
  sectionId: string,
): CourseGroup | undefined {
  const group = groups.find((g) => g.code === courseCode);
  if (!group) return undefined;
  const section = group.sections.find((s) => String(s.id) === String(sectionId));
  if (!section) return undefined;
  return { ...group, sections: [section] };
}
