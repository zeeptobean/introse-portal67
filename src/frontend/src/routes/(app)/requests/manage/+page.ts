import { error } from "@sveltejs/kit";
import type { PageLoad } from "./$types";

export const load: PageLoad = async ({ parent }) => {
  const { user } = await parent();

  if (user?.role !== "AFFAIRS_STAFF") {
    error(403, "Only Affairs Staff can manage requests.");
  }

  // const { response, data } = await api.GET('/api/academic/terms', {
  //   fetch: withAuth(fetch),
  //   headers: { Authorization: `Bearer ${accessToken}` },
  // });

  // if (!response.ok) {
  //   error(response.status, 'Unable to load requests.');
  // }
  // if (!data) {
  //   error(500, 'The response was empty.');
  // }

  // return { terms: data };
  return {};
};
