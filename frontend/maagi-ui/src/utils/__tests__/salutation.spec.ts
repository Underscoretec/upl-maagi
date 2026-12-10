import { describe, it, expect } from 'vitest'
import {
  SALUTATION_CODES,
  salutationForCreate,
  salutationForUpdate,
  salutationFromApi,
  salutationPrefix,
  withSalutation,
} from '../salutation'

const fr: Record<string, string> = { 'salutation.short.mr': 'M.', 'salutation.short.mrs': 'Mme' }
const t = (key: string) => fr[key] ?? key

describe('salutation helpers', () => {
  it('lists the six codes', () => {
    expect(SALUTATION_CODES).toEqual(['mr', 'mrs', 'miss', 'dr', 'me', 'pr'])
  })

  it('omits an empty title on create, clears it on update', () => {
    expect(salutationForCreate('')).toBeUndefined()
    expect(salutationForCreate('mr')).toBe('mr')
    expect(salutationForUpdate('')).toBe('')
    expect(salutationForUpdate(undefined)).toBe('')
    expect(salutationFromApi(null)).toBe('')
    expect(salutationFromApi('dr')).toBe('dr')
  })

  it('prefixes a name with the short title when there is one', () => {
    expect(salutationPrefix('mrs', t)).toBe('Mme')
    expect(salutationPrefix('me', t)).toBe('')
    expect(salutationPrefix(null, t)).toBe('')
    expect(withSalutation('mr', 'Kouassi Yao', t)).toBe('M. Kouassi Yao')
    expect(withSalutation('me', 'Kouassi Yao', t)).toBe('Kouassi Yao')
    expect(withSalutation('mr', '', t)).toBe('')
  })
})
