import { error } from "@sveltejs/kit";
import type { PageLoad } from "./$types";

export const load: PageLoad = async ({ parent }) => {
  const { user } = await parent();

  if (user?.role !== "LECTURER") {
    error(403, "Only Lecturers can manage their sections.");
  }

  return {};
};
