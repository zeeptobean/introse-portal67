import { error } from "@sveltejs/kit";
import type { PageLoad } from "./$types";
export const load: PageLoad = async ({ parent, params }) => {
  if ((await parent()).user?.role !== "ACADEMIC_STAFF")
    error(403, "Only Academic Affairs staff can review grade sheets.");
  return { sectionId: params.id };
};
