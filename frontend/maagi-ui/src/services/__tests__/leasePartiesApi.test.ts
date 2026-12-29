import { describe, it, expect, vi, beforeEach } from 'vitest'

const get = vi.fn()
const post = vi.fn()
const patch = vi.fn()
const del = vi.fn()
vi.mock('@/services/apiClient', () => ({ apiClient: { get, post, patch, delete: del } }))

const { leasePartiesApi, isRenterOnlyRole } = await import('../leasePartiesApi')

describe('leasePartiesApi', () => {
  beforeEach(() => vi.clearAllMocks())

  it('coalesces a null list to an empty array', async () => {
    get.mockResolvedValueOnce({ data: { data: { parties: null, total: 0 } } })
    expect(await leasePartiesApi.list('l1')).toEqual([])
    expect(get).toHaveBeenCalledWith('/leases/l1/parties')
  })

  it('treats the nil UUID renter id of a named person as no renter', async () => {
    get.mockResolvedValueOnce({ data: { data: { parties: [{ id: 'p', renter_id: '00000000-0000-0000-0000-000000000000' }] } } })
    expect((await leasePartiesApi.list('l1'))[0].renter_id).toBeNull()
  })

  it('unwraps the created party', async () => {
    post.mockResolvedValueOnce({ data: { data: { party: { id: 'p1' } } } })
    const p = await leasePartiesApi.create('l1', { role: 'occupant', full_name: 'Paul' })
    expect(p.id).toBe('p1')
  })

  it('sends the reason as a query param on remove', async () => {
    del.mockResolvedValueOnce({})
    await leasePartiesApi.remove('l1', 'p1', 'moved out')
    expect(del).toHaveBeenCalledWith('/leases/l1/parties/p1', { params: { reason: 'moved out' } })
  })

  it('knows which roles must be renters', () => {
    expect(isRenterOnlyRole('co_renter')).toBe(true)
    expect(isRenterOnlyRole('primary_renter')).toBe(true)
    expect(isRenterOnlyRole('occupant')).toBe(false)
  })
})
