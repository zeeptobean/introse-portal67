import { fail, redirect } from '@sveltejs/kit';
import { api } from '#lib/api/client';
import type { Actions } from './$types';
import { safeNextPath } from "#lib/util";

// export const actions: Actions = {
//   default: async ({ request, cookies }) => {
//     const form = await request.formData();
//     const email = String(form.get("email") ?? "").trim();
//     const password = String(form.get("password") ?? "");
//     const next = safeNextPath(String(form.get("next") ?? ""));

//     if (!email || !password) {
//       return fail(400, { message: "Enter your email and password." });
//     }

//     const { response } = await api.POST("/api/auth/login", {
//       body: { email, password },
//     });

//     if (response.status !== 200) {
//       return fail(401, { message: "Invalid credentials" });
//     }

//     const { session } = await response.json();
//     cookies.set('session', session, { path: '/', maxAge: 60 * 60 * 24 });

//     throw redirect(303, next);
//   },
// };