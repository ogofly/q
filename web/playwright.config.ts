import { defineConfig } from '@playwright/test'

export default defineConfig({
  testDir: './e2e',
  timeout: 60_000,
  fullyParallel: false,
  use: {
    baseURL: 'http://127.0.0.1:8099',
    trace: 'retain-on-failure',
  },
  webServer: {
    command: 'bash e2e/start.sh',
    url: 'http://127.0.0.1:8099/api/health',
    reuseExistingServer: false,
    timeout: 180_000,
  },
})
