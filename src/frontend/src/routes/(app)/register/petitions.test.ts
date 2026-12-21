import { expect, it } from "vite-plus/test";
import { accessFor, canRegister, type Petition } from "./petitions";
const offered = {
  id: "9007199254740993",
  program_track: "STANDARD",
  is_cross_enrollment_allowed: true,
} as const;
const approved: Petition = {
  student_id: "10",
  section_id: offered.id,
  status: "APPROVED",
  purpose: "Capstone",
  submitted_at: "2026-10-20T12:00:00Z",
};
it("keeps native offerings open when the petition lookup fails", () => {
  expect(canRegister({ ...offered, program_track: "PROJECT_BASED" }, undefined)).toBe(true);
  expect(accessFor(offered, undefined)).toBe("UNKNOWN");
  expect(canRegister(offered, undefined)).toBe(false);
});
it("requires approval for the exact eligible section", () => {
  expect(accessFor(offered, [])).toBe("PREPARE");
  expect(canRegister(offered, [{ ...approved, section_id: "9007199254740992" }])).toBe(false);
  expect(canRegister(offered, [{ ...approved, status: "SUBMITTED" }])).toBe(false);
  expect(canRegister(offered, [{ ...approved, status: "REJECTED" }])).toBe(false);
  expect(canRegister({ ...offered, is_cross_enrollment_allowed: false }, [approved])).toBe(false);
  expect(canRegister(offered, [approved])).toBe(true);
});
