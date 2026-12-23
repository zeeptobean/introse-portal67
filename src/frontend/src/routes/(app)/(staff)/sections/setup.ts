import type { Schemas } from "../staff";
export type Setup = Schemas["SectionSetup"];
export type Meeting = Setup["schedules"][number];
export function meeting(session_type: Meeting["session_type"]): Meeting {
  return {
    session_type,
    classroom_id: "",
    day_of_week: session_type === "THEORY" ? 2 : 3,
    start_period: 1,
    end_period: 3,
  };
}
export function meetingsForCourse(schedules: Meeting[], practice: boolean) {
  const meetings = schedules.filter((m) => practice || m.session_type === "THEORY");
  if (!meetings.some((m) => m.session_type === "THEORY")) meetings.unshift(meeting("THEORY"));
  if (practice && !meetings.some((m) => m.session_type === "PRACTICE"))
    meetings.push(meeting("PRACTICE"));
  return meetings;
}

export function newSection(term_id: string, course?: Schemas["CatalogCourse"]): Setup {
  return {
    term_id,
    course_id: course?.id ?? "",
    section_code: "",
    capacity: 40,
    program_track: "STANDARD",
    cohort_year: null,
    is_cross_enrollment_allowed: false,
    publication_status: "PUBLISHED",
    lecturers: [{ lecturer_id: "", role: "PRIMARY" }],
    schedules: meetingsForCourse([], course?.has_lab ?? false),
  };
}
export function fromSection(s: Schemas["Section"], staff: Schemas["SectionLecturer"][]): Setup {
  return {
    term_id: s.term.id,
    course_id: s.course.id,
    section_code: s.section_code,
    capacity: s.capacity,
    program_track: s.program_track ?? "STANDARD",
    cohort_year: s.cohort_year ?? null,
    publication_status: s.publication_status ?? "PUBLISHED",
    is_cross_enrollment_allowed: s.is_cross_enrollment_allowed ?? false,
    lecturers: staff.map((a) => ({ lecturer_id: a.id, role: a.role })),
    schedules: s.schedules.map(
      ({ classroom, session_type, day_of_week, start_period, end_period }) => ({
        classroom_id: classroom.id,
        session_type,
        day_of_week,
        start_period,
        end_period,
      }),
    ),
  };
}
export function validate(setup: Setup, lab: boolean, rooms: Schemas["CatalogClassroom"][]) {
  if (!setup.section_code.trim()) return "Enter a section code.";
  if (setup.section_code.trim().length > 30) return "Use up to 30 characters for the section code.";
  if (!Number.isInteger(setup.capacity) || setup.capacity < 1 || setup.capacity > 2147483647)
    return "Enter a positive whole number for capacity.";
  if (
    setup.cohort_year != null &&
    (!Number.isInteger(setup.cohort_year) || setup.cohort_year < 2000 || setup.cohort_year > 2100)
  )
    return "Choose a cohort year from 2000 to 2100 or leave it blank.";
  if (setup.lecturers.filter((l) => l.role === "PRIMARY").length !== 1)
    return "Choose exactly one primary lecturer.";
  const ids = setup.lecturers.map((l) => l.lecturer_id);
  if (ids.some((id) => !/^\d+$/.test(id) || id.startsWith("0")))
    return "Select an active lecturer for each teaching role.";
  if (new Set(ids).size !== ids.length) return "Each lecturer can be assigned only once.";
  if (!setup.schedules.some((m) => m.session_type === "THEORY"))
    return "Add at least one theory meeting.";
  if (lab !== setup.schedules.some((m) => m.session_type === "PRACTICE"))
    return lab
      ? "Add a practice meeting for this lab course."
      : "This course only has theory meetings.";
  const occupied = new Set<string>();
  for (const m of setup.schedules) {
    if (!Number.isInteger(m.day_of_week) || m.day_of_week < 2 || m.day_of_week > 8)
      return "Choose a meeting day.";
    if (![m.start_period, m.end_period].every((p) => Number.isInteger(p) && p >= 1 && p <= 12))
      return "Choose whole periods from 1 to 12.";
    if (m.end_period < m.start_period) return "The last period cannot precede the first.";
    for (let period = m.start_period; period <= m.end_period; period++) {
      const key = m.day_of_week + "/" + period;
      if (occupied.has(key)) return "Meetings in the same section cannot overlap.";
      occupied.add(key);
    }
  }
  for (const m of setup.schedules) {
    const room = rooms.find((r) => r.id === m.classroom_id);
    if (!room) return "Choose a room for every meeting.";
    if (m.session_type === "PRACTICE" && room.room_type !== "COMPUTER_LAB")
      return "Practice meetings require a computer lab.";
    if (room.room_capacity < setup.capacity)
      return (
        room.room_code +
        " has only " +
        room.room_capacity +
        " seats. Choose a larger room or reduce capacity."
      );
  }
  return "";
}

type Lecturer = Schemas["CatalogLecturer"];

// An institutional ID can itself be numeric. Prefer the identifier shown on the
// account, and accept a record number only when it cannot identify someone else.
export function findLecturer(people: Lecturer[], text: string) {
  const key = text.trim().toUpperCase();
  if (!key) return;
  const byIdentifier = people.find((p) => p.institutional_id.toUpperCase() === key);
  if (byIdentifier) return byIdentifier;
  const matches = people.filter((p) => p.full_name.toUpperCase() === key || p.id === key);
  return matches.length === 1 ? matches[0] : undefined;
}
