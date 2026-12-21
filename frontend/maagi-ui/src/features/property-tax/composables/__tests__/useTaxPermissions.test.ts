import { describe, it, expect, vi, beforeEach } from 'vitest'
import { reactive } from 'vue'

const perms = reactive<{ value: Record<string, string[]> }>({ value: {} })

vi.mock('@/composables/useRolePermissions', () => ({
  useRolePermissions: () => ({
    getAllPermissions: () => perms.value,
    // Same wildcard semantics as the real hasPermission
    hasPermission: (resource: string, action: string) => {
      const g = perms.value['*'] || []
      if (g.includes('*') || g.includes(action)) return true
      const r = perms.value[resource] || []
      return r.includes(action) || r.includes('*')
    }
  })
}))

import { useTaxPermissions } from '../useTaxPermissions'

describe('useTaxPermissions', () => {
  beforeEach(() => {
    perms.value = {}
  })

  it('fails closed while the permission catalog is unresolved', () => {
    const { canViewTax, canManageTax } = useTaxPermissions()
    expect(canViewTax.value).toBe(false)
    expect(canManageTax.value).toBe(false)
  })

  it('tax:view only grants view, not manage', () => {
    perms.value = { tax: ['view'] }
    const { canViewTax, canManageTax } = useTaxPermissions()
    expect(canViewTax.value).toBe(true)
    expect(canManageTax.value).toBe(false)
  })

  it('tax:manage grants manage', () => {
    perms.value = { tax: ['view', 'manage'] }
    const { canManageTax } = useTaxPermissions()
    expect(canManageTax.value).toBe(true)
  })

  it('resolved catalog without tax permissions grants nothing', () => {
    perms.value = { financial: ['view'] }
    const { canViewTax, canManageTax } = useTaxPermissions()
    expect(canViewTax.value).toBe(false)
    expect(canManageTax.value).toBe(false)
  })

  it('*:* and tax:* pass', () => {
    perms.value = { '*': ['*'] }
    let p = useTaxPermissions()
    expect(p.canViewTax.value).toBe(true)
    expect(p.canManageTax.value).toBe(true)
    perms.value = { tax: ['*'] }
    p = useTaxPermissions()
    expect(p.canViewTax.value).toBe(true)
    expect(p.canManageTax.value).toBe(true)
  })
})
