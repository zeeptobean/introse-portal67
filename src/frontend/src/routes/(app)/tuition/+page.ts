import type { PageLoad } from "./$types";
import { api, withAuth } from "#lib/api/client";
import type { components } from "#lib/api";

type TuitionSummary = components["schemas"]["TuitionSummary"];

export const load: PageLoad = async ({ fetch }) => {
  const accessToken = localStorage.getItem("access_token");

  let tuition: TuitionSummary | undefined = undefined;

  if (accessToken) {
    const { response, data } = await api.GET("/api/affairs/me/tuition", {
      fetch: withAuth(fetch),
      headers: { Authorization: `Bearer ${accessToken}` },
    });

    if (response.ok && data) tuition = data;
  }

  return { tuition };
};
