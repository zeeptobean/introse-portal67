import { defineEnvVars } from "@sveltejs/kit/env";

export const variables = defineEnvVars({
  BACKEND_URL: { public: true, static: true }, // public + inlined at build time
});
