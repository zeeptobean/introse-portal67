import { error } from "@sveltejs/kit";

export function forStaff(role: "ACADEMIC_STAFF" | "AFFAIRS_STAFF") {
  return async ({ parent }: { parent: () => Promise<{ user?: { role: string } }> }) => {
    const { user } = await parent();
    if (user?.role !== role) error(403, "This page is restricted to the assigned staff role.");
    return {};
  };
}
