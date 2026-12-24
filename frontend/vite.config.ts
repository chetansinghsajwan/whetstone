import { svelte } from "@sveltejs/vite-plugin-svelte";
import { svelteTesting } from "@testing-library/svelte/vite";
import { defineConfig } from "vitest/config";

// The page is built into the Go package that embeds it, so `go build` picks it up.
export default defineConfig({
  plugins: [svelte(), svelteTesting()],
  build: {
    outDir: "../backend/internal/web/dist",
    // Left off so the .gitkeep that lets a fresh checkout build survives. `bun run build` clears assets/.
    emptyOutDir: false,
  },
  test: {
    environment: "jsdom",
    setupFiles: ["./src/test-setup.ts"],
  },
  server: {
    // `task start-frontend` serves the page here and sends API calls to `task start-server`.
    proxy: { "/api": "http://127.0.0.1:8080" },
  },
});
