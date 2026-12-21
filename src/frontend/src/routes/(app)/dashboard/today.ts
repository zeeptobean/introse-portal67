import type { components } from "#lib/api";
import { campusZone, dateKey } from "#lib/academics/calendar";
import type { TimetableEntry } from "../register/registration";
import type { StudentRequest } from "#lib/requests";

// Period boundaries from db/services/00016_section_schedules.sql, in campus time.
const periods = [
  ["07:30", "08:20"],
  ["08:20", "09:10"],
  ["09:10", "10:00"],
  ["10:00", "10:50"],
  ["10:50", "11:40"],
  ["13:30", "14:20"],
  ["14:20", "15:10"],
  ["15:10", "16:00"],
  ["16:00", "16:50"],
  ["16:50", "17:40"],
  ["17:50", "18:40"],
  ["18:40", "19:30"],
];
const clock = new Intl.DateTimeFormat("en-GB", {
  timeZone: campusZone,
  hour: "2-digit",
  minute: "2-digit",
});
export const longDate = new Intl.DateTimeFormat("en-GB", {
  timeZone: campusZone,
  dateStyle: "full",
});

export function dailyClasses<
  T extends Pick<TimetableEntry, "day_of_week" | "start_period" | "end_period"> & {
    term: { starts_on: string; ends_on: string };
  },
>(entries: T[], now: Date) {
  const date = dateKey(now);
  const weekday = (new Date(date).getUTCDay() || 7) + 1;
  const time = clock.format(now);
  let upcoming = true;
  return entries
    .filter((e) => e.day_of_week === weekday && e.term.starts_on <= date && date <= e.term.ends_on)
    .sort((a, b) => a.start_period - b.start_period)
    .map((entry) => {
      const start = periods[entry.start_period - 1][0];
      const end = periods[entry.end_period - 1][1];
      let status = "";
      if (time >= end) status = "Finished";
      else if (time >= start) status = "In class";
      else if (upcoming) {
        status = "Up next";
        upcoming = false;
      }
      return { entry, start, end, status };
    });
}

export function pendingRequests<T extends Pick<StudentRequest, "status" | "updated_at">>(
  rows: T[],
) {
  return rows
    .filter((r) => ["REQUIRES_INFORMATION", "UNDER_REVIEW", "SUBMITTED"].includes(r.status))
    .sort(
      (a, b) =>
        Number(b.status === "REQUIRES_INFORMATION") - Number(a.status === "REQUIRES_INFORMATION") ||
        Date.parse(b.updated_at) - Date.parse(a.updated_at),
    );
}

type Window = components["schemas"]["RegistrationWindow"];
type Exam = components["schemas"]["ExamEntry"];
export function openWindows(windows: Window[], now: Date) {
  return windows.filter(
    (w) =>
      w.status === "OPEN" &&
      Date.parse(w.opens_at) <= now.getTime() &&
      Math.max(Date.parse(w.closes_at), Date.parse(w.drop_deadline)) > now.getTime(),
  );
}
export function upcoming(windows: Window[], exams: Exam[], now: Date) {
  const events = exams.map((e) => ({
    at: e.starts_at,
    name: e.course_code + " · " + e.label + " · " + (e.room || "Room pending"),
    href: "/exams",
  }));
  for (const w of windows) {
    if (w.status === "SCHEDULED" || w.status === "OPEN")
      events.push({ at: w.opens_at, name: "Registration opens", href: "/register" });
    if (w.status === "OPEN") {
      events.push({ at: w.closes_at, name: "Registration closes", href: "/register" });
      if (w.drop_deadline !== w.closes_at)
        events.push({ at: w.drop_deadline, name: "Drop deadline", href: "/register" });
    }
  }
  return events
    .filter((e) => Date.parse(e.at) > now.getTime())
    .sort((a, b) => Date.parse(a.at) - Date.parse(b.at))
    .slice(0, 4);
}
