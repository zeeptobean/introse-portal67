import type { CourseGroup, PeriodRange, Section, TimetableEntry } from "./registration";
import { DAYS, DAY_NAMES, overlaps } from "./registration";

export type SortMode = "days_off_desc" | "days_off_asc" | "study_days_asc" | "study_days_desc";

export interface GeneratedSchedule {
  sections: Section[];
  totalCredits: number;
  studyDays: number[];
  studyDayNames: string[];
  daysOff: number[];
  daysOffNames: string[];
}

export interface GenerateOptions {
  groups: CourseGroup[];
  selectedCourseCodes: string[];
  /** Optional subset of section IDs per course code. Empty/absent means all sections of that course. */
  sectionSelections?: Record<string, string[]>;
  /** Already-enrolled timetable entries that generated candidates must not overlap. */
  existingTimetable?: TimetableEntry[];
  /** Weekdays (2..8) that must stay completely free of candidate classes. */
  filterDaysOff?: number[];
  sortBy?: SortMode;
  maxResults?: number;
}

export function normalizeText(value: string): string {
  return value
    .toLowerCase()
    .normalize("NFD")
    .replace(/[\u0300-\u036f]/g, "")
    .replace(/đ/g, "d")
    .trim();
}

export function sectionRanges(section: Section): PeriodRange[] {
  return section.schedules.map((sc) => ({
    day_of_week: sc.day_of_week,
    start_period: sc.start_period,
    end_period: sc.end_period,
  }));
}

export function sectionsConflict(a: Section, b: Section): boolean {
  const rangesA = sectionRanges(a);
  const rangesB = sectionRanges(b);
  for (const ra of rangesA) {
    for (const rb of rangesB) {
      if (overlaps(ra, rb)) return true;
    }
  }
  return false;
}

export function sectionConflictsWithTimetable(
  section: Section,
  timetable: TimetableEntry[],
): boolean {
  const ranges = sectionRanges(section);
  for (const r of ranges) {
    for (const t of timetable) {
      if (overlaps(r, t)) return true;
    }
  }
  return false;
}

export function generateSchedules({
  groups,
  selectedCourseCodes,
  sectionSelections = {},
  existingTimetable = [],
  filterDaysOff = [],
  sortBy = "days_off_desc",
  maxResults = 500,
}: GenerateOptions): GeneratedSchedule[] {
  if (!selectedCourseCodes.length || maxResults <= 0) return [];

  const requiredOff = new Set(filterDaysOff);
  const groupMap = new Map(groups.map((g) => [g.code, g]));
  const existingDays = existingTimetable.map((t) => t.day_of_week);

  const pools: Section[][] = [];
  for (const code of selectedCourseCodes) {
    const group = groupMap.get(code);
    if (!group) return [];

    const allowedIds = sectionSelections[code];
    let candidates =
      allowedIds && allowedIds.length > 0
        ? group.sections.filter((s) => allowedIds.includes(String(s.id)))
        : [...group.sections];

    if (requiredOff.size > 0) {
      candidates = candidates.filter(
        (s) => !s.schedules.some((sc) => requiredOff.has(sc.day_of_week)),
      );
    }

    if (existingTimetable.length > 0) {
      candidates = candidates.filter((s) => !sectionConflictsWithTimetable(s, existingTimetable));
    }

    if (!candidates.length) return [];
    pools.push(candidates);
  }

  // MRV heuristic: explore courses with fewest candidate sections first.
  pools.sort((a, b) => a.length - b.length);

  const results: GeneratedSchedule[] = [];
  const chosen: Section[] = [];

  function backtrack(idx: number) {
    if (results.length >= maxResults) return;
    if (idx === pools.length) {
      const studySet = new Set<number>(existingDays);
      let totalCredits = 0;
      for (const s of chosen) {
        totalCredits += s.course.credits;
        for (const sc of s.schedules) studySet.add(sc.day_of_week);
      }
      const studyDays = DAYS.filter((d) => studySet.has(d));
      const daysOff = DAYS.filter((d) => !studySet.has(d));
      results.push({
        sections: [...chosen],
        totalCredits,
        studyDays,
        studyDayNames: studyDays.map((d) => DAY_NAMES[d]),
        daysOff,
        daysOffNames: daysOff.map((d) => DAY_NAMES[d]),
      });
      return;
    }

    for (const candidate of pools[idx]) {
      if (chosen.some((picked) => sectionsConflict(candidate, picked))) continue;
      chosen.push(candidate);
      backtrack(idx + 1);
      chosen.pop();
      if (results.length >= maxResults) return;
    }
  }

  backtrack(0);

  results.sort((a, b) => {
    if (sortBy === "days_off_asc") return a.daysOff.length - b.daysOff.length;
    if (sortBy === "study_days_asc") return a.studyDays.length - b.studyDays.length;
    if (sortBy === "study_days_desc") return b.studyDays.length - a.studyDays.length;
    return b.daysOff.length - a.daysOff.length || a.studyDays.length - b.studyDays.length;
  });

  return results;
}
