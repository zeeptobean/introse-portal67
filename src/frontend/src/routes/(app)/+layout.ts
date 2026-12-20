import type { LayoutLoad } from './$types';
import { api, withAuth } from "#lib/api/client";
import type { paths } from "#lib/api";

// Makes this layout (and its child routes) client-only SPA rendering
export const ssr = false;

export const load: LayoutLoad = async( {fetch} ) => {
    type User = paths["/api/auth/me"]["get"]["responses"][200]["content"]["application/json"];
    const accessToken = localStorage.getItem("access_token");

    let user: User | undefined = undefined;
    
	const { response, data } = await api.GET("/api/auth/me", {
        fetch: withAuth(fetch),
        headers: {
            Authorization: `Bearer ${accessToken}`,
        },
    });

    if (response.ok && data) {
        user = data;
    }

	return {
        user
	};
};