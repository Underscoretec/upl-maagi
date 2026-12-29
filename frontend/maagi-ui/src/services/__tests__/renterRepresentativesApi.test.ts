import { describe, it, expect, vi, beforeEach } from 'vitest'

const { get, post, patch, del } = vi.hoisted(() => ({ get: vi.fn(), post: vi.fn(), patch: vi.fn(), del: vi.fn() }))
vi.mock('@/services/apiClient', () => ({ apiClient: { get, post, patch, delete: del } }))

import { renterRepresentativesApi } from '../renterRepresentativesApi'

describe('renterRepresentativesApi', () => {
  beforeEach(() => vi.clearAllMocks())

  it('coalesces a null list to an empty array', async () => {
    get.mockResolvedValue({ data: { data: { representatives: null } } })
    expect(await renterRepresentativesApi.list('r1')).toEqual([])
    expect(get).toHaveBeenCalledWith('/renters/r1/representatives')
  })

  it('creates, verifies, rejects and removes on the renter path', async () => {
    post.mockResolvedValue({ data: { data: { id: 'x' } } })
    patch.mockResolvedValue({ data: { data: { id: 'x' } } })
    del.mockResolvedValue({})
    await renterRepresentativesApi.create('r1', { role: 'contact', full_name: 'A' })
    expect(post).toHaveBeenCalledWith('/renters/r1/representatives', { role: 'contact', full_name: 'A' })
    await renterRepresentativesApi.verify('r1', 'x')
    expect(patch).toHaveBeenCalledWith('/renters/r1/representatives/x', { action: 'verify' })
    await renterRepresentativesApi.reject('r1', 'x')
    expect(patch).toHaveBeenLastCalledWith('/renters/r1/representatives/x', { action: 'reject' })
    await renterRepresentativesApi.remove('r1', 'x')
    expect(del).toHaveBeenCalledWith('/renters/r1/representatives/x')
  })
})
