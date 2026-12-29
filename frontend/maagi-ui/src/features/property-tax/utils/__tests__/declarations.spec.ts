import { describe, it, expect } from 'vitest'
import { VIEWS, defaultDeclarationYear, remaining, stepIndex, stepsFor, viewCount, viewQuery } from '../declarations'

describe('declarations workflow', () => {
  it('shows the review only for annual declarations and the approval only when the owner approves', () => {
    expect(stepsFor({ kind: 'annual', requires_owner_approval: false, status: 'in_preparation' })).toEqual([
      'fiscal_review_scheduled', 'declaration_required', 'in_preparation', 'ready_for_submission', 'submitted', 'acknowledged'
    ])
    expect(stepsFor({ kind: 'supplementary', requires_owner_approval: true, status: 'declaration_required' })[0]).toBe('declaration_required')
    expect(stepsFor({ kind: 'supplementary', requires_owner_approval: true, status: 'declaration_required' })).toContain('awaiting_approval')
  })

  it('places no filing required after the review', () => {
    expect(stepIndex({ kind: 'annual', requires_owner_approval: false, status: 'no_filing_required' })).toBe(1)
    expect(stepIndex({ kind: 'annual', requires_owner_approval: false, status: 'submitted' })).toBe(4)
  })

  it('opens on next year from September when it is opened', () => {
    expect(defaultDeclarationYear([2026, 2027], new Date('2026-12-28'))).toBe(2027)
    expect(defaultDeclarationYear([2026, 2027], new Date('2027-03-01'))).toBe(2027)
    expect(defaultDeclarationYear([2026], new Date('2026-12-28'))).toBe(2026)
    expect(defaultDeclarationYear([2024], new Date('2026-12-28'))).toBe(2024)
  })

  it('counts the tax files still to start', () => {
    expect(remaining({ code: 'legal_entity', annual_required: true, tax_files: 5, with_declaration: 2 })).toBe(3)
  })
})

describe('list views', () => {
  const list = {
    counts: { fiscal_review_scheduled: 2, declaration_required: 1, in_preparation: 3, submitted: 1, acknowledged: 4, no_filing_required: 1, cancelled: 2 },
    attention: { legally_overdue: 1 }
  }
  const byKey = (k: string) => VIEWS.find((v) => v.key === k)!

  it('counts a view from the statuses it groups or its deadline state', () => {
    expect(viewCount(byKey('open'), list)).toBe(7)
    expect(viewCount(byKey('prepare'), list)).toBe(4)
    expect(viewCount(byKey('done'), list)).toBe(5)
    expect(viewCount(byKey('overdue'), list)).toBe(1)
    expect(viewCount(byKey('behind'), list)).toBe(0)
    expect(viewCount(byKey('open'), null)).toBe(0)
  })

  it('queries several statuses at once, or a deadline state', () => {
    expect(viewQuery(byKey('prepare'))).toEqual({ status: 'declaration_required,in_preparation' })
    expect(viewQuery(byKey('overdue'))).toEqual({ deadline_state: 'legally_overdue' })
  })
})
