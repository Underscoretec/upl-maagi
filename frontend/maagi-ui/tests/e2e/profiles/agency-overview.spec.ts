/**
 * Agency Home > Overview E2E Tests
 *
 * Home UI workstream — Slice 1. Covers GET /reporting/agency-overview
 * rendering: KPI tiles, Portfolio / Leasing & commitments / Mandates,
 * and (for financial:view holders) the Financial cycle block.
 */

import { test, expect } from '@playwright/test'

test.use({ storageState: 'tests/fixtures/.auth/agency.json' })

test.describe('Agency Home > Overview', () => {
  test.beforeEach(async ({ page }) => {
    await page.goto('/agency/overview')
    await page.waitForLoadState('networkidle')
  })

  test('should display the Overview header', async ({ page }) => {
    await expect(page.locator('h1')).toContainText(/overview|aper[çc]u/i)
  })

  test('should render the 4 KPI tiles', async ({ page }) => {
    await expect(page.getByText(/active owners|propri[ée]taires actifs/i)).toBeVisible()
    await expect(page.getByText(/managed properties|biens g[ée]r[ée]s/i)).toBeVisible()
    await expect(page.getByText(/occupancy rate|taux d'occupation/i)).toBeVisible()
    await expect(page.getByText(/active leases|baux actifs/i)).toBeVisible()
  })

  test('should render the Mandates (engagements) block', async ({ page }) => {
    const mandatesCard = page.locator('[data-testid="mandates-card"]')
    await expect(mandatesCard).toBeVisible()
    await expect(mandatesCard).toContainText(/mandates|mandats/i)
  })

  test('should render the Portfolio and Leasing & commitments blocks', async ({ page }) => {
    await expect(page.getByText(/^Portfolio$|^Portefeuille$/i)).toBeVisible()
    await expect(page.getByText(/leasing & commitments|location et engagements/i)).toBeVisible()
  })

  test('should render Recent activity', async ({ page }) => {
    await expect(page.getByText(/recent activity|activit[ée] r[ée]cente/i)).toBeVisible()
  })

  test('should be reachable from the Home nav group', async ({ page }) => {
    await page.goto('/dashboard')
    await page.getByText(/^Home$|^Accueil$/i).first().click()
    await page.getByText(/^Overview$|^Aper[çc]u$/i).first().click()
    await expect(page).toHaveURL(/\/agency\/overview$/)
  })
})
