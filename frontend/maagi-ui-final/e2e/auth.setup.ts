import { test as setup } from '@playwright/test'
import { login } from './fixtures.js'

const AUTH_FILE = 'e2e/fixtures/.auth/agency.json'

setup('authenticate as agency user', async ({ page }) => {
  await login(page)
  await page.context().storageState({ path: AUTH_FILE })
})
