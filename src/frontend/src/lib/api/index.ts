export { api, createApi } from "./client.js";
export type { ApiClient, ApiClientOptions } from "./client.js";
export {
  apiErrorMessage,
  isScheduleConflictError,
} from "./errors.js";
export type { ApiError, ScheduleConflictError } from "./errors.js";

// Re-export the generated schema types for convenience.
export type {
  components,
  paths,
  operations,
  webhooks,
} from "./schema.js";