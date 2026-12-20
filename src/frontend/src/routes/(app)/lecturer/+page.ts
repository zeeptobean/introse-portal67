import { error } from "@sveltejs/kit";
import type { PageLoad } from "./$types";
import { api, withAuth } from "#lib/api/client";

export const load: PageLoad = async ({ fetch, parent }) => {
  const { user } = await parent();

  if (user?.role !== "LECTURER") {
    error(403, "Only Lecturers can manage their sections.");
  }

  return {  };
};
