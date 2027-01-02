import { defineConfig } from "astro/config";

// Static site. In development /api is proxied to the Go API so the form uses
// same-origin URLs, exactly as it will behind the production ingress.
export default defineConfig({
  site: process.env.SITE_URL ?? "http://localhost:4321",
  build: { format: "directory" },
  server: { port: 4321 },
  vite: {
    server: {
      proxy: {
        "/api": process.env.API_PROXY_TARGET ?? "http://localhost:8080",
      },
    },
  },
});
