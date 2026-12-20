import type { components } from "#lib/api";

export type StudentRequest = components["schemas"]["StudentRequest"];
export type RequestStatus = components["schemas"]["RequestStatus"];
export type RequestTypeCode = components["schemas"]["RequestType"];
export type RequestAttachment = components["schemas"]["RequestAttachment"];
export type RequestAttachmentInput = components["schemas"]["RequestAttachmentInput"];
export type RequestHistoryEvent = components["schemas"]["RequestEvent"];
export type RequestRevision = components["schemas"]["RequestRevision"];

export const REQUEST_STATUSES = [
  "SUBMITTED",
  "UNDER_REVIEW",
  "REQUIRES_INFORMATION",
  "APPROVED",
  "REJECTED",
  "COMPLETED",
] as const satisfies readonly RequestStatus[];

export const REQUEST_TYPES = [
  "ENROLLMENT_VERIFICATION",
  "MILITARY_POSTPONEMENT",
  "BANK_LOAN_CONFIRMATION",
  "VISA_SUPPORT_LETTER",
  "INTRODUCTION_LETTER",
  "ACHIEVEMENT_CONFIRMATION",
  "TRAINING_POINT_CONFIRMATION",
  "HEALTH_INSURANCE_CONFIRMATION",
  "OFFICIAL_TRANSCRIPT",
  "ENGLISH_CERTIFICATE",
  "IT_CERTIFICATE",
  "TUITION_EXTENSION",
  "EXAM_POSTPONEMENT",
  "OTHER",
] as const satisfies readonly RequestTypeCode[];

export const REQUEST_TYPE_LABELS: Record<RequestTypeCode, string> = {
  ENROLLMENT_VERIFICATION: "Student-status verification",
  MILITARY_POSTPONEMENT: "Military-service postponement",
  BANK_LOAN_CONFIRMATION: "Bank loan confirmation",
  VISA_SUPPORT_LETTER: "Visa support letter",
  INTRODUCTION_LETTER: "Introduction letter",
  ACHIEVEMENT_CONFIRMATION: "Achievement confirmation",
  TRAINING_POINT_CONFIRMATION: "Training point confirmation",
  HEALTH_INSURANCE_CONFIRMATION: "Health insurance confirmation",
  OFFICIAL_TRANSCRIPT: "Official transcript",
  ENGLISH_CERTIFICATE: "English certificate",
  IT_CERTIFICATE: "IT certificate",
  TUITION_EXTENSION: "Tuition extension",
  EXAM_POSTPONEMENT: "Exam postponement",
  OTHER: "Other",
};

export const STATUS_LABELS: Record<RequestStatus, string> = {
  SUBMITTED: "Submitted",
  UNDER_REVIEW: "Under review",
  REQUIRES_INFORMATION: "Requires information",
  APPROVED: "Approved",
  REJECTED: "Rejected",
  COMPLETED: "Completed",
};
