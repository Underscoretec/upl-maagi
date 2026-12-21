import { describe, it, expect, vi, beforeEach } from 'vitest'
import { setActivePinia, createPinia } from 'pinia'
import { useOwnerStore } from '@/stores/owner'

const { post, put, get } = vi.hoisted(() => ({ post: vi.fn(), put: vi.fn(), get: vi.fn() }))

vi.mock('@/services/apiClient', () => ({
  isSessionExpiredRedirect: vi.fn(() => false),
  apiClient: { get, post, put, delete: vi.fn() },
}))
vi.mock('@/stores/auth', () => ({
  useAuthStore: () => ({ token: 'token', isAuthenticated: true }),
}))

const created = (extra: Record<string, unknown> = {}) => ({
  data: { success: true, data: { id: 'o-1', email: 'a@b.c', owner_type: 'individual', ...extra } },
})

describe('owner store: title (salutation)', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    post.mockReset()
    put.mockReset()
    get.mockReset()
  })

  it('sends the owner title for an individual and reads it back', async () => {
    post.mockResolvedValue(created({ first_name: 'Affoué', last_name: 'Kouamé', salutation: 'mrs' }))
    const store = useOwnerStore()
    const owner = await store.createOwner({
      email: 'a@b.c', firstName: 'Affoué', lastName: 'Kouamé', ownerType: 'individual', salutation: 'mrs',
      managerSalutation: 'mr',
    })
    expect(post.mock.calls[0][1]).toMatchObject({ salutation: 'mrs' })
    // an individual has no manager: its title is not sent
    expect(post.mock.calls[0][1]).not.toHaveProperty('manager_salutation')
    expect(owner.salutation).toBe('mrs')
  })

  it('sends the manager title for a represented owner, not the owner title', async () => {
    post.mockResolvedValue(created({ owner_type: 'company', company_name: 'SCI Kncig', manager_name: 'Kouassi', manager_salutation: 'mr' }))
    const store = useOwnerStore()
    const owner = await store.createOwner({
      email: 'a@b.c', firstName: '', lastName: '', companyName: 'SCI Kncig', managerName: 'Kouassi',
      ownerType: 'company', salutation: 'mrs', managerSalutation: 'mr',
    })
    const payload = post.mock.calls[0][1]
    expect(payload).toMatchObject({ manager_name: 'Kouassi', manager_salutation: 'mr' })
    expect(payload).not.toHaveProperty('salutation')
    expect(owner.managerSalutation).toBe('mr')
  })

  it('drops the manager title when there is no manager name', async () => {
    post.mockResolvedValue(created({ owner_type: 'company', company_name: 'SCI Kncig' }))
    const store = useOwnerStore()
    await store.createOwner({
      email: 'a@b.c', firstName: '', lastName: '', companyName: 'SCI Kncig', managerName: '',
      ownerType: 'company', managerSalutation: 'mr',
    })
    expect(post.mock.calls[0][1]).not.toHaveProperty('manager_salutation')
  })

  it('update sends an empty string to clear a title and leaves an untouched one out', async () => {
    put.mockResolvedValue(created())
    const store = useOwnerStore()
    await store.updateOwner('o-1', { salutation: '' })
    expect(put.mock.calls[0][1]).toEqual({ salutation: '' })
  })
})
