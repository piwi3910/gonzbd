import { defineConfig } from "@playwright/test";

// The end-to-end tests load the built extension (dist/chrome, built with
// E2E=1) into Chromium and talk to a small stand-in for gonzbd's API.
export default defineConfig({
  testDir: "e2e",
  workers: 1,
  timeout: 45_000,
  retries: 0,
  reporter: [["list"]],
});
