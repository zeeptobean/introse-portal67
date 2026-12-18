import { error, redirect, type RequestEvent } from "@sveltejs/kit";
import { ApiError } from "#lib/server/client.ts";
import type { Area, User } from "#lib/schemas/shared.ts";
import { roleArea, roleHome } from "#lib/domain.ts";
export async function currentUser(event: RequestEvent): Promise<User | null> {
  if (!event.cookies.get("session")) return null;
  if (!event.locals.userPromise)
    event.locals.userPromise = event.locals.api.me().catch((err) => {
      if (err instanceof ApiError && err.status === 401) {
        event.cookies.delete("session", { path: "/" });
        return null;
      }
      throw err;
    });
  return event.locals.userPromise;
}
// requireUser returns the signed-in user. With an area, the user's role must
// work in that workspace.
export async function requireUser(event: RequestEvent, area?: Area): Promise<User> {
  let user: User | null;
  try {
    user = await currentUser(event);
  } catch {
    error(503, "Portal67 is temporarily unavailable. Try again.");
  }
  if (!user)
    redirect(303, `/sign-in?next=${encodeURIComponent(event.url.pathname + event.url.search)}`);
  if (area && roleArea[user.role] !== area)
    error(403, "This page is not available for your account.");
  return user;
}
export function destination(user: User, next: string | null) {
  const area = roleArea[user.role];
  return next &&
    ((area && (next.startsWith(`/${area}/`) || next === `/${area}`)) || next === "/account")
    ? next
    : roleHome[user.role];
}
