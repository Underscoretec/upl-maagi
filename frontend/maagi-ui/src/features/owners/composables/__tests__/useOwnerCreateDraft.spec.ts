import { beforeEach, describe, expect, it, vi } from 'vitest'

vi.mock('@/stores/auth', () => ({
  useAuthStore: () => ({ tenantId: 't1', user: { id: 'u1' } }),
}))

import { useOwnerCreateDraft } from '../useOwnerCreateDraft'

function memoryStorage(throwOnSet = false) {
  const data = new Map<string, string>()
  return {
    getItem: (k: string) => data.get(k) ?? null,
    setItem: (k: string, v: string) => {
      if (throwOnSet) throw new Error('blocked')
      data.set(k, v)
    },
    removeItem: (k: string) => void data.delete(k),
    clear: () => data.clear(),
  }
}

describe('useOwnerCreateDraft', () => {
  beforeEach(() => vi.stubGlobal('localStorage', memoryStorage()))

  it('starts clean and notices changes', () => {
    const d = useOwnerCreateDraft()
    expect(d.hasUnsavedChanges.value).toBe(false)
    d.form.firstName = 'Aya'
    expect(d.hasUnsavedChanges.value).toBe(true)
  })

  it('saves a draft, which a new page offers back and resumes on its step', () => {
    const first = useOwnerCreateDraft()
    first.form.firstName = 'Aya'
    first.form.email = 'aya@example.test'
    first.step.value = 1
    expect(first.saveDraft()).toBe(true)
    expect(first.hasUnsavedChanges.value).toBe(false)

    const second = useOwnerCreateDraft()
    expect(second.existingDraft.value).not.toBeNull()
    expect(second.resumeDraft()).toBe(true)
    expect(second.form.firstName).toBe('Aya')
    expect(second.step.value).toBe(1)
    expect(second.existingDraft.value).toBeNull()
    expect(second.hasUnsavedChanges.value).toBe(false)
  })

  it('discards the stored draft', () => {
    const first = useOwnerCreateDraft()
    first.form.firstName = 'Aya'
    first.saveDraft()
    const second = useOwnerCreateDraft()
    second.discardDraft()
    expect(useOwnerCreateDraft().existingDraft.value).toBeNull()
  })

  it('survives blocked storage', () => {
    vi.stubGlobal('localStorage', memoryStorage(true))
    const d = useOwnerCreateDraft()
    d.form.firstName = 'Aya'
    expect(d.saveDraft()).toBe(false)
  })
})
