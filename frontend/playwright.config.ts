import { defineConfig, devices } from "@playwright/test";

// The smoke test runs against the server-mode build. Build it first with `task build:server`.
//
// Each project gets a server of its own, on its own port and data folder, so the two run side by side without
// sharing accounts or the server's limit on how many sign up at once. e2e/smoke.spec.ts finds the folder the same way.
const basePort = Number(process.env.SMOKE_PORT ?? "18080");
const dataDir = process.env.SMOKE_DATA_DIR ?? "../.task/smoke-data";
const interfaces = ["phone", "desktop"] as const;
const port = (name: (typeof interfaces)[number]) => String(basePort + interfaces.indexOf(name));
const baseURL = (name: (typeof interfaces)[number]) => `http://localhost:${port(name)}`;

export default defineConfig({
  testDir: "e2e",
  forbidOnly: !!process.env.CI,
  reporter: process.env.CI ? "list" : "line",
  // Every flow runs twice, once in each interface (docs/ui.md): as a phone, a 390×844 touch screen, and as a desktop,
  // a 1440×900 window with a mouse. A test that only makes sense in one says so with test.skip.
  projects: [
    {
      name: "phone",
      use: {
        ...devices["Desktop Chrome"],
        baseURL: baseURL("phone"),
        viewport: { width: 390, height: 844 },
        isMobile: true,
        hasTouch: true,
      },
    },
    {
      name: "desktop",
      use: { ...devices["Desktop Chrome"], baseURL: baseURL("desktop"), viewport: { width: 1440, height: 900 } },
    },
  ],
  webServer: interfaces.map((name) => ({
    command: "../bin/utanabi-server",
    url: `${baseURL(name)}/health`,
    reuseExistingServer: false,
    timeout: 30_000,
    env: {
      WAILS_SERVER_PORT: port(name),
      UTANABI_DATA_DIR: `${dataDir}-${name}`,
      // A test value: the smoke server's accounts sign up with it.
      UTANABI_SIGNUP_CODE: "smoke-test-sign-up-code",
      // Every test signs up its own users, more than a real server's 30 an hour.
      UTANABI_SIGNUPS_PER_HOUR: "1000",
    },
  })),
});
