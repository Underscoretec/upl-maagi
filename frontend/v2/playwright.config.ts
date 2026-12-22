import { defineConfig, devices } from '@playwright/test'

const PORT = 5174

// E2E tests mock the REST API in the browser (page.route), so no backend is needed.
// The dev server still requires VITE_API_PROXY_TARGET, so a dummy is supplied.
export default defineConfig({
  testDir: './e2e',
  fullyParallel: true,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 2 : 0,
  reporter: process.env.CI ? 'github' : 'html',
  use: {
    baseURL: `http://localhost:${PORT}`,
    trace: 'on-first-retry',
    // PW_SLOWMO=800 slows every browser action (ms) so a headed run can be followed by eye.
    launchOptions: { slowMo: Number(process.env.PW_SLOWMO ?? 0) || 0 },
  },
  projects: [{ name: 'chromium', use: { ...devices['Desktop Chrome'] } }],
  webServer: {
    command: 'npm run dev -- --port 5174 --strictPort',
    url: `http://localhost:${PORT}`,
    reuseExistingServer: !process.env.CI,
    env: { VITE_API_PROXY_TARGET: process.env.VITE_API_PROXY_TARGET ?? 'http://localhost:8080' },
  },
})
