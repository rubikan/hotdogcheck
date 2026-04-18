const { defineConfig } = require("@playwright/test");

module.exports = defineConfig({
  testDir: "./e2e",
  timeout: 30_000,
  expect: {
    timeout: 5_000,
  },
  fullyParallel: false,
  retries: process.env.CI ? 2 : 0,
  workers: process.env.CI ? 1 : undefined,
  reporter: process.env.CI
    ? [["github"], ["html", { open: "never" }]]
    : [["list"]],
  use: {
    baseURL: "http://127.0.0.1:18080",
    trace: "retain-on-failure",
    screenshot: "only-on-failure",
    video: "retain-on-failure",
  },
  webServer: {
    command: "go run ./cmd/hotdogcheck",
    url: "http://127.0.0.1:18080/healthz",
    timeout: 120_000,
    reuseExistingServer: !process.env.CI,
    env: {
      OPENAI_API_KEY: "dummy-e2e-key",
      PORT: "18080",
    },
  },
});
