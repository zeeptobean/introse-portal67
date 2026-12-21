import type { Schemas } from "../staff";
export type Period = Schemas["RegistrationWindow"];
export const labels = {
  SCHEDULED: "Scheduled",
  OPEN: "Open",
  SUSPENDED: "Suspended",
  CLOSED: "Closed",
};
export function keyOf(row: Pick<Period, "term_id" | "program_track" | "cohort_year">) {
  return [row.term_id, row.program_track, row.cohort_year].join("/");
}
// datetime-local inputs represent campus wall time regardless of the operator's time zone.
export function campusTime(iso: string) {
  return new Date(Date.parse(iso) + 7 * 3600000).toISOString().slice(0, 16);
}
export function dates(opens: string, closes: string, deadline: string) {
  const [start, end, drop] = [opens, closes, deadline || closes].map((s) =>
    Date.parse(s + "+07:00"),
  );
  if (!(start < end)) throw new Error("Closing time must be after opening time.");
  if (!(drop >= start && drop <= end))
    throw new Error("The drop deadline must fall inside the registration period.");
  return {
    opens_at: new Date(start).toISOString(),
    closes_at: new Date(end).toISOString(),
    drop_deadline: new Date(drop).toISOString(),
  };
}
