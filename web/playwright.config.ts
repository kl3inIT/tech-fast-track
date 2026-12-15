import { defineConfig, devices } from "@playwright/test"

// The browser tests run the production build as the server serves it: tests/serve.ts embeds web/dist in the Go
// binary and starts it. The page is opened on localhost, not 127.0.0.1: the session cookie is Secure, which the
// browser keeps over plain HTTP only from localhost. PLAYWRIGHT_PREBUILT=1 skips `pnpm build`.
const port = process.env.FASTTRACK_E2E_PORT ?? "4180"
const prebuilt = process.env.PLAYWRIGHT_PREBUILT === "1"

export default defineConfig({
  testDir: "./tests",
  fullyParallel: true,
  forbidOnly: !!process.env.CI,
  reporter: process.env.CI ? [["list"], ["html", { open: "never" }]] : "list",
  use: { baseURL: `http://localhost:${port}`, trace: "retain-on-failure" },
  projects: [
    { name: "desktop", use: { ...devices["Desktop Chrome"], viewport: { width: 1440, height: 900 } } },
    {
      name: "phone",
      use: { ...devices["Pixel 7"], deviceScaleFactor: 1, viewport: { width: 390, height: 844 } },
    },
  ],
  webServer: {
    command: prebuilt ? "node tests/serve.ts" : "pnpm build && node tests/serve.ts",
    url: `http://127.0.0.1:${port}/readyz`,
    reuseExistingServer: !process.env.CI,
    timeout: 300_000,
    gracefulShutdown: { signal: "SIGTERM", timeout: 15_000 },
  },
})
