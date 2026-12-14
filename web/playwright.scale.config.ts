import { defineConfig, devices } from "@playwright/test";

// TestUILiveAndScale (GONZBD-96.1) runs against a REAL gonzbd, not the mock
// used by the other e2e tests: the webServer builds gonzbd, seeds a temporary
// state directory with 5,000 queued and 5,000 finished jobs, fakes a news
// server and serves it (test/uiscale/cmd/seed-serve). It needs the frontend
// built into internal/web/dist first (make web) and a C toolchain.
const port = Number(process.env.UISCALE_PORT ?? 18471);

export default defineConfig({
  testDir: "e2e",
  testMatch: "scale.e2e.ts",
  timeout: 120_000,
  workers: 1,
  fullyParallel: false,
  forbidOnly: !!process.env.CI,
  retries: 0,
  reporter: process.env.CI ? "github" : "list",
  use: {
    baseURL: `http://127.0.0.1:${port}`,
    trace: "retain-on-failure",
    serviceWorkers: "block",
  },
  projects: [{ name: "scale", use: { ...devices["Desktop Chrome"] } }],
  webServer: {
    command: `go run ./test/uiscale/cmd/seed-serve -listen 127.0.0.1:${port}`,
    cwd: "..",
    url: `http://127.0.0.1:${port}/healthz/ready`,
    reuseExistingServer: !process.env.CI,
    timeout: 300_000,
    stderr: "pipe",
  },
});
