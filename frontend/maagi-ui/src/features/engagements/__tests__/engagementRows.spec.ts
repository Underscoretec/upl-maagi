import { describe, it, expect } from 'vitest'
import { filterRowEngagements, hasMixedStatuses, isExpiring, serviceChips, statusPillCounts } from '../engagementRows'
import type { Engagement } from '@/types/engagement'

const e = (o: Partial<Engagement>) => ({ id: Math.random().toString(), engagement_type: 'rental', status: 'active', ...o }) as Engagement

describe('serviceChips', () => {
  it('names one chip per service, even when everything is closed', () => {
    expect(serviceChips([e({ status: 'closed' })])).toEqual([{ service: 'rental', status: 'closed' }])
  })

  it('shows the current status of a service: active > scheduled > paused > draft > closed', () => {
    const chips = serviceChips([
      e({ engagement_type: 'tax', status: 'closed' }),
      e({ engagement_type: 'rental', status: 'closed' }),
      e({ engagement_type: 'rental', status: 'paused' }),
      e({ engagement_type: 'rental', status: 'draft' }),
      e({ engagement_type: 'sales', status: 'scheduled' })
    ])
    expect(chips.map(c => [c.service, c.status])).toEqual([
      ['rental', 'paused'],
      ['sales', 'scheduled'],
      ['tax', 'closed']
    ])
  })

  it('adds the start of a scheduled engagement that follows an active one', () => {
    const chips = serviceChips([
      e({ status: 'active' }),
      e({ status: 'scheduled', start_date: '2026-12-01T00:00:00Z' })
    ])
    expect(chips).toEqual([{ service: 'rental', status: 'active', scheduledStart: '2026-12-01T00:00:00Z' }])
  })
})

describe('hasMixedStatuses', () => {
  it('is false when all share a status', () => {
    expect(hasMixedStatuses([e({}), e({})])).toBe(false)
    expect(hasMixedStatuses([e({}), e({ status: 'closed' })])).toBe(true)
  })
})

describe('isExpiring / filterRowEngagements', () => {
  const today = '2026-11-27'
  it('flags active engagements ending within 30 days', () => {
    expect(isExpiring(e({ end_date: '2026-12-20T00:00:00Z' }), today)).toBe(true)
    expect(isExpiring(e({ end_date: '2027-02-01T00:00:00Z' }), today)).toBe(false)
    expect(isExpiring(e({ end_date: '2026-11-01T00:00:00Z' }), today)).toBe(false)
    expect(isExpiring(e({ status: 'closed', end_date: '2026-12-01T00:00:00Z' }), today)).toBe(false)
    expect(isExpiring(e({}), today)).toBe(false)
  })

  it('narrows a property engagement list by service, status and expiring', () => {
    const list = [e({ engagement_type: 'rental' }), e({ engagement_type: 'tax' }), e({ engagement_type: 'tax', status: 'closed' })]
    expect(filterRowEngagements(list, { type: 'tax' }, today)).toHaveLength(2)
    expect(filterRowEngagements(list, { type: 'tax', status: 'closed' }, today)).toHaveLength(1)
    expect(filterRowEngagements(list, {}, today)).toHaveLength(3)
  })
})

describe('statusPillCounts', () => {
  const stats = {
    total: 327,
    by_status: { active: 274, closed: 53 },
    by_type: { rental: 183, sales: 10, tax: 134 },
    by_type_and_status: { rental: { active: 131, closed: 52 }, sales: { active: 9, closed: 1 }, tax: { active: 134 } }
  }
  it('is global without a service', () => {
    const c = statusPillCounts(stats)
    expect(c.all).toBe(327)
    expect(c.byStatus.active).toBe(274)
    expect(c.byStatus.paused).toBe(0)
  })
  it('counts the selected service when there is one', () => {
    const c = statusPillCounts(stats, 'rental')
    expect(c.all).toBe(183)
    expect(c.byStatus).toMatchObject({ active: 131, closed: 52, draft: 0 })
    expect(statusPillCounts(stats, 'tax').byStatus.closed).toBe(0)
  })
})
