import { defineConfig } from "vite";
import { svelte } from "@sveltejs/vite-plugin-svelte";

// The client is served by the Go binary at /web/ and embedded from
// internal/webui/dist. In dev, Vite proxies API calls to a local skein.
const backend = process.env.SKEIN_URL ?? "http://localhost:8096";

export default defineConfig({
  base: "/web/",
  plugins: [svelte()],
  build: {
    outDir: "../internal/webui/dist",
    emptyOutDir: true,
  },
  server: {
    proxy: {
      "/api": backend,
      "/System": backend,
    },
  },
});
