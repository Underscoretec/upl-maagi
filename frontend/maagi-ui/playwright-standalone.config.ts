import { defineConfig, devices } from '@playwright/test'

/**
 * Standalone configuration without auth setup
 * Use this for tests that handle authentication themselves
 */
export default defineConfig({
  testDir: './tests/e2e',
  fullyParallel: false,
  forbidOnly: !!process.env.CI,
  retries: 0,
  workers: 1,
  reporter: 'line',

  use: {
    baseURL: 'http://localhost:5174',
    trace: 'on-first-retry',
    screenshot: 'only-on-failure',
    video: 'retain-on-failure',
    actionTimeout: 15000,
    navigationTimeout: 30000,
  },

  projects: [
    {
      name: 'standalone',
      use: { ...devices['Desktop Chrome'] },
      // No dependencies, no storageState - test handles auth itself
    },
  ],

  webServer: {
    command: 'npm run dev',
    url: 'http://localhost:5174',
    reuseExistingServer: true,
    timeout: 120000,
  },

  timeout: 60000,

  expect: {
    timeout: 10000,
  },

  outputDir: 'test-results',
})