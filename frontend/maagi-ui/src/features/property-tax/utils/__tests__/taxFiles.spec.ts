import { describe, it, expect } from 'vitest'
import { distinctTermsOptions, termsOptionFor } from '../taxFiles'

describe('instalment terms (P0.2e)', () => {
  const four = { terms: 'individual', dates: ['2026-03-15', '2026-06-15', '2026-09-15', '2026-12-15'], percentages: [25, 25, 25, 25] }
  const ent = { terms: 'individual_enterprise', dates: ['2026-03-15', '2026-06-15'], percentages: [50, 50] }
  const co = { terms: 'legal_entity', dates: ['2026-03-15', '2026-06-15'], percentages: [50, 50] }

  it('shows each distinct schedule once, keeping the preferred terms of a pair', () => {
    expect(distinctTermsOptions([four, ent, co]).map((o) => o.terms)).toEqual(['individual', 'individual_enterprise'])
    expect(distinctTermsOptions([four, ent, co], 'legal_entity').map((o) => o.terms)).toEqual(['individual', 'legal_entity'])
  })

  it('finds the option of given terms', () => {
    expect(termsOptionFor([four, co], 'legal_entity')?.dates).toHaveLength(2)
    expect(termsOptionFor([four], 'weekly')).toBeUndefined()
  })
})
