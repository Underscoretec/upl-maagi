import { describe, it, expect, vi, beforeEach } from 'vitest'
import { setActivePinia, createPinia } from 'pinia'
import { useOwnerStore } from '@/stores/owner'

const { get } = vi.hoisted(() => ({ get: vi.fn() }))
vi.mock('@/services/apiClient', () => ({
  isSessionExpiredRedirect: vi.fn(() => false),
  apiClient: { get, post: vi.fn(), put: vi.fn(), delete: vi.fn() },
}))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => ({ token: 't', isAuthenticated: true }) }))

describe('owner store: properties count', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    get.mockReset()
  })

  it('reads properties_count of a single owner, so the owner page does not show 0', async () => {
    get.mockResolvedValue({ data: { success: true, data: { id: 'o1', email: 'a@b.c', owner_type: 'company', properties_count: 4 } } })
    expect((await useOwnerStore().getOwnerById('o1'))?.properties_count).toBe(4)
  })

  it('is 0 only when the API says nothing', async () => {
    get.mockResolvedValue({ data: { success: true, data: { id: 'o2', email: 'a@b.c' } } })
    expect((await useOwnerStore().getOwnerById('o2'))?.properties_count).toBe(0)
  })
})
