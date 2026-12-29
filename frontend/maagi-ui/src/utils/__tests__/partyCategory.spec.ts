import { describe, it, expect } from 'vitest'
import {
  PARTY_CATEGORIES,
  OWNER_LEGACY_CATEGORIES,
  normalizePartyCategory,
  isNaturalPersonCategory,
  isOrganizationCategory,
  partyCategoryLabelKey,
} from '../partyCategory'

describe('partyCategory', () => {
  it('lists the six categories in display order', () => {
    expect([...PARTY_CATEGORIES]).toEqual([
      'individual', 'individual_enterprise', 'company', 'nonprofit', 'public_body', 'other_organization',
    ])
    expect([...OWNER_LEGACY_CATEGORIES]).toEqual(['trust', 'partnership', 'joint_tenancy'])
  })

  it('normalizes legacy and empty codes', () => {
    expect(normalizePartyCategory('association')).toBe('nonprofit')
    expect(normalizePartyCategory('government')).toBe('public_body')
    expect(normalizePartyCategory('corporate')).toBe('company')
    expect(normalizePartyCategory('')).toBe('individual')
    expect(normalizePartyCategory(null)).toBe('individual')
    expect(normalizePartyCategory(undefined)).toBe('individual')
    expect(normalizePartyCategory('trust')).toBe('trust')
  })

  it('classifies natural persons and organisations', () => {
    expect(isNaturalPersonCategory('individual')).toBe(true)
    expect(isNaturalPersonCategory('individual_enterprise')).toBe(true)
    expect(isNaturalPersonCategory('company')).toBe(false)
    for (const c of ['company', 'nonprofit', 'public_body', 'other_organization', 'trust', 'partnership', 'joint_tenancy', 'association', 'government', 'corporate']) {
      expect(isOrganizationCategory(c)).toBe(true)
    }
    expect(isOrganizationCategory('individual')).toBe(false)
    expect(isOrganizationCategory('')).toBe(false)
    expect(isOrganizationCategory('mystery')).toBe(false)
  })

  it('builds label keys from the normalized code', () => {
    expect(partyCategoryLabelKey('government')).toBe('party_categories.public_body')
    expect(partyCategoryLabelKey(null)).toBe('party_categories.individual')
  })
})
