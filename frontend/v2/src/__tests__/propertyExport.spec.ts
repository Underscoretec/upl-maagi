import { afterEach, describe, expect, it, vi } from 'vitest'

import { exportPropertiesCsv, PROPERTY_EXPORT_LIMIT } from '../features/properties/api'
import { propertyExportErrorKey } from '../features/properties/composables/usePropertyExport'
import { ApiError } from '../lib/api'
import { readBlobText } from '../lib/download'

afterEach(() => {
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

const HEADER =
  'property_id,property_code,title,property_type,status,address,district,estate,lot_number,block,parcel,city,neighborhood,region,country,owner_id,owner_name,owner_code,legacy_property_id,legacy_owner_id\n'
const row = (n: number, title = `Résidence ${n}`) =>
  `p${n},VT-${n},"${title.replace(/"/g, '""')}",villa,available,"Rue ${n}",,,,,,Abidjan,Cocody,,CI,o1,"Awa Koné",P-1,,\n`

const stubFetch = (body: string, contentType = 'text/csv; charset=utf-8', status = 200) => {
  const fetchMock = vi.fn<(input: RequestInfo | URL, init?: RequestInit) => Promise<Response>>(
    async (_input: RequestInfo | URL, _init?: RequestInit) =>
      new Response(body, { status, headers: { 'Content-Type': contentType } }),
  )
  vi.stubGlobal('fetch', fetchMock)
  return fetchMock
}
const params = (fetchMock: ReturnType<typeof stubFetch>, call = 0) =>
  new URL(String(fetchMock.mock.calls[call]![0]), 'http://localhost')

describe('export properties to CSV', () => {
  it('asks for the file without any filter by default', async () => {
    const fetchMock = stubFetch(HEADER + row(1))
    await exportPropertiesCsv()
    const url = params(fetchMock)
    expect(url.pathname).toBe('/api/v1/properties/export')
    expect([...url.searchParams.keys()]).toEqual([])
  })

  it('asks for sold, terminated and inactive properties only when told to', async () => {
    const fetchMock = stubFetch(HEADER + row(1))
    await exportPropertiesCsv({ includeAll: true })
    expect(params(fetchMock).searchParams.get('include_all_statuses')).toBe('true')
    await exportPropertiesCsv({ includeAll: false })
    expect(params(fetchMock, 1).searchParams.has('include_all_statuses')).toBe(false)
  })

  it('counts the properties in the file, and gives a file Excel reads', async () => {
    stubFetch(HEADER + row(1) + row(2) + row(3))
    const result = await exportPropertiesCsv()
    expect(result.rows).toBe(3)
    expect(result.truncated).toBe(false)
    expect(result.file.type).toBe('text/csv;charset=utf-8')
    const bytes = new Uint8Array(await result.file.arrayBuffer())
    expect(Array.from(bytes.slice(0, 3))).toEqual([0xef, 0xbb, 0xbf])
    expect(await readBlobText(result.file)).toContain('Résidence 2')
  })

  it('makes free text safe to open in a spreadsheet, and leaves ids and codes alone', async () => {
    stubFetch(HEADER + row(1, '=HYPERLINK("http://evil.example","Open")'))
    const text = await readBlobText((await exportPropertiesCsv()).file)
    expect(text).toContain(`"'=HYPERLINK(""http://evil.example"",""Open"")"`)
    expect(text).toContain('p1,VT-1,')
  })

  it('says there is nothing to export when the file holds only its header', async () => {
    stubFetch(HEADER)
    const result = await exportPropertiesCsv()
    expect(result.rows).toBe(0)
    expect(result.truncated).toBe(false)
  })

  it('warns when the file reached the server’s limit, so some properties may be missing', async () => {
    const rows = Array.from(
      { length: PROPERTY_EXPORT_LIMIT },
      (_, i) => `p${i},C${i},T${i},villa,available,A,,,,,,C,N,,CI,o,O,C,,\n`,
    ).join('')
    stubFetch(HEADER + rows)
    const result = await exportPropertiesCsv()
    expect(result.rows).toBe(PROPERTY_EXPORT_LIMIT)
    expect(result.truncated).toBe(true)
  })

  it('refuses an answer that is not a CSV file', async () => {
    for (const [body, type] of [
      ['<html>Please sign in</html>', 'text/html'],
      ['', 'text/csv'],
      ['  \n', 'text/csv'],
      ['one word', 'text/csv'],
    ]) {
      stubFetch(body!, type)
      await expect(exportPropertiesCsv()).rejects.toMatchObject({ code: 'export_invalid' })
    }
  })

  it('passes a refusal on, and words every failure without the server’s text', async () => {
    stubFetch(JSON.stringify({ error: 'forbidden', code: 'forbidden' }), 'application/json', 403)
    await expect(exportPropertiesCsv()).rejects.toMatchObject({ status: 403 })
    expect(propertyExportErrorKey(new ApiError(403, 'forbidden', 'x'))).toBe(
      'properties.export.errors.forbidden',
    )
    expect(propertyExportErrorKey(new ApiError(0, 'network_error', 'x'))).toBe(
      'properties.export.errors.network',
    )
    expect(propertyExportErrorKey(new ApiError(502, 'export_invalid', 'x'))).toBe(
      'properties.export.errors.invalid',
    )
    expect(propertyExportErrorKey(new ApiError(500, 'server_error', 'pq: boom'))).toBe(
      'properties.export.errors.failed',
    )
    expect(propertyExportErrorKey('boom')).toBe('properties.export.errors.generic')
  })
})
