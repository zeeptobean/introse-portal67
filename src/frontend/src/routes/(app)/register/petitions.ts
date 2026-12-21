import type { components } from "#lib/api";
import type { Section } from "./registration";
export type Petition = components["schemas"]["CrossRegistrationPetition"];

type Offering = Pick<Section, "id" | "program_track" | "is_cross_enrollment_allowed">;
export function accessFor(section: Offering, petitions: Petition[] | undefined) {
  if (section.program_track === "PROJECT_BASED") return "DIRECT";
  if (section.program_track !== "STANDARD" || !section.is_cross_enrollment_allowed)
    return "RESTRICTED";
  if (!petitions) return "UNKNOWN";
  return petitions.find((p) => p.section_id === section.id)?.status ?? "PREPARE";
}
export function canRegister(section: Offering, petitions: Petition[] | undefined) {
  const access = accessFor(section, petitions);
  return access === "DIRECT" || access === "APPROVED";
}
