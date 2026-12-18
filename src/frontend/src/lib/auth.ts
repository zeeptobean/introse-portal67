import type { components } from "#lib/api";

export type User = components["schemas"]["User"];
export type Role = components["schemas"]["Role"];

const USER_KEY = "portal67.user";

/**
 * Caches the logged-in user returned by the API. The session itself lives in
 * the HttpOnly `session` cookie; this is only a UI convenience so pages can
 * show the user's name and role without an extra round trip.
 */
export function getStoredUser(): User | null {
  try {
    const raw = localStorage.getItem(USER_KEY);
    return raw ? (JSON.parse(raw) as User) : null;
  } catch {
    return null;
  }
}

export function setStoredUser(user: User): void {
  localStorage.setItem(USER_KEY, JSON.stringify(user));
}

export function clearStoredUser(): void {
  localStorage.removeItem(USER_KEY);
}