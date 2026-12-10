import { defineConfig } from "vitest/config";
import react from "@vitejs/plugin-react";

// The build lands in the Go embed directory so `go build` ships the UI.
export default defineConfig({
  plugins: [react()],
  // Relative asset URLs keep the UI working when served below a path prefix.
  base: "./",
  build: { outDir: "../internal/web/dist", emptyOutDir: true },
  server: { proxy: { "/api": "http://localhost:8080" } },
  test: { environment: "jsdom", include: ["src/**/*.test.{ts,tsx}"] },
});
