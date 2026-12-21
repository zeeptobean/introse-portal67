import { defineEnvVars } from "@sveltejs/kit/env";

export const variables = defineEnvVars({
  BACKEND_URL: {
    public: true,
    static: true,
    schema: (value) => (value || "http://127.0.0.1:8080").replace(/\/+$/, ""),
  },
});
