import { describe, it, expect } from 'vitest'
import router from '@/router'

describe('Retired tax notice routes', () => {
  it.each([
    ['property-tax-notices', '/property-tax/notices'],
    ['property-tax-notices-create', '/property-tax/notices/create'],
    ['property-tax-notices-detail', '/property-tax/notices/:id'],
    ['property-tax-notices-edit', '/property-tax/notices/:id/edit']
  ])('%s is kept as a redirect to the tax dashboard', (name, path) => {
    const rec = router.getRoutes().find((x) => x.name === name)
    expect(rec, name).toBeDefined()
    expect(rec!.path).toBe(path)
    expect(rec!.redirect).toEqual({ name: 'property-tax-dashboard' })
    expect(router.resolve({ name: 'property-tax-dashboard' }).path).toBe('/property-tax')
  })
})
