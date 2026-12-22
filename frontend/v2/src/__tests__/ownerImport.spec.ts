import { afterEach, describe, expect, it, vi } from 'vitest'

import { importOwnersCsv } from '../features/owners/api'
import { importErrorKey } from '../features/owners/composables/useOwnerBulk'
import {
  checkImportFile,
  PREVIEW_MAX_CELL,
  PREVIEW_MAX_COLUMNS,
  PREVIEW_SAMPLE_ROWS,
  normalizeHeader,
  OWNER_IMPORT_MAX_BYTES,
  OWNER_IMPORT_MAX_ROWS,
  OWNER_IMPORT_TEMPLATE_HEADERS,
  ownerImportTemplate,
  previewOwnerImport,
  readImportResult,
} from '../features/owners/importFile'
import { ApiError } from '../lib/api'
import { parseCsv } from '../lib/csv'
import { fail, mockApi, ok } from './helpers'

afterEach(() => {
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

describe('import file checks', () => {
  it('accepts a .csv of a sensible size, in any letter case', () => {
    expect(checkImportFile({ name: 'owners.csv', size: 1200 })).toBeNull()
    expect(checkImportFile({ name: 'OWNERS.CSV', size: 1 })).toBeNull()
    expect(checkImportFile({ name: 'owners.csv', size: OWNER_IMPORT_MAX_BYTES })).toBeNull()
  })

  it('refuses what cannot work: another type, an empty file, a file over the limit', () => {
    expect(checkImportFile({ name: 'owners.xlsx', size: 1200 })).toBe('notCsv')
    expect(checkImportFile({ name: 'owners.csv.exe', size: 1200 })).toBe('notCsv')
    expect(checkImportFile({ name: 'owners', size: 1200 })).toBe('notCsv')
    expect(checkImportFile({ name: 'owners.csv', size: 0 })).toBe('empty')
    expect(checkImportFile({ name: 'owners.csv', size: OWNER_IMPORT_MAX_BYTES + 1 })).toBe(
      'tooLarge',
    )
  })
})

describe('import template', () => {
  it('has the columns the import reads, and two rows that match them', () => {
    const rows = parseCsv(ownerImportTemplate())
    expect(rows[0]).toEqual([...OWNER_IMPORT_TEMPLATE_HEADERS])
    expect(rows).toHaveLength(3)
    for (const row of rows) expect(row).toHaveLength(OWNER_IMPORT_TEMPLATE_HEADERS.length)
    const [, person, company] = rows.map((row) =>
      Object.fromEntries(OWNER_IMPORT_TEMPLATE_HEADERS.map((name, i) => [name, row[i]])),
    )
    expect(person).toMatchObject({ owner_type: 'individual', first_name: 'Awa', last_name: 'Koné' })
    expect(company).toMatchObject({ owner_type: 'company', company_name: 'Baobab Immobilier' })
  })

  it('is read as a good file by the preview itself, with nothing unread', () => {
    expect(previewOwnerImport(ownerImportTemplate())).toMatchObject({
      rows: 2,
      unread: [],
      noEmail: false,
      problem: null,
      hiddenColumns: 0,
    })
  })

  it('leaves out the columns the owners import does not read (the server’s own template has them)', () => {
    for (const unread of ['address', 'city', 'province', 'postal_code', 'preferred_language']) {
      expect(OWNER_IMPORT_TEMPLATE_HEADERS).not.toContain(unread)
    }
  })
})

describe('import preview', () => {
  const file = (...lines: string[]) => lines.join('\n') + '\n'

  it('counts the owners under the header and ignores empty lines', () => {
    const text = file('email,first_name,last_name', 'a@b.c,Awa,Koné', ',,', '', 'd@e.f,Yao,Kouadio')
    expect(previewOwnerImport(text)).toMatchObject({ rows: 2, problem: null, noEmail: false })
  })

  it('reads a file saved with a UTF-8 mark, Windows line ends and semicolons', () => {
    const text = '\uFEFFemail;first_name;last_name\r\na@b.c;Awa;Koné\r\nd@e.f;Yao;Kouadio\r\n'
    expect(previewOwnerImport(text)).toMatchObject({ rows: 2, unread: [], problem: null })
  })

  it('skips a title line above the header, as the server does', () => {
    const text = file('Liste des propriétaires,', 'email,first_name', 'a@b.c,Awa')
    expect(previewOwnerImport(text)).toMatchObject({ rows: 1, problem: null })
  })

  it('warns about columns the import may not read, without blocking', () => {
    const preview = previewOwnerImport(
      file('email,first_name,city,Province,address', 'a@b.c,Awa,Abidjan,,x'),
    )
    expect(preview.unread).toEqual(['city', 'province', 'address'])
    expect(preview.problem).toBeNull()
  })

  it('warns when there is no email column, but not for a French file or an owner_ file', () => {
    expect(previewOwnerImport(file('first_name,last_name', 'Awa,Koné')).noEmail).toBe(true)
    expect(previewOwnerImport(file('Nom et Prénoms,Contact', 'Awa Koné,0700')).noEmail).toBe(false)
    expect(previewOwnerImport(file('owner_email,owner_first_name', 'a@b.c,Awa')).noEmail).toBe(
      false,
    )
    // The server maps accents and spaces the same way.
    expect(normalizeHeader(' Nom et Prénoms ')).toBe('nom_et_prenoms')
    expect(normalizeHeader('Address-City')).toBe('address_city')
  })

  it('refuses a file with no owners, only a header, or nothing', () => {
    for (const text of [
      '',
      '\n\n',
      'email,first_name\n',
      'email,first_name\n,\n',
      'just one line',
    ]) {
      expect(previewOwnerImport(text).problem).toBe('noRows')
    }
  })

  it('refuses a binary file, and a file with too many owners', () => {
    expect(previewOwnerImport('PK\u0003\u0004\u0000\u0000 binary').problem).toBe('notText')
    const many = 'email,first_name\n' + 'a@b.c,Awa\n'.repeat(OWNER_IMPORT_MAX_ROWS + 1)
    expect(previewOwnerImport(many)).toMatchObject({
      problem: 'tooManyRows',
      rows: OWNER_IMPORT_MAX_ROWS + 1,
    })
    const limit = 'email,first_name\n' + 'a@b.c,Awa\n'.repeat(OWNER_IMPORT_MAX_ROWS)
    expect(previewOwnerImport(limit).problem).toBeNull()
  })

  it('lists no more than a dozen unread columns, and each once', () => {
    const columns = Array.from({ length: 40 }, (_, i) => `extra_${i % 30}`)
    const preview = previewOwnerImport(
      `email,${columns.join(',')}\na@b.c,${columns.map(() => 'x').join(',')}\n`,
    )
    expect(preview.unread).toHaveLength(12)
    expect(new Set(preview.unread).size).toBe(12)
  })
})

describe('import review table', () => {
  it('lists the columns as typed, with the first rows under them', () => {
    const preview = previewOwnerImport(
      'Email,First_Name,City\na@b.c,Awa,Abidjan\nd@e.f,Yao,Bouaké\n',
    )
    expect(preview.columns).toEqual([
      { label: 'Email', unread: false, isEmail: true },
      { label: 'First_Name', unread: false, isEmail: false },
      { label: 'City', unread: true, isEmail: false },
    ])
    expect(preview.sample).toEqual([
      ['a@b.c', 'Awa', 'Abidjan'],
      ['d@e.f', 'Yao', 'Bouaké'],
    ])
    expect(preview.hiddenColumns).toBe(0)
  })

  it('shows at most five rows, however many there are', () => {
    const rows = Array.from({ length: 12 }, (_, i) => `o${i}@b.c,Owner ${i}`).join('\n')
    const preview = previewOwnerImport(`email,first_name\n${rows}\n`)
    expect(preview.rows).toBe(12)
    expect(preview.sample).toHaveLength(PREVIEW_SAMPLE_ROWS)
    expect(preview.sample[4]).toEqual(['o4@b.c', 'Owner 4'])
  })

  it('cuts long cells and long headers, so one huge value cannot flood the page', () => {
    const long = 'x'.repeat(5000)
    const preview = previewOwnerImport(`email,${'h'.repeat(300)}\na@b.c,${long}\n`)
    expect(preview.sample[0]![1]).toHaveLength(PREVIEW_MAX_CELL)
    expect(preview.sample[0]![1]!.endsWith('…')).toBe(true)
    expect(preview.columns[1]!.label.length).toBeLessThanOrEqual(40)
  })

  it('shows the first twenty columns and counts the rest', () => {
    const names = Array.from({ length: 35 }, (_, i) => `col_${i}`)
    const preview = previewOwnerImport(
      `email,${names.join(',')}\na@b.c,${names.map(() => '1').join(',')}\n`,
    )
    expect(preview.columns).toHaveLength(PREVIEW_MAX_COLUMNS)
    expect(preview.hiddenColumns).toBe(36 - PREVIEW_MAX_COLUMNS)
    expect(preview.sample[0]).toHaveLength(PREVIEW_MAX_COLUMNS)
  })

  it('keeps cells under their own column when a row is short, and skips a column with no name', () => {
    const preview = previewOwnerImport('email,,first_name\na@b.c\nd@e.f,x,Yao\n')
    expect(preview.columns.map((c) => c.label)).toEqual(['email', 'first_name'])
    expect(preview.sample).toEqual([
      ['a@b.c', ''],
      ['d@e.f', 'Yao'],
    ])
  })

  it('keeps markup as plain text (it is only ever shown as text)', () => {
    const preview = previewOwnerImport('email,first_name\na@b.c,<img src=x onerror=alert(1)>\n')
    expect(preview.sample[0]![1]).toBe('<img src=x onerror=alert(1)>')
  })

  it('reads a file shaped like an export of owners', () => {
    const text =
      'owner_id,owner_code,email,first_name,last_name\nf330ffa8-b9c3,P-49VDP,kou@example.fr,,\n'
    expect(previewOwnerImport(text)).toMatchObject({
      rows: 1,
      problem: null,
      unread: [],
      noEmail: false,
    })
  })
})

describe('import result', () => {
  it('reads the answer of the English-column import', () => {
    expect(
      readImportResult({
        created: 3,
        total_rows: 5,
        errors: [
          'row 2: owner create failed: pq: duplicate key',
          'row 4: missing required field: email',
        ],
        warnings: ['row 1: unknown salutation'],
      }),
    ).toEqual({ created: 3, skipped: 0, failed: 2, warned: 1, total: 5, failedRows: [2, 4] })
  })

  it('reads the answer of the owner_-column import, with skipped rows', () => {
    expect(
      readImportResult({
        created: 4,
        skipped: 2,
        failed: 1,
        total_rows: 7,
        errors: ['row 6: boom'],
        file_name: 'x.csv',
      }),
    ).toEqual({ created: 4, skipped: 2, failed: 1, warned: 0, total: 7, failedRows: [6] })
  })

  it('keeps only numbers from the server’s lines, never its words', () => {
    const result = readImportResult({ errors: ['row 3: <script>alert(1)</script> pq: secret'] })
    expect(JSON.stringify(result)).not.toMatch(/script|secret|pq:/)
  })

  it('counts an error line without a row number, and each row once', () => {
    expect(readImportResult({ errors: ['csv trouble'] })).toMatchObject({
      failed: 1,
      failedRows: [],
    })
    expect(readImportResult({ errors: ['row 2: a', 'row 2: b', 'row 9: c'] })).toMatchObject({
      failed: 2,
      failedRows: [2, 9],
    })
  })

  it('survives an answer that is not what it should be', () => {
    const none = { created: 0, skipped: 0, failed: 0, warned: 0, total: null, failedRows: [] }
    for (const bad of [
      null,
      undefined,
      'ok',
      7,
      [],
      {},
      { created: -5, errors: 'x', warnings: {} },
    ]) {
      expect(readImportResult(bad)).toMatchObject({ created: 0, failedRows: [] })
    }
    expect(readImportResult({})).toEqual(none)
    expect(readImportResult({ created: 1.5, skipped: '3', failed: Number.NaN })).toMatchObject({
      created: 0,
      skipped: 0,
      failed: 0,
    })
  })
})

describe('importOwnersCsv', () => {
  const csv = () => new File(['email,first_name\na@b.c,Awa\n'], 'owners.csv', { type: 'text/csv' })

  it('sends the file as a multipart form to the owners import, and reads the answer', async () => {
    const calls = mockApi({
      'POST /imports/owners': ok({ created: 1, errors: [], warnings: [], total_rows: 1 }),
    })
    const result = await importOwnersCsv(csv())
    expect(calls).toHaveLength(1)
    expect(calls[0]!.route).toBe('POST /imports/owners')
    expect(calls[0]!.body).toBeInstanceOf(FormData)
    const sent = (calls[0]!.body as FormData).get('file') as File
    expect(sent.name).toBe('owners.csv')
    expect(result).toMatchObject({ created: 1, failed: 0, total: 1 })
  })

  it('refuses a file that cannot work, before sending anything', async () => {
    const calls = mockApi({ 'POST /imports/owners': ok({}) })
    await expect(importOwnersCsv(new File(['x'], 'owners.xlsx'))).rejects.toMatchObject({
      code: 'import_notCsv',
    })
    await expect(importOwnersCsv(new File([], 'owners.csv'))).rejects.toMatchObject({
      code: 'import_empty',
    })
    expect(calls).toHaveLength(0)
  })

  it('passes a refusal on, in the user’s words', async () => {
    mockApi({ 'POST /imports/owners': fail(403, 'forbidden', 'needs tenant:bulk_import') })
    await expect(importOwnersCsv(csv())).rejects.toMatchObject({ status: 403 })
    expect(importErrorKey(new ApiError(403, 'forbidden', 'x'))).toBe(
      'owners.import.errors.forbidden',
    )
    expect(importErrorKey(new ApiError(413, 'x', 'x'))).toBe('owners.import.errors.tooLarge')
    expect(importErrorKey(new ApiError(0, 'network_error', 'x'))).toBe(
      'owners.import.errors.network',
    )
    expect(importErrorKey(new ApiError(400, 'bad_request', 'csv parse error: boom'))).toBe(
      'owners.import.errors.unreadable',
    )
    expect(importErrorKey(new ApiError(500, 'server_error', 'pq: boom'))).toBe(
      'owners.import.errors.failed',
    )
    expect(importErrorKey(new ApiError(400, 'import_notCsv', 'x'))).toBe(
      'owners.import.errors.notCsv',
    )
    expect(importErrorKey(new Error('boom'))).toBe('owners.import.errors.generic')
  })
})
