import type { PageLoad } from "./$types";
import { api, withAuth } from "#lib/api/client";
import type { paths } from "#lib/api";

type LecturerSection =
  paths["/api/academic/lecturer/sections"]["get"]["responses"][200]["content"]["application/json"][number];

export const load: PageLoad = async ({ parent, fetch }) => {
  const { user } = await parent();

  let sections: LecturerSection[] = [];

  // Lecturers additionally see their teaching assignments on the profile.
  if (user?.role === "LECTURER") {
    const accessToken = localStorage.getItem("access_token");
    if (accessToken) {
      const { response, data } = await api.GET("/api/academic/lecturer/sections", {
        fetch: withAuth(fetch),
        headers: {
          Authorization: `Bearer ${accessToken}`,
        },
      });
      if (response.ok && data) {
        sections = data;
      }
    }
  }

  return { user, sections };
};
