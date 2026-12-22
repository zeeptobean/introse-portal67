import { campusInterval } from "#lib/academics/calendar";
import { expect, it } from "vite-plus/test";
import { findLecturer, newSection, meeting, validate } from "./sections/setup";
import { campusTime, dates, keyOf } from "./windows/windows";
import { content, recipient, type Audience } from "./announcements/audience";
import type { Schemas } from "./staff";

const rooms: Schemas["CatalogClassroom"][] = [
  {
    id: "1",
    room_code: "B204",
    room_capacity: 60,
    room_type: "THEORY",
    campus: "CS2_LINH_TRUNG",
    building: "B",
  },
  {
    id: "2",
    room_code: "Lab",
    room_capacity: 40,
    room_type: "COMPUTER_LAB",
    campus: "CS2_LINH_TRUNG",
    building: "C",
  },
];
function fixture() {
  const setup = newSection("3");
  setup.course_id = "4";
  setup.section_code = "24CTT1";
  setup.lecturers[0].lecturer_id = "5";
  setup.schedules[0].classroom_id = "1";
  return setup;
}
it("requires practice exactly for lab offerings", () => {
  const s = fixture();
  expect(validate(s, false, rooms)).toBe("");
  expect(validate(s, true, rooms)).toMatch(/practice/);
  s.schedules.push({ ...meeting("PRACTICE"), classroom_id: "1" });
  expect(validate(s, true, rooms)).toMatch(/computer lab/);
  s.schedules[1].classroom_id = "2";
  expect(validate(s, true, rooms)).toBe("");
  expect(validate(s, false, rooms)).toMatch(/theory/);
  s.capacity = 41;
  expect(validate(s, true, rooms)).toMatch(/40 seats/);
});
it("treats an overlapping period as occupied, but allows consecutive meetings", () => {
  const s = fixture();
  s.schedules.push({ ...s.schedules[0], start_period: 3, end_period: 5 });
  expect(validate(s, false, rooms)).toMatch(/overlap/);
  s.schedules[1].start_period = 4;
  expect(validate(s, false, rooms)).toBe("");
});
it("requires one primary and prevents duplicate lecturer IDs", () => {
  const s = fixture();
  s.lecturers.push({ lecturer_id: "6", role: "PRIMARY" });
  expect(validate(s, false, rooms)).toMatch(/primary/);
  s.lecturers[1].role = "TA";
  expect(validate(s, false, rooms)).toBe("");
  s.lecturers[1].lecturer_id = "5";
  expect(validate(s, false, rooms)).toMatch(/only once/);
});
it("uses Vietnam campus dates across the UTC date boundary", () => {
  const times = dates("2026-11-09T01:00", "2026-11-13T17:00", "");
  expect(times.opens_at).toBe("2026-11-08T18:00:00.000Z");
  expect(campusTime(times.opens_at)).toBe("2026-11-09T01:00");
  expect(times.drop_deadline).toBe(times.closes_at);
});
it("rejects invalid window and drop deadline ordering", () => {
  const a = "2026-11-09T08:00",
    b = "2026-11-09T09:00";
  expect(() => dates(b, a, "")).toThrow(/Closing/);
  expect(() => dates(a, b, "2026-11-09T09:01")).toThrow(/deadline/);
  expect(() => dates(a, b, "2026-11-09T07:59")).toThrow(/deadline/);
});
it("distinguishes registration windows with different scopes", () => {
  const row = { term_id: "12", program_track: "STANDARD", cohort_year: 2024 } as const;
  expect(
    new Set([
      keyOf(row),
      keyOf({ ...row, program_track: "PROJECT_BASED" }),
      keyOf({ ...row, cohort_year: 2025 }),
      keyOf({ ...row, term_id: "13" }),
    ]).size,
  ).toBe(4);
});
const targets: Audience[] = [
  { audience_type: "PROGRAM", id: "8", name: "Computer Science", code: "CS" },
  { audience_type: "FACULTY", id: "8", name: "Information Technology", code: "FIT" },
];
it("previews the exact published audience even when catalog IDs coincide", () => {
  const program = content(" Title ", " Text ", "PROGRAM/8", targets);
  expect(program).toEqual({
    title: "Title",
    body_markdown: "Text",
    audience_type: "PROGRAM",
    program_id: "8",
  });
  expect(recipient(program, targets)).toContain("Computer Science");
  const faculty = content("Title", "Text", "FACULTY/8", targets);
  expect(faculty.faculty_id).toBe("8");
  expect(faculty.program_id).toBeUndefined();
  expect(recipient(faculty, targets)).toContain("Information Technology");
  expect(content("Title", "Text", "GLOBAL", targets)).toEqual({
    title: "Title",
    body_markdown: "Text",
    audience_type: "GLOBAL",
  });
});
it("never falls back to a global announcement for an invalid target", () => {
  expect(() => content("Title", "Text", "", targets)).toThrow(/audience/);
  expect(() => content("Title", "Text", "FACULTY/9", targets)).toThrow(/audience/);
  expect(() => content("Title", "  ", "GLOBAL", targets)).toThrow(/message/);
});

it("resolves unassigned lecturers independently of existing sections", () => {
  const people = [{ id: "12", institutional_id: "NEWFAC", full_name: "New Lecturer" }];
  expect(findLecturer(people, " newfac ")?.id).toBe("12");
  expect(findLecturer(people, "new lecturer")?.id).toBe("12");
  expect(findLecturer(people, "12")?.id).toBe("12");
  expect(findLecturer(people, "NEW")).toBeUndefined();
  expect(findLecturer([], "NEWFAC")).toBeUndefined();
});
it("keeps numeric institutional IDs distinct and requires an ID for duplicate names", () => {
  const people = [
    { id: "12", institutional_id: "GV1", full_name: "Test Name" },
    { id: "14", institutional_id: "12", full_name: "Test Name" },
  ];
  expect(findLecturer(people, "12")?.id).toBe("14");
  expect(findLecturer(people, "GV1")?.id).toBe("12");
  expect(findLecturer(people, "Test Name")).toBeUndefined();
});

it("checks blank and fractional section inputs before compiling the schedule", () => {
  const setup = fixture();
  for (const value of [NaN, 0, 1.5, 13]) {
    setup.schedules[0].start_period = value;
    expect(validate(setup, false, rooms)).toMatch(/periods/);
  }
  expect(validate({ ...fixture(), capacity: 1.5 }, false, rooms)).toMatch(/capacity/);
  expect(validate({ ...fixture(), cohort_year: 1999 }, false, rooms)).toMatch(/cohort/);
  expect(validate({ ...fixture(), cohort_year: null }, false, rooms)).toBe("");
});
it("uses the same campus interval for appeals and registration regardless of browser timezone", () => {
  expect(campusInterval("2026-11-01T00:15", "2026-11-01T01:15")).toEqual({
    opens_at: "2026-10-31T17:15:00.000Z",
    closes_at: "2026-10-31T18:15:00.000Z",
  });
  expect(() => campusInterval("2026-11-01T00:15", "2026-11-01T00:15")).toThrow(/Closing/);
  expect(() => campusInterval("", "2026-11-01T00:15")).toThrow(/Closing/);
});
