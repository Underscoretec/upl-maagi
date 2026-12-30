import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { BULK_STATUS_LIMIT, bulkUpdateOwnerStatus, exportOwnersCsv } from '../features/owners/api'
import { bulkStatusErrorKey, exportErrorKey } from '../features/owners/composables/useOwnerBulk'
import { ApiError } from '../lib/api'
import { downloadBlob, readBlobText } from '../lib/download'
import { fail, mockApi, ok } from './helpers'

afterEach(() => {
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

const ids = (n: number) => Array.from({ length: n }, (_, i) => `owner-${i + 1}`)
const answer = (done: string[], failed: string[] = []) => ({
  processed: done.length,
  failed: failed.length,
  results: [
    ...done.map((owner_id) => ({ owner_id, status: 'success' })),
    ...failed.map((owner_id) => ({ owner_id, status: 'failed', error: 'db: pq timeout' })),
  ],
})

describe('bulk status change', () => {
  it('sends the owners, the status and a trimmed reason', async () => {
    const calls = mockApi({ 'PATCH /owners/bulk-status': ok(answer(['owner-1', 'owner-2'])) })
    const outcome = await bulkUpdateOwnerStatus(
      ['owner-1', 'owner-2'],
      'inactive',
      '  Left the agency ',
    )
    expect(calls[0]?.body).toEqual({
      owner_ids: ['owner-1', 'owner-2'],
      status: 'inactive',
      reason: 'Left the agency',
    })
    expect(outcome).toEqual({ processed: 2, failed: 0, failedIds: [] })
  })

  it('leaves the reason out when it is empty, and caps a long one', async () => {
    const calls = mockApi({ 'PATCH /owners/bulk-status': ok(answer(['owner-1'])) })
    await bulkUpdateOwnerStatus(['owner-1'], 'active', '   ')
    expect(calls[0]?.body).not.toHaveProperty('reason')
    await bulkUpdateOwnerStatus(['owner-1'], 'active', 'x'.repeat(500))
    expect((calls[1]!.body as { reason: string }).reason).toHaveLength(200)
  })

  it('refuses what the server would refuse, before sending anything', async () => {
    const calls = mockApi({ 'PATCH /owners/bulk-status': ok(answer([])) })
    await expect(bulkUpdateOwnerStatus(['owner-1'], 'pending' as never)).rejects.toMatchObject({
      code: 'invalid_status',
    })
    await expect(bulkUpdateOwnerStatus([], 'active')).rejects.toBeInstanceOf(ApiError)
    await expect(
      bulkUpdateOwnerStatus(['owner-1', '../etc/passwd'], 'active'),
    ).rejects.toBeInstanceOf(ApiError)
    await expect(bulkUpdateOwnerStatus(['a b'], 'active')).rejects.toBeInstanceOf(ApiError)
    expect(calls).toHaveLength(0)
  })

  it('sends each owner once', async () => {
    const calls = mockApi({ 'PATCH /owners/bulk-status': ok(answer(['owner-1'])) })
    await bulkUpdateOwnerStatus(['owner-1', 'owner-1', 'owner-1'], 'active')
    expect((calls[0]!.body as { owner_ids: string[] }).owner_ids).toEqual(['owner-1'])
  })

  it('reports the owners a 207 says failed, so they can stay ticked', async () => {
    mockApi({
      'PATCH /owners/bulk-status': [
        207,
        { success: true, message: 'mixed', data: answer(['owner-1'], ['owner-2']) },
      ],
    })
    expect(await bulkUpdateOwnerStatus(['owner-1', 'owner-2'], 'active')).toEqual({
      processed: 1,
      failed: 1,
      failedIds: ['owner-2'],
    })
  })

  it('counts every owner as failed when the server says none could be updated', async () => {
    mockApi({
      'PATCH /owners/bulk-status': [
        400,
        {
          success: false,
          code: 'OWNER_BULK_ALL_FAILED',
          message: 'all failed',
          data: answer([], ['owner-1', 'owner-2']),
        },
      ],
    })
    expect(await bulkUpdateOwnerStatus(['owner-1', 'owner-2'], 'active')).toEqual({
      processed: 0,
      failed: 2,
      failedIds: ['owner-1', 'owner-2'],
    })
  })

  it('counts an owner the answer does not mention as not changed, and ignores strangers', async () => {
    mockApi({
      'PATCH /owners/bulk-status': ok({
        results: [
          { owner_id: 'owner-1', status: 'success' },
          { owner_id: 'someone-else', status: 'success' },
          { owner_id: 'owner-1', status: 7 },
          null,
          'junk',
        ],
      }),
    })
    expect(await bulkUpdateOwnerStatus(['owner-1', 'owner-2'], 'active')).toEqual({
      processed: 1,
      failed: 1,
      failedIds: ['owner-2'],
    })
    mockApi({ 'PATCH /owners/bulk-status': ok('not an object') })
    expect((await bulkUpdateOwnerStatus(['owner-1'], 'active')).failed).toBe(1)
  })

  it('sends more than 100 owners in several requests and adds the outcomes up', async () => {
    const calls = mockApi({
      'PATCH /owners/bulk-status': (body) => {
        const sent = (body as { owner_ids: string[] }).owner_ids
        return ok(
          answer(
            sent.filter((id) => id !== 'owner-150'),
            sent.includes('owner-150') ? ['owner-150'] : [],
          ),
        )
      },
    })
    const outcome = await bulkUpdateOwnerStatus(ids(250), 'active')
    expect(calls.map((c) => (c.body as { owner_ids: string[] }).owner_ids.length)).toEqual([
      BULK_STATUS_LIMIT,
      BULK_STATUS_LIMIT,
      50,
    ])
    expect(outcome).toEqual({ processed: 249, failed: 1, failedIds: ['owner-150'] })
  })

  it('throws when nothing changed and the request itself failed', async () => {
    for (const [status, code] of [
      [403, 'forbidden'],
      [500, 'server_error'],
    ] as const) {
      mockApi({ 'PATCH /owners/bulk-status': fail(status, code) })
      await expect(bulkUpdateOwnerStatus(['owner-1'], 'active')).rejects.toMatchObject({ status })
    }
  })

  it('does not hide owners already changed when a later request fails', async () => {
    let call = 0
    mockApi({
      'PATCH /owners/bulk-status': (body) =>
        ++call === 1
          ? ok(answer((body as { owner_ids: string[] }).owner_ids))
          : fail(500, 'server_error'),
    })
    const outcome = await bulkUpdateOwnerStatus(ids(150), 'active')
    expect(outcome.processed).toBe(100)
    expect(outcome.failed).toBe(50)
    expect(outcome.failedIds).toHaveLength(50)
  })

  it('words failures without the server’s text', () => {
    expect(bulkStatusErrorKey(new ApiError(403, 'forbidden', 'x'))).toBe(
      'owners.bulk.errors.forbidden',
    )
    expect(bulkStatusErrorKey(new ApiError(0, 'network_error', 'x'))).toBe(
      'owners.bulk.errors.network',
    )
    expect(bulkStatusErrorKey(new ApiError(500, 'server_error', 'pq: boom'))).toBe(
      'owners.bulk.errors.statusFailed',
    )
    expect(bulkStatusErrorKey(new Error('boom'))).toBe('owners.bulk.errors.generic')
  })
})

describe('export to CSV', () => {
  const CSV =
    'id,owner_code,owner_name,email,phone,owner_type,status,verification_status,id_verification_status,legacy_owner_id\n' +
    '1,P-1,Awa Koné,awa@example.com,+2250700000000,individual,active,verified,verified,\n' +
    '2,P-2,=HYPERLINK("http://evil"),+bad@example.com,+225,company,active,verified,verified,\n'

  const stubFetch = (body: string, contentType = 'text/csv; charset=utf-8', status = 200) => {
    const fetchMock = vi.fn<(input: RequestInfo | URL, init?: RequestInit) => Promise<Response>>(
      async (_input: RequestInfo | URL, _init?: RequestInit) =>
        new Response(body, { status, headers: { 'Content-Type': contentType } }),
    )
    vi.stubGlobal('fetch', fetchMock)
    return fetchMock
  }
  const textOf = (blob: Blob) => readBlobText(blob)

  it('asks for the CSV with the list’s filters, and only those that are set', async () => {
    const fetchMock = stubFetch(CSV)
    await exportOwnersCsv({ status: 'active', ownerType: 'company', search: 'baobab' })
    const url = new URL(String(fetchMock.mock.calls[0]![0]), 'http://localhost')
    expect(url.pathname).toBe('/api/v1/owners')
    expect(Object.fromEntries(url.searchParams)).toEqual({
      format: 'csv',
      status: 'active',
      owner_type: 'company',
      search: 'baobab',
    })
    await exportOwnersCsv({})
    expect(
      Object.fromEntries(
        new URL(String(fetchMock.mock.calls[1]![0]), 'http://localhost').searchParams,
      ),
    ).toEqual({
      format: 'csv',
    })
    // The export knows only the older types: an estate is left out rather than refused.
    await exportOwnersCsv({ ownerType: 'succession' })
    expect(
      Object.fromEntries(
        new URL(String(fetchMock.mock.calls[2]![0]), 'http://localhost').searchParams,
      ),
    ).toEqual({ format: 'csv' })
  })

  it('returns a file Excel reads (UTF-8 mark) with free text made safe', async () => {
    stubFetch(CSV)
    const blob = await exportOwnersCsv({})
    expect(blob.type).toBe('text/csv;charset=utf-8')
    const text = await textOf(blob)
    expect(text.startsWith('\uFEFF')).toBe(false) // a Response strips the mark when reading text
    const raw = await blob.arrayBuffer()
    expect([...new Uint8Array(raw).slice(0, 3)]).toEqual([0xef, 0xbb, 0xbf])
    expect(text).toContain('Awa Koné')
    expect(text).toContain(`"'=HYPERLINK(""http://evil"")"`)
    expect(text).toContain("'+bad@example.com")
    // Numbers and fixed codes are not touched.
    expect(text).toContain('+2250700000000')
  })

  it('refuses an answer that is not a CSV file', async () => {
    for (const [body, type] of [
      ['<html>Sign in</html>', 'text/html'],
      ['', 'text/csv'],
      ['   \n', 'text/csv'],
      ['just one word', 'text/csv'],
    ]) {
      stubFetch(body!, type)
      await expect(exportOwnersCsv({})).rejects.toMatchObject({ code: 'export_invalid' })
    }
  })

  it('passes the server’s refusals on, in the user’s words', async () => {
    stubFetch(JSON.stringify({ error: 'forbidden', code: 'forbidden' }), 'application/json', 403)
    await expect(exportOwnersCsv({})).rejects.toMatchObject({ status: 403 })
    expect(exportErrorKey(new ApiError(403, 'forbidden', 'x'))).toBe('owners.bulk.errors.forbidden')
    expect(exportErrorKey(new ApiError(0, 'network_error', 'x'))).toBe('owners.bulk.errors.network')
    expect(exportErrorKey(new ApiError(502, 'export_invalid', 'x'))).toBe(
      'owners.bulk.errors.exportInvalid',
    )
    expect(exportErrorKey(new ApiError(500, 'server_error', 'pq: boom'))).toBe(
      'owners.bulk.errors.exportFailed',
    )
    expect(exportErrorKey('boom')).toBe('owners.bulk.errors.generic')
  })
})

describe('download', () => {
  beforeEach(() => {
    vi.useFakeTimers()
  })
  afterEach(() => vi.useRealTimers())

  it('offers the file under the app’s own name and releases the address after', () => {
    const create = vi.fn<() => string>(() => 'blob:abc')
    const revoke = vi.fn<(url: string) => void>()
    vi.stubGlobal('URL', { createObjectURL: create, revokeObjectURL: revoke })
    const click = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(function (
      this: HTMLAnchorElement,
    ) {
      expect(this.download).toBe('owners-2026-12-22.csv')
      expect(this.href).toContain('blob:abc')
    })
    downloadBlob(new Blob(['x']), 'owners-2026-12-22.csv')
    expect(click).toHaveBeenCalledOnce()
    expect(document.querySelector('a[download]')).toBeNull()
    expect(revoke).not.toHaveBeenCalled()
    vi.advanceTimersByTime(1000)
    expect(revoke).toHaveBeenCalledWith('blob:abc')
  })
})
