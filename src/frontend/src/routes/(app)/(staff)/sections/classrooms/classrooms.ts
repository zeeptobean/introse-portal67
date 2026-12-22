import type { Schemas } from "../../staff";
type Room = Pick<Schemas["CatalogClassroom"], "campus" | "room_code">;

export const ROOM_TYPES: Record<string, string> = {
  THEORY: "Theory room",
  COMPUTER_LAB: "Computer lab",
  HALL: "Hall",
};
export function byRoom(a: Room, b: Room) {
  return a.campus.localeCompare(b.campus) || a.room_code.localeCompare(b.room_code);
}
