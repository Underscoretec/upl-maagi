import { describe, it, expect } from 'vitest'
import {
  AVATAR_PALETTE_SIZE,
  ownerAvatarColors,
  initialsSource,
  ownerDisplayName,
  ownerInitials,
  stripLeadingPrefix,
} from '../ownerIdentity'

const PREFIXES = [
  'AYANTS DROIT', 'AYANT DROIT', 'AYANTS-DROIT', 'AYANT-DROIT', 'SUCCESSION', 'SUCC.', 'HOIRIE', 'INDIVISION',
]
const FORMS = ['SCI', 'S.C.I', 'Société civile immobilière', 'SARL', 'SA', 'SAS', 'SARLU', 'GIE']

const company = (name: string, extra: Record<string, unknown> = {}) => ({ id: 'x', company_name: name, ...extra })

describe('ownerDisplayName', () => {
  it('is the full legal name, prefix and legal form included', () => {
    expect(ownerDisplayName(company('AYANTS DROIT Serifou'))).toBe('AYANTS DROIT Serifou')
    expect(ownerDisplayName(company('SUCCESSION Kouadio Jean'))).toBe('SUCCESSION Kouadio Jean')
    expect(ownerDisplayName(company('SCI Résidence Laguna'))).toBe('SCI Résidence Laguna')
  })

  it('prefers the curated display name', () => {
    expect(ownerDisplayName(company('AYANTS DROIT Serifou', { display_name: 'Famille Serifou' }))).toBe('Famille Serifou')
    expect(ownerDisplayName({ id: 'p', displayName: 'Mme Koné' })).toBe('Mme Koné')
  })

  it('uses first and last name for a person', () => {
    expect(ownerDisplayName({ id: 'p', first_name: 'Koffi', last_name: 'Marie-Claire' })).toBe('Koffi Marie-Claire')
    expect(ownerDisplayName(null)).toBe('')
  })
})

describe('initialsSource', () => {
  it('drops a recognised leading prefix, whole words, ignoring case and spacing', () => {
    expect(initialsSource(company('AYANTS DROIT Serifou'), PREFIXES)).toBe('Serifou')
    expect(initialsSource(company('SUCCESSION Kouadio Jean'), PREFIXES)).toBe('Kouadio Jean')
    expect(initialsSource(company('  ayants   droit   Serifou '), PREFIXES)).toBe('Serifou')
    expect(initialsSource(company('Ayants-Droit Dosso'), PREFIXES)).toBe('Dosso')
    expect(initialsSource(company('SUCC. Bamba'), PREFIXES)).toBe('Bamba')
    expect(initialsSource(company('SUCCESSIONS Kone'), PREFIXES)).toBe('SUCCESSIONS Kone')
  })

  it('keeps legal forms, and falls back to the whole name when nothing remains or there is no list', () => {
    expect(initialsSource(company('SCI Résidence Laguna'), PREFIXES)).toBe('SCI Résidence Laguna')
    expect(initialsSource(company('SUCCESSION'), PREFIXES)).toBe('SUCCESSION')
    expect(initialsSource(company('SUCCESSION Kouadio Jean'))).toBe('SUCCESSION Kouadio Jean')
  })

  it('gives the examples of the design: Serifou/SE, Kouadio Jean/KJ, SCI Résidence Laguna/RL', () => {
    const initials = (name: string) => ownerInitials(initialsSource(company(name), PREFIXES), FORMS)
    expect(initials('AYANTS DROIT Serifou')).toBe('SE')
    expect(initials('SUCCESSION Kouadio Jean')).toBe('KJ')
    expect(initials('SCI Résidence Laguna')).toBe('RL')
    expect(initials('SARL Ivoire Immobilier')).toBe('II')
    expect(initials('Koffi Marie-Claire')).toBe('KM')
  })
})

describe('stripLeadingPrefix', () => {
  it('returns null when there is no prefix', () => {
    expect(stripLeadingPrefix('Serifou', PREFIXES)).toBeNull()
  })
})

describe('ownerInitials', () => {
  it('one meaningful word gives its first two letters', () => {
    expect(ownerInitials('Serifou', FORMS)).toBe('SE')
  })

  it('several words give the first letters of the first two', () => {
    expect(ownerInitials('Kouadio Jean', FORMS)).toBe('KJ')
    expect(ownerInitials('Koffi Marie-Claire', FORMS)).toBe('KM')
    expect(ownerInitials('Aïcha Koné Traoré', FORMS)).toBe('AK')
  })

  it('skips legal forms and linking words', () => {
    expect(ownerInitials('SCI Résidence Laguna', FORMS)).toBe('RL')
    expect(ownerInitials('SARL Ivoire Immobilier', FORMS)).toBe('II')
    expect(ownerInitials('Commune de Bassam', FORMS)).toBe('CB')
    expect(ownerInitials('Société civile immobilière Alpha', FORMS)).toBe('AL')
    expect(ownerInitials('sci s.c.i Beta Gamma', FORMS)).toBe('BG')
  })

  it('returns null when no meaningful letters remain', () => {
    expect(ownerInitials('SCI', FORMS)).toBeNull()
    expect(ownerInitials('  ', FORMS)).toBeNull()
    expect(ownerInitials('& - 12', FORMS)).toBeNull()
  })
})

describe('ownerAvatarColors', () => {
  it('is stable per id and always from the palette', () => {
    const a = ownerAvatarColors('42834c6a-1f7b-460c-b156-e958959a63d7')
    expect(ownerAvatarColors('42834c6a-1f7b-460c-b156-e958959a63d7')).toEqual(a)
    expect(a.background).toMatch(/^#/)
    const distinct = new Set(Array.from({ length: 200 }, (_, i) => ownerAvatarColors(`id-${i}`).background))
    expect(distinct.size).toBe(AVATAR_PALETTE_SIZE)
  })
})
