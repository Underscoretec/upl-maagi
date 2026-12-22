import { readFileSync } from 'node:fs'

import { expect, test, type Page } from '@playwright/test'

import { fail, mockApi, ok, paged } from './support/api'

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
  properties_count: 1,
}
const STATS = {
  total: { count: 1, previous_month: 1, change: 0 },
  by_status: { active: { count: 1, previous_month: 1, change: 0 } },
  by_owner_type: { individual: { count: 1, previous_month: 1, change: 0 } },
}
const BASE = { 'GET /owners': paged([OWNER]), 'GET /owners/stats': ok(STATS) }

const GOOD_CSV =
  'email,first_name,last_name,phone\nyao@example.com,Yao,Kouadio,+2250500000000\nfatou@example.com,Fatou,Dosso,+2250100000000\n'
const csvFile = (content: string, name = 'owners.csv') => ({
  name,
  mimeType: 'text/csv',
  buffer: Buffer.from(content),
})

const openImport = async (page: Page) => {
  await page.goto('/en/agency/owners')
  await expect(page.getByTestId('owner-row')).toHaveCount(1)
  await page.getByTestId('add-owner').click()
  await page.getByTestId('owners-import').click()
  await expect(page.getByTestId('owner-import-dialog')).toBeVisible()
}
const choose = (page: Page, content: string, name?: string) =>
  page.getByTestId('owner-import-file').setInputFiles(csvFile(content, name))
const submit = (page: Page) => page.getByTestId('owner-import-submit')

const VIEWER = {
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
        permissions: [{ slug: 'owners:read' }, { slug: 'owners:create' }],
      },
    },
    access_token: 'access-token',
    refresh_token: 'refresh-token-2',
    expires_in: 900,
  }),
}

test.describe('the Import owners menu item', () => {
  test('is a working item, not "coming soon", for a user who may import', async ({ page }) => {
    await mockApi(page, BASE)
    await page.goto('/en/agency/owners')
    await expect(page.getByTestId('owner-row')).toHaveCount(1)
    await page.getByTestId('add-owner').click()
    const item = page.getByTestId('owners-import')
    await expect(item).toContainText('Import owners')
    await expect(item).not.toHaveAttribute('data-disabled', '')
    await expect(item).not.toContainText('Coming soon')
  })

  test('is off for a user without the import permission, and says so', async ({ page }) => {
    await mockApi(page, { ...BASE, ...VIEWER })
    await page.goto('/en/agency/owners')
    await expect(page.getByTestId('owner-row')).toHaveCount(1)
    await page.getByTestId('add-owner').click()
    const item = page.getByTestId('owners-import')
    await expect(item).toHaveAttribute('data-disabled', '')
    await expect(item).toContainText('Not allowed')
  })
})

test.describe('the import dialog', () => {
  test('offers a template with the columns the import reads', async ({ page }) => {
    await mockApi(page, BASE)
    await openImport(page)
    const download = page.waitForEvent('download')
    await page.getByTestId('owner-import-template').click()
    const file = await download
    expect(file.suggestedFilename()).toBe('owners-import-template.csv')
    const bytes = readFileSync((await file.path())!)
    expect([...bytes.subarray(0, 3)]).toEqual([0xef, 0xbb, 0xbf])
    const text = bytes.toString('utf8')
    expect(text.split('\n')[0]).toContain('owner_type,first_name,last_name,company_name')
    expect(text).toContain('address_street')
    // The server's own template has columns this import does not read.
    expect(text).not.toMatch(/(^|,)(city|province|postal_code)(,|\n)/)
  })

  test('shows what is in the file before anything is sent', async ({ page }) => {
    const api = await mockApi(page, BASE)
    await openImport(page)
    await expect(submit(page)).toBeDisabled()
    await choose(page, GOOD_CSV)
    await expect(page.getByTestId('owner-import-filename')).toHaveText('owners.csv')
    await expect(page.getByTestId('owner-import-rowcount')).toContainText('2 owners found')
    await expect(page.getByTestId('owner-import-unread')).toHaveCount(0)
    await expect(submit(page)).toBeEnabled()
    expect(api.calls('POST /imports/owners')).toHaveLength(0)
  })

  test('warns about columns that may be ignored, and a missing email, without blocking', async ({
    page,
  }) => {
    await mockApi(page, BASE)
    await openImport(page)
    await choose(page, 'first_name,last_name,city,Province\nYao,Kouadio,Abidjan,\n')
    await expect(page.getByTestId('owner-import-unread')).toContainText('city, province')
    await expect(page.getByTestId('owner-import-noemail')).toBeVisible()
    await expect(submit(page)).toBeEnabled()
  })

  test('reads a semicolon file saved by a French spreadsheet', async ({ page }) => {
    await mockApi(page, BASE)
    await openImport(page)
    await choose(page, '\uFEFFemail;first_name;last_name\r\nyao@example.com;Yao;Kouadio\r\n')
    await expect(page.getByTestId('owner-import-rowcount')).toContainText('1 owner found')
    await expect(page.getByTestId('owner-import-unread')).toHaveCount(0)
  })

  test('sends the file, then reports what was created and refreshes the list', async ({ page }) => {
    const api = await mockApi(page, {
      ...BASE,
      'POST /imports/owners': ok({ created: 2, errors: [], warnings: [], total_rows: 2 }),
    })
    await openImport(page)
    await choose(page, GOOD_CSV)
    const before = api.calls('GET /owners').length
    await submit(page).click()

    await expect(page.getByTestId('owner-import-summary')).toHaveText('2 owners were created.')
    await expect(page.getByTestId('owner-import-created')).toHaveText('2')
    await expect(page.getByTestId('owner-import-failed')).toHaveText('0')
    const sent = api.last('POST /imports/owners')
    expect(String(sent?.body)).toContain('filename="owners.csv"')
    expect(String(sent?.body)).toContain('yao@example.com')
    // The list and the cards are fetched again.
    await expect.poll(() => api.calls('GET /owners').length).toBeGreaterThan(before)
    await expect.poll(() => api.calls('GET /owners/stats').length).toBeGreaterThan(1)
    await page.getByTestId('owner-import-done').click()
    await expect(page.getByTestId('owner-import-dialog')).toHaveCount(0)
  })

  test('lists the rows that failed by number, never the server’s own words', async ({ page }) => {
    await mockApi(page, {
      ...BASE,
      'POST /imports/owners': ok({
        created: 1,
        total_rows: 3,
        errors: [
          'row 2: owner create failed: pq: duplicate key value violates unique constraint "uq_owner_email"',
          'row 3: missing required field: email',
        ],
        warnings: ['row 1: unknown salutation <b>x</b>'],
      }),
    })
    await openImport(page)
    await choose(page, GOOD_CSV)
    await submit(page).click()

    await expect(page.getByTestId('owner-import-summary')).toHaveText('1 owner was created.')
    await expect(page.getByTestId('owner-import-failed')).toHaveText('2')
    await expect(page.getByTestId('owner-import-rows')).toContainText('2, 3')
    await expect(page.getByTestId('owner-import-warned')).toContainText(
      '1 row was imported with a remark',
    )
    const dialog = page.getByTestId('owner-import-dialog')
    await expect(dialog).not.toContainText('duplicate key')
    await expect(dialog).not.toContainText('uq_owner_email')
    await expect(dialog).not.toContainText('unknown salutation')
  })

  test('says so when no owner was created', async ({ page }) => {
    await mockApi(page, {
      ...BASE,
      'POST /imports/owners': ok({ created: 0, total_rows: 2, errors: ['row 1: x', 'row 2: y'] }),
    })
    await openImport(page)
    await choose(page, GOOD_CSV)
    await submit(page).click()
    await expect(page.getByTestId('owner-import-summary')).toHaveText('No owner was created.')
    await expect(page.getByTestId('owner-import-rows')).toContainText('1, 2')
  })

  test('shows at most 20 failed rows, and how many more', async ({ page }) => {
    await mockApi(page, {
      ...BASE,
      'POST /imports/owners': ok({
        created: 0,
        errors: Array.from({ length: 35 }, (_, i) => `row ${i + 1}: x`),
      }),
    })
    await openImport(page)
    await choose(page, GOOD_CSV)
    await submit(page).click()
    const rows = page.getByTestId('owner-import-rows')
    await expect(rows).toContainText('20')
    await expect(rows).not.toContainText('21,')
    await expect(rows).toContainText('and 15 more')
  })

  test('can import another file after a result', async ({ page }) => {
    const api = await mockApi(page, {
      ...BASE,
      'POST /imports/owners': ok({ created: 2, total_rows: 2 }),
    })
    await openImport(page)
    await choose(page, GOOD_CSV)
    await submit(page).click()
    await expect(page.getByTestId('owner-import-result')).toBeVisible()
    await page.getByTestId('owner-import-another').click()
    await expect(page.getByTestId('owner-import-result')).toHaveCount(0)
    await expect(submit(page)).toBeDisabled()
    await choose(page, GOOD_CSV, 'second.csv')
    await submit(page).click()
    await expect(page.getByTestId('owner-import-result')).toBeVisible()
    expect(api.calls('POST /imports/owners')).toHaveLength(2)
  })

  test('starts empty each time it is opened', async ({ page }) => {
    await mockApi(page, BASE)
    await openImport(page)
    await choose(page, GOOD_CSV)
    await expect(page.getByTestId('owner-import-preview')).toBeVisible()
    await page.keyboard.press('Escape')
    await expect(page.getByTestId('owner-import-dialog')).toHaveCount(0)
    await page.getByTestId('add-owner').click()
    await page.getByTestId('owners-import').click()
    await expect(page.getByTestId('owner-import-preview')).toHaveCount(0)
    await expect(submit(page)).toBeDisabled()
  })
})

/** Drop files on the drop zone, as a user dragging from the desktop would. */
const dropFiles = (page: Page, files: { name: string; content: string }[]) =>
  page.getByTestId('owner-import-dropzone').evaluate((zone, items) => {
    const transfer = new DataTransfer()
    for (const item of items) {
      transfer.items.add(new File([item.content], item.name, { type: 'text/csv' }))
    }
    zone.dispatchEvent(
      new DragEvent('dragover', { dataTransfer: transfer, bubbles: true, cancelable: true }),
    )
    zone.dispatchEvent(
      new DragEvent('drop', { dataTransfer: transfer, bubbles: true, cancelable: true }),
    )
  }, files)

test.describe('reviewing the file before importing', () => {
  const REVIEW_CSV =
    'email,first_name,last_name,City\n' +
    'yao@example.com,Yao,Kouadio,Abidjan\n' +
    ',Fatou,Dosso,Bouaké\n' +
    'aya@example.com,<b>Aya</b>,Traoré,Yamoussoukro\n'

  test('shows the first rows in a table, with the numbers the report will use', async ({
    page,
  }) => {
    await mockApi(page, BASE)
    await openImport(page)
    await choose(page, REVIEW_CSV)
    const table = page.getByTestId('owner-import-table')
    await expect(table.getByRole('columnheader')).toHaveText([
      /^Row$/,
      /^email\s*$/,
      /^first_name\s*$/,
      /^last_name\s*$/,
      // A column the import may ignore says so, to screen readers too.
      /^City\s*\(may be ignored\)\s*\*$/,
    ])
    const rows = page.getByTestId('owner-import-sample-row')
    await expect(rows).toHaveCount(3)
    await expect(rows.nth(0)).toContainText('1')
    await expect(rows.nth(0)).toContainText('yao@example.com')
    await expect(rows.nth(2)).toContainText('Traoré')
    await expect(page.getByTestId('owner-import-showing')).toContainText(
      'Showing the first 3 of 3.',
    )
  })

  test('marks a column that may be ignored, and an email that is missing', async ({ page }) => {
    await mockApi(page, BASE)
    await openImport(page)
    await choose(page, REVIEW_CSV)
    await expect(page.getByTestId('owner-import-col-unread')).toHaveCount(1)
    await expect(page.getByTestId('owner-import-col-unread')).toContainText('City')
    await expect(page.getByTestId('owner-import-col-unread')).toHaveAttribute(
      'title',
      'may be ignored',
    )
    // Row 2 has no email: flagged where it happens.
    await expect(page.getByTestId('owner-import-missing-email')).toHaveCount(1)
    await expect(page.getByTestId('owner-import-sample-row').nth(1)).toContainText('missing')
  })

  test('shows file content as text, never as markup', async ({ page }) => {
    await mockApi(page, BASE)
    await openImport(page)
    await choose(page, REVIEW_CSV)
    const row = page.getByTestId('owner-import-sample-row').nth(2)
    await expect(row).toContainText('<b>Aya</b>')
    await expect(row.locator('b')).toHaveCount(0)
  })

  test('shows five rows at most, and says how many there are', async ({ page }) => {
    await mockApi(page, BASE)
    await openImport(page)
    const rows = Array.from({ length: 12 }, (_, i) => `o${i + 1}@example.com,Owner${i + 1},X`).join(
      '\n',
    )
    await choose(page, `email,first_name,last_name\n${rows}\n`)
    await expect(page.getByTestId('owner-import-sample-row')).toHaveCount(5)
    await expect(page.getByTestId('owner-import-showing')).toContainText(
      'Showing the first 5 of 12.',
    )
    await expect(page.getByTestId('owner-import-rowcount')).toContainText('12 owners found')
  })

  test('says how many columns the table leaves out', async ({ page }) => {
    await mockApi(page, BASE)
    await openImport(page)
    const names = Array.from({ length: 30 }, (_, i) => `extra_${i}`)
    await choose(
      page,
      `email,${names.join(',')}\na@example.com,${names.map(() => '1').join(',')}\n`,
    )
    await expect(page.getByTestId('owner-import-showing')).toContainText(
      '11 more columns are not shown.',
    )
  })

  test('the footer says what will be imported, and the button repeats it', async ({ page }) => {
    await mockApi(page, BASE)
    await openImport(page)
    await expect(page.getByTestId('owner-import-ready')).toHaveText('Choose a file to continue')
    await expect(submit(page)).toHaveText('Import')
    await choose(page, GOOD_CSV)
    await expect(page.getByTestId('owner-import-ready')).toHaveText('2 owners ready to import')
    await expect(submit(page)).toHaveText('Import 2 owners')
  })

  test('removes the file, and goes back to choosing', async ({ page }) => {
    await mockApi(page, BASE)
    await openImport(page)
    await choose(page, GOOD_CSV)
    await expect(page.getByTestId('owner-import-chosen')).toBeVisible()
    await page.getByTestId('owner-import-remove').click()
    await expect(page.getByTestId('owner-import-chosen')).toHaveCount(0)
    await expect(page.getByTestId('owner-import-dropzone')).toBeVisible()
    await expect(page.getByTestId('owner-import-table')).toHaveCount(0)
    await expect(submit(page)).toBeDisabled()
  })

  test('works with a file shaped like an export of owners', async ({ page }) => {
    await mockApi(page, BASE)
    await openImport(page)
    await choose(
      page,
      'owner_id,owner_code,email,first_name,last_name\nf330ffa8-b9c3-4a6d-8fc8-c0629691289a,P-49VDP,kou@example.fr,,\n',
      'testing.csv',
    )
    await expect(page.getByTestId('owner-import-filename')).toHaveText('testing.csv')
    await expect(page.getByTestId('owner-import-unread')).toHaveCount(0)
    await expect(submit(page)).toBeEnabled()
    await expect(submit(page)).toHaveText('Import 1 owner')
  })
})

test.describe('dragging a file in', () => {
  test('takes a dropped CSV and reviews it', async ({ page }) => {
    await mockApi(page, BASE)
    await openImport(page)
    await dropFiles(page, [{ name: 'dropped.csv', content: GOOD_CSV }])
    await expect(page.getByTestId('owner-import-filename')).toHaveText('dropped.csv')
    await expect(page.getByTestId('owner-import-sample-row')).toHaveCount(2)
    await expect(submit(page)).toBeEnabled()
  })

  test('takes one file only', async ({ page }) => {
    await mockApi(page, BASE)
    await openImport(page)
    await dropFiles(page, [
      { name: 'a.csv', content: GOOD_CSV },
      { name: 'b.csv', content: GOOD_CSV },
    ])
    await expect(page.getByTestId('owner-import-blocked')).toContainText('Drop one file at a time.')
    await expect(submit(page)).toBeDisabled()
  })

  test('checks a dropped file like a chosen one', async ({ page }) => {
    await mockApi(page, BASE)
    await openImport(page)
    await dropFiles(page, [{ name: 'photo.png', content: 'not a csv' }])
    await expect(page.getByTestId('owner-import-blocked')).toContainText('ends in .csv')
    await expect(submit(page)).toBeDisabled()
  })

  test('ignores something dragged that is not a file', async ({ page }) => {
    await mockApi(page, BASE)
    await openImport(page)
    await page.getByTestId('owner-import-dropzone').evaluate((zone) => {
      const transfer = new DataTransfer()
      transfer.setData('text/plain', 'just some text')
      zone.dispatchEvent(
        new DragEvent('drop', { dataTransfer: transfer, bubbles: true, cancelable: true }),
      )
    })
    await expect(page.getByTestId('owner-import-blocked')).toHaveCount(0)
    await expect(page.getByTestId('owner-import-dropzone')).toBeVisible()
  })

  test('highlights the zone while a file is over it', async ({ page }) => {
    await mockApi(page, BASE)
    await openImport(page)
    const zone = page.getByTestId('owner-import-dropzone')
    await zone.evaluate((el) => {
      const transfer = new DataTransfer()
      transfer.items.add(new File(['x'], 'a.csv', { type: 'text/csv' }))
      el.dispatchEvent(
        new DragEvent('dragover', { dataTransfer: transfer, bubbles: true, cancelable: true }),
      )
    })
    await expect(zone).toContainText('Release to choose this file')
  })
})

test.describe('files that cannot be imported', () => {
  const blocked = async (
    page: Page,
    file: Parameters<typeof csvFile>[0] | { name: string; mimeType: string; buffer: Buffer },
    message: string | RegExp,
  ) => {
    const api = await mockApi(page, BASE)
    await openImport(page)
    await page.getByTestId('owner-import-file').setInputFiles(file)
    await expect(page.getByTestId('owner-import-blocked')).toContainText(message)
    await expect(submit(page)).toBeDisabled()
    await expect(page.getByTestId('owner-import-preview')).toHaveCount(0)
    expect(api.calls('POST /imports/owners')).toHaveLength(0)
  }

  test('a file that is not a .csv', async ({ page }) => {
    await blocked(
      page,
      {
        name: 'owners.xlsx',
        mimeType: 'application/vnd.ms-excel',
        buffer: Buffer.from('x,y\n1,2\n'),
      },
      'Choose a file that ends in .csv.',
    )
  })

  test('an empty file', async ({ page }) => {
    await blocked(page, csvFile(''), 'This file is empty.')
  })

  test('a header with no owners under it', async ({ page }) => {
    await blocked(page, csvFile('email,first_name,last_name\n'), 'no owner rows')
  })

  test('a binary file renamed .csv', async ({ page }) => {
    await blocked(
      page,
      {
        name: 'owners.csv',
        mimeType: 'text/csv',
        buffer: Buffer.from([0x50, 0x4b, 0x03, 0x04, 0x00, 0x00, 0x09, 0x00]),
      },
      'not a text CSV file',
    )
  })

  test('a file with more than 5,000 owners', async ({ page }) => {
    const rows = 'email,first_name\n' + 'a@example.com,Awa\n'.repeat(5001)
    await blocked(page, csvFile(rows), /more than 5,000 owners/)
  })

  test('a file over the size limit', async ({ page }) => {
    const big = {
      name: 'owners.csv',
      mimeType: 'text/csv',
      buffer: Buffer.alloc(10 * 1024 * 1024 + 10, 'a'),
    }
    await blocked(page, big, 'This file is too large: 10 MB at most.')
  })

  test('choosing a good file after a bad one clears the message', async ({ page }) => {
    await mockApi(page, BASE)
    await openImport(page)
    await page.getByTestId('owner-import-file').setInputFiles(csvFile(''))
    await expect(page.getByTestId('owner-import-blocked')).toBeVisible()
    await choose(page, GOOD_CSV)
    await expect(page.getByTestId('owner-import-blocked')).toHaveCount(0)
    await expect(submit(page)).toBeEnabled()
  })
})

test.describe('when the import request fails', () => {
  const failing = async (page: Page, reply: ReturnType<typeof fail>, message: string | RegExp) => {
    await mockApi(page, { ...BASE, 'POST /imports/owners': reply })
    await openImport(page)
    await choose(page, GOOD_CSV)
    await submit(page).click()
    const alert = page.getByTestId('owner-import-error')
    await expect(alert).toContainText(message)
    // The dialog stays, with the file, so the user can try again.
    await expect(page.getByTestId('owner-import-preview')).toBeVisible()
    await expect(submit(page)).toBeEnabled()
    await expect(alert).not.toContainText('raw backend text')
  }

  test('403: no permission', async ({ page }) => {
    await failing(
      page,
      fail(403, 'forbidden', 'raw backend text'),
      'You do not have permission to import owners.',
    )
  })

  test('400: the server cannot read the file', async ({ page }) => {
    await failing(
      page,
      fail(400, 'bad_request', 'raw backend text'),
      'could not read this file as a list of owners',
    )
  })

  test('413: too large for the server', async ({ page }) => {
    await failing(page, fail(413, 'too_large', 'raw backend text'), 'too large for the server')
  })

  test('500: says nothing is known to be created', async ({ page }) => {
    await failing(
      page,
      fail(500, 'server_error', 'raw backend text'),
      'check the owners list before trying again',
    )
  })
})

test('the dialog speaks French', async ({ page }) => {
  await mockApi(page, {
    ...BASE,
    'POST /imports/owners': ok({ created: 1, errors: ['row 2: x'], total_rows: 2 }),
  })
  await page.goto('/fr/agency/owners')
  await expect(page.getByTestId('owner-row')).toHaveCount(1)
  await page.getByTestId('add-owner').click()
  await page.getByTestId('owners-import').click()
  await expect(page.getByTestId('owner-import-template')).toContainText('Télécharger le modèle')
  await choose(page, GOOD_CSV)
  await expect(page.getByTestId('owner-import-rowcount')).toContainText('2 propriétaires trouvés')
  await submit(page).click()
  await expect(page.getByTestId('owner-import-summary')).toHaveText('1 propriétaire a été créé.')
})
