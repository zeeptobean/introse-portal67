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

export interface SolveResult {
  schedules: GeneratedSchedule[];
  /** True when search stopped at `maxResults`, so ranking covers only the first `maxResults` valid options. */
  truncated: boolean;
  /** True when search stopped early due to the node/time budget before proving no solution exists. */
  timedOut: boolean;
  /** Required days off that already contain an enrolled meeting from `existingTimetable`. */
  conflictedDaysOff: number[];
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
  maxNodes?: number;
  timeBudgetMs?: number;
}

export function normalizeText(value: string): string {
  return value
    .toLowerCase()
    .normalize("NFD")
    .replace(/[\u0300-\u036f]/g, "")
    .replace(/đ/g, "d")
    .trim();
}

export function isSectionRegisterable(section: Section): boolean {
  return (
    section.seats_available > 0 &&
    !section.enrollment_id &&
    section.schedules.length > 0 &&
    (!section.has_lab ||
      (section.schedules.some((s) => s.session_type === "THEORY") &&
        section.schedules.some((s) => s.session_type === "PRACTICE")))
  );
}

/** Stable signature for a section's meetings so refreshes that move a class invalidate stale results. */
export function sectionMeetingSignature(section: Pick<Section, "schedules">): string {
  return section.schedules
    .map(
      (sc) =>
        `${sc.day_of_week}-${sc.start_period}-${sc.end_period}-${sc.session_type}-${sc.classroom.room_code}`,
    )
    .sort()
    .join("|");
}

/** Stable signature for the enrolled timetable so refreshes that change or move enrolled classes invalidate conflict-aware results. */
export function timetableSignature(timetable: TimetableEntry[]): string {
  return timetable
    .map(
      (t) =>
        `${t.section_id}-${t.day_of_week}-${t.start_period}-${t.end_period}-${t.session_type}-${t.classroom.room_code}`,
    )
    .sort()
    .join("|");
}

/**
 * Returns true if any generated option references a section that was removed from the
 * current catalog or whose meeting schedule changed since the search ran.
 */
export function isSolveResultStale(
  result: SolveResult,
  liveSectionsById: Map<string, Section>,
): boolean {
  for (const schedule of result.schedules) {
    for (const s of schedule.sections) {
      const live = liveSectionsById.get(String(s.id));
      if (!live) return true;
      if (sectionMeetingSignature(live) !== sectionMeetingSignature(s)) return true;
    }
  }
  return false;
}

/**
 * Drop course codes and section IDs that are no longer present in `availableGroups`
 * (e.g., after enrolling in a course or refreshing the catalog).
 */
export function reconcileSelections(
  availableGroups: CourseGroup[],
  selectedCourses: Set<string>,
  sectionSelections: Record<string, string[]>,
): { selectedCourses: Set<string>; sectionSelections: Record<string, string[]>; changed: boolean } {
  const byCode = new Map(availableGroups.map((g) => [g.code, g]));
  let changed = false;

  const nextCourses = new Set<string>();
  for (const code of selectedCourses) {
    if (byCode.has(code)) nextCourses.add(code);
    else changed = true;
  }

  const nextSections: Record<string, string[]> = {};
  for (const [code, ids] of Object.entries(sectionSelections)) {
    const group = byCode.get(code);
    if (!group) {
      changed = true;
      continue;
    }
    const validIds = new Set(group.sections.map((s) => String(s.id)));
    const kept = ids.filter((id) => validIds.has(String(id)));
    if (kept.length !== ids.length) changed = true;
    if (kept.length > 0 && kept.length < group.sections.length) {
      nextSections[code] = kept;
    } else if (kept.length === group.sections.length && ids.length !== kept.length) {
      changed = true;
    }
  }

  return { selectedCourses: nextCourses, sectionSelections: nextSections, changed };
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
  maxNodes = 25_000,
  timeBudgetMs = 250,
}: GenerateOptions): SolveResult {
  const requiredOff = new Set(filterDaysOff);
  const enrolledDays = new Set(existingTimetable.map((t) => t.day_of_week));
  const conflictedDaysOff = DAYS.filter((d) => requiredOff.has(d) && enrolledDays.has(d));

  if (!selectedCourseCodes.length || maxResults <= 0) {
    return { schedules: [], truncated: false, timedOut: false, conflictedDaysOff };
  }

  const groupMap = new Map(groups.map((g) => [g.code, g]));

  const pools: Section[][] = [];
  for (const code of selectedCourseCodes) {
    const group = groupMap.get(code);
    if (!group) {
      return { schedules: [], truncated: false, timedOut: false, conflictedDaysOff };
    }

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

    if (!candidates.length) {
      return { schedules: [], truncated: false, timedOut: false, conflictedDaysOff };
    }
    pools.push(candidates);
  }

  // MRV heuristic: explore courses with fewest candidate sections first.
  pools.sort((a, b) => a.length - b.length);

  const schedules: GeneratedSchedule[] = [];
  const chosen: Section[] = [];
  const startedAt = Date.now();
  let nodes = 0;
  let truncated = false;
  let timedOut = false;

  function hasViableFuture(nextIdx: number, candidate: Section): boolean {
    for (let i = nextIdx; i < pools.length; i++) {
      const viable = pools[i].some(
        (other) =>
          !sectionsConflict(candidate, other) &&
          !chosen.some((picked) => sectionsConflict(other, picked)),
      );
      if (!viable) return false;
    }
    return true;
  }

  function backtrack(idx: number) {
    if (truncated || timedOut) return;
    nodes++;
    if (nodes > maxNodes || Date.now() - startedAt > timeBudgetMs) {
      timedOut = true;
      return;
    }
    if (idx === pools.length) {
      const studySet = new Set<number>(enrolledDays);
      let totalCredits = 0;
      for (const s of chosen) {
        totalCredits += s.course.credits;
        for (const sc of s.schedules) studySet.add(sc.day_of_week);
      }
      const studyDays = DAYS.filter((d) => studySet.has(d));
      const daysOff = DAYS.filter((d) => !studySet.has(d));
      schedules.push({
        sections: [...chosen],
        totalCredits,
        studyDays,
        studyDayNames: studyDays.map((d) => DAY_NAMES[d]),
        daysOff,
        daysOffNames: daysOff.map((d) => DAY_NAMES[d]),
      });
      if (schedules.length >= maxResults) {
        truncated = true;
      }
      return;
    }

    for (const candidate of pools[idx]) {
      if (chosen.some((picked) => sectionsConflict(candidate, picked))) continue;
      if (!hasViableFuture(idx + 1, candidate)) continue;
      chosen.push(candidate);
      backtrack(idx + 1);
      chosen.pop();
      if (truncated || timedOut) return;
    }
  }

  backtrack(0);

  schedules.sort((a, b) => {
    if (sortBy === "days_off_asc") return a.daysOff.length - b.daysOff.length;
    if (sortBy === "study_days_asc") return a.studyDays.length - b.studyDays.length;
    if (sortBy === "study_days_desc") return b.studyDays.length - a.studyDays.length;
    return b.daysOff.length - a.daysOff.length || a.studyDays.length - b.studyDays.length;
  });

  return { schedules, truncated, timedOut, conflictedDaysOff };
}
