import { readFileSync } from 'node:fs'

import { expect, test, type Page } from '@playwright/test'

import { fail, mockApi, ok, paged, type Handler } from './support/api'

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
const PROPERTY = {
  id: 'property-1',
  title: 'Résidence Test',
  property_type: 'villa',
  property_status: 'available',
  address: { street: 'Rue des Jardins', city: 'Abidjan', country: 'CI' },
  neighborhood: 'Cocody',
  city: 'Abidjan',
  characteristics: { total_area: 120, bedrooms: 3, bathrooms: 2 },
  property_code: 'VTEST-1',
  owner_id: 'owner-1',
  is_multi_unit: false,
}
const HEADER =
  'property_id,property_code,title,property_type,status,address,district,estate,lot_number,block,parcel,city,neighborhood,region,country,owner_id,owner_name,owner_code,legacy_property_id,legacy_owner_id\n'
const CSV =
  HEADER +
  'p1,VT-1,Résidence Test,villa,available,"Rue des Jardins",,,,,,Abidjan,Cocody,,CI,o1,"Awa Koné",P-1,,\n' +
  'p2,VT-2,"=HYPERLINK(""http://evil.example"",""Open"")",villa,available,"Rue 2",,,,,,Abidjan,Cocody,,CI,o1,"Awa Koné",P-1,,\n'

const csvReply = (body: string): Handler => [200, body, 'text/csv; charset=utf-8']
const BASE = {
  'GET /properties': paged([PROPERTY]),
  'GET /properties/stats': ok({ total: 1, by_status: { available: 1 } }),
  'GET /owners': paged([OWNER]),
  'GET /properties/export': csvReply(CSV),
}

const openMenu = async (page: Page) => {
  await page.goto('/en/agency/properties')
  await expect(page.getByTestId('property-card')).toHaveCount(1)
  await page.getByTestId('properties-export-menu').click()
  await expect(page.getByTestId('properties-export')).toBeVisible()
}
const notice = (page: Page) => page.getByTestId('property-export-notice')

test.describe('export all properties', () => {
  test('is a working menu, not "coming soon"', async ({ page }) => {
    await mockApi(page, BASE)
    await openMenu(page)
    await expect(page.getByTestId('properties-export')).toHaveText('Export to CSV')
    await expect(page.getByTestId('properties-export-all-statuses')).toContainText(
      'Include sold, terminated and inactive properties',
    )
    await expect(page.getByText('Every property of the agency', { exact: false })).toBeVisible()
    await expect(page.getByText('Coming soon')).toHaveCount(0)
  })

  test('downloads every property, with free text made safe for a spreadsheet', async ({ page }) => {
    const api = await mockApi(page, BASE)
    await openMenu(page)
    const download = page.waitForEvent('download')
    await page.getByTestId('properties-export').click()
    const file = await download
    expect(file.suggestedFilename()).toMatch(/^properties-\d{4}-\d{2}-\d{2}\.csv$/)

    const bytes = readFileSync((await file.path())!)
    expect([...bytes.subarray(0, 3)]).toEqual([0xef, 0xbb, 0xbf])
    const text = bytes.toString('utf8')
    expect(text).toContain('Résidence Test')
    expect(text).toContain(`"'=HYPERLINK(""http://evil.example"",""Open"")"`)
    await expect(notice(page)).toContainText('2 properties were exported to a CSV file.')
    // By default the server's own rule applies: nothing extra is asked for.
    expect(api.last('GET /properties/export')?.query).toEqual({})
  })

  test('asks for sold, terminated and inactive properties when the option is ticked', async ({
    page,
  }) => {
    const api = await mockApi(page, BASE)
    await openMenu(page)
    await page.getByTestId('properties-export-all-statuses').click()
    // The menu stays open so the choice can be seen.
    await expect(page.getByTestId('properties-export')).toBeVisible()
    const download = page.waitForEvent('download')
    await page.getByTestId('properties-export').click()
    await download
    expect(api.last('GET /properties/export')?.query).toEqual({ include_all_statuses: 'true' })
  })

  test('says so, and downloads nothing, when there is no property to export', async ({ page }) => {
    await mockApi(page, { ...BASE, 'GET /properties/export': csvReply(HEADER) })
    await openMenu(page)
    let downloaded = false
    page.on('download', () => (downloaded = true))
    await page.getByTestId('properties-export').click()
    await expect(notice(page)).toContainText('There is no property to export.')
    // Without the option, it explains what is left out.
    await expect(notice(page)).toContainText(
      'Sold, terminated and inactive properties are left out',
    )
    expect(downloaded).toBe(false)
  })

  test('warns when the file stopped at the server’s limit of 10,000', async ({ page }) => {
    const rows = Array.from(
      { length: 10_000 },
      (_, i) => `p${i},C${i},T${i},villa,available,A,,,,,,C,N,,CI,o,O,C,,\n`,
    ).join('')
    await mockApi(page, { ...BASE, 'GET /properties/export': csvReply(HEADER + rows) })
    await openMenu(page)
    await page.getByTestId('properties-export').click()
    await expect(notice(page)).toContainText('The file holds the first 10,000 properties only')
  })

  test('says it in plain words when the server refuses or fails, never in its own', async ({
    page,
  }) => {
    await mockApi(page, {
      ...BASE,
      'GET /properties/export': fail(403, 'forbidden', 'raw backend text'),
    })
    await openMenu(page)
    await page.getByTestId('properties-export').click()
    await expect(notice(page)).toContainText('You do not have permission to export properties.')
    await expect(notice(page)).not.toContainText('raw backend text')
  })

  test('says so when the server fails', async ({ page }) => {
    await mockApi(page, {
      ...BASE,
      'GET /properties/export': fail(500, 'server_error', 'pq: boom'),
    })
    await openMenu(page)
    await page.getByTestId('properties-export').click()
    await expect(notice(page)).toContainText('The export could not be created. Try again.')
    await expect(notice(page)).not.toContainText('pq: boom')
  })

  test('refuses an answer that is not a CSV file', async ({ page }) => {
    await mockApi(page, {
      ...BASE,
      'GET /properties/export': [200, '<html>Please sign in</html>', 'text/html'],
    })
    await openMenu(page)
    await page.getByTestId('properties-export').click()
    await expect(notice(page)).toContainText('The server did not send a valid file.')
  })

  test('can be tried again after a failure, and the notice can be dismissed', async ({ page }) => {
    let calls = 0
    await mockApi(page, {
      ...BASE,
      'GET /properties/export': () =>
        ++calls === 1 ? fail(500, 'server_error') : [200, CSV, 'text/csv'],
    })
    await openMenu(page)
    await page.getByTestId('properties-export').click()
    await expect(notice(page)).toContainText('could not be created')
    await page.getByTestId('properties-export-menu').click()
    const download = page.waitForEvent('download')
    await page.getByTestId('properties-export').click()
    await download
    await expect(notice(page)).toContainText('2 properties were exported')
    await notice(page).getByRole('button', { name: 'Dismiss' }).click()
    await expect(notice(page)).toHaveCount(0)
  })

  test('is not tied to the list’s filters, and says so', async ({ page }) => {
    const api = await mockApi(page, BASE)
    await page.goto('/en/agency/properties?type=villa&city=Abidjan&status=available')
    await expect(page.getByTestId('property-card')).toHaveCount(1)
    await page.getByTestId('properties-export-menu').click()
    const download = page.waitForEvent('download')
    await page.getByTestId('properties-export').click()
    await download
    expect(api.last('GET /properties/export')?.query).toEqual({})
  })

  test('speaks French', async ({ page }) => {
    await mockApi(page, BASE)
    await page.goto('/fr/agency/properties')
    await expect(page.getByTestId('property-card')).toHaveCount(1)
    await page.getByTestId('properties-export-menu').click()
    await expect(page.getByTestId('properties-export')).toHaveText('Exporter en CSV')
    await expect(page.getByTestId('properties-export-all-statuses')).toContainText(
      'Inclure les biens vendus, résiliés et inactifs',
    )
    const download = page.waitForEvent('download')
    await page.getByTestId('properties-export').click()
    await download
    await expect(notice(page)).toContainText('2 biens ont été exportés dans un fichier CSV.')
  })
})
