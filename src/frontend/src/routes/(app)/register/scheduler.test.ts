import { expect, it } from "vite-plus/test";
import {
  generateSchedules,
  isSectionRegisterable,
  isSolveResultStale,
  normalizeText,
  reconcileSelections,
  timetableSignature,
} from "./scheduler";
import type { CourseGroup, Section, TimetableEntry } from "./registration";

function makeSection(
  id: string,
  code: string,
  sectionCode: string,
  credits: number,
  meetings: { day: number; start: number; end: number }[],
  seatsAvailable = 20,
): Section {
  return {
    id,
    section_code: sectionCode,
    capacity: 40,
    seats_available: seatsAvailable,
    course: { id: code, code, name: `Course ${code}`, credits, kind: "course" },
    lecturer: { id: "1", full_name: "Dr. Demo" },
    schedules: meetings.map((m, i) => ({
      id: `${id}-${i}`,
      session_type: "THEORY",
      day_of_week: m.day,
      start_period: m.start,
      end_period: m.end,
      classroom: { id: "1", room_code: "F102", building: "F", campus: "CS1_NV_CU" },
    })),
  } as unknown as Section;
}

function makeGroup(code: string, sections: Section[]): CourseGroup {
  return {
    key: code,
    code,
    name: `Course ${code}`,
    credits: sections[0].course.credits,
    kind: "course",
    sections,
    practice: [],
    seatsAvailable: sections.reduce((sum, s) => sum + s.seats_available, 0),
    capacity: sections.reduce((sum, s) => sum + s.capacity, 0),
    registered: false,
  };
}

it("normalizes Vietnamese accents for search", () => {
  expect(normalizeText("Cấu trúc dữ liệu & Giải thuật")).toBe("cau truc du lieu & giai thuat");
  expect(normalizeText("Đồ án phần mềm")).toBe("do an phan mem");
});

it("generates only non-overlapping schedule combinations", () => {
  const a1 = makeSection("a1", "CSC10001", "01", 4, [{ day: 2, start: 1, end: 5 }]);
  const a2 = makeSection("a2", "CSC10001", "02", 4, [{ day: 3, start: 1, end: 5 }]);
  const b1 = makeSection("b1", "CSC10002", "01", 4, [{ day: 2, start: 3, end: 5 }]);
  const b2 = makeSection("b2", "CSC10002", "02", 4, [{ day: 4, start: 1, end: 5 }]);

  const res = generateSchedules({
    groups: [makeGroup("CSC10001", [a1, a2]), makeGroup("CSC10002", [b1, b2])],
    selectedCourseCodes: ["CSC10001", "CSC10002"],
  });

  expect(res.schedules).toHaveLength(3);
  expect(res.truncated).toBe(false);
  expect(res.timedOut).toBe(false);
  expect(res.schedules.some((r) => r.sections.includes(a1) && r.sections.includes(b1))).toBe(false);
});

it("excludes candidates conflicting with enrolled classes and flags conflicted days off", () => {
  const a1 = makeSection("a1", "CSC10001", "01", 4, [{ day: 2, start: 1, end: 4 }]);
  const a2 = makeSection("a2", "CSC10001", "02", 4, [{ day: 5, start: 1, end: 4 }]);
  const enrolled = [{ day_of_week: 2, start_period: 3, end_period: 5 }] as TimetableEntry[];

  const res = generateSchedules({
    groups: [makeGroup("CSC10001", [a1, a2])],
    selectedCourseCodes: ["CSC10001"],
    existingTimetable: enrolled,
    filterDaysOff: [2],
  });

  expect(res.schedules).toHaveLength(1);
  expect(res.schedules[0].sections[0].id).toBe("a2");
  expect(res.conflictedDaysOff).toEqual([2]);
  // Study days must include Monday (enrolled) + Thursday (a2) = 2 study days, 5 days off.
  expect(res.schedules[0].studyDays).toEqual([2, 5]);
  expect(res.schedules[0].daysOff.length).toBe(5);
});

it("filters required days off and sorts by days off count", () => {
  const a1 = makeSection("a1", "CSC10001", "01", 4, [{ day: 2, start: 1, end: 3 }]);
  const a2 = makeSection("a2", "CSC10001", "02", 4, [{ day: 6, start: 1, end: 3 }]);
  const b1 = makeSection("b1", "CSC10002", "01", 3, [{ day: 2, start: 6, end: 8 }]);
  const b2 = makeSection("b2", "CSC10002", "02", 3, [{ day: 4, start: 1, end: 3 }]);

  const res = generateSchedules({
    groups: [makeGroup("CSC10001", [a1, a2]), makeGroup("CSC10002", [b1, b2])],
    selectedCourseCodes: ["CSC10001", "CSC10002"],
    filterDaysOff: [6],
    sortBy: "days_off_desc",
  });

  expect(res.schedules).toHaveLength(2);
  expect(res.schedules[0].daysOff.length).toBe(6);
  expect(res.schedules[1].daysOff.length).toBe(5);
});

it("flags truncated results when combinations hit maxResults", () => {
  const a1 = makeSection("a1", "CSC10001", "01", 3, [{ day: 2, start: 1, end: 2 }]);
  const a2 = makeSection("a2", "CSC10001", "02", 3, [{ day: 3, start: 1, end: 2 }]);
  const b1 = makeSection("b1", "CSC10002", "01", 3, [{ day: 4, start: 1, end: 2 }]);
  const b2 = makeSection("b2", "CSC10002", "02", 3, [{ day: 5, start: 1, end: 2 }]);

  const res = generateSchedules({
    groups: [makeGroup("CSC10001", [a1, a2]), makeGroup("CSC10002", [b1, b2])],
    selectedCourseCodes: ["CSC10001", "CSC10002"],
    maxResults: 2,
  });

  expect(res.schedules).toHaveLength(2);
  expect(res.truncated).toBe(true);
});

it("reports timedOut when node budget is exceeded", () => {
  const groups = Array.from({ length: 6 }, (_, i) =>
    makeGroup(`C${i}`, [
      makeSection(`c${i}-1`, `C${i}`, "01", 3, [{ day: i + 2, start: 1, end: 2 }]),
      makeSection(`c${i}-2`, `C${i}`, "02", 3, [{ day: i + 2, start: 6, end: 7 }]),
    ]),
  );

  const res = generateSchedules({
    groups,
    selectedCourseCodes: groups.map((g) => g.code),
    maxNodes: 3,
  });

  expect(res.timedOut).toBe(true);
});

it("marks zero-seat, unscheduled, or incomplete lab sections as not registerable", () => {
  const full = makeSection("f1", "CSC10001", "01", 3, [{ day: 2, start: 1, end: 3 }], 0);
  const empty = makeSection("e1", "CSC10001", "02", 3, [], 10);
  const open = makeSection("o1", "CSC10001", "03", 3, [{ day: 2, start: 1, end: 3 }], 5);

  const labTheoryOnly = {
    ...makeSection("l1", "CSC14005", "01", 4, [{ day: 3, start: 1, end: 3 }], 5),
    has_lab: true,
    schedules: [
      {
        id: "l1-0",
        session_type: "THEORY",
        day_of_week: 3,
        start_period: 1,
        end_period: 3,
        classroom: { id: "1", room_code: "F102", building: "F", campus: "CS1_NV_CU" },
      },
    ],
  } as unknown as Section;

  const labPracticeOnly = {
    ...makeSection("l2", "CSC14005", "02", 4, [{ day: 4, start: 1, end: 3 }], 5),
    has_lab: true,
    schedules: [
      {
        id: "l2-0",
        session_type: "PRACTICE",
        day_of_week: 4,
        start_period: 1,
        end_period: 3,
        classroom: { id: "1", room_code: "I.41", building: "I", campus: "CS1_NV_CU" },
      },
    ],
  } as unknown as Section;

  const labComplete = {
    ...makeSection("l3", "CSC14005", "03", 4, [{ day: 5, start: 1, end: 3 }], 5),
    has_lab: true,
    schedules: [
      {
        id: "l3-0",
        session_type: "THEORY",
        day_of_week: 5,
        start_period: 1,
        end_period: 3,
        classroom: { id: "1", room_code: "F102", building: "F", campus: "CS1_NV_CU" },
      },
      {
        id: "l3-1",
        session_type: "PRACTICE",
        day_of_week: 6,
        start_period: 1,
        end_period: 3,
        classroom: { id: "2", room_code: "I.41", building: "I", campus: "CS1_NV_CU" },
      },
    ],
  } as unknown as Section;

  expect(isSectionRegisterable(full)).toBe(false);
  expect(isSectionRegisterable(empty)).toBe(false);
  expect(isSectionRegisterable(open)).toBe(true);
  expect(isSectionRegisterable(labTheoryOnly)).toBe(false);
  expect(isSectionRegisterable(labPracticeOnly)).toBe(false);
  expect(isSectionRegisterable(labComplete)).toBe(true);
});

it("reconciles selected courses and section IDs after enrolling in course A", () => {
  const b1 = makeSection("b1", "CSC10002", "01", 3, [{ day: 4, start: 1, end: 3 }]);
  const b2 = makeSection("b2", "CSC10002", "02", 3, [{ day: 5, start: 1, end: 3 }]);
  const remaining = [makeGroup("CSC10002", [b1, b2])];

  const reconciled = reconcileSelections(remaining, new Set(["CSC10001", "CSC10002"]), {
    CSC10001: ["a1"],
    CSC10002: ["b1", "stale"],
  });

  expect(reconciled.changed).toBe(true);
  expect([...reconciled.selectedCourses]).toEqual(["CSC10002"]);
  expect(reconciled.sectionSelections).toEqual({ CSC10002: ["b1"] });

  const solved = generateSchedules({
    groups: remaining,
    selectedCourseCodes: [...reconciled.selectedCourses],
    sectionSelections: reconciled.sectionSelections,
  });
  expect(solved.schedules).toHaveLength(1);
  expect(solved.schedules[0].sections[0].id).toBe("b1");
});

it("marks solve results stale when a generated section is removed from the catalog", () => {
  const b1 = makeSection("b1", "CSC10002", "01", 3, [{ day: 2, start: 1, end: 3 }]);
  const b2 = makeSection("b2", "CSC10002", "02", 3, [{ day: 4, start: 1, end: 3 }]);
  const res = generateSchedules({
    groups: [makeGroup("CSC10002", [b1, b2])],
    selectedCourseCodes: ["CSC10002"],
  });

  // Catalog refreshes with only B2 (B1 disappeared).
  const liveMap = new Map<string, Section>([["b2", b2]]);
  expect(isSolveResultStale(res, liveMap)).toBe(true);
  expect(
    isSolveResultStale(
      res,
      new Map([
        ["b1", b1],
        ["b2", b2],
      ]),
    ),
  ).toBe(false);
});

it("marks solve results stale when a generated section moves to another day", () => {
  const b1Mon = makeSection("b1", "CSC10002", "01", 3, [{ day: 2, start: 1, end: 3 }]);
  const res = generateSchedules({
    groups: [makeGroup("CSC10002", [b1Mon])],
    selectedCourseCodes: ["CSC10002"],
  });

  const b1Wed = makeSection("b1", "CSC10002", "01", 3, [{ day: 4, start: 1, end: 3 }]);
  expect(isSolveResultStale(res, new Map([["b1", b1Wed]]))).toBe(true);
});

it("changes timetableSignature when an enrolled class moves to another day", () => {
  const tTue = [
    {
      section_id: "1",
      day_of_week: 3,
      start_period: 1,
      end_period: 3,
      session_type: "THEORY",
      classroom: { room_code: "F102" },
    },
  ] as TimetableEntry[];
  const tMon = [
    {
      section_id: "1",
      day_of_week: 2,
      start_period: 1,
      end_period: 3,
      session_type: "THEORY",
      classroom: { room_code: "F102" },
    },
  ] as TimetableEntry[];

  expect(timetableSignature(tTue)).not.toBe(timetableSignature(tMon));
  expect(timetableSignature(tTue)).toBe(timetableSignature([...tTue]));
});
