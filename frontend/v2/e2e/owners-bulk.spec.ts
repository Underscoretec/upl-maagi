import { readFileSync } from 'node:fs'

import { expect, test, type Page } from '@playwright/test'

import { fail, mockApi, ok, paged, type ApiCall, type Handler } from './support/api'

const owner = (n: number, extra: Record<string, unknown> = {}) => ({
  id: `owner-${n}`,
  created_at: '2026-01-10T09:00:00Z',
  first_name: ['Awa', 'Yao', 'Fatou'][n - 1] ?? 'Aya',
  last_name: ['Koné', 'Kouadio', 'Dosso'][n - 1] ?? 'Test',
  email: `owner${n}@example.com`,
  phone: '+2250700000000',
  owner_type: 'individual',
  owner_code: `P-0000${n}`,
  status: 'active',
  verification_status: 'verified',
  id_verification_status: 'verified',
  properties_count: n,
  ...extra,
})
const OWNERS = [owner(1), owner(2, { status: 'inactive' }), owner(3)]
const STATS = {
  total: { count: 3, previous_month: 3, change: 0 },
  by_status: { active: { count: 2, previous_month: 2, change: 0 } },
  by_owner_type: { individual: { count: 3, previous_month: 3, change: 0 } },
}

const CSV =
  'id,owner_code,owner_name,email,phone,owner_type,status,verification_status,id_verification_status,legacy_owner_id\n' +
  '1,P-00001,Awa Koné,owner1@example.com,+2250700000000,individual,active,verified,verified,\n' +
  '2,P-00002,"=HYPERLINK(""http://evil.example"")",owner2@example.com,+2250700000000,individual,inactive,verified,verified,\n'

/** GET /owners answers the list, or the CSV file when asked for one. */
const list =
  (items: unknown[] = OWNERS, csv: Handler = [200, CSV, 'text/csv; charset=utf-8']): Handler =>
  (call: ApiCall) =>
    call.query.format === 'csv' ? (typeof csv === 'function' ? csv(call) : csv) : paged(items)

const BASE = { 'GET /owners': list(), 'GET /owners/stats': ok(STATS) }

const openMenu = async (page: Page) => {
  await page.getByTestId('bulk-options').click()
  await expect(page.getByTestId('owners-bulk-heading')).toBeVisible()
}
const tick = (page: Page, name: string) =>
  page.getByRole('checkbox', { name: `Select ${name}` }).click()
const bulkNotice = (page: Page) => page.getByTestId('owner-bulk-notice')

test.describe('bulk options menu', () => {
  test('is one button, with Export and Change status inside', async ({ page }) => {
    await mockApi(page, BASE)
    await page.goto('/en/agency/owners')
    await expect(page.getByTestId('owner-row')).toHaveCount(3)
    await expect(page.getByRole('button', { name: 'Bulk options' })).toHaveCount(1)
    await openMenu(page)
    await expect(page.getByTestId('owners-export')).toHaveText('Export to CSV')
    await expect(page.getByTestId('owners-bulk-heading')).toHaveText('Change status')
    await expect(page.getByTestId('owners-bulk-hint')).toHaveText(
      'Tick owners in the table to change their status',
    )
    // Nothing ticked: the two status actions wait.
    await expect(page.getByTestId('owners-bulk-activate')).toHaveAttribute('data-disabled', '')
    await expect(page.getByTestId('owners-bulk-deactivate')).toHaveAttribute('data-disabled', '')
    await expect(page.getByText('Coming soon')).toHaveCount(0)
  })

  test('counts the ticked owners and enables the status actions', async ({ page }) => {
    await mockApi(page, BASE)
    await page.goto('/en/agency/owners')
    await tick(page, 'Awa Koné')
    await tick(page, 'Yao Kouadio')
    await openMenu(page)
    await expect(page.getByTestId('owners-bulk-hint')).toHaveText('2 owners ticked')
    await expect(page.getByTestId('owners-bulk-activate')).not.toHaveAttribute('data-disabled', '')
  })

  test('keeps the status actions off for a user who may not approve owners', async ({ page }) => {
    await mockApi(page, {
      ...BASE,
      'POST /auth/refresh': ok({
        user: {
          id: 'user-1',
          email: 'viewer@example.com',
          first_name: 'Vi',
          last_name: 'Ewer',
          tenant_id: 'tenant-1',
          tenant_name: 'MAAGI Demo Company',
          ui_profile: 'agency_dashboard',
          primary_role: {
            name: 'Agency Viewer',
            slug: 'agency_viewer',
            ui_profile: 'agency_dashboard',
            permissions: [{ slug: 'owners:read' }],
          },
        },
        access_token: 'access-token',
        refresh_token: 'refresh-token-2',
        expires_in: 900,
      }),
    })
    await page.goto('/en/agency/owners')
    await tick(page, 'Awa Koné')
    await openMenu(page)
    await expect(page.getByTestId('owners-bulk-nopermission')).toBeVisible()
    await expect(page.getByTestId('owners-bulk-activate')).toHaveAttribute('data-disabled', '')
    await expect(page.getByTestId('owners-bulk-deactivate')).toHaveAttribute('data-disabled', '')
    // Reading is enough to export.
    await expect(page.getByTestId('owners-export')).not.toHaveAttribute('data-disabled', '')
  })
})

test.describe('export to CSV', () => {
  test('downloads the owners that match the filters, safe to open in a spreadsheet', async ({
    page,
  }) => {
    const api = await mockApi(page, BASE)
    await page.goto('/en/agency/owners?status=active&type=individual&search=awa')
    await expect(page.getByTestId('owner-row')).toHaveCount(3)
    await openMenu(page)

    const download = page.waitForEvent('download')
    await page.getByTestId('owners-export').click()
    const file = await download
    expect(file.suggestedFilename()).toMatch(/^owners-\d{4}-\d{2}-\d{2}\.csv$/)

    const request = api.last('GET /owners')!
    // The export asks for the same filters as the list, as the file's contents.
    await expect
      .poll(() => api.calls('GET /owners').find((c) => c.query.format === 'csv')?.query)
      .toMatchObject({ format: 'csv', status: 'active', owner_type: 'individual', search: 'awa' })
    expect(request).toBeTruthy()

    const bytes = readFileSync((await file.path())!)
    // A UTF-8 mark, so Excel reads the accents.
    expect([...bytes.subarray(0, 3)]).toEqual([0xef, 0xbb, 0xbf])
    const text = bytes.toString('utf8')
    expect(text).toContain('Awa Koné')
    // A name that starts with "=" would run as a formula: it gets an apostrophe.
    expect(text).toContain(`"'=HYPERLINK(""http://evil.example"")"`)
    await expect(bulkNotice(page)).toContainText('The owners were exported to a CSV file.')
  })

  test('is off when no owner matches', async ({ page }) => {
    await mockApi(page, { ...BASE, 'GET /owners': list([]) })
    await page.goto('/en/agency/owners?status=pending')
    await expect(page.getByTestId('owners-empty')).toBeVisible()
    await openMenu(page)
    await expect(page.getByTestId('owners-export')).toHaveAttribute('data-disabled', '')
  })

  test('says so, in plain words, when the server refuses or fails', async ({ page }) => {
    await mockApi(page, {
      ...BASE,
      'GET /owners': list(OWNERS, fail(403, 'forbidden', 'raw backend text')),
    })
    await page.goto('/en/agency/owners')
    await expect(page.getByTestId('owner-row')).toHaveCount(3)
    await openMenu(page)
    await page.getByTestId('owners-export').click()
    await expect(bulkNotice(page)).toContainText('You do not have permission to do this.')
    await expect(bulkNotice(page)).not.toContainText('raw backend text')
  })

  test('refuses an answer that is not a CSV file', async ({ page }) => {
    await mockApi(page, {
      ...BASE,
      'GET /owners': list(OWNERS, [200, '<html>Please sign in</html>', 'text/html']),
    })
    await page.goto('/en/agency/owners')
    await expect(page.getByTestId('owner-row')).toHaveCount(3)
    await openMenu(page)
    await page.getByTestId('owners-export').click()
    await expect(bulkNotice(page)).toContainText('The server did not send a valid file.')
  })
})

test.describe('change status of the ticked owners', () => {
  const confirm = (page: Page) => page.getByTestId('confirm-action-confirm')

  test('activates the owners that are not active yet, with a reason', async ({ page }) => {
    const api = await mockApi(page, {
      ...BASE,
      'PATCH /owners/bulk-status': ok({
        processed: 1,
        failed: 0,
        results: [{ owner_id: 'owner-2', status: 'success' }],
      }),
    })
    await page.goto('/en/agency/owners')
    // Awa is active already, Yao is inactive.
    await tick(page, 'Awa Koné')
    await tick(page, 'Yao Kouadio')
    await openMenu(page)
    await page.getByTestId('owners-bulk-activate').click()

    const dialog = page.getByTestId('confirm-action')
    // Only the owner that is not active yet counts.
    await expect(dialog).toContainText('Activate 1 owner?')
    await page.getByTestId('owner-bulk-reason').fill('  Back from leave ')
    await confirm(page).click()

    await expect(bulkNotice(page)).toContainText('1 owner was activated.')
    await expect(dialog).toHaveCount(0)
    expect(api.last('PATCH /owners/bulk-status')?.body).toEqual({
      owner_ids: ['owner-2'],
      status: 'active',
      reason: 'Back from leave',
    })
    // The list, the cards and the selection are fresh.
    await expect(page.getByRole('checkbox', { name: 'Select Awa Koné' })).not.toBeChecked()
    expect(api.calls('GET /owners/stats').length).toBeGreaterThan(1)
  })

  test('deactivates several owners, in a confirmation that warns', async ({ page }) => {
    const api = await mockApi(page, {
      ...BASE,
      'PATCH /owners/bulk-status': ok({
        processed: 2,
        failed: 0,
        results: [
          { owner_id: 'owner-1', status: 'success' },
          { owner_id: 'owner-3', status: 'success' },
        ],
      }),
    })
    await page.goto('/en/agency/owners')
    await tick(page, 'Awa Koné')
    await tick(page, 'Fatou Dosso')
    await openMenu(page)
    await page.getByTestId('owners-bulk-deactivate').click()
    await expect(page.getByTestId('confirm-action')).toContainText('Deactivate 2 owners?')
    await confirm(page).click()
    await expect(bulkNotice(page)).toContainText('2 owners were deactivated.')
    expect(api.last('PATCH /owners/bulk-status')?.body).toEqual({
      owner_ids: ['owner-1', 'owner-3'],
      status: 'inactive',
    })
  })

  test('says what worked and what did not, and keeps the failed owner ticked', async ({ page }) => {
    await mockApi(page, {
      ...BASE,
      'PATCH /owners/bulk-status': [
        207,
        {
          success: true,
          message: 'mixed',
          data: {
            processed: 1,
            failed: 1,
            results: [
              { owner_id: 'owner-1', status: 'success' },
              { owner_id: 'owner-3', status: 'failed', error: 'pq: deadlock detected' },
            ],
          },
        },
      ],
    })
    await page.goto('/en/agency/owners')
    await tick(page, 'Awa Koné')
    await tick(page, 'Fatou Dosso')
    await openMenu(page)
    await page.getByTestId('owners-bulk-deactivate').click()
    await confirm(page).click()

    await expect(bulkNotice(page)).toContainText('1 updated, 1 could not be updated.')
    await expect(bulkNotice(page)).not.toContainText('deadlock')
    await expect(page.getByRole('checkbox', { name: 'Select Fatou Dosso' })).toBeChecked()
    await expect(page.getByRole('checkbox', { name: 'Select Awa Koné' })).not.toBeChecked()
  })

  test('stays in the dialog when no owner could be updated', async ({ page }) => {
    await mockApi(page, {
      ...BASE,
      'PATCH /owners/bulk-status': [
        400,
        {
          success: false,
          code: 'OWNER_BULK_ALL_FAILED',
          message: 'all failed',
          data: { processed: 0, failed: 1, results: [{ owner_id: 'owner-1', status: 'failed' }] },
        },
      ],
    })
    await page.goto('/en/agency/owners')
    await tick(page, 'Awa Koné')
    await openMenu(page)
    await page.getByTestId('owners-bulk-deactivate').click()
    await confirm(page).click()

    await expect(page.getByTestId('owner-bulk-error')).toContainText(
      'None of the owners could be updated.',
    )
    // Nothing was lost: the dialog is open and the owner still ticked.
    await expect(page.getByTestId('confirm-action')).toBeVisible()
    await page.getByTestId('confirm-action-cancel').click()
    await expect(page.getByTestId('confirm-action')).toHaveCount(0)
    await expect(page.getByRole('checkbox', { name: 'Select Awa Koné' })).toBeChecked()
  })

  test('explains a refusal (403) in plain words, in the dialog', async ({ page }) => {
    await mockApi(page, {
      ...BASE,
      'PATCH /owners/bulk-status': fail(403, 'forbidden', 'needs owners:approve'),
    })
    await page.goto('/en/agency/owners')
    await tick(page, 'Awa Koné')
    await openMenu(page)
    await page.getByTestId('owners-bulk-deactivate').click()
    await confirm(page).click()
    await expect(page.getByTestId('owner-bulk-error')).toHaveText(
      'You do not have permission to do this.',
    )
  })

  test('does not ask when every ticked owner is already in that status', async ({ page }) => {
    const api = await mockApi(page, BASE)
    await page.goto('/en/agency/owners')
    await tick(page, 'Awa Koné')
    await openMenu(page)
    await page.getByTestId('owners-bulk-activate').click()
    await expect(bulkNotice(page)).toContainText('The ticked owner is already active.')
    await expect(page.getByTestId('confirm-action')).toHaveCount(0)
    expect(api.calls('PATCH /owners/bulk-status')).toHaveLength(0)
  })

  test('refuses a reason that is too long, and sends nothing', async ({ page }) => {
    const api = await mockApi(page, BASE)
    await page.goto('/en/agency/owners')
    await tick(page, 'Awa Koné')
    await openMenu(page)
    await page.getByTestId('owners-bulk-deactivate').click()
    await page.getByTestId('owner-bulk-reason').fill('x'.repeat(230))
    await confirm(page).click()
    await expect(page.getByText('The reason is too long: 200 characters at most.')).toBeVisible()
    expect(api.calls('PATCH /owners/bulk-status')).toHaveLength(0)
  })

  test('forgets the selection when the filters change', async ({ page }) => {
    await mockApi(page, BASE)
    await page.goto('/en/agency/owners')
    await tick(page, 'Awa Koné')
    await page.getByTestId('status-filter').click()
    await page.getByRole('menuitemradio', { name: 'Active', exact: true }).click()
    await expect(page.getByRole('checkbox', { name: 'Select Awa Koné' })).not.toBeChecked()
    await openMenu(page)
    await expect(page.getByTestId('owners-bulk-hint')).toContainText('Tick owners')
  })

  test('speaks French', async ({ page }) => {
    await mockApi(page, BASE)
    await page.goto('/fr/agency/owners')
    await expect(page.getByTestId('owner-row')).toHaveCount(3)
    await page.getByTestId('bulk-options').click()
    await expect(page.getByTestId('owners-bulk-heading')).toHaveText('Changer le statut')
    await expect(page.getByTestId('owners-export')).toHaveText('Exporter en CSV')
    await expect(page.getByTestId('owners-bulk-activate')).toHaveText('Activer la sélection')
  })
})
