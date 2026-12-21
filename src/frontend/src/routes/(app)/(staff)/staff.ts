import type { components } from "#lib/api";
import { apiErrorMessage } from "#lib/util";
export type Schemas = components["schemas"];
export const tracks = { STANDARD: "Chuẩn", PROJECT_BASED: "Đề án" };
export const field =
  "mt-1 block h-10 w-full min-w-0 rounded-md border border-[#7f8b99] bg-white px-3 text-sm font-normal disabled:bg-slate-100 disabled:text-slate-600";
export const secondary =
  "min-h-10 rounded-md border border-[#7f8b99] bg-white px-4 text-sm font-semibold hover:bg-slate-50 disabled:opacity-50";
export const action =
  "cursor-pointer text-sm font-semibold text-[#146151] hover:underline disabled:opacity-50";
export const primary =
  "min-h-10 rounded-md bg-[#172c42] px-5 text-sm font-semibold text-white hover:bg-[#254561] disabled:opacity-50";
export const badge =
  "inline-block whitespace-nowrap rounded-full bg-[#e7f2ee] px-2.5 py-1 text-xs font-medium text-[#146151]";
const date = new Intl.DateTimeFormat("en-GB", {
  timeZone: "Asia/Ho_Chi_Minh",
  day: "numeric",
  month: "short",
  year: "numeric",
  hour: "2-digit",
  minute: "2-digit",
});
export function displayTime(value: string) {
  return date.format(new Date(value));
}
export function message(error: unknown) {
  return error instanceof Error ? error.message : "Could not reach the server. Please try again.";
}
export function result<T>(
  response: { data?: T; error?: unknown; response: Response },
  fallback: string,
): T {
  if (!response.response.ok || response.data == null)
    throw new Error(apiErrorMessage(response.error, fallback));
  return response.data;
}
