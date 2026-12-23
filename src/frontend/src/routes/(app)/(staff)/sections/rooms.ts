import { overlaps } from "../../register/registration";
import type { Schemas } from "../staff";
import type { Meeting, Setup } from "./setup";
import { byRoom } from "./classrooms/classrooms";

type Room = Schemas["CatalogClassroom"];
type Booking = Pick<Schemas["Section"], "id" | "section_code" | "publication_status"> & {
  term: { id: string };
  course: { code: string };
  schedules: Pick<
    Schemas["Schedule"],
    "classroom" | "day_of_week" | "start_period" | "end_period"
  >[];
};

// Match SectionSetup.checkReferences. The server rechecks the booking under a term lock.
export function roomOptions(
  rooms: Room[],
  sections: Booking[],
  draft: Setup,
  meeting: Meeting,
  editing?: string,
) {
  // A section cannot meet twice at once, even in different rooms.
  const conflict = draft.schedules.find((other) => other !== meeting && overlaps(meeting, other));
  const booked = new Map<string, string>();
  if (draft.publication_status !== "CLOSED") {
    for (const s of sections) {
      if (s.id === editing || s.term.id !== draft.term_id || s.publication_status === "CLOSED")
        continue;
      for (const other of s.schedules) {
        if (overlaps(meeting, other))
          booked.set(other.classroom.id, s.course.code + " · " + s.section_code);
      }
    }
  }

  const options = rooms.map((room) => {
    let reason = "";
    if (meeting.session_type === "PRACTICE" && room.room_type !== "COMPUTER_LAB")
      reason = "Practice requires a computer lab";
    else if (room.room_capacity < draft.capacity) reason = "Too few seats";
    else if (booked.has(room.id)) reason = "Booked by " + booked.get(room.id);
    return { room, reason };
  });
  // Preserve labs for practice when a suitable regular room exists.
  const available = options
    .filter((o) => !conflict && !o.reason)
    .sort(
      (a, b) =>
        Number(a.room.room_type === "COMPUTER_LAB") - Number(b.room.room_type === "COMPUTER_LAB") ||
        a.room.room_capacity - b.room.room_capacity ||
        byRoom(a.room, b.room),
    );
  return {
    conflict,
    options,
    available,
    selected: options.find((o) => o.room.id === meeting.classroom_id),
  };
}
