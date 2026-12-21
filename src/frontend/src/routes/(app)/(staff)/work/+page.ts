import { error } from "@sveltejs/kit";
import type { PageLoad } from "./$types";

export const load: PageLoad = async ({ parent }) => {
  const { user } = await parent();
  if (user?.role !== "ACADEMIC_STAFF" && user?.role !== "AFFAIRS_STAFF")
    error(403, "The work queue is available to staff only.");
  return { academic: user.role === "ACADEMIC_STAFF" };
};
