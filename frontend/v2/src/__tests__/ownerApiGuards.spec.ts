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
import {
  createOwnerExpense,
  getExpense,
  getExpenseFigures,
  listOwnerExpenses,
  runExpenseAction,
} from '@/features/owners/api'
import { getOwnerStatement, listOwnerProperties, listOwnerStatements } from '@/features/owners/api'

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
  it("lists the owner's statements from the owner endpoint, paged and normalised", async () => {
    request.mockResolvedValue({ statements: [{ id: 's1' }], total: 45, total_pages: 3 })
    const page = await listOwnerStatements(ID, 3)
    expect(request).toHaveBeenCalledWith(
      `/owners/${ID}/statements`,
      expect.objectContaining({ query: { page: 3, limit: 20 } }),
    )
    expect(page).toMatchObject({ total: 45, page: 3, pageSize: 20, totalPages: 3 })
    expect(page.items).toHaveLength(1)
  })

  it('treats a null list as empty and a bad page as page 1', async () => {
    request.mockResolvedValue({ statements: null, total: 0 })
    const page = await listOwnerStatements(ID, -4)
    expect(page).toMatchObject({ items: [], page: 1, totalPages: 1 })
    expect(request).toHaveBeenCalledWith(
      `/owners/${ID}/statements`,
      expect.objectContaining({ query: expect.objectContaining({ page: 1 }) }),
    )
  })

  it('refuses a bad owner or statement id without a request', async () => {
    await expect(listOwnerStatements('../x', 1)).rejects.toMatchObject({ code: 'invalid_id' })
    expect(code(() => getOwnerStatement('../x', 'st-1'))).toBe('invalid_id')
    expect(code(() => getOwnerStatement(ID, 'a/b'))).toBe('invalid_id')
    expect(request).not.toHaveBeenCalled()
    await getOwnerStatement(ID, 'st-1')
    expect(request).toHaveBeenCalledWith(`/owners/${ID}/statements/st-1`, expect.anything())
  })
})

describe('owner properties filters', () => {
  it('sends the filters to the server as query params', async () => {
    request.mockResolvedValue({ properties: [], total: 0, page: 1, page_size: 20 })
    await listOwnerProperties(ID, {
      page: 2,
      status: 'available',
      propertyType: 'villa',
      listingType: 'rental',
    })
    expect(request).toHaveBeenCalledWith(
      `/owners/${ID}/properties`,
      expect.objectContaining({
        query: {
          limit: 20,
          offset: 20,
          status: 'available',
          property_type: 'villa',
          listing_type: 'rental',
        },
      }),
    )
  })

  it('leaves out a filter that is not a known value', async () => {
    request.mockResolvedValue({ properties: null, total: 0, page: 1, page_size: 20 })
    await listOwnerProperties(ID, {
      page: 1,
      status: 'hack' as never,
      propertyType: undefined,
      listingType: 'x' as never,
    })
    const query = (request.mock.calls[0]![1] as { query: Record<string, unknown> }).query
    expect(query.status).toBeUndefined()
    expect(query.property_type).toBeUndefined()
    expect(query.listing_type).toBeUndefined()
  })
})

describe('expenses', () => {
  const page = (extra: object = {}) => ({
    items: [],
    total: 0,
    page: 1,
    page_size: 20,
    total_pages: 0,
    ...extra,
  })

  it("lists one owner's expenses with the server-side filters, using the handler's names", async () => {
    request.mockResolvedValue(
      page({ total: 45, total_pages: 3, amount_total: 900, currency: 'XOF' }),
    )
    const result = await listOwnerExpenses(ID, {
      page: 2,
      status: 'paid',
      category: 'maintenance',
      incurredFrom: '2026-01-01',
      incurredTo: '2026-02-28',
      search: '  roof ',
    })
    expect(request).toHaveBeenCalledWith(
      '/expenses',
      expect.objectContaining({
        query: {
          bearer_type: 'owner',
          bearer_id: ID,
          page: 2,
          limit: 20,
          status: 'paid',
          category: 'maintenance',
          incurred_from: '2026-01-01T00:00:00Z',
          incurred_to: '2026-02-28T23:59:59Z',
          search: 'roof',
        },
      }),
    )
    expect(result).toMatchObject({ total: 45, totalPages: 3, amountTotal: 900, currency: 'XOF' })
  })

  it('leaves out unknown filters and impossible dates, and clamps the page size', async () => {
    request.mockResolvedValue(page({ items: null }))
    const result = await listOwnerExpenses(ID, {
      page: 0,
      pageSize: 500,
      status: 'hack' as never,
      category: "x'" as never,
      incurredFrom: '2026-02-31',
      incurredTo: 'tomorrow',
    })
    const query = (request.mock.calls[0]![1] as { query: Record<string, unknown> }).query
    expect(query).toMatchObject({ page: 1, limit: 20 })
    for (const key of ['status', 'category', 'incurred_from', 'incurred_to', 'search']) {
      expect(query[key]).toBeUndefined()
    }
    expect(result).toMatchObject({ items: [], page: 1, amountTotal: null })
    await expect(listOwnerExpenses('../x', { page: 1 })).rejects.toMatchObject({
      code: 'invalid_id',
    })
  })

  it('reads the four figures from the statistics endpoint in one request', async () => {
    request.mockResolvedValue({
      total_count: 156,
      count_by_status: { draft: 3, paid: 100 },
      pending_approval_count: 2,
      pending_approval_amount: { amount: 150000, currency: 'XOF' },
    })
    expect(await getExpenseFigures()).toEqual({
      total: 156,
      pendingApproval: 2,
      pendingAmount: { amount: 150000, currency: 'XOF' },
      drafts: 3,
    })
    expect(request).toHaveBeenCalledTimes(1)
    expect(request).toHaveBeenCalledWith('/expenses/statistics', expect.anything())
  })

  it('shows zero for missing counts instead of failing', async () => {
    request.mockResolvedValue({ total_count: 0, count_by_status: null, pending_approval_count: 0 })
    expect(await getExpenseFigures()).toEqual({
      total: 0,
      pendingApproval: 0,
      pendingAmount: null,
      drafts: 0,
    })
  })

  it('books an expense on this owner only, after checking it', async () => {
    await createOwnerExpense(ID, {
      category: 'repair',
      description: ' Pump ',
      amount: 1200.5,
      currency: 'xof',
      incurredDate: '2026-03-04',
    })
    expect(request).toHaveBeenCalledWith(
      '/expenses',
      expect.objectContaining({
        amount: { amount: 1200.5, currency: 'XOF' },
        bearer_type: 'owner',
        bearer_id: ID,
        description: 'Pump',
        incurred_date: '2026-03-04',
      }),
    )
    request.mockClear()
    const base = {
      category: 'repair' as const,
      description: 'x',
      amount: 10,
      currency: 'XOF',
      incurredDate: '2026-03-04',
    }
    for (const bad of [
      { amount: 0 },
      { amount: Number.NaN },
      { currency: 'FR' },
      { description: '  ' },
      { description: 'x'.repeat(2001) },
      { incurredDate: '2026-13-01' },
      { category: 'weird' as never },
    ]) {
      expect(code(() => createOwnerExpense(ID, { ...base, ...bad }))).toBe('invalid_expense')
    }
    expect(code(() => createOwnerExpense('../x', base))).toBe('invalid_id')
    expect(request).not.toHaveBeenCalled()
  })

  it('runs an expense action with what it needs', async () => {
    await runExpenseAction('ex-1', { action: 'approve' })
    expect(request).toHaveBeenLastCalledWith('/expenses/ex-1', { action: 'approve' })
    await runExpenseAction('ex-1', { action: 'reject', reason: ' too high ' })
    expect(request).toHaveBeenLastCalledWith('/expenses/ex-1', {
      action: 'reject',
      reason: 'too high',
    })
    await runExpenseAction('ex-1', { action: 'mark-paid', paidAt: '2026-03-04T10:00:00Z' })
    expect(request).toHaveBeenLastCalledWith('/expenses/ex-1', {
      action: 'mark-paid',
      paid_at: '2026-03-04T10:00:00Z',
    })
    request.mockClear()
    expect(code(() => runExpenseAction('ex-1', { action: 'void', reason: '  ' }))).toBe(
      'reason_required',
    )
    expect(
      code(() => runExpenseAction('ex-1', { action: 'mark-paid', paidAt: '2026-03-04' })),
    ).toBe('invalid_paid_at')
    expect(code(() => runExpenseAction('ex-1', { action: 'nuke' as never }))).toBe('invalid_action')
    expect(code(() => runExpenseAction('a/b', { action: 'submit' }))).toBe('invalid_id')
    expect(code(() => getExpense('../x'))).toBe('invalid_id')
    expect(request).not.toHaveBeenCalled()
  })
})
