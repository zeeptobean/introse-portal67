import type { components } from "./schema.js";

/** Error body returned by the gateway: `{"error": "<message>"}`. */
export type ApiError = components["schemas"]["Error"];

/**
 * Registration timetable clash: an `error` message plus the clashing
 * meetings in `conflicts`.
 */
export type ScheduleConflictError =
  components["schemas"]["ScheduleConflictError"];

/**
 * Normalizes a failed response into a user-safe message. The gateway's
 * `error` field is documented as safe to show to the user.
 */
export async function apiErrorMessage(response: Response): Promise<string> {
  try {
    const body = (await response.json()) as Partial<ApiError>;
    if (typeof body.error === "string" && body.error.length > 0) {
      return body.error;
    }
  } catch {
    // Non-JSON body; fall through to the status-based message.
  }
  switch (response.status) {
    case 400:
      return "Invalid request.";
    case 401:
      return "not logged in";
    case 403:
      return "permission denied";
    case 404:
      return "Not found.";
    case 429:
      return "too many login attempts; try again later";
    default:
      return "Something went wrong. Please try again.";
  }
}

/** Type guard for the timetable-clash error variant. */
export function isScheduleConflictError(
  body: ApiError | ScheduleConflictError,
): body is ScheduleConflictError {
  return Array.isArray((body as ScheduleConflictError).conflicts);
}