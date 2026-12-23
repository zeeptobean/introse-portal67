import { expect, it } from "vite-plus/test";
import { roomOptions } from "./rooms";
import { meeting, meetingsForCourse, newSection } from "./setup";
import type { Schemas } from "../staff";

const room: Schemas["CatalogClassroom"] = {
  id: "1",
  room_code: "E101",
  building: "E",
  campus: "CS1_NV_CU",
  room_capacity: 50,
  room_type: "THEORY",
};
const small = { ...room, id: "2", room_code: "E102", room_capacity: 30 };
const lab = { ...room, id: "3", room_code: "Lab", room_type: "COMPUTER_LAB", room_capacity: 40 };
const rooms = [lab, small, room];
const booking = {
  id: "8",
  term: { id: "1" },
  course: { code: "CSC1" },
  section_code: "02",
  schedules: [{ classroom: room, day_of_week: 2, start_period: 3, end_period: 5 }],
};

it("suggests the smallest fitting regular classroom before using a computer lab", () => {
  const draft = newSection("1");
  const options = roomOptions(rooms, [], draft, draft.schedules[0]);
  expect(options.available.map((o) => o.room.id)).toEqual(["1", "3"]);
  expect(options.options.find((o) => o.room.id === "2")?.reason).toMatch(/seats/);
  draft.capacity = 30;
  expect(roomOptions(rooms, [], draft, draft.schedules[0]).available[0].room).toBe(small);
});

it("only suggests fitting labs for practice", () => {
  const draft = newSection("1");
  const practice = meeting("PRACTICE");
  expect(roomOptions(rooms, [], draft, practice).available.map((o) => o.room)).toEqual([lab]);
  draft.capacity = 41;
  expect(roomOptions(rooms, [], draft, practice).available).toHaveLength(0);
});

it("excludes the edited section, other semesters, other days and closed bookings", () => {
  const draft = newSection("1");
  const m = { ...draft.schedules[0], classroom_id: room.id };
  const check = (id?: string) =>
    roomOptions(rooms, [{ ...booking, publication_status: "DRAFT" }], draft, m, id).selected
      ?.reason;
  expect(check()).toContain("CSC1 · 02");
  expect(check("8")).toBe("");
  expect(
    roomOptions(rooms, [{ ...booking, publication_status: "CLOSED" }], draft, m).selected?.reason,
  ).toBe("");
  m.end_period = 2;
  expect(check()).toBe("");
  m.end_period = 3;
  m.day_of_week = 3;
  expect(check()).toBe("");
  m.day_of_week = 2;
  draft.term_id = "2";
  expect(check()).toBe("");
  draft.term_id = "1";
  draft.publication_status = "CLOSED";
  expect(check()).toBe("");
});

it("creates both meetings for a lab course and keeps existing theory assignments when switching format", () => {
  const draft = newSection("1", {
    id: "9",
    code: "CSC1",
    name: "Software",
    credits: 4,
    kind: "course",
    has_lab: true,
  });
  expect(draft.course_id).toBe("9");
  expect(draft.schedules.map((m) => m.session_type)).toEqual(["THEORY", "PRACTICE"]);
  draft.schedules[0].classroom_id = room.id;
  expect(meetingsForCourse(draft.schedules, true)).toHaveLength(2);
  expect(meetingsForCourse(draft.schedules, false)).toEqual([draft.schedules[0]]);
  expect(meetingsForCourse([], true)).toHaveLength(2);
});
