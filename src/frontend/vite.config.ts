import adapter from "@sveltejs/adapter-node";
import { sveltekit } from "@sveltejs/kit/vite";
import tailwindcss from "@tailwindcss/vite";
import { env } from "node:process";
import { defineConfig, lazyPlugins } from "vite-plus";

const backendTarget = (
  env.BACKEND_URL ||
  "http://127.0.0.1:8080"
).replace(/\/+$/, "");

// client side only!
const apiProxy = {
  "/api": {
    target: backendTarget,
    changeOrigin: true,
    cookieDomainRewrite: "",
    cookiePathRewrite: "/",
  },
};

export default defineConfig({
  server: {
    port: 5173,
    strictPort: true,
    proxy: apiProxy,
  },
  preview: {
    proxy: apiProxy,
  },
  fmt: {
    svelte: true,
    htmlWhitespaceSensitivity: "ignore",
  },
  test: {
    include: ["src/**/*.test.ts"],
  },
  lint: {
    jsPlugins: [{ name: "vite-plus", specifier: "vite-plus/oxlint-plugin" }],
    rules: { "vite-plus/prefer-vite-plus-imports": "error" },
    options: { typeAware: true, typeCheck: true },
  },
  plugins: lazyPlugins(() => [
    tailwindcss(),
    sveltekit({
      alias: {
        "#lib/*": "./src/lib/*",
      },
      adapter: adapter(),
      paths: { origin: env.ORIGIN },
      compilerOptions: {
        runes: ({ filename }) =>
          filename.split(/[/\\]/).includes("node_modules") ? undefined : true,
      },
    }),
  ]),
});