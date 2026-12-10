import { describe, it, expect } from 'vitest'
import router from '@/router'

const perm = { resource: 'insights', action: 'view' }

describe('Insights routes', () => {
  it.each([
    ['/insights/reports', 'insights-reports'],
    ['/insights/reports/submit', 'insights-reports-submit'],
    ['/insights/reports/abc-123', 'insights-reports-detail']
  ])('%s requires insights:view', (path, name) => {
    const r = router.resolve(path)
    expect(r.name).toBe(name)
    expect(r.meta.requiresPermission).toEqual(perm)
    expect(r.meta.requiresAuth).toBe(true)
  })

  it('legacy /analytics/reports addresses are redirect records carrying the permission meta', () => {
    for (const name of ['analytics-reports', 'analytics-reports-submit', 'analytics-reports-detail']) {
      const rec = router.getRoutes().find((x) => x.name === name)
      expect(rec, name).toBeDefined()
      expect(rec!.redirect).toBeDefined()
      expect(rec!.meta.requiresPermission).toEqual(perm)
    }
  })

  it.each([
    ['/analytics/reports', '/insights/reports'],
    ['/analytics/reports/submit', '/insights/reports/submit'],
    ['/analytics/reports/abc-123', '/insights/reports/abc-123'],
    ['/financial/reports', '/insights/reports'],
    ['/agency/multi-owner-reports', '/insights/reports'],
    ['/agency/operations/reports', '/insights/reports']
  ])('redirects %s -> %s', (from, to) => {
    const r = router.resolve(from)
    // resolve() follows redirects only through navigation; check the record's redirect target.
    const rec = router.getRoutes().find((x) => x.path === from.replace(/abc-123/, ':id'))
    expect(rec?.redirect).toBeDefined()
    const target =
      typeof rec!.redirect === 'function'
        ? (rec!.redirect as (t: unknown) => unknown)(r)
        : rec!.redirect
    const resolved = router.resolve(target as never)
    expect(resolved.path).toBe(to)
  })

  it('keeps the owner reports and tax reports screens reachable', () => {
    expect(router.resolve({ name: 'owner-financial-reports' }).path).toBe('/financial/owner-reports')
    expect(router.resolve({ name: 'property-tax-reports' }).path).toBe('/property-tax/reports')
  })
})
