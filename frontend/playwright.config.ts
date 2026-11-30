import { defineConfig, devices } from "@playwright/test";

// The smoke test runs against the server-mode build. Build it first with `task build:server`.
const port = process.env.SMOKE_PORT ?? "18080";
const baseURL = `http://localhost:${port}`;

export default defineConfig({
  testDir: "e2e",
  forbidOnly: !!process.env.CI,
  reporter: process.env.CI ? "list" : "line",
  use: { baseURL },
  // A phone's width, since the app is built for a phone first: the expanded layout starts at 1000px
  // (src/lib/layout.svelte.ts), and the desktop test widens the window itself.
  projects: [{ name: "chromium", use: { ...devices["Desktop Chrome"], viewport: { width: 390, height: 844 } } }],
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
