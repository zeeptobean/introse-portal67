import { expect, it } from "vite-plus/test";
import { generateSchedules, normalizeText } from "./scheduler";
import type { CourseGroup, Section, TimetableEntry } from "./registration";

function makeSection(
  id: string,
  code: string,
  sectionCode: string,
  credits: number,
  meetings: { day: number; start: number; end: number }[],
): Section {
  return {
    id,
    section_code: sectionCode,
    capacity: 40,
    seats_available: 20,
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
    seatsAvailable: 40,
    capacity: 80,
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
  const b1 = makeSection("b1", "CSC10002", "01", 4, [{ day: 2, start: 3, end: 5 }]); // clashes with a1
  const b2 = makeSection("b2", "CSC10002", "02", 4, [{ day: 4, start: 1, end: 5 }]);

  const results = generateSchedules({
    groups: [makeGroup("CSC10001", [a1, a2]), makeGroup("CSC10002", [b1, b2])],
    selectedCourseCodes: ["CSC10001", "CSC10002"],
  });

  expect(results).toHaveLength(3);
  expect(results.some((r) => r.sections.includes(a1) && r.sections.includes(b1))).toBe(false);
});

it("excludes candidates that conflict with already-enrolled timetable entries", () => {
  const a1 = makeSection("a1", "CSC10001", "01", 4, [{ day: 2, start: 1, end: 4 }]);
  const a2 = makeSection("a2", "CSC10001", "02", 4, [{ day: 5, start: 1, end: 4 }]);
  const enrolled = [{ day_of_week: 2, start_period: 3, end_period: 5 }] as TimetableEntry[];

  const results = generateSchedules({
    groups: [makeGroup("CSC10001", [a1, a2])],
    selectedCourseCodes: ["CSC10001"],
    existingTimetable: enrolled,
  });

  expect(results).toHaveLength(1);
  expect(results[0].sections[0].id).toBe("a2");
});

it("filters required days off and sorts by days off count", () => {
  const a1 = makeSection("a1", "CSC10001", "01", 4, [{ day: 2, start: 1, end: 3 }]);
  const a2 = makeSection("a2", "CSC10001", "02", 4, [{ day: 6, start: 1, end: 3 }]);
  const b1 = makeSection("b1", "CSC10002", "01", 3, [{ day: 2, start: 6, end: 8 }]);
  const b2 = makeSection("b2", "CSC10002", "02", 3, [{ day: 4, start: 1, end: 3 }]);

  const withoutFri = generateSchedules({
    groups: [makeGroup("CSC10001", [a1, a2]), makeGroup("CSC10002", [b1, b2])],
    selectedCourseCodes: ["CSC10001", "CSC10002"],
    filterDaysOff: [6],
    sortBy: "days_off_desc",
  });

  expect(withoutFri).toHaveLength(2);
  // a1 + b1 shares Monday (6 days off) and must rank before a1 + b2 (5 days off).
  expect(withoutFri[0].daysOff.length).toBe(6);
  expect(withoutFri[1].daysOff.length).toBe(5);
});
