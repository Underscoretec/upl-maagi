import { defineConfig, devices } from '@playwright/test'

/**
 * @see https://playwright.dev/docs/test-configuration
 */
export default defineConfig({
  testDir: './tests/e2e',
  
  /* Run tests in files in parallel */
  fullyParallel: true,
  
  /* Fail the build on CI if you accidentally left test.only in the source code. */
  forbidOnly: !!process.env.CI,
  
  /* Retry on CI only */
  retries: process.env.CI ? 2 : 0,
  
  /* Opt out of parallel tests on CI. */
  workers: process.env.CI ? 1 : undefined,
  
  /* Reporter to use. See https://playwright.dev/docs/test-reporters */
  reporter: [
    ['html', { outputFolder: 'playwright-report' }],
    ['json', { outputFile: 'test-results/results.json' }],
    ['junit', { outputFile: 'test-results/junit.xml' }],
    ['line']
  ],
  
  /* Shared settings for all the projects below. See https://playwright.dev/docs/api/class-testoptions. */
  use: {
    /* Base URL to use in actions like `await page.goto('/')`. */
    baseURL: process.env.PLAYWRIGHT_BASE_URL || 'http://localhost:5173',

    /* Collect trace when retrying the failed test. See https://playwright.dev/docs/trace-viewer */
    trace: 'on-first-retry',
    
    /* Take screenshot on failure */
    screenshot: 'only-on-failure',
    
    /* Record video on failure */
    video: 'retain-on-failure',
    
    /* Global test timeout */
    actionTimeout: 15000,
    
    /* Navigation timeout */
    navigationTimeout: 30000,
  },

  /* Configure projects for major browsers */
  projects: [
    // Setup project to authenticate users
    {
      name: 'setup',
      testMatch: /.*\.setup\.ts/,
      teardown: 'cleanup',
    },
    
    // Cleanup project
    {
      name: 'cleanup',
      testMatch: /.*\.teardown\.ts/,
    },

    // Live specs against the real dev backend (no API mocks). Named *.live.ts so the browser projects
    // above never pick them up; each spec signs in as the tenant's own users and builds its fixture
    // through the API.
    {
      name: 'live',
      testMatch: /.*\.live\.ts/,
      fullyParallel: false,
      timeout: 180_000,
      use: { ...devices['Desktop Chrome'], viewport: { width: 1440, height: 1100 }, locale: 'en-US' },
    },
    
    // Desktop browsers with authentication
    {
      name: 'chromium',
      use: { 
        ...devices['Desktop Chrome'],
        storageState: 'tests/fixtures/.auth/user.json'
      },
      dependencies: ['setup'],
    },
    {
      name: 'firefox',
      use: { 
        ...devices['Desktop Firefox'],
        storageState: 'tests/fixtures/.auth/user.json'
      },
      dependencies: ['setup'],
    },
    {
      name: 'webkit',
      use: { 
        ...devices['Desktop Safari'],
        storageState: 'tests/fixtures/.auth/user.json'
      },
      dependencies: ['setup'],
    },
    
    /* Test against mobile viewports with authentication */
    {
      name: 'Mobile Chrome',
      use: { 
        ...devices['Pixel 5'],
        storageState: 'tests/fixtures/.auth/user.json'
      },
      dependencies: ['setup'],
    },
    {
      name: 'Mobile Safari',
      use: { 
        ...devices['iPhone 12'],
        storageState: 'tests/fixtures/.auth/user.json'
      },
      dependencies: ['setup'],
    },
    
    // Role-specific test configurations
    {
      name: 'admin-tests',
      testMatch: /.*admin.*\.spec\.ts/,
      use: { 
        ...devices['Desktop Chrome'],
        storageState: 'tests/fixtures/.auth/admin.json'
      },
      dependencies: ['setup'],
    },
    {
      name: 'agency-tests',
      testMatch: /.*agency.*\.spec\.ts/,
      use: { 
        ...devices['Desktop Chrome'],
        storageState: 'tests/fixtures/.auth/agency.json'
      },
      dependencies: ['setup'],
    },
    {
      name: 'property-tests',
      testMatch: /.*property.*\.spec\.ts/,
      use: {
        ...devices['Desktop Chrome'],
        storageState: 'tests/fixtures/.auth/property.json'
      },
      dependencies: ['setup'],
    },

    // Standalone wizard tests (no auth setup dependency)
    {
      name: 'wizard-tests',
      testMatch: /.*wizard.*\.spec\.ts/,
      use: {
        ...devices['Desktop Chrome'],
        // No storageState - tests will mock auth directly
      },
      // No dependencies - runs standalone
    },
  ],

  /* Run your local dev server before starting the tests */
  webServer: {
    command: 'npm run dev',
    // Same URL as baseURL: reuse the running dev server (vite serves on 5173).
    url: process.env.PLAYWRIGHT_BASE_URL || 'http://localhost:5173',
    reuseExistingServer: !process.env.CI,
    timeout: 120000,
  },
  
  /* Global setup and teardown */
  // globalSetup: './tests/utils/global-setup.ts',
  // globalTeardown: './tests/utils/global-teardown.ts',
  
  /* Test timeout */
  timeout: 30000,
  
  /* Expect timeout */
  expect: {
    timeout: 10000,
  },
  
  /* Output directory */
  outputDir: 'test-results',
})