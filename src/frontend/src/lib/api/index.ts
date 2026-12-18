export { api, createApi } from "./client";
export type { ApiClient, ApiClientOptions } from "./client";
export {
  apiErrorMessage,
  isScheduleConflictError,
} from "./errors.js";
export type { ApiError, ScheduleConflictError } from "./errors";

// Re-export the generated schema types for convenience.
export type {
  components,
  paths,
  operations,
  webhooks,
} from "./schema";