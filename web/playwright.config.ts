import { defineConfig, devices } from "@playwright/test";

// Accessibility and keyboard tests run against the production build served by
// `vite preview`; the API is mocked per test with page.route (e2e/mock.ts).
// PW_PORT lets parallel checkouts each serve their own build.
const port = Number(process.env.PW_PORT ?? 4173);

export default defineConfig({
  testDir: "e2e",
  testMatch: "*.e2e.ts",
  // scale.e2e.ts needs a real backend: see playwright.scale.config.ts.
  testIgnore: "scale.e2e.ts",
  timeout: 30_000,
  fullyParallel: true,
  forbidOnly: !!process.env.CI,
  reporter: process.env.CI ? "github" : "list",
  use: {
    baseURL: `http://127.0.0.1:${port}`,
    trace: "retain-on-failure",
    // The build registers a service worker; the tests mock the API per page
    // (page.route), so no test sees a worker unless it asks (pwa.e2e.ts).
    serviceWorkers: "block",
  },
  projects: [{ name: "chromium", use: { ...devices["Desktop Chrome"] } }],
  webServer: {
    command: `npm run build && npx vite preview --host 127.0.0.1 --port ${port} --strictPort`,
    url: `http://127.0.0.1:${port}`,
    reuseExistingServer: !process.env.CI,
    timeout: 120_000,
  },
});
