import { error } from "@sveltejs/kit";
import type { PageLoad } from "../manage/$types";

export const load: PageLoad = async ({ parent }) => {
  const { user } = await parent();
  if (user?.role !== "ACADEMIC_STAFF") {
    error(403, "Only Academic Affairs staff can review appeals.");
  }
  return {};
  // No localStorage/withAuth here: client.ts already injects the bearer token
  // and refreshes on 401.
};
