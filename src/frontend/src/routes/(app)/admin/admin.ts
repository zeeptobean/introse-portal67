import type { components } from "#lib/api";
import { apiErrorMessage } from "#lib/util";

type Schemas = components["schemas"];
export type Account = Schemas["AccountSummary"];
export type Role = Schemas["Role"];
export type Profile = Schemas["AdminProfile"];
export type Settings = Schemas["SecuritySettings"];
export type Rule = Schemas["ActiveRestriction"];
export type AuditEvent = Schemas["AuditEvent"];

export const roles: Record<Role, string> = {
  STUDENT: "Student",
  LECTURER: "Lecturer",
  ACADEMIC_STAFF: "Academic Affairs",
  AFFAIRS_STAFF: "Student Affairs",
  SYSTEM_ADMIN: "System administrator",
};
export const services: Record<Rule["service"], string> = {
  academic: "Academic catalog",
  registration: "Registration",
  grades: "Grades",
  affairs: "Student affairs",
  notification: "Notifications",
  identity: "Staff directory",
};
export const panel = "rounded-lg border border-slate-300 bg-white";
export const heading = "text-[26px] font-semibold tracking-tight";
export const caption = "mt-1 text-slate-600";
export const warning = "rounded-lg border border-amber-200 bg-amber-50 p-3 text-amber-950";

export function accountProfile(
  name: string,
  email: string,
  role: Role,
  track: Profile["program_track"],
  cohort: number | undefined,
): Profile {
  const profile = { full_name: name.trim(), email: email.trim(), role };
  if (!profile.full_name) throw new Error("Enter a full name.");
  if (role !== "STUDENT") return profile;
  if (!track || !cohort || !Number.isInteger(cohort) || cohort < 2000 || cohort > 2100)
    throw new Error("Choose a study track and a cohort year between 2000 and 2100.");
  return { ...profile, program_track: track, cohort };
}

export function checkPassword(password: string, confirmation: string, settings: Settings) {
  if (
    // Match the Go service's count of Unicode code points after trimming.
    Array.from(password.trim()).length < settings.min_password_length ||
    new TextEncoder().encode(password).length > 1024
  )
    throw new Error(
      "Use at least " + settings.min_password_length + " characters and at most 1024 bytes.",
    );
  if (settings.require_digit && !/\p{Nd}/u.test(password))
    throw new Error("Include at least one digit.");
  if (password !== confirmation) throw new Error("The two passwords do not match.");
}

// The generated path and query types require numbers. Never round a database ID.
export function numericId(id: string) {
  if (!/^[1-9]\d*$/.test(id) || !Number.isSafeInteger(Number(id)))
    throw new Error("Enter a valid positive numeric ID.");
  return Number(id);
}

export function checkWrite({ response, error }: { response: Response; error?: unknown }) {
  if (!response.ok)
    throw new Error(
      apiErrorMessage(
        error,
        "The change could not be saved. Check your permissions and try again.",
      ),
    );
}
