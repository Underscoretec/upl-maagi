import { describe, it, expect, afterEach } from 'vitest'
import { isCompanyParty, partyName, setPartyTitlesShown, titledName, titledPartyName } from '../partyName'

const short: Record<string, string> = { 'salutation.short.mrs': 'Mme', 'salutation.short.mr': 'M.' }
const t = (key: string) => short[key] ?? key

describe('partyName', () => {
  afterEach(() => setPartyTitlesShown(true))

  it('names a person with their title', () => {
    expect(titledPartyName({ salutation: 'mrs', first_name: 'Affoué', last_name: 'Kouamé', renter_type: 'individual' }, t)).toBe('Mme Affoué Kouamé')
    expect(titledPartyName({ salutation: 'mr', firstName: 'Jean', lastName: 'Kouassi' }, t)).toBe('M. Jean Kouassi')
  })

  it('names a company alone: its title is its contact person’s', () => {
    const company = { salutation: 'mr', company_name: 'SCI Les Palmiers', renter_type: 'company', first_name: 'Jean' }
    expect(isCompanyParty(company)).toBe(true)
    expect(titledPartyName(company, t)).toBe('SCI Les Palmiers')
    expect(titledPartyName({ ownerType: 'trust', companyName: 'Ayants droit DOSSO', salutation: 'mrs' }, t)).toBe('Ayants droit DOSSO')
  })

  it('reads a company from its name when no type is given', () => {
    expect(partyName({ company_name: 'INFOPIP', first_name: 'Myriam' })).toBe('INFOPIP')
    expect(partyName({ first_name: 'Awa', last_name: 'Diallo' })).toBe('Awa Diallo')
  })

  it('falls back to a name already put together', () => {
    expect(titledPartyName({ salutation: 'mrs', full_name: 'Awa Diallo' }, t)).toBe('Mme Awa Diallo')
    expect(partyName(null)).toBe('')
  })

  it('titles a name the API put together', () => {
    expect(titledName('BALDE Néné', 'mrs', t)).toBe('Mme BALDE Néné')
    expect(titledName('SCI X', null, t)).toBe('SCI X')
    expect(titledName(undefined, 'mr', t)).toBe('')
  })

  it('drops the title everywhere when titles are switched off', () => {
    setPartyTitlesShown(false)
    expect(titledPartyName({ salutation: 'mrs', first_name: 'Affoué', last_name: 'Kouamé' }, t)).toBe('Affoué Kouamé')
    expect(titledName('BALDE Néné', 'mrs', t)).toBe('BALDE Néné')
    setPartyTitlesShown(true)
    expect(titledName('BALDE Néné', 'mrs', t)).toBe('Mme BALDE Néné')
  })
})
