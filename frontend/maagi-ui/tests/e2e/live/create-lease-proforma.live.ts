/**
 * Live end-to-end: create-lease form → proforma → agency-owner approval → lease, against the REAL dev
 * backend (no API mocks). Runs as the KCRA agency's own users.
 *
 *   npx playwright test --project=live
 *
 * Env (defaults target the dev KCRA tenant):
 *   LIVE_API_BASE        http://localhost:8080
 *   LIVE_AGENT_EMAIL     agent@kcra.com    (property agent: drafts and sends the proforma)
 *   LIVE_OWNER_EMAIL     king@kcra.com     (agency owner: approves)
 *   LIVE_ADMIN_EMAIL     admin@kcra.com    (creates the fixture through the API)
 *   LIVE_PASSWORD        password123
 *
 * Each run creates its own owner, property, active rental engagement (10 %), unit and approved prospect
 * through the API, so it never consumes the tenant's real units. These rows stay on the dev tenant
 * (the API cannot delete them), like the Bruno scenarios; names carry an "E2E-PW" tag.
 */
import { expect, test, type APIRequestContext, type Browser, type Page } from '@playwright/test'

const API = process.env.LIVE_API_BASE || 'http://localhost:8080'
const PASSWORD = process.env.LIVE_PASSWORD || 'password123'
const AGENT = process.env.LIVE_AGENT_EMAIL || 'agent@kcra.com'
const OWNER = process.env.LIVE_OWNER_EMAIL || 'king@kcra.com'
const ADMIN = process.env.LIVE_ADMIN_EMAIL || 'admin@kcra.com'

const TAG = `E2E-PW-${Date.now().toString(36)}`
const BUDGET_MAX = 150_000

test.describe.configure({ mode: 'serial' })

// ── API helpers (fixture + assertions on server state) ────────────────────────
async function apiToken(request: APIRequestContext, email: string): Promise<string> {
  const r = await request.post(`${API}/api/v1/auth/login`, { data: { email, password: PASSWORD } })
  expect(r.ok(), `login ${email}`).toBeTruthy()
  return (await r.json()).data.access_token
}

async function call(
  request: APIRequestContext,
  token: string,
  method: 'GET' | 'POST' | 'PATCH',
  path: string,
  data?: unknown,
) {
  const r = await request.fetch(`${API}/api/v1${path}`, {
    method,
    headers: { Authorization: `Bearer ${token}` },
    data,
  })
  const body = await r.json().catch(() => ({}))
  expect(r.status(), `${method} ${path}: ${JSON.stringify(body).slice(0, 300)}`).toBeLessThan(300)
  return body.data
}

const idOf = (d: Record<string, { id?: string }> & { id?: string }) =>
  d?.id ?? d?.owner?.id ?? d?.property?.id ?? d?.engagement?.id ?? d?.unit?.id ?? d?.prospect?.id

async function createFixture(request: APIRequestContext) {
  const t = await apiToken(request, ADMIN)
  const n = Date.now().toString().slice(-8)
  const owner = idOf(
    await call(request, t, 'POST', '/owners', {
      first_name: 'E2E', last_name: `Owner ${TAG}`, email: `owner-${TAG.toLowerCase()}@e2e.maagi.test`,
      phone: `+22501${n}`, owner_type: 'individual', status: 'active',
    }),
  )
  const property = idOf(
    await call(request, t, 'POST', '/properties', {
      title: `Residence ${TAG}`, description: 'Playwright live create-lease spec — safe to clean up',
      property_type: 'residential', owner_id: owner, city: 'Abidjan', country: 'CI',
      address: { street: '1 Playwright Lane', city: 'Abidjan', country: 'CI' }, characteristics: {}, legal_info: {},
    }),
  )
  const engagement = idOf(
    await call(request, t, 'POST', '/engagements', {
      property_id: property, owner_id: owner, engagement_type: 'rental', commission_rate: 10.0, notes: TAG,
    }),
  )
  await call(request, t, 'POST', `/engagements/${engagement}/activate`)
  for (const u of ['A1', 'A2']) {
    await call(request, t, 'POST', `/properties/${property}/units`, {
      unit_number: `${u}-${n.slice(-4)}`, unit_type: 'apartment', bedrooms: 2, bathrooms: 1,
    })
  }
  const prospect = await createApprovedProspect(request, t, property, 'A')
  return { property, prospect }
}

/** An approved prospect interested in `property` (the stage the proforma flow starts from). */
async function createApprovedProspect(request: APIRequestContext, t: string, property: string, tag: string) {
  const n = `${Date.now().toString().slice(-7)}${tag.charCodeAt(0) % 10}`
  const prospect = idOf(
    await call(request, t, 'POST', '/prospects', {
      first_name: 'Awa', last_name: `Koné ${TAG} ${tag}`, email: `prospect-${tag.toLowerCase()}-${TAG.toLowerCase()}@e2e.maagi.test`,
      phone_number: `+22507${n}`, source: 'agent', interested_properties: [property],
      budget_range: { min: { amount: 100_000, currency: 'XOF' }, max: { amount: BUDGET_MAX, currency: 'XOF' } },
    }),
  )
  for (const body of [
    {
      action: 'submit_application',
      personal_info: { date_of_birth: '1990-01-15T00:00:00Z', nationality: 'CI', id_type: 'national_id', id_number: `CI-${n}`, marital_status: 'single' },
      employment_info: { employment_status: 'employed', employer_name: 'E2E Corp', job_title: 'Engineer', monthly_income: { amount: 50_000_000, currency: 'XOF' } },
      references: [{ name: 'Ama Kone', relationship: 'former_landlord', phone: '+2250700000000', years_known: 3 }],
      consent_credit_check: true,
    },
    { action: 'start_vetting', prospect_id: prospect, workflow_type: 'standard', auto_approve: false },
    { action: 'approve', reason: 'Playwright live create-lease spec', auto_convert: false },
  ]) {
    await call(request, t, 'PATCH', `/prospects/${prospect}`, body)
  }
  return prospect as string
}

async function proformaState(request: APIRequestContext, prospectId: string) {
  const t = await apiToken(request, AGENT)
  return call(request, t, 'GET', `/prospects/${prospectId}/proforma`)
}

// ── UI helpers ─────────────────────────────────────────────────────────────────
async function login(page: Page, email: string) {
  await page.goto('/login')
  await page.fill('#identifier', email)
  await page.keyboard.press('Enter')
  await page.locator('input[type=password]').fill(PASSWORD)
  await page.keyboard.press('Enter')
  await page.waitForURL((u) => !u.pathname.includes('login'), { timeout: 20_000 })
}

async function openCreateLease(page: Page, prospectId: string) {
  await page.goto(`/prospects/${prospectId}`)
  await page.getByRole('button', { name: /create lease|créer le bail/i }).first().click()
  const form = page.getByTestId('create-lease-form')
  await expect(form).toBeVisible()
  // The live preview has composed once the total shows.
  await expect(page.getByTestId('proforma-total')).toBeVisible({ timeout: 20_000 })
  return form
}

async function newUserPage(browser: Browser, email: string): Promise<Page> {
  const ctx = await browser.newContext({ viewport: { width: 1440, height: 1100 }, locale: 'en-US' })
  const page = await ctx.newPage()
  await login(page, email)
  return page
}

// ── Specs ──────────────────────────────────────────────────────────────────────
let fixture: { property: string; prospect: string }

test.beforeAll(async ({ request }) => {
  fixture = await createFixture(request)
})

test('the form opens pre-filled from the prospect and the agency defaults', async ({ browser }) => {
  const page = await newUserPage(browser, AGENT)
  await openCreateLease(page, fixture.prospect)

  // Step 1 is done: parties and the first free unit are pre-selected.
  const steps = page.getByTestId('step')
  await expect(steps.nth(0)).toHaveAttribute('data-state', 'done')
  await expect(page.getByTestId('property-name')).toContainText(`Residence ${TAG}`)
  await expect(page.getByTestId('property-name')).toContainText('A1-')

  // Rent seeded from the prospect's budget (the unit has no listing rent).
  await expect(page.locator('#cl-rent')).toHaveValue('150,000')
  await expect(page.getByTestId('rent-from-budget')).toBeVisible()

  // Labels and field order.
  await expect(page.locator('label[for="cl-start"]')).toContainText('Effective date')
  await expect(page.locator('label[for="cl-cadence"]')).toHaveText('Billing frequency')
  const due = await page.locator('#cl-dueday').boundingBox()
  const grace = await page.locator('#cl-grace').boundingBox()
  expect(due!.x).toBeLessThan(grace!.x)

  // Commission from the active rental engagement, not 0 %.
  await expect(page.getByTestId('commission-value')).toHaveValue('10')

  // Preview lines in the UI language (the CI catalog's base wording is French).
  const lines = page.getByTestId('proforma-line')
  await expect(lines.first()).toBeVisible()
  await expect(page.getByTestId('proforma-lines')).not.toContainText('Honoraires')
  await expect(page.getByTestId('proforma-lines')).toContainText('Agency fee')

  // Waiving the advance rent drops the line from the server preview.
  const before = await page.getByTestId('proforma-total').innerText()
  await page.getByRole('group', { name: /advance rent/i }).getByRole('button', { name: 'Custom' }).click()
  await page.getByTestId('advance-custom').fill('0')
  await expect(page.getByTestId('advance-total')).toContainText('Waived')
  await expect(page.getByTestId('proforma-total')).not.toHaveText(before, { timeout: 15_000 })
  await page.context().close()
})

test('a deviation goes through agency-owner approval, then the lease is created', async ({ browser, request }) => {
  // ── Agent: deviate (3-month deposit), generate the proforma, send it for approval ──
  const agent = await newUserPage(browser, AGENT)
  await openCreateLease(agent, fixture.prospect)
  await agent.getByTestId('deposit-months').fill('3')
  await expect(agent.getByTestId('badge-deposit')).toBeVisible()

  await agent.getByTestId('submit').click() // Generate proforma (saves the terms and issues v1)
  await expect.poll(async () => (await proformaState(request, fixture.prospect)).current?.status, { timeout: 20_000 }).toBe('issued')

  // The prospect accepted; the terms differ from the defaults → justification + send for approval.
  await expect(agent.getByTestId('justification')).toBeVisible({ timeout: 15_000 })
  await agent.getByTestId('justification').fill('No guarantor: a 3-month deposit was agreed with the prospect.')
  await agent.getByTestId('submit').click()
  await expect.poll(async () => (await proformaState(request, fixture.prospect)).current?.status, { timeout: 20_000 }).toBe('pending_approval')
  await expect(agent.getByTestId('approval-link')).toBeVisible()
  const version = (await proformaState(request, fixture.prospect)).current.version
  await agent.context().close()

  // ── Owner: My Work → approval screen → reject needs a note → approve ──
  const owner = await newUserPage(browser, OWNER)
  await owner.goto('/agency/my-work')
  await owner.getByTestId('scope-all').click()
  const row = owner.locator('[data-testid^="work-item-"]', { hasText: TAG })
  await expect(row).toBeVisible({ timeout: 20_000 })
  await row.getByTestId('approval-review-link').click()

  await expect(owner.getByTestId('lease-approval-view')).toBeVisible()
  await expect(owner.getByTestId('approval-justification')).toContainText('3-month deposit')
  await expect(owner.getByTestId('approval-diff')).toContainText(/deposit/i)

  await owner.getByTestId('approval-reject').click()
  await expect(owner.getByTestId('approval-note-error')).toBeVisible()
  await expect.poll(async () => (await proformaState(request, fixture.prospect)).current?.status).toBe('pending_approval')

  await owner.getByTestId('approval-note').fill('Approved: the owner accepts the larger deposit.')
  await owner.getByTestId('approval-approve').click()
  await owner.waitForURL(/\/agency\/my-work/, { timeout: 20_000 })
  await expect(owner.locator('[data-testid^="work-item-"]', { hasText: TAG })).toHaveCount(0)
  await owner.context().close()

  const agreed = await proformaState(request, fixture.prospect)
  expect(agreed.current.status).toBe('agreed')
  expect(agreed.current.version).toBe(version)
  expect(agreed.current.approval?.decision).toBe('approved')

  // ── Agent: the agreed proforma unlocks the lease ──
  const agent2 = await newUserPage(browser, AGENT)
  await openCreateLease(agent2, fixture.prospect)
  await expect(agent2.getByTestId('terms-fieldset')).toHaveAttribute('disabled', '') // terms locked once agreed
  const create = agent2.getByTestId('submit')
  await expect(create).toBeEnabled()
  await create.click()
  // Closing the page right away is deliberate: the server must finish create_lease (first invoice,
  // contract) even when the client goes away.
  await expect(agent2.getByTestId('create-lease-form')).toBeHidden({ timeout: 30_000 })
  await agent2.context().close()

  // The first invoice copies the agreed proforma (read as the admin: agents cannot list invoices).
  const t = await apiToken(request, ADMIN)
  let leaseId = ''
  await expect
    .poll(async () => {
      const p = await call(request, t, 'GET', `/prospects/${fixture.prospect}`)
      leaseId = p?.lease_id ?? p?.prospect?.lease_id ?? ''
      return leaseId
    }, { timeout: 30_000 })
    .not.toBe('')
  const lease = await call(request, t, 'GET', `/leases/${leaseId}`)
  const renterId = lease?.renter_id ?? lease?.lease?.renter_id
  expect(renterId, 'the lease has its renter').toBeTruthy()
  // The renter is new to this run, so its only invoice is the lease's first invoice.
  await expect
    .poll(async () => {
      const page = await call(request, t, 'GET', `/invoices?client_id=${renterId}&page_size=50`)
      const items = (page?.items ?? []) as Array<{ total_amount?: number }>
      return items.length === 1 ? items[0].total_amount : items.length
    }, { timeout: 30_000, message: 'one first invoice, equal to the agreed proforma' })
    .toBe(agreed.current.total_minor)

  // ── After create_lease: sign → first invoice paid → activate (the renter becomes active) ──
  const invoiceTotals = async () => {
    const page = await call(request, t, 'GET', `/invoices?client_id=${renterId}&page_size=50`)
    return ((page?.items ?? []) as Array<{ total_amount?: number }>).map((i) => i.total_amount)
  }
  await call(request, t, 'PATCH', `/leases/${leaseId}`, {
    action: 'sign',
    signed_contract_url: `https://e2e.maagi.test/contracts/${leaseId}.pdf`,
  })
  // Signing must not issue a second first invoice: the proforma flow already issued it.
  expect(await invoiceTotals(), 'still one first invoice after signing').toEqual([agreed.current.total_minor])

  const signed = await call(request, t, 'GET', `/leases/${leaseId}`)
  const obligation = (signed?.lease ?? signed)?.initial_obligation?.total?.amount
  expect(obligation, 'the amount due before activation is the agreed proforma').toBe(agreed.current.total_minor)

  const blocked = await request.fetch(`${API}/api/v1/leases/${leaseId}`, {
    method: 'PATCH', headers: { Authorization: `Bearer ${t}` }, data: { action: 'activate' },
  })
  expect(blocked.status(), 'activation waits for the first invoice to be paid').toBe(409)

  await call(request, t, 'POST', '/payments/invoice-settlement', {
    client_id: renterId,
    amount: { amount: agreed.current.total_minor, currency: 'XOF' },
    method: 'cash',
    receipt_ref: `${TAG}-FIRST`,
    description: 'Playwright live spec: first invoice',
  })
  await call(request, t, 'PATCH', `/leases/${leaseId}`, { action: 'activate' })
  const active = await call(request, t, 'GET', `/leases/${leaseId}`)
  expect((active?.lease ?? active)?.status).toBe('active')
  await expect
    .poll(async () => {
      const r = await call(request, t, 'GET', `/renters/${renterId}`)
      return (r?.renter ?? r)?.status
    }, { timeout: 30_000, message: 'the renter is promoted to active on activation' })
    .toBe('active')
})

test('withdrawing a sent proforma cancels its draft lease and releases the unit', async ({ browser, request }) => {
  const admin = await apiToken(request, ADMIN)
  const prospect = await createApprovedProspect(request, admin, fixture.property, 'B')
  type UnitRow = { id: string; status: string }
  const units = async () => {
    const d = await call(request, admin, 'GET', `/properties/${fixture.property}/units?limit=50`)
    return (d?.items ?? d?.units ?? d ?? []) as UnitRow[]
  }

  // Agent: generate the proforma (saves the terms → the draft lease reserves the unit).
  const agent = await newUserPage(browser, AGENT)
  await openCreateLease(agent, prospect)
  await agent.getByTestId('submit').click()
  await expect.poll(async () => (await proformaState(request, prospect)).current?.status, { timeout: 20_000 }).toBe('issued')
  const issued = await proformaState(request, prospect)
  const lease = await call(request, admin, 'GET', `/leases/${issued.current.lease_id}`)
  const unitId = lease?.unit_id ?? lease?.lease?.unit_id
  expect((await units()).find((u) => u.id === unitId)?.status).toBe('reserved')

  // The prospect declined: the agent withdraws from the form (confirmation first).
  await agent.getByTestId('withdraw-open').click()
  await agent.getByTestId('withdraw-confirm').click()
  await expect.poll(async () => (await proformaState(request, prospect)).current?.status, { timeout: 20_000 }).toBe('withdrawn')
  const after = await proformaState(request, prospect)
  expect(after.lease_id ?? null).toBeNull()
  const cancelled = await call(request, admin, 'GET', `/leases/${issued.current.lease_id}`)
  expect(cancelled?.status ?? cancelled?.lease?.status).toBe('cancelled')
  expect((await units()).find((u) => u.id === unitId)?.status).toBe('available')

  // The form explains it and offers v2 as a fresh draft (also after reopening).
  await expect(agent.getByTestId('lock-banner')).toContainText('withdrawn')
  await openCreateLease(agent, prospect)
  await expect(agent.getByTestId('lock-banner')).toContainText('withdrawn')
  await expect(agent.getByTestId('proforma-status')).toContainText(/draft/i)
  await agent.context().close()
})
