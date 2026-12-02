import { defineConfig, devices } from "@playwright/test";

// The smoke test runs against the server-mode build. Build it first with `task build:server`.
const port = process.env.SMOKE_PORT ?? "18080";
const baseURL = `http://localhost:${port}`;

export default defineConfig({
  testDir: "e2e",
  forbidOnly: !!process.env.CI,
  reporter: process.env.CI ? "list" : "line",
  use: { baseURL },
  // Every flow runs twice, once in each interface (docs/ui.md): as a phone, a 390×844 touch screen, and as a desktop,
  // a 1440×900 window with a mouse. A test that only makes sense in one says so with test.skip.
  projects: [
    {
      name: "phone",
      use: { ...devices["Desktop Chrome"], viewport: { width: 390, height: 844 }, isMobile: true, hasTouch: true },
    },
    { name: "desktop", use: { ...devices["Desktop Chrome"], viewport: { width: 1440, height: 900 } } },
  ],
  webServer: {
    command: "../bin/utanabi-server",
    url: `${baseURL}/health`,
    reuseExistingServer: false,
    timeout: 30_000,
    env: {
      WAILS_SERVER_PORT: port,
      UTANABI_DATA_DIR: process.env.SMOKE_DATA_DIR ?? "../.task/smoke-data",
      // A test value: the smoke server's accounts sign up with it.
      UTANABI_SIGNUP_CODE: "smoke-test-sign-up-code",
    },
  },
});
