/**
 * Live end-to-end (real dev backend, no mocks): the instalment terms printed on a DGI notice (property tax redesign
 * P0.2e).
 *
 * On the test owner "E2E Tax": the tax file offers the year's instalment terms and shows the notice's; on a notice
 * none of whose instalments is paid or being paid, the terms are changed (four instalments become two or the
 * reverse) and the instalments follow, then put back. A notice with a paid instalment refuses the change.
 *
 *   LIVE_PASSWORD=... npx playwright test --project=live tests/e2e/live/tax-notice-instalment-terms.live.ts --workers=1
 *
 * Leaves behind: the notice with its original terms (its unpaid instalments are recreated). Env: see support/session.ts.
 */
import { expect, test } from '@playwright/test'
import { api, canSignIn, openSession, signIn, type LiveSession } from './support/session'

interface Option { terms: string; dates: string[] }
interface Obligation { id: string; status: string; paid: { amount: number }; allocated?: { amount: number } }
interface Notice { id: string; status: string; instalment_terms: string }
interface TaxFile {
  id: string
  status: string
  notices: Notice[]
  obligations: Obligation[]
  instalment_terms_options: Option[]
  default_instalment_terms: string
}

let session: LiveSession
const files: TaxFile[] = []

test.beforeAll(async ({ request }) => {
  test.skip(!canSignIn, 'LIVE_PASSWORD or LIVE_SESSION_FILE is not set')
  session = await openSession(request)
  const c = api(request, session)
  const reg = (await (await c.get('/tax/register?search=E2E%20Tax')).json()).data as { rows: { dossier_id: string }[] }
  for (const r of reg.rows ?? []) {
    const f = (await (await c.get(`/tax/dossiers/${r.dossier_id}`)).json()).data as TaxFile
    if (f.status === 'open' && f.notices.some((n) => n.status === 'recorded')) files.push(f)
  }
  test.skip(files.length === 0, 'the test owner "E2E Tax" has no open tax file with a notice')
})

test('the tax file shows the notice\'s terms; a notice with a paid instalment refuses a change', async ({ page, request }) => {
  const c = api(request, session)
  const live = (o: Obligation) => o.status !== 'cancelled'
  const untouched = files.find((f) => f.obligations.filter(live).every((o) => o.paid.amount === 0 && o.status !== 'paid' && o.status !== 'partial'))
  const paid = files.find((f) => f.obligations.some((o) => o.paid.amount > 0))
  const any = untouched ?? paid ?? files[0]
  expect(any.instalment_terms_options.length).toBeGreaterThan(1)

  await signIn(page, session)
  await page.goto(`/property-tax/tax-files/${any.id}`)
  await expect(page.getByTestId('notice-instalment-terms-line')).toBeVisible()

  if (paid) {
    const n = paid.notices.find((x) => x.status === 'recorded')!
    const other = paid.instalment_terms_options.find((o) => o.terms !== (n.instalment_terms || paid.default_instalment_terms))!
    const refused = await c.patch(`/tax/notices/${n.id}`, { action: 'set_instalment_terms', instalment_terms: other.terms })
    expect(refused.status()).toBe(409)
    expect(JSON.stringify(await refused.json())).toContain('tax.assessment.instalments_in_use')
  }

  test.skip(!paid, 'no notice of the test owner has a paid instalment')
})

test('terms changed on a notice free of payments: the instalments follow, then are put back', async ({ request }) => {
  const c = api(request, session)
  const live = (o: Obligation) => o.status !== 'cancelled'
  const untouched = files.find((f) => f.obligations.filter(live).every((o) => o.paid.amount === 0 && o.status !== 'paid' && o.status !== 'partial'))
  test.skip(!untouched, 'no notice of the test owner is free of payments')
  const f = untouched!
  const n = f.notices.find((x) => x.status === 'recorded')!
  const original = n.instalment_terms || f.default_instalment_terms
  const before = f.obligations.filter(live).length
  const other = f.instalment_terms_options.find((o) => o.dates.length !== before)!
  const changed = await c.patch(`/tax/notices/${n.id}`, { action: 'set_instalment_terms', instalment_terms: other.terms })
  expect(changed.ok(), await changed.text()).toBeTruthy()
  try {
    const after = (await (await c.get(`/tax/dossiers/${f.id}`)).json()).data as TaxFile
    expect(after.notices.find((x) => x.id === n.id)!.instalment_terms).toBe(other.terms)
    expect(after.obligations.filter(live)).toHaveLength(other.dates.length)
  } finally {
    const back = await c.patch(`/tax/notices/${n.id}`, { action: 'set_instalment_terms', instalment_terms: original })
    expect(back.ok(), await back.text()).toBeTruthy()
  }
  const restored = (await (await c.get(`/tax/dossiers/${f.id}`)).json()).data as TaxFile
  expect(restored.obligations.filter(live)).toHaveLength(before)
})
