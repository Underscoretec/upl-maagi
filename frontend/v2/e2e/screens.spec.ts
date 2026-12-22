import { mkdirSync, writeFileSync } from 'node:fs'

import { expect, test, type Locator, type Page } from '@playwright/test'

import { fail, mockApi, ok, paged } from './support/api'

/**
 * Screenshots of the screens changed in the Portfolio work, each changed spot
 * outlined in red with a numbered label, and a gallery page to open:
 *
 *   SCREENSHOTS=1 npx playwright test e2e/screens.spec.ts
 *   → screenshots/index.html
 *
 * Skipped in a normal run (it writes files, and asserts nothing new).
 */
test.skip(!process.env.SCREENSHOTS, 'set SCREENSHOTS=1 to take the screenshots')
test.use({ viewport: { width: 1440, height: 900 } })

const DIR = 'screenshots'
const shots: { file: string; title: string; notes: string[] }[] = []

/** Outline a spot in red with a numbered label, so the change can be found at a glance. */
async function mark(spot: Locator, label: string, below = false) {
  await expect(spot.first()).toBeVisible()
  await spot.first().evaluate(
    (el, [text, under]) => {
      const node = el as HTMLElement
      node.style.outline = '3px solid #e11d48'
      node.style.outlineOffset = '2px'
      const r = node.getBoundingClientRect()
      const tag = document.createElement('div')
      tag.textContent = text
      tag.setAttribute('data-mark', '1')
      Object.assign(tag.style, {
        position: 'absolute',
        left: `${r.left + window.scrollX}px`,
        top: `${(under || r.top < 30 ? r.bottom + 6 : r.top - 26) + window.scrollY}px`,
        background: '#e11d48',
        color: '#fff',
        font: '700 12px system-ui, sans-serif',
        padding: '2px 8px',
        borderRadius: '999px',
        zIndex: '2147483647',
        whiteSpace: 'nowrap',
        pointerEvents: 'none',
      })
      document.body.appendChild(tag)
    },
    [label, below] as const,
  )
}

async function snap(page: Page, name: string, title: string, notes: string[]) {
  mkdirSync(DIR, { recursive: true })
  await page.waitForTimeout(400)
  await page.screenshot({ path: `${DIR}/${name}.png`, fullPage: true })
  shots.push({ file: `${name}.png`, title, notes })
}

test.afterAll(() => {
  const cards = shots
    .map(
      (s, i) =>
        `<section><h2>${i + 1}. ${s.title}</h2><ol>${s.notes
          .map((n) => `<li>${n}</li>`)
          .join('')}</ol><a href="${s.file}"><img src="${s.file}" alt="${s.title}"></a></section>`,
    )
    .join('\n')
  writeFileSync(
    `${DIR}/index.html`,
    `<!doctype html><meta charset="utf-8"><title>Changed screens</title>
<style>body{font:15px system-ui,sans-serif;max-width:1500px;margin:24px auto;padding:0 16px;color:#111}
h1{margin-bottom:4px}section{margin:32px 0;border-top:2px solid #e5e7eb;padding-top:12px}
img{width:100%;border:1px solid #d1d5db;border-radius:8px}ol{margin:6px 0 12px;padding-left:20px}
li::marker{color:#e11d48;font-weight:700}p{color:#555}</style>
<h1>Changed screens</h1><p>Each red outline and label marks something that changed. Click an image to open it full size.</p>
${cards}`,
  )
})

const OWNER = {
  id: 'owner-1',
  created_at: '2026-01-10T09:00:00Z',
  first_name: 'Awa',
  last_name: 'Koné',
  email: 'awa@example.com',
  phone: '+2250700000000',
  owner_type: 'individual',
  owner_code: 'P-00001',
  status: 'active',
  verification_status: 'verified',
  id_verification_status: 'verified',
  properties_count: 2,
}
const STATS = {
  total: { count: 13, previous_month: 10, change: 3, change_percent: 30 },
  by_status: { active: { count: 12, previous_month: 10, change: 2, change_percent: 20 } },
  by_owner_type: {
    individual: { count: 9, previous_month: 8, change: 1, change_percent: 12.5 },
    company: { count: 3, previous_month: 2, change: 1, change_percent: 50 },
    trust: { count: 1, previous_month: 0, change: 1 },
  },
}
const unit = (n: number, status: string, extra: Record<string, unknown> = {}) => ({
  id: `unit-${n}`,
  unit_number: `A${n}`,
  unit_type: 'apartment',
  bedrooms: 2,
  bathrooms: 1,
  status,
  ...extra,
})
const PROPERTY = {
  id: 'property-1',
  title: 'Résidence Test',
  property_type: 'villa',
  property_status: 'available',
  address: { street: 'Rue des Jardins', city: 'Abidjan', country: 'CI' },
  neighborhood: 'Cocody',
  city: 'Abidjan',
  country: 'CI',
  characteristics: { total_area: 120, bedrooms: 3, bathrooms: 2 },
  property_code: 'VTEST-1',
  owner_id: 'owner-1',
  is_multi_unit: true,
  ownership_model: 'co_ownership',
  total_units: 3,
  last_inspection_at: '2026-06-01T09:00:00Z',
  gps: { latitude: 5.36, longitude: -4.0083 },
  landmark: 'Behind the Cocody market',
  virtual_tour_url: 'https://tour.example.com/villa',
  units: [
    unit(1, 'rented', {
      floor_number: 3,
      current_lease: {
        lease_id: 'lease-1',
        status: 'active',
        renter_name: 'Aya Traoré',
        start_date: '2026-01-01T00:00:00Z',
        end_date: '2026-12-31T00:00:00Z',
        move_in_date: '2025-12-20T00:00:00Z',
        monthly_rent: 250000,
        balance: 75000,
        currency: 'XOF',
      },
    }),
    unit(2, 'available'),
    unit(3, 'rented', { market_rent: { amount: 150000, currency: 'XOF' } }),
  ],
}
const engagement = (extra: Record<string, unknown> = {}) => ({
  id: 'eng-1',
  reference: 'ENG-001',
  property_id: 'property-1',
  owner_id: 'owner-1',
  engagement_type: 'rental',
  status: 'active',
  start_date: '2026-03-01T00:00:00Z',
  end_date: null,
  commission_type: 'percent',
  commission_rate: 8,
  property_title: 'Résidence Test',
  property_city: 'Abidjan',
  owner_name: 'Awa Koné',
  owner_salutation: 'mrs',
  created_at: '2026-02-01T09:00:00Z',
  updated_at: '2026-02-01T09:00:00Z',
  ...extra,
})
const lease = (n: number, extra: Record<string, unknown> = {}) => ({
  id: `lease-${n}`,
  lease_number: `BAIL-000${n}`,
  unit_id: null,
  renter_name: `Aya Traoré ${n}`,
  monthly_rent: { amount: 250000, currency: 'XOF' },
  start_date: '2026-03-01T00:00:00Z',
  end_date: '2027-02-28T00:00:00Z',
  status: 'active',
  ...extra,
})
const LEASES = paged([
  lease(1, {
    security_deposit: { amount: 500000, currency: 'XOF' },
    signed_contract_url: 'https://files.example.com/signed.pdf',
    lease_terms: { payment_day: 5, grace_period_days: 3, late_fee_percentage: 2 },
  }),
  lease(2, { contract_url: 'javascript:alert(1)' }),
  lease(3),
])
const PROPERTY_LIST = {
  'GET /properties': paged([PROPERTY]),
  'GET /properties/stats': ok({ total: 1, by_status: { available: 1 } }),
  'GET /owners': paged([OWNER]),
}

test('1. owners list: real counts and the type filter', async ({ page }) => {
  await mockApi(page, { 'GET /owners': paged([OWNER]), 'GET /owners/stats': ok(STATS) })
  await page.goto('/en/agency/owners')
  await expect(page.getByTestId('owner-row')).toHaveCount(1)
  await mark(page.getByTestId('owner-kpi-total'), '1 real total')
  await mark(page.getByTestId('owner-kpi-corporate'), '2 corporate = sum of types')
  await mark(page.getByTestId('type-filter'), '3 new owner-type filter')
  await snap(page, '01-owners-list', 'Owners list', [
    'The four cards come from GET /owners/stats (they were invented numbers).',
    '“Corporate” is the sum of every type but individual, worked out in the app.',
    'New Owner type filter, sent to the server as owner_type. The contact and manager columns are gone.',
  ])
})

test('2. properties list: new filters in the toolbar', async ({ page }) => {
  await mockApi(page, PROPERTY_LIST)
  await page.goto(
    '/en/agency/properties?type=villa&value_min=1000&value_max=9000&bedrooms=2&city=Abidjan&sort=value',
  )
  await expect(page.getByTestId('property-card')).toHaveCount(1)
  for (const [id, text] of [
    ['type-filter', '1 type'],
    ['status-filter', '2 status'],
    ['value-filter', '3 value range'],
    ['bedrooms-filter', '4 bedrooms'],
    ['city-filter', '5 city'],
    ['area-filter', '6 area'],
    ['sort-filter', '7 sort'],
  ] as const) {
    await mark(page.getByTestId(id), text)
  }
  await snap(page, '02-properties-filters', 'Properties list: filters', [
    'These were “coming soon” placeholders; now every one is sent to the server.',
    'Value filters the property’s current value (not rent), in the agency currency.',
    'Owner and status now combine. The address bar keeps every filter.',
  ])
})

test('3. properties list: range filter with an error', async ({ page }) => {
  await mockApi(page, PROPERTY_LIST)
  await page.goto('/en/agency/properties')
  await expect(page.getByTestId('property-card')).toHaveCount(1)
  await page.getByTestId('area-filter').click()
  await page.locator('[data-slot="popover-content"] input[name="min"]').fill('200')
  await page.locator('[data-slot="popover-content"] input[name="max"]').fill('50')
  await page.locator('[data-slot="popover-content"]').getByRole('button', { name: 'Apply' }).click()
  await mark(page.locator('[data-slot="popover-content"]'), '1 refused: “To” below “From”')
  await snap(page, '03-range-error', 'Range filter: a reversed range is refused', [
    'Nothing is sent to the server until the range is valid.',
  ])
})

test('4. properties list: units table with floor, tenant and amount due', async ({ page }) => {
  const api = await mockApi(page, PROPERTY_LIST)
  await page.goto('/en/agency/properties')
  await page.getByTestId('property-units-toggle').click()
  await expect(page.getByTestId('unit-floor-A1')).toBeVisible()
  await mark(page.getByTestId('unit-floor-A1'), '1 new Floor column', true)
  await mark(page.getByTestId('unit-due-A1'), '2 real amount due', true)
  await mark(
    page.getByTestId('property-units').getByText('Aya Traoré'),
    '3 tenant from the unit',
    true,
  )
  expect(api.calls('GET /leases')).toHaveLength(0)
  await snap(page, '04-units-table', 'Units table', [
    'Tenant, dates, rent and Due all come with the unit: no request per lease (the Network tab shows no GET /leases).',
    'The Due column used to be a dash. The Floor column is new.',
    'The property card no longer shows invented “rent collected” and “open repairs”.',
  ])
})

test('5. property page: landmark, tour link and ownership', async ({ page }) => {
  await mockApi(page, {
    ...PROPERTY_LIST,
    'GET /properties/property-1': ok({ property: PROPERTY }),
    'GET /properties/property-1/units': ok({ units: PROPERTY.units }),
    'GET /properties/property-1/units/stats': ok({
      property_id: 'property-1',
      total_units: 4,
      available_units: 1,
      rented_units: 3,
      owner_occupied_units: 0,
      maintenance_units: 0,
      renovation_units: 0,
      reserved_units: 0,
      inactive_units: 0,
      occupancy_rate: 75,
    }),
    'GET /properties/property-1/engagements': ok([]),
    'GET /owners/owner-1': ok(OWNER),
    'GET /leases': paged([]),
    'GET /expenses': paged([]),
  })
  await page.goto('/en/agency/properties/property-1')
  await expect(page.getByTestId('property-detail-header')).toBeVisible()
  await expect(page.getByTestId('kpi-occupancy-hint')).toBeVisible()
  await mark(page.getByTestId('kpi-occupancy'), '5 occupancy from GET /units/stats', true)
  await mark(page.getByTestId('property-landmark'), '1 landmark')
  await mark(page.getByTestId('property-tour-link'), '2 virtual tour (https only)')
  await mark(page.getByTestId('property-kpis'), '3 three cards: no invented rent')
  await mark(page.getByRole('region', { name: 'Characteristics' }), '4 new Ownership tile')
  await snap(page, '05-property-page', 'Property page', [
    'Landmark and the virtual tour link now show. A tour address that is not https is never a link.',
    'The “rent collected” card is gone until the API provides it.',
    'The Characteristics strip has an Ownership tile for a multi-unit property.',
  ])
})

test('6. property rental tab: deposit, terms and contract', async ({ page }) => {
  await mockApi(page, {
    ...PROPERTY_LIST,
    'GET /properties/property-1': ok({
      property: { ...PROPERTY, is_multi_unit: false, units: null },
    }),
    'GET /properties/property-1/engagements': ok([]),
    'GET /owners/owner-1': ok(OWNER),
    'GET /expenses': paged([]),
    'GET /leases': LEASES,
  })
  await page.goto('/en/agency/properties/property-1?tab=rental')
  const rows = page.getByTestId('lease-row')
  await expect(rows).toHaveCount(3)
  await mark(page.getByRole('columnheader', { name: 'Deposit' }), '1 Deposit column')
  await mark(rows.nth(0).getByTestId('lease-terms'), '2 payment terms', true)
  await mark(rows.nth(0).getByTestId('lease-contract-link'), '3 signed contract link', true)
  await mark(rows.nth(1).getByTestId('lease-contract-onfile'), '4 unsafe address: not a link', true)
  await snap(page, '06-rental-tab', 'Property → Rental tab: lease details', [
    'Deposit, payment terms (day due, grace days, late fee) and the contract are new.',
    'The second lease has a javascript: address: shown as “On file”, never clickable.',
  ])
})

test('7. owner page: titles', async ({ page }) => {
  await mockApi(page, {
    'GET /owners': paged([OWNER]),
    'GET /owners/stats': ok(STATS),
    'GET /owners/owner-1': ok({
      ...OWNER,
      version: 1,
      invitation_status: 'none',
      has_linked_user: false,
      has_identity_docs: false,
      owner_type: 'company',
      first_name: '',
      last_name: '',
      company_name: 'Baobab Immobilier',
      manager_name: 'Yao Kouadio',
      salutation: 'dr',
      manager_salutation: 'mrs',
    }),
    'GET /owners/owner-1/bank-accounts': ok([]),
    'GET /owners/owner-1/documents': paged([]),
    'GET /owners/owner-1/properties': ok({ properties: [], total: 0 }),
  })
  await page.goto('/en/agency/owners/owner-1')
  await mark(page.getByTestId('owner-salutation'), '1 owner title')
  await mark(page.getByTestId('owner-manager-name'), '2 representative’s title')
  await snap(page, '07-owner-page', 'Owner page', [
    'The owner’s title and the representative’s title now show. An unknown code is never displayed.',
  ])
})

test('8. engagement edit: start date locked', async ({ page }) => {
  await mockApi(page, {
    'GET /engagements': paged([engagement()]),
    'GET /engagements/eng-1': ok(engagement()),
    'GET /properties': paged([PROPERTY]),
    'GET /properties/property-1': ok({ property: PROPERTY }),
    'GET /properties/property-1/engagements': ok([engagement()]),
    'GET /owners/owner-1': ok(OWNER),
  })
  await page.goto('/en/agency/engagements/eng-1/edit')
  await expect(page.getByTestId('engagement-form')).toBeVisible()
  await mark(page.getByTestId('engagement-start'), '1 start date locked (greyed out)')
  await mark(page.getByText("The start date can't change", { exact: false }), '2 why')
  await snap(page, '08-engagement-edit', 'Engagement edit: active engagement', [
    'The start date of an active or paused engagement is disabled, with the reason below it.',
    'Saving never sends the locked start date.',
  ])
})

test('9. engagement page: owner title and leases', async ({ page }) => {
  await mockApi(page, {
    'GET /engagements': paged([engagement()]),
    'GET /engagements/eng-1': ok(engagement()),
    'GET /properties/property-1': ok({ property: PROPERTY }),
    'GET /properties/property-1/engagements': ok([engagement()]),
    'GET /owners/owner-1': ok(OWNER),
    'GET /leases': LEASES,
  })
  await page.goto('/en/agency/engagements/eng-1')
  await expect(page.getByTestId('engagement-lease-row')).toHaveCount(3)
  await mark(page.getByTestId('engagement-leases'), '1 new Leases card')
  await mark(page.getByTestId('engagement-owner'), '2 owner title (Mrs)')
  await mark(
    page.getByTestId('engagement-lease-row').first().getByTestId('lease-deposit'),
    '3 deposit',
    true,
  )
  await snap(page, '09-engagement-page', 'Engagement page', [
    'The Leases card lists the leases signed under this rental engagement (GET /leases?engagement_id=).',
    'It shows deposit, payment terms and the contract too. The owner’s title shows before the name.',
  ])
})

test('10. engagement form: no-owner error in plain words', async ({ page }) => {
  await mockApi(page, {
    'GET /engagements': paged([engagement()]),
    'GET /properties': paged([PROPERTY]),
    'GET /properties/property-1': ok({ property: PROPERTY }),
    'GET /properties/property-1/engagements': ok([engagement()]),
    'GET /owners/owner-1': ok(OWNER),
    'POST /engagements': fail(400, 'ENGAGEMENT_PROPERTY_HAS_NO_OWNER', 'raw backend text'),
  })
  await page.goto('/en/agency/engagements/new?property_id=property-1&type=rental')
  await expect(page.getByTestId('engagement-property')).toContainText('Résidence Test')
  await page.getByTestId('engagement-start').click()
  await page.locator('[data-reka-calendar-cell-trigger]:not([data-outside-view])').first().click()
  await page.getByTestId('commission-rate').fill('8')
  await page.getByTestId('engagement-save').click()
  await mark(
    page.getByTestId('engagement-form-error'),
    '1 clear message (was “could not be saved”)',
  )
  await snap(page, '10-engagement-error', 'New engagement: property without an owner', [
    'The backend code ENGAGEMENT_PROPERTY_HAS_NO_OWNER is turned into a sentence. The backend’s own text is never shown.',
  ])
})

test('11. owners list: invitation could not be sent', async ({ page }) => {
  await mockApi(page, {
    'GET /owners': paged([]),
    'GET /owners/stats': ok(STATS),
    'POST /owners': ok({
      ...OWNER,
      id: 'owner-9',
      owner_type: 'company',
      first_name: '',
      last_name: '',
      company_name: 'Baobab Immobilier',
      owner_code: 'P-00042',
      invitation_status: 'failed',
      invitation_error: 'dial tcp: connection refused',
    }),
  })
  await page.goto('/en/agency/owners/new')
  await page.getByTestId('owner-type-company').click()
  await page.locator('input[name="company_name"]').fill('Baobab Immobilier')
  await page.locator('input[name="manager_name"]').fill('Yao Kouadio')
  await page.locator('input[name="email"]').fill('contact@baobab.example')
  await page.getByTestId('owner-form-submit').click()
  await expect(page.getByTestId('owner-notice')).toBeVisible()
  await mark(page.getByTestId('owner-notice'), '1 owner created, invitation failed')
  await mark(page.getByTestId('owner-notice-invite'), '2 link to resend')
  await snap(page, '11-owner-invitation', 'After creating an owner: the invitation failed', [
    'The owner is created, and the page says the portal invitation was not sent, with a link to try again.',
    'The raw error (“connection refused”) is not shown.',
  ])
})

test('12. new owner: phone error under the field', async ({ page }) => {
  await mockApi(page, {
    'GET /owners': paged([]),
    'GET /owners/stats': ok(STATS),
    'POST /owners': fail(400, 'INVALID_PHONE', 'backend text'),
  })
  await page.goto('/en/agency/owners/new')
  await page.getByTestId('owner-type-company').click()
  await page.locator('input[name="company_name"]').fill('Baobab Immobilier')
  await page.locator('input[name="manager_name"]').fill('Yao Kouadio')
  await page.locator('input[name="email"]').fill('contact@baobab.example')
  await page.getByTestId('owner-form-submit').click()
  const message = page.getByText('Enter a valid phone number', { exact: false })
  await expect(message).toBeVisible()
  await mark(message, '1 error on the phone field')
  await snap(page, '12-owner-phone-error', 'New owner: backend error INVALID_PHONE', [
    'The backend’s 400 code is mapped to the phone field, in the user’s language.',
  ])
})

const IMPORT_CSV =
  'email,first_name,last_name,phone,City\n' +
  'yao@example.com,Yao,Kouadio,+225 05 00 00 00 00,Abidjan\n' +
  ',Fatou,Dosso,+225 01 00 00 00 00,Bouaké\n' +
  'aya@example.com,Aya,Traoré,+225 07 00 00 00 00,Yamoussoukro\n'

async function openImportDialog(page: Page) {
  await page.goto('/en/agency/owners')
  await expect(page.getByTestId('owner-row')).toHaveCount(1)
  await page.getByTestId('add-owner').click()
  await page.getByTestId('owners-import').click()
  await expect(page.getByTestId('owner-import-dialog')).toBeVisible()
}
const IMPORT_BASE = { 'GET /owners': paged([OWNER]), 'GET /owners/stats': ok(STATS) }

test('13. import owners: choose a file', async ({ page }) => {
  await mockApi(page, IMPORT_BASE)
  await openImportDialog(page)
  await mark(page.getByTestId('owner-import-template'), '1 template', true)
  await mark(page.getByTestId('owner-import-dropzone'), '2 drop a file or browse')
  await snap(page, '13-import-choose', 'Import owners: choose a file', [
    'Three steps: get the template, choose a file, review it.',
    'The file can be dropped on the zone or picked from the computer; the footer says what is missing.',
  ])
})

test('14. import owners: review before importing', async ({ page }) => {
  await mockApi(page, IMPORT_BASE)
  await openImportDialog(page)
  await page.getByTestId('owner-import-file').setInputFiles({
    name: 'owners.csv',
    mimeType: 'text/csv',
    buffer: Buffer.from(IMPORT_CSV),
  })
  await expect(page.getByTestId('owner-import-table')).toBeVisible()
  await mark(page.getByTestId('owner-import-chosen'), '1 the file, with Remove', true)
  await mark(page.getByTestId('owner-import-unread'), '2 columns that may be ignored')
  await mark(page.getByTestId('owner-import-table'), '3 first rows, to check')
  await mark(page.getByTestId('owner-import-missing-email'), '4 missing email')
  await mark(page.getByTestId('owner-import-submit'), '5 says how many', true)
  await snap(page, '14-import-review', 'Import owners: review before importing', [
    'The first rows of the file are shown, with the Row numbers the report uses afterwards.',
    'A column the import may ignore is starred; an empty email is flagged where it is.',
    'The footer and the button say how many owners will be imported.',
  ])
})

test('15. import owners: result', async ({ page }) => {
  await mockApi(page, {
    ...IMPORT_BASE,
    'POST /imports/owners': ok({
      created: 1,
      total_rows: 3,
      errors: ['row 2: missing required field: email'],
      warnings: ['row 3: unknown salutation'],
    }),
  })
  await openImportDialog(page)
  await page.getByTestId('owner-import-file').setInputFiles({
    name: 'owners.csv',
    mimeType: 'text/csv',
    buffer: Buffer.from(IMPORT_CSV),
  })
  await page.getByTestId('owner-import-submit').click()
  await expect(page.getByTestId('owner-import-result')).toBeVisible()
  await mark(page.getByTestId('owner-import-summary'), '1 what happened')
  await mark(page.getByTestId('owner-import-rows'), '2 rows to fix, by number', true)
  await snap(page, '15-import-result', 'Import owners: result', [
    'Counts of owners created, skipped and not imported.',
    'Rows that failed are listed by number only: the server’s own wording is never shown.',
  ])
})

test('16. properties: export menu and result', async ({ page }) => {
  await mockApi(page, {
    ...PROPERTY_LIST,
    'GET /properties/export': [
      200,
      'property_id,property_code,title,property_type,status,address,district,estate,lot_number,block,parcel,city,neighborhood,region,country,owner_id,owner_name,owner_code,legacy_property_id,legacy_owner_id\np1,VT-1,Residence Test,villa,available,Rue 1,,,,,,Abidjan,Cocody,,CI,o1,Awa Kone,P-1,,\n',
      'text/csv',
    ],
  })
  await page.goto('/en/agency/properties')
  await expect(page.getByTestId('property-card')).toHaveCount(1)
  await page.getByTestId('properties-export-menu').click()
  await page.getByTestId('properties-export-all-statuses').click()
  await mark(
    page.getByTestId('properties-export-all-statuses'),
    '1 also sold, terminated, inactive',
  )
  await mark(page.getByTestId('properties-export'), '2 download the CSV', true)
  await snap(page, '16-properties-export-menu', 'Properties: Export all', [
    'Exports every property of the agency (not only the page or the filters). The option adds sold, terminated and inactive ones.',
  ])
  const download = page.waitForEvent('download')
  await page.getByTestId('properties-export').click()
  await download
  await expect(page.getByTestId('property-export-notice')).toBeVisible()
  await mark(page.getByTestId('property-export-notice'), '1 what happened')
  await snap(page, '17-properties-export-done', 'Properties: after the export', [
    'The file downloads and a notice says how many properties it holds.',
  ])
})
