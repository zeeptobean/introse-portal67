import { defineEnvVars } from "@sveltejs/kit/env";

export const variables = defineEnvVars({
  BACKEND_URL: {
    public: true,
    static: false,
    schema: (value) => (value || "http://fallback.invalid").replace(/\/+$/, ""),
  },
});
