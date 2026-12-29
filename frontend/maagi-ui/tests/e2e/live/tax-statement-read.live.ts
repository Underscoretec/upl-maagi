/**
 * Live end-to-end (real dev backend, no mocks): reading a DGI account statement downloaded from the DGI (property tax
 * redesign P0.5d).
 *
 * The agency starts a statement for the test owner "E2E Tax", adds a PDF with a text layer laid out like the DGI's
 * downloaded statement (made-up rows, payments and withholdings; no account number, so the test owner's own number is
 * not needed) and clicks "Read the file": the draft fills with the rows, the payments booked by the DGI and the tax
 * withheld by renters, ready to check and record.
 *
 *   LIVE_PASSWORD=... npx playwright test --project=live tests/e2e/live/tax-statement-read.live.ts --workers=1
 *
 * Leaves behind: one draft statement labelled "E2E statement read test" (drafts record nothing). Env: see
 * support/session.ts.
 */
import { expect, test, type APIRequestContext } from '@playwright/test'
import { api, canSignIn, openSession, signIn, type LiveSession } from './support/session'

let session: LiveSession

async function data<T>(res: Awaited<ReturnType<APIRequestContext['get']>>): Promise<T> {
  expect(res.ok(), await res.text()).toBeTruthy()
  return (await res.json()).data as T
}

const STATEMENT = [
  '                                                     Republique de Cote d Ivoire                              Date                    10/11/2026 09:15:42',
  '                                                        des Finances et du Budget                             Raison Sociale          E2E TAX TEST',
  '',
  'FICHE DE COMPTE                                    IMPOT: Impot Foncier',
  'PARTIE 1 - DETAIL DES EMISSIONS',
  '   1     2019900000001       TF/001       905     Impots fonciers Exemple       2019             500 000                0              0            0         200 000             0         300 000',
  '   2     2023990000003       TF/001       905     Impots fonciers Exemple       2023           1 200 000                0              0            0         300 000             0         900 000',
  '                                                          TOTAL GENERAL DES EMISSIONS         1 700 000                0              0            0         500 000             0       1 200 000',
  'FICHE DE COMPTE                                    IMPOT: Impot Foncier',
  'PARTIE 2 - DETAIL DES REGLEMENTS',
  '   1     2019900000001         CHB21020100001             Cheque                01/02/2021           01/02/2021             QUIT21020100001                200 000                     0',
  '   2     2023990000003         VIR23050500002             Virement bancaire     05/05/2023           08/05/2023             QUIT23050800002                300 000                     0',
  '                                                                                               TOTAL GENERAL DES REGLEMENTS                      500 000                     0',
  'FICHE DE COMPTE                                    IMPOT: Impot Foncier',
  'PARTIE 3 - DETAIL DES REGULARISATIONS IPR',
  '   1   2023990000003     IPR001       905    Impots fonciers Exemple    8888888Y      SOCIETE LOCATAIRE SA    IRL          VIR24011500009          QUIT24011500009    15/01/2024              120 000             120 000',
  'PARTIE 4 - DETAIL DES IPR A AFFECTER',
  '    1        IPR002         QUIT26030100010      VIR26030100010   8888888Y        SOCIETE LOCATAIRE SA      905          IRL                    60 000                   0              60 000',
]

/** A one-page PDF with the lines as text (Courier), so the reader gets them back laid out as printed. */
function statementPdf(lines: string[]): Buffer {
  const esc = (s: string) => s.replace(/\\/g, '\\\\').replace(/\(/g, '\\(').replace(/\)/g, '\\)')
  const height = 40 + lines.length * 9
  const ops = ['BT', '/F1 6 Tf', ...lines.map((l, i) => `1 0 0 1 20 ${height - 20 - i * 9} Tm (${esc(l)}) Tj`), 'ET'].join('\n')
  const objects = [
    '<< /Type /Catalog /Pages 2 0 R >>',
    '<< /Type /Pages /Kids [3 0 R] /Count 1 >>',
    `<< /Type /Page /Parent 2 0 R /MediaBox [0 0 1400 ${height}] /Resources << /Font << /F1 5 0 R >> >> /Contents 4 0 R >>`,
    `<< /Length ${Buffer.byteLength(ops, 'latin1')} >>\nstream\n${ops}\nendstream`,
    '<< /Type /Font /Subtype /Type1 /BaseFont /Courier /Encoding /WinAnsiEncoding >>',
  ]
  let out = '%PDF-1.4\n'
  const offsets: number[] = []
  objects.forEach((o, i) => {
    offsets.push(Buffer.byteLength(out, 'latin1'))
    out += `${i + 1} 0 obj\n${o}\nendobj\n`
  })
  const xref = Buffer.byteLength(out, 'latin1')
  out += `xref\n0 ${objects.length + 1}\n0000000000 65535 f \n` + offsets.map((o) => `${String(o).padStart(10, '0')} 00000 n \n`).join('')
  out += `trailer\n<< /Size ${objects.length + 1} /Root 1 0 R >>\nstartxref\n${xref}\n%%EOF\n`
  return Buffer.from(out, 'latin1')
}

test.beforeAll(async ({ request }) => {
  test.skip(!canSignIn, 'LIVE_PASSWORD or LIVE_SESSION_FILE is not set')
  session = await openSession(request)
  const owners = await data<{ items: { first_name: string; last_name: string }[] }>(await api(request, session).get('/owners?search=E2E%20Tax&page_size=50'))
  test.skip(!owners.items.some((o) => o.first_name === 'E2E' && o.last_name === 'Tax'), 'the test owner "E2E Tax" does not exist on this environment')
})

test('a statement downloaded from the DGI is read from its file into the draft', async ({ page, request }) => {
  await signIn(page, session)
  await page.goto('/property-tax/statements/new')
  await expect(page.getByTestId('tax-statement')).toBeVisible()
  await page.getByTestId('statement-taxpayer').click()
  await page.getByTestId('statement-taxpayer-search').fill('E2E Tax')
  await page.locator('[data-testid^="statement-taxpayer-option-"]').first().click()
  await page.getByTestId('statement-file').setInputFiles({ name: 'fiche-de-compte.pdf', mimeType: 'application/pdf', buffer: statementPdf(STATEMENT) })

  await page.getByTestId('statement-read-file').click()
  await expect(page).toHaveURL(/\/property-tax\/statements\/[0-9a-f-]{36}$/)
  await expect(page.getByTestId('statement-read-notice')).toContainText('E2E TAX TEST')
  await expect(page.getByTestId('statement-year-0')).toHaveValue('2019')
  await expect(page.getByTestId('statement-year-1')).toHaveValue('2023')
  await expect(page.getByTestId('statement-payments')).toBeVisible()
  await expect(page.getByTestId('statement-payment-1')).toContainText('QUIT23050800002')
  await expect(page.getByTestId('statement-withholdings-applied')).toContainText('SOCIETE LOCATAIRE SA')
  await expect(page.getByTestId('statement-withholdings-unapplied')).toContainText('QUIT26030100010')
  await expect(page.getByTestId('statement-status')).toContainText('Draft')

  const id = page.url().split('/').pop()!
  const c = api(request, session)
  const s = await data<{ read_from_file: boolean; rows: unknown[]; payments: { receipt_number: string }[]; withholdings: { part: number }[]; statement_at: string }>(
    await c.get(`/tax/account-statements/${id}`)
  )
  expect(s.read_from_file).toBe(true)
  expect(s.rows).toHaveLength(2)
  expect(s.payments.map((p) => p.receipt_number)).toEqual(['QUIT21020100001', 'QUIT23050800002'])
  expect(s.withholdings.map((w) => w.part)).toEqual([3, 4])
  expect(s.statement_at).toBe('2026-11-10T09:15:42Z')
  await c.patch(`/tax/account-statements/${id}`, { tax_label: 'E2E statement read test' })
})
