import { defineConfig, devices } from "@playwright/test";

const desktop = devices["Desktop Chrome"]; // WebView2 is Chromium; WebKitGTK is checked by hand

// There is no server to share: every test starts its own e2e build of the app
// (fixtures.ts), so they run in parallel and never see each other's state.
export default defineConfig({
  testMatch: "*.e2e.ts",
  outputDir: "test-results", // here, not next to package.json
  fullyParallel: true,
  forbidOnly: Boolean(process.env.CI),
  use: {
    channel: "chrome", // the installed one: nothing to download, and as current as WebView2
    trace: process.env.CI ? "retain-on-failure" : "off", // recording slows every test by a third
  },
  projects: [
    { name: "desktop-light", use: { ...desktop, viewport: { width: 1180, height: 800 }, colorScheme: "light" } },
    { name: "desktop-dark", use: { ...desktop, viewport: { width: 1180, height: 800 }, colorScheme: "dark" } },
    // The window's minimum size (gui/main.go).
    { name: "min-window", use: { ...desktop, viewport: { width: 900, height: 640 }, colorScheme: "light" } },
  ],
});
