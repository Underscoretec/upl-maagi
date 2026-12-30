import { expect, test, type Page } from '@playwright/test'

import { mockApi, ok, paged, type Handler } from './support/api'

const money = (amount: number) => ({ amount, amount_major: amount, currency: 'XOF' })

const OWNER = {
  id: 'owner-1',
  created_at: '2026-01-10T09:00:00Z',
  updated_at: '2026-11-04T09:00:00Z',
  first_name: 'Awa',
  last_name: 'Koné',
  email: 'awa@example.com',
  owner_type: 'individual',
  owner_code: 'P-00001',
  status: 'active',
  verification_status: 'verified',
  id_verification_status: 'verified',
  properties_count: 2,
  version: 1,
}

const advance = (id: string, status: string, outstanding = 500000) => ({
  id,
  owner_id: 'owner-1',
  owner_name: 'Awa Koné',
  owner_salutation: 'mrs',
  principal_amount: money(500000),
  outstanding_amount: money(outstanding),
  currency: 'XOF',
  status,
  requested_at: '2026-12-05T09:30:00Z',
  disbursed_at: ['requested', 'rejected'].includes(status) ? null : '2026-12-06T09:30:00Z',
  recoupment_mode: 'full',
  reason: 'Emergency plumbing repairs before the next tenant',
  agreement_note: 'Agreed by phone',
  kind: 'advance',
  funding_source: 'agency_funds',
})

/** A small fake backend: a decision changes what is read next. */
function advancesApi(extra: Record<string, Handler> = {}) {
  const rows = [
    advance('adv-1', 'requested'),
    advance('adv-2', 'requested'),
    advance('adv-3', 'partially_recouped', 300000),
  ]
  const handlers: Record<string, Handler> = {
    'GET /owners': paged([OWNER]),
    'GET /owners/owner-1': ok(OWNER),
    'GET /owners/owner-1/bank-accounts': ok([]),
    'GET /owners/owner-1/documents': paged([]),
    'GET /owners/advances': () => paged(rows),
    'GET /owners/advances/aging': ok({
      bucket_0_30: money(800000),
      bucket_31_60: money(300000),
      bucket_61_90: money(0),
      bucket_90_plus: money(0),
      total: money(1100000),
    }),
    'GET /accounts/owners/funds': ok({
      as_of: '2026-12-30',
      totals: {},
      owners: [
        {
          owner_id: 'owner-1',
          owner_name: 'Awa Koné',
          owner_code: 'P-00001',
          currency: 'XOF',
          property_count: 2,
          balance: 90000,
          deferred: 0,
          available: 90000,
          status: 'ready',
        },
      ],
    }),
    'GET /owners/owner-1/advances/funds-check': ok({
      requested: money(590000),
      reserve: money(90000),
      from_reserve: money(90000),
      to_advance: money(500000),
    }),
    'POST /owners/owner-1/advances': ok(advance('adv-4', 'requested')),
    'GET /owners/owner-1/advances/adv-3/recoupments': ok([
      { id: 'r-1', recouped_at: '2026-12-20T09:00:00Z', amount: money(200000) },
    ]),
  }
  for (const row of rows) {
    handlers[`GET /owners/owner-1/advances/${row.id}`] = () => ok(row)
    handlers[`PATCH /owners/owner-1/advances/${row.id}`] = (call) => {
      const { action } = call.body as { action: string }
      row.status = { approve: 'disbursed', reject: 'rejected', 'write-off': 'written_off' }[action]!
      return ok(row)
    }
  }
  return { ...handlers, ...extra }
}

const PAGE = '/en/agency/finance/owner-advances'
const openRow = (page: Page, n: number) => page.getByTestId('advance-view').nth(n).click()

test.describe('owner advances', () => {
  test('shows the totals and records an advance for a picked owner', async ({ page }) => {
    const api = await mockApi(page, advancesApi())
    await page.goto(PAGE)

    await expect(page.getByTestId('advances-kpi-total')).toContainText(/1\D?100\D?000/)
    await expect(page.getByTestId('advance-row')).toHaveCount(3)

    await page.getByTestId('advances-new').click()
    await page.getByTestId('new-advance-owner-owner-1').click()
    await page.getByTestId('new-advance-confirm').click()

    await page.getByTestId('owner-advance-requested').fill('590000')
    await expect(page.getByTestId('owner-advance-amount')).toHaveValue('500000')
    await page.getByTestId('owner-advance-reason-input').fill('Roof repair before the rainy season')
    await page.getByTestId('owner-advance-submit').click()

    await expect(page.getByTestId('owner-advance-dialog')).toBeHidden()
    expect(api.last('POST /owners/owner-1/advances')?.body).toMatchObject({
      principal_amount: { amount: 500000, currency: 'XOF' },
    })
  })

  test('approves, rejects with a reason and writes off from the drawer', async ({ page }) => {
    const api = await mockApi(page, advancesApi())
    await page.goto(PAGE)
    const status = page.getByTestId('advance-sheet-status')

    await openRow(page, 0)
    await page.getByTestId('owner-advance-approve').click()
    await page.getByTestId('owner-advance-confirm').click()
    await expect(status).toContainText('Paid out')
    await page.keyboard.press('Escape')

    await openRow(page, 1)
    await page.getByTestId('owner-advance-reject').click()
    await expect(page.getByTestId('owner-advance-reason')).toBeFocused()
    await expect(page.getByTestId('owner-advance-confirm')).toBeDisabled()
    await page.getByTestId('owner-advance-reason').fill('Not enough rent expected')
    await page.getByTestId('owner-advance-confirm').click()
    await expect(status).toContainText('Rejected')
    await page.keyboard.press('Escape')

    await openRow(page, 2)
    await expect(page.getByTestId('advance-recoveries')).toContainText(/200\D?000/)
    await page.getByTestId('owner-advance-writeoff').click()
    await page.getByTestId('owner-advance-reason').fill('Owner contract ended')
    await page.getByTestId('owner-advance-confirm').click()
    await expect(status).toContainText('Written off')

    expect(api.last('PATCH /owners/owner-1/advances/adv-2')?.body).toEqual({
      action: 'reject',
      reason: 'Not enough rent expected',
    })
  })

  test('opens the same dialog on the owner page, and the advance page', async ({ page }) => {
    await mockApi(page, advancesApi())
    await page.goto('/en/agency/owners/owner-1?tab=advances')

    await page.getByTestId('owner-advance-record').click()
    await expect(page.getByTestId('owner-advance-dialog')).toBeVisible()
    await page.keyboard.press('Escape')

    await page.getByTestId('owner-advance-view').first().click()
    await expect(page.getByTestId('owner-advance-page')).toBeVisible()
    await expect(page.getByTestId('owner-advance-status')).toContainText('Requested')
    await expect(page.getByTestId('owner-advance-approve')).toBeVisible()
  })

  test('still approves an advance from the Payment center', async ({ page }) => {
    const item = {
      key: 'advance_approval:adv-1',
      kind: 'advance_approval',
      group: 'approval',
      entity_id: 'adv-1',
      payee_type: 'owner',
      payee_id: 'owner-1',
      payee_name: 'Awa Koné',
      amount: 500000,
      currency: 'XOF',
      since: '2026-12-05T09:30:00Z',
      reference: '',
      batch_id: null,
      detail: '',
      assignee_id: null,
      assignee_name: '',
      note: '',
    }
    const api = await mockApi(
      page,
      advancesApi({
        'GET /payment-exceptions': ok({
          items: [item],
          group_counts: { approval: 1 },
          counts: { advance_approval: 1 },
          total: 1,
          action_total: 1,
          currency: 'XOF',
        }),
        'GET /users': paged([]),
      }),
    )
    await page.goto('/en/agency/finance/payouts?tab=approvals')

    await page
      .getByTestId('approvals-table')
      .getByRole('button', { name: /approve/i })
      .click()
    await page.getByTestId('approvals-advance-approve').click()

    await expect(page.getByTestId('approvals-advance-dialog')).toBeHidden()
    expect(api.last('PATCH /owners/owner-1/advances/adv-1')?.body).toEqual({ action: 'approve' })
  })
})
