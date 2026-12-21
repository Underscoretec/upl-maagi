import { expect, test } from '@playwright/test'

test('login page renders in English', async ({ page }) => {
  await page.goto('/en/login')
  await expect(page.getByText('Sign in', { exact: true }).first()).toBeVisible()
  await expect(page.getByLabel('Email or phone number')).toBeVisible()
})

test('identifier step moves to the password step', async ({ page }) => {
  await page.route('**/api/v1/auth/discover', (route) =>
    route.fulfill({
      json: {
        identifier_type: 'email',
        display_name: 'admin@maagi-demo.com',
        available_methods: [{ method: 'password', enabled: true, display_name: 'Password' }],
        recommended_method: 'password',
      },
    }),
  )
  await page.goto('/en/login')
  await page.getByLabel('Email or phone number').fill('admin@maagi-demo.com')
  await page.getByRole('button', { name: 'Continue' }).click()
  await expect(page.getByLabel('Password', { exact: true })).toBeVisible()
})
