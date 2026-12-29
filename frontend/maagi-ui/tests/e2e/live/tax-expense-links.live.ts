/**
 * Live end-to-end (real dev backend, no mocks): property tax paid through owner expenses, linked to the owners' tax
 * files (property tax redesign P0.4e).
 *
 * The audit lists the agency's paid property tax expenses; nothing is linked without the agency's choice (the imported
 * expense carries only its statement's date, so it may have paid that year or the year before). One expense is
 * linked from the page to a tax file it can pay, another set aside as an earlier year, and both are undone.
 *
 *   LIVE_PASSWORD=... npx playwright test --project=live tests/e2e/live/tax-expense-links.live.ts --workers=1
 *
 * Leaves behind: the ended link (the expense is not linked, as before). Env: see support/session.ts.
 */
import { expect, test } from '@playwright/test'
import { api, canSignIn, openSession, signIn, type LiveSession } from './support/session'

interface Expense {
  expense_id: string
  amount: number
  link?: { id: string; kind: string; applied: number; pending: number }
  choices: { dossier_id: string }[]
  years: number[]
}
interface Audit { expenses: Expense[]; count: number; unlinked_count: number; legacy_instalments_without_file: number }

let session: LiveSession

test.beforeAll(async ({ request }) => {
  test.skip(!canSignIn, 'LIVE_PASSWORD or LIVE_SESSION_FILE is not set')
  session = await openSession(request)
})

async function audit(request: Parameters<typeof api>[0]): Promise<Audit> {
  const res = await api(request, session).get('/tax/expense-links')
  expect(res.ok(), await res.text()).toBeTruthy()
  return (await res.json()).data as Audit
}

test('audit, link a chosen tax file from the page, set one aside as an earlier year, undo both', async ({ page, request }) => {
  const before = await audit(request)
  test.skip(before.count === 0, 'no paid property tax expense of an owner on this environment')
  for (const e of before.expenses) expect(e.years).toHaveLength(2)
  const target = before.expenses.find((e) => !e.link && e.choices.length > 0)
  const aside = before.expenses.find((e) => !e.link && e.expense_id !== target?.expense_id)
  test.skip(!target || !aside, 'not enough expenses to link on this environment')

  await signIn(page, session)
  await page.goto('/property-tax/register')
  await page.getByTestId('tax-register-expense-links').click()
  await expect(page.getByTestId('tax-expense-links')).toBeVisible()
  await expect(page.getByTestId('tax-expense-link-suggested')).toHaveCount(0)
  await expect(page.getByTestId(`tax-expense-file-${target!.expense_id}`)).toHaveValue('')
  await page.getByTestId(`tax-expense-file-${target!.expense_id}`).selectOption(target!.choices[0].dossier_id)
  await page.getByTestId(`tax-expense-link-${target!.expense_id}`).click()
  await page.getByTestId(`tax-expense-file-${aside!.expense_id}`).selectOption('__earlier_year__')
  await page.getByTestId(`tax-expense-link-${aside!.expense_id}`).click()

  let linked: Expense | undefined
  let setAside: Expense | undefined
  await expect.poll(async () => {
    const a = await audit(request)
    linked = a.expenses.find((e) => e.expense_id === target!.expense_id)
    setAside = a.expenses.find((e) => e.expense_id === aside!.expense_id)
    return `${linked?.link?.kind ?? ''}/${setAside?.link?.kind ?? ''}`
  }, { timeout: 30_000 }).toBe('tax_file/earlier_year')
  expect(linked!.link!.applied + linked!.link!.pending).toBe(target!.amount)

  for (const e of [linked!, setAside!]) {
    const ended = await api(request, session).patch(`/tax/expense-links/${e.link!.id}`, { action: 'unlink' })
    expect(ended.ok(), await ended.text()).toBeTruthy()
  }
  const after = await audit(request)
  for (const id of [target!.expense_id, aside!.expense_id]) expect(after.expenses.find((e) => e.expense_id === id)?.link).toBeFalsy()
})
