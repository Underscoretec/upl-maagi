import { beforeEach, describe, expect, it, vi } from 'vitest'

import { ApiError } from '@/lib/api'

const request = vi.hoisted(() => vi.fn<(...args: unknown[]) => Promise<unknown>>())
vi.mock('@/lib/api/client', async (orig) => {
  const mod = await orig<typeof import('@/lib/api/client')>()
  return {
    ...mod,
    request,
    api: { ...mod.api, get: request, post: request, patch: request, delete: request, put: request },
  }
})

import { deleteOwner, findOwnerByCode, getOwner, runOwnerAction } from '@/features/owners/api'
import { createOwnerBankAccount, updateOwnerBankAccount } from '@/features/owners/api'
import { OWNER_DOCUMENT_MAX_BYTES, uploadOwnerDocument } from '@/features/owners/api'
import { bankAccountPath, ownerPath } from '@/features/owners/api'
import { getOwnerStatement, listOwnerStatements } from '@/features/owners/api'

const ID = '123e4567-e89b-12d3-a456-426614174000'

beforeEach(() => request.mockReset().mockResolvedValue(undefined))

const code = (fn: () => unknown) => {
  try {
    fn()
  } catch (e) {
    return e instanceof ApiError ? e.code : 'other'
  }
  return 'none'
}

describe('ids', () => {
  it('refuses ids that would reach another route', () => {
    for (const bad of ['', ' ', '../x', `${ID}/full`, 'a?b=1', 'a#b']) {
      expect(code(() => ownerPath(bad))).toBe('invalid_id')
    }
    expect(ownerPath(ID, '/full')).toBe(`/owners/${ID}/full`)
    expect(code(() => bankAccountPath(ID, '../x'))).toBe('invalid_id')
  })
  it('never calls the API with a bad id', () => {
    expect(code(() => getOwner(''))).toBe('invalid_id')
    expect(request).not.toHaveBeenCalled()
  })
})

describe('owner calls', () => {
  it('refuses an unknown action and an empty code', () => {
    expect(code(() => runOwnerAction(ID, 'delete' as never))).toBe('invalid_action')
    expect(code(() => findOwnerByCode('  '))).toBe('invalid_code')
  })
  it('sends the reason as a query param, trimmed, and omits it when blank', async () => {
    await deleteOwner(ID, '  moved  ')
    expect(request.mock.calls[0]?.[1]).toMatchObject({ query: { reason: 'moved' } })
    await deleteOwner(ID, '   ')
    expect(request.mock.calls[1]?.[1]).toMatchObject({ query: { reason: undefined } })
  })
})

describe('bank accounts', () => {
  it('requires holder, bank and number, and refuses an empty patch', () => {
    expect(
      code(() =>
        createOwnerBankAccount(ID, {
          account_holder_name: ' ',
          bank_name: 'B',
          account_number: '1',
          is_primary: false,
        }),
      ),
    ).toBe('validation_failed')
    expect(code(() => updateOwnerBankAccount(ID, ID, {}))).toBe('validation_failed')
  })
})

describe('document upload', () => {
  const file = (size: number) => new File([new Uint8Array(size)], 'a.pdf')
  it('refuses empty, oversized files and unknown types', () => {
    expect(code(() => uploadOwnerDocument(ID, { file: file(0), documentType: 'passport' }))).toBe(
      'file_empty',
    )
    expect(
      code(() =>
        uploadOwnerDocument(ID, {
          file: file(OWNER_DOCUMENT_MAX_BYTES + 1),
          documentType: 'passport',
        }),
      ),
    ).toBe('file_too_large')
    expect(code(() => uploadOwnerDocument(ID, { file: file(1), documentType: 'x' as never }))).toBe(
      'invalid_document_type',
    )
    expect(request).not.toHaveBeenCalled()
  })
})

describe('statements', () => {
  it("lists the owner's statements from the shared endpoint, paged and normalised", async () => {
    request.mockResolvedValue({ statements: [{ id: 's1' }], total_count: 45 })
    const page = await listOwnerStatements(ID, 3)
    expect(request).toHaveBeenCalledWith(
      '/statements',
      expect.objectContaining({
        query: { party_type: 'owner', party_id: ID, limit: 20, offset: 40 },
      }),
    )
    expect(page).toMatchObject({ total: 45, page: 3, pageSize: 20, totalPages: 3 })
    expect(page.items).toHaveLength(1)
  })

  it('treats a null list as empty and a bad page as page 1', async () => {
    request.mockResolvedValue({ statements: null, total_count: 0 })
    const page = await listOwnerStatements(ID, -4)
    expect(page).toMatchObject({ items: [], page: 1, totalPages: 1 })
    expect(request).toHaveBeenCalledWith(
      '/statements',
      expect.objectContaining({ query: expect.objectContaining({ offset: 0 }) }),
    )
  })

  it('refuses a bad owner or statement id without a request', async () => {
    await expect(listOwnerStatements('../x', 1)).rejects.toMatchObject({ code: 'invalid_id' })
    expect(code(() => getOwnerStatement('a/b'))).toBe('invalid_id')
    expect(request).not.toHaveBeenCalled()
    await getOwnerStatement('st-1')
    expect(request).toHaveBeenCalledWith('/statements/owner/st-1', expect.anything())
  })
})
