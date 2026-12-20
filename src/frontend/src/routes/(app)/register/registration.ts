import type { components } from "#lib/api";

export type Section = components["schemas"]["Section"];
export type Enrollment = components["schemas"]["Enrollment"];
export type TimetableEntry = components["schemas"]["TimetableEntry"];
export type PlannerDraft = components["schemas"]["PlannerDraft"];
export type Term = components["schemas"]["Term"];
export type Schedule = components["schemas"]["Schedule"];
export type CourseKind = components["schemas"]["CourseKind"];

export const DAYS = [2, 3, 4, 5, 6, 7, 8];
export const PERIODS = Array.from({ length: 12 }, (_, i) => i + 1);

export const DAY_NAMES: Record<number, string> = {
  2: "Mon",
  3: "Tue",
  4: "Wed",
  5: "Thu",
  6: "Fri",
  7: "Sat",
  8: "Sun",
};

export const CAMPUS_LABELS: Record<string, string> = {
  CS1_NV_CU: "CS1 — Nguyễn Văn Cừ",
  CS2_LINH_TRUNG: "CS2 — Linh Trung",
};

const CAMPUS_SHORT: Record<string, string> = {
  CS1_NV_CU: "CS1",
  CS2_LINH_TRUNG: "Linh Trung",
};

export function campusShort(campus: string): string {
  return CAMPUS_SHORT[campus] ?? campus;
}

export function cap(s: string): string {
  return s.charAt(0) + s.slice(1).toLowerCase();
}

export interface PeriodRange {
  day_of_week: number;
  start_period: number;
  end_period: number;
}

export function overlaps(a: PeriodRange, b: PeriodRange): boolean {
  return (
    a.day_of_week === b.day_of_week &&
    a.start_period <= b.end_period &&
    b.start_period <= a.end_period
  );
}

export function isPracticeSection(section: Section): boolean {
  return section.schedules.some((s) => s.session_type === "PRACTICE");
}

export function scheduleSummary(section: Section): string {
  return section.schedules
    .map(
      (sc) =>
        `${cap(sc.session_type)} ${section.section_code} · ${DAY_NAMES[sc.day_of_week]} P${sc.start_period}–P${sc.end_period}, ${sc.classroom.room_code}`,
    )
    .join(" / ");
}

export interface CourseGroup {
  key: string;
  code: string;
  name: string;
  credits: number;
  kind: CourseKind;
  sections: Section[];
  theory: Section[];
  practice: Section[];
  seatsAvailable: number;
  capacity: number;
  registered: boolean;
}

export function groupByCourse(sections: Section[]): CourseGroup[] {
  const map = new Map<string, Section[]>();
  for (const s of sections) {
    const key = String(s.course.id);
    map.set(key, [...(map.get(key) ?? []), s]);
  }
  return [...map.values()].map((group) => ({
    key: String(group[0].course.id),
    code: group[0].course.code,
    name: group[0].course.name,
    credits: group[0].course.credits,
    kind: group[0].course.kind,
    sections: group,
    theory: group.filter((s) => !isPracticeSection(s)),
    practice: group.filter(isPracticeSection),
    seatsAvailable: group.reduce((sum, s) => sum + s.seats_available, 0),
    capacity: group.reduce((sum, s) => sum + s.capacity, 0),
    registered: group.every((s) => s.enrollment_id != null),
  }));
}

const PALETTE = [
  "bg-blue-50 border-blue-600 text-blue-900",
  "bg-emerald-50 border-emerald-600 text-emerald-900",
  "bg-violet-50 border-violet-600 text-violet-900",
  "bg-amber-50 border-amber-600 text-amber-900",
  "bg-rose-50 border-rose-600 text-rose-900",
  "bg-cyan-50 border-cyan-600 text-cyan-900",
];

const DOTS = [
  "bg-blue-700",
  "bg-emerald-700",
  "bg-violet-700",
  "bg-amber-700",
  "bg-rose-700",
  "bg-cyan-700",
];

function hash(code: string): number {
  let h = 0;
  for (const ch of code) h = (h * 31 + ch.charCodeAt(0)) | 0;
  return Math.abs(h);
}

export function courseColor(code: string): string {
  return PALETTE[hash(code) % PALETTE.length];
}

export function courseDot(code: string): string {
  return DOTS[hash(code) % DOTS.length];
}

export function sleep(ms: number): Promise<void> {
  return new Promise((resolve) => setTimeout(resolve, ms));
}
