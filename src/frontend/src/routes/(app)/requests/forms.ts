import { shiftDay } from "#lib/academics/calendar";
import type { RequestTypeCode, StudentRequest } from "#lib/requests";
import type { operations } from "#lib/api";
export type Templates =
  operations["listRequestTypes"]["responses"][200]["content"]["application/json"];
const certificate = [
  "certificate_type",
  "issuing_organisation",
  "certificate_number",
  "score_or_result",
  "issue_date",
  "expiry_date",
];
const layouts: Record<RequestTypeCode, string[]> = {
  ENROLLMENT_VERIFICATION: ["language", "copies", "collect_from"],
  MILITARY_POSTPONEMENT: ["local_authority", "registered_address", "copies", "collect_from"],
  BANK_LOAN_CONFIRMATION: ["bank", "loan_purpose", "copies", "collect_from"],
  VISA_SUPPORT_LETTER: ["destination_country", "travel_dates", "language", "collect_from"],
  INTRODUCTION_LETTER: ["organisation", "addressed_to", "copies"],
  ACHIEVEMENT_CONFIRMATION: ["achievement", "date", "issued_by", "copies"],
  TRAINING_POINT_CONFIRMATION: ["semester", "language", "copies"],
  HEALTH_INSURANCE_CONFIRMATION: ["coverage_year", "copies", "collect_from"],
  OFFICIAL_TRANSCRIPT: ["transcript_type", "language", "grade_scale", "copies"],
  ENGLISH_CERTIFICATE: certificate,
  IT_CERTIFICATE: certificate,
  TUITION_EXTENSION: ["semester", "amount_vnd", "requested_date"],
  EXAM_POSTPONEMENT: ["exam", "exam_date", "reason_category", "contact_phone"],
  OTHER: ["receiving_office", "subject", "copies"],
};
const requiredFiles: Partial<Record<RequestTypeCode, string>> = {
  BANK_LOAN_CONFIRMATION: "Bank form",
  VISA_SUPPORT_LETTER: "Invitation letter",
  ACHIEVEMENT_CONFIRMATION: "Award evidence",
  ENGLISH_CERTIFICATE: "Certificate scan",
  IT_CERTIFICATE: "Certificate scan",
  TUITION_EXTENSION: "Supporting evidence",
  EXAM_POSTPONEMENT: "Medical or emergency evidence",
};
export function formFor(code: RequestTypeCode, templates: Templates = []) {
  const policy = templates.find((t) => t.code === code)?.required_evidence;
  const required = policy?.fields ?? [];
  const names = [...new Set([...layouts[code], ...required])].filter((name) => name.trim() !== "");
  return {
    attachment: requiredFiles[code] ?? (policy?.attachment ? "Evidence" : ""),
    fields: names.map((name) => {
      let type = "text";
      if (name === "date" || name.endsWith("_date")) type = "date";
      if (["amount_vnd", "copies", "coverage_year"].includes(name)) type = "number";
      if (name === "contact_phone") type = "tel";
      const label = name === "amount_vnd" ? "Amount to extend (VND)" : name.replaceAll("_", " ");
      return {
        name,
        type,
        label: label[0].toUpperCase() + label.slice(1),
        required: required.includes(name) || !["expiry_date", "copies"].includes(name),
      };
    }),
  };
}
export function minimumExpiry(issue: string | number | undefined) {
  if (
    typeof issue !== "string" ||
    !/^\d{4}-\d{2}-\d{2}$/.test(issue) ||
    !Number.isFinite(Date.parse(issue)) ||
    new Date(issue).toISOString().slice(0, 10) !== issue
  )
    return;
  return shiftDay(issue, 1);
}
export function cleanFields(values: Record<string, string | number | undefined>) {
  return Object.fromEntries(
    Object.entries(values)
      .map(([k, v]) => [k, String(v ?? "").trim()])
      .filter(([, v]) => v),
  );
}
export function isCertificate(code: RequestTypeCode) {
  return code === "ENGLISH_CERTIFICATE" || code === "IT_CERTIFICATE";
}
export function requiresPickup(code: RequestTypeCode) {
  return (
    !isCertificate(code) && !["TUITION_EXTENSION", "EXAM_POSTPONEMENT", "OTHER"].includes(code)
  );
}
export function decisionLabel(code: RequestTypeCode, status: StudentRequest["status"]) {
  if (!requiresPickup(code) && !isCertificate(code)) return "";
  if (status === "APPROVED")
    return isCertificate(code) ? "Verify and record" : "Approve and schedule pickup";
  if (status === "COMPLETED")
    return isCertificate(code) ? "Complete verification" : "Record collection";
  return "";
}
export function pickupStatus(
  r: Pick<StudentRequest, "pickup_date" | "status" | "request_type_code">,
  today: string,
) {
  if (isCertificate(r.request_type_code) && ["APPROVED", "COMPLETED"].includes(r.status))
    return "Verified";
  if (r.status !== "APPROVED" || !r.pickup_date) return "";
  return r.pickup_date <= today
    ? "Ready for pickup · " + r.pickup_date
    : "Pickup scheduled · " + r.pickup_date;
}
