import { defineConfig } from "@playwright/test";

const PORT = Number(process.env.KISHTIN_DEMO_PORT ?? 8398);

// The browser demo, served as the docs site serves it: static files in a
// folder of a folder, so the sub-path is really tested. `make demo-e2e`
// builds and copies them into .demo-root.
export default defineConfig({
  testDir: "./demo",
  workers: 1,
  fullyParallel: false,
  retries: 0,
  // Each test downloads and starts its own Kishtin.
  timeout: 120_000,
  expect: { timeout: 20_000 },
  reporter: [["list"]],
  use: {
    baseURL: `http://127.0.0.1:${PORT}/Kishtin/demo/`,
    viewport: { width: 1280, height: 900 },
    trace: "retain-on-failure",
  },
  webServer: {
    command: `python3 -m http.server ${PORT} --bind 127.0.0.1 --directory .demo-root`,
    url: `http://127.0.0.1:${PORT}/Kishtin/demo/`,
    reuseExistingServer: false,
    timeout: 30_000,
  },
});
