import { describe, it, expect } from 'vitest'
import { createI18n } from 'vue-i18n'
import en from '@/locales/enhanced/en/engagements.json'
import fr from '@/locales/enhanced/fr/engagements.json'
import {
  commissionFormFromEngagement,
  commissionTermsFromForm,
  computeCommission,
  computeYearlyFee,
  estimateLeases,
  termsFromRule,
  dayBefore,
  decideActivation,
  defaultSampleAmount,
  emptyCommissionForm,
  engagementErrorCode,
  engagementErrorKey,
  engagementErrorMessage,
  summarizeCommission,
  tierLabels,
  validateCommission,
  validateTiers
} from '../engagementCommission'
import type { CommissionTerms, Engagement, EngagementType } from '@/types/engagement'

function makeI18n(locale: 'en' | 'fr') {
  const i18n = createI18n({
    legacy: false,
    locale,
    fallbackLocale: 'en',
    missingWarn: false,
    fallbackWarn: false,
    messages: { en: { engagements: en }, fr: { engagements: fr } }
  })
  return i18n.global
}

const i18nEn = makeI18n('en')
const i18nFr = makeI18n('fr')
const tEn = (k: string, p?: Record<string, unknown>) => i18nEn.t(k, p ?? {}) as string
const tFr = (k: string, p?: Record<string, unknown>) => i18nFr.t(k, p ?? {}) as string
const fmt = (n: number) => `${String(n).replace(/\B(?=(\d{3})+(?!\d))/g, ' ')} FCFA`

const TIERS = [
  { up_to: 500000, rate: 8 },
  { up_to: null, rate: 5 }
]

function summary(service: EngagementType, terms: CommissionTerms, t = tEn) {
  return summarizeCommission({ engagement_type: service, ...terms }, t, fmt)
}

describe('summarizeCommission', () => {
  it('describes a percentage per service', () => {
    expect(summary('rental', { commission_type: 'percent', commission_rate: 8 })).toBe('8% of rent collected')
    expect(summary('sales', { commission_type: 'percent', commission_rate: 3.5 })).toBe('3.5% of the sale price')
  })

  it('describes a fixed amount per service', () => {
    expect(summary('rental', { commission_type: 'fixed', commission_amount: 50000 })).toBe('Fixed 50 000 FCFA / month')
    expect(summary('sales', { commission_type: 'fixed', commission_amount: 1000000 })).toBe('1 000 000 FCFA per sale')
    expect(summary('tax', { commission_type: 'fixed', commission_amount: 75000 })).toBe('75 000 FCFA / year')
  })

  it('shows a zero tax fee rather than hiding it', () => {
    expect(summary('tax', { commission_type: 'fixed', commission_amount: 0 })).toBe('0 FCFA / year')
  })

  it('flags an imported percent tax engagement as charging no yearly fee', () => {
    expect(summary('tax', { commission_type: 'percent', commission_rate: 5 })).toBe(
      '5% (imported) — no yearly fee charged'
    )
  })

  it('flags an imported tax percent without a rate too', () => {
    expect(summary('tax', { commission_type: 'percent' })).toBe('Imported percentage — no yearly fee charged')
  })

  it('describes tiers in words', () => {
    expect(summary('rental', { commission_type: 'tiered', commission_tiers: TIERS })).toBe(
      '8% up to 500 000 FCFA, then 5%'
    )
    expect(
      summary('rental', {
        commission_type: 'tiered',
        commission_tiers: [
          { up_to: 500000, rate: 8 },
          { up_to: 1000000, rate: 6 },
          { up_to: null, rate: 4 }
        ]
      })
    ).toBe('8% up to 500 000 FCFA, 6% up to 1 000 000 FCFA, then 4%')
  })

  it('mentions progressive tiers only when progressive', () => {
    const progressive = summary('rental', {
      commission_type: 'tiered',
      commission_tiers: TIERS,
      commission_tier_mode: 'progressive'
    })
    expect(progressive).toBe('8% up to 500 000 FCFA, then 5% (progressive)')
    expect(
      summary('rental', { commission_type: 'tiered', commission_tiers: TIERS, commission_tier_mode: 'flat_by_band' })
    ).not.toContain('progressive')
  })

  it('is translated to French without English left over', () => {
    expect(summary('rental', { commission_type: 'percent', commission_rate: 8 }, tFr)).toBe('8 % des loyers encaissés')
    expect(summary('tax', { commission_type: 'fixed', commission_amount: 75000 }, tFr)).toBe('75 000 FCFA / an')
    expect(summary('rental', { commission_type: 'tiered', commission_tiers: TIERS }, tFr)).toBe(
      "8 % jusqu'à 500 000 FCFA, puis 5 %"
    )
  })

  it('falls back when nothing is set', () => {
    expect(summary('rental', { commission_type: 'percent' })).toBe('No commission set')
    expect(summary('rental', { commission_type: 'tiered', commission_tiers: [] })).toBe('No commission set')
  })
})

describe('tierLabels', () => {
  it('generates First / Above labels from the limits', () => {
    expect(tierLabels(TIERS, fmt, tEn)).toEqual(['First 500 000 FCFA', 'Above 500 000 FCFA'])
  })

  it('generates between-labels for middle tiers', () => {
    const labels = tierLabels(
      [
        { up_to: 500000, rate: 8 },
        { up_to: 1000000, rate: 6 },
        { up_to: null, rate: 4 }
      ],
      fmt,
      tEn
    )
    expect(labels).toEqual(['First 500 000 FCFA', '500 000 FCFA to 1 000 000 FCFA', 'Above 1 000 000 FCFA'])
  })
})

describe('validateTiers', () => {
  it('accepts ascending limits with a last open band', () => {
    expect(validateTiers(TIERS)).toEqual([])
  })

  it('requires at least one tier', () => {
    expect(validateTiers([])).toEqual(['ENGAGEMENT_COMMISSION_TIERS_REQUIRED'])
    expect(validateTiers(null)).toEqual(['ENGAGEMENT_COMMISSION_TIERS_REQUIRED'])
  })

  it('rejects limits that do not ascend', () => {
    expect(
      validateTiers([
        { up_to: 500000, rate: 8 },
        { up_to: 400000, rate: 6 },
        { up_to: null, rate: 5 }
      ])
    ).toContain('ENGAGEMENT_COMMISSION_TIERS_NOT_ASCENDING')
    expect(
      validateTiers([
        { up_to: 500000, rate: 8 },
        { up_to: 500000, rate: 6 },
        { up_to: null, rate: 5 }
      ])
    ).toContain('ENGAGEMENT_COMMISSION_TIERS_NOT_ASCENDING')
  })

  it('rejects an open band that is not last, and a missing open band', () => {
    expect(
      validateTiers([
        { up_to: null, rate: 8 },
        { up_to: null, rate: 5 }
      ])
    ).toContain('ENGAGEMENT_COMMISSION_TIER_OPEN_NOT_LAST')
    expect(
      validateTiers([
        { up_to: 500000, rate: 8 },
        { up_to: 900000, rate: 5 }
      ])
    ).toContain('ENGAGEMENT_COMMISSION_TIER_OPEN_REQUIRED')
  })

  it('rejects rates outside 0-100 and empty rates', () => {
    expect(
      validateTiers([
        { up_to: 500000, rate: 101 },
        { up_to: null, rate: 5 }
      ])
    ).toContain('ENGAGEMENT_COMMISSION_TIER_RATE_INVALID')
    expect(
      validateTiers([
        { up_to: 500000, rate: -1 },
        { up_to: null, rate: 5 }
      ])
    ).toContain('ENGAGEMENT_COMMISSION_TIER_RATE_INVALID')
    expect(
      validateTiers([
        { up_to: 500000, rate: NaN },
        { up_to: null, rate: 5 }
      ])
    ).toContain('ENGAGEMENT_COMMISSION_TIER_RATE_INVALID')
  })
})

describe('validateCommission', () => {
  it('validates percent rates', () => {
    expect(validateCommission({ commission_type: 'percent', commission_rate: 0 }, 'rental')).toEqual([])
    expect(validateCommission({ commission_type: 'percent', commission_rate: 100 }, 'rental')).toEqual([])
    expect(validateCommission({ commission_type: 'percent', commission_rate: 100.5 }, 'rental')).toEqual([
      'ENGAGEMENT_COMMISSION_RATE_INVALID'
    ])
    expect(validateCommission({ commission_type: 'percent' }, 'rental')).toEqual(['ENGAGEMENT_COMMISSION_RATE_INVALID'])
  })

  it('allows a zero fixed fee but not a negative or empty one', () => {
    expect(validateCommission({ commission_type: 'fixed', commission_amount: 0 }, 'tax')).toEqual([])
    expect(validateCommission({ commission_type: 'fixed', commission_amount: -1 }, 'tax')).toEqual([
      'ENGAGEMENT_COMMISSION_AMOUNT_INVALID'
    ])
    expect(validateCommission({ commission_type: 'fixed' }, 'rental')).toEqual(['ENGAGEMENT_COMMISSION_AMOUNT_INVALID'])
  })

  it('rejects tiered tax and unknown types', () => {
    expect(validateCommission({ commission_type: 'tiered', commission_tiers: TIERS }, 'tax')).toEqual([
      'ENGAGEMENT_COMMISSION_TYPE_INVALID'
    ])
    expect(validateCommission({}, 'rental')).toEqual(['ENGAGEMENT_COMMISSION_TYPE_INVALID'])
  })

  it('validates a tiered commission through the tier rules', () => {
    expect(validateCommission({ commission_type: 'tiered', commission_tiers: TIERS }, 'rental')).toEqual([])
    expect(validateCommission({ commission_type: 'tiered', commission_tiers: [] }, 'rental')).toEqual([
      'ENGAGEMENT_COMMISSION_TIERS_REQUIRED'
    ])
  })
})

describe('computeCommission (worked example)', () => {
  const flat: CommissionTerms = { commission_type: 'tiered', commission_tiers: TIERS, commission_tier_mode: 'flat_by_band' }
  const progressive: CommissionTerms = { ...flat, commission_tier_mode: 'progressive' }

  it('flat by band: the band rate applies to the whole amount (750 000 -> 37 500)', () => {
    expect(computeCommission(flat, 750000)).toBe(37500)
  })

  it('progressive: each slice at its own rate (750 000 -> 52 500)', () => {
    expect(computeCommission(progressive, 750000)).toBe(52500)
  })

  it('treats the upper limit as inclusive', () => {
    expect(computeCommission(flat, 500000)).toBe(40000)
    expect(computeCommission(progressive, 500000)).toBe(40000)
    expect(computeCommission(flat, 500001)).toBeCloseTo(25000.05, 2)
  })

  it('progressive stays inside the first band for small amounts', () => {
    expect(computeCommission(progressive, 100000)).toBe(8000)
  })

  it('progressive over three bands', () => {
    const terms: CommissionTerms = {
      commission_type: 'tiered',
      commission_tier_mode: 'progressive',
      commission_tiers: [
        { up_to: 500000, rate: 8 },
        { up_to: 1000000, rate: 6 },
        { up_to: null, rate: 4 }
      ]
    }
    // 40 000 + 30 000 + 4% of 500 000 = 90 000
    expect(computeCommission(terms, 1500000)).toBe(90000)
  })

  it('defaults to flat_by_band when the mode is missing', () => {
    expect(computeCommission({ commission_type: 'tiered', commission_tiers: TIERS }, 750000)).toBe(37500)
  })

  it('handles percent and fixed', () => {
    expect(computeCommission({ commission_type: 'percent', commission_rate: 8 }, 750000)).toBe(60000)
    expect(computeCommission({ commission_type: 'fixed', commission_amount: 50000 }, 750000)).toBe(50000)
  })

  it('returns 0 for an invalid sample amount', () => {
    expect(computeCommission(progressive, -5)).toBe(0)
    expect(computeCommission(progressive, NaN)).toBe(0)
  })
})

describe('defaultSampleAmount', () => {
  it('uses the average active lease rent for rental', () => {
    expect(defaultSampleAmount('rental', [400000, 600000, 500000])).toBe(500000)
  })
  it('falls back to 750 000', () => {
    expect(defaultSampleAmount('rental', [])).toBe(750000)
    expect(defaultSampleAmount('sales', [400000])).toBe(750000)
  })
})

describe('form <-> terms', () => {
  it('always sends the last tier as open-ended', () => {
    const form = emptyCommissionForm('rental')
    form.type = 'tiered'
    form.tiers = [
      { up_to: 500000, rate: 8 },
      { up_to: 900000, rate: 5 } // the UI never shows a limit for the last row
    ]
    expect(commissionTermsFromForm(form).commission_tiers).toEqual(TIERS)
  })

  it('only sends the fields of the chosen type', () => {
    const form = emptyCommissionForm('rental')
    form.rate = 8
    form.amount = 5
    expect(commissionTermsFromForm(form)).toEqual({ commission_type: 'percent', commission_rate: 8 })
    form.type = 'fixed'
    expect(commissionTermsFromForm(form)).toEqual({ commission_type: 'fixed', commission_amount: 5 })
  })

  it('round-trips an engagement', () => {
    const e = {
      engagement_type: 'rental',
      commission_type: 'tiered',
      commission_tiers: TIERS,
      commission_tier_mode: 'progressive'
    } as Engagement
    const terms = commissionTermsFromForm(commissionFormFromEngagement(e))
    expect(terms).toEqual({ commission_type: 'tiered', commission_tier_mode: 'progressive', commission_tiers: TIERS })
  })

  it('treats an empty amount as missing, not zero', () => {
    const form = emptyCommissionForm('tax')
    expect(validateCommission(commissionTermsFromForm(form), 'tax')).toEqual(['ENGAGEMENT_COMMISSION_AMOUNT_INVALID'])
    form.amount = 0
    expect(validateCommission(commissionTermsFromForm(form), 'tax')).toEqual([])
  })
})

describe('dayBefore', () => {
  it('handles month and year boundaries', () => {
    expect(dayBefore('2026-12-01')).toBe('2026-11-30')
    expect(dayBefore('2027-01-01')).toBe('2026-12-31')
    expect(dayBefore('2028-03-01')).toBe('2028-02-29')
  })
})

describe('decideActivation (handover)', () => {
  const today = '2026-11-27'
  const active = {
    id: 'a1',
    reference: 'ENG-0248',
    engagement_type: 'rental',
    status: 'active'
  } as Engagement

  it('activates when nothing else is active', () => {
    const d = decideActivation({ engagementType: 'rental', startDate: '2026-11-27', today, siblings: [] })
    expect(d.kind).toBe('activate')
    expect(d.replaces).toBeUndefined()
  })

  it('schedules when the start is in the future and nothing is active', () => {
    const d = decideActivation({ engagementType: 'rental', startDate: '2026-12-01', today, siblings: [] })
    expect(d.kind).toBe('schedule')
  })

  it('schedules a handover when the start is in the future and one is active', () => {
    const d = decideActivation({ engagementType: 'rental', startDate: '2026-12-01', today, siblings: [active] })
    expect(d.kind).toBe('schedule_handover')
    expect(d.replaces?.reference).toBe('ENG-0248')
    expect(d.endsOn).toBe('2026-11-30')
  })

  it('asks to confirm a replacement when starting today or earlier over an active one', () => {
    const now = decideActivation({ engagementType: 'rental', startDate: '2026-11-27', today, siblings: [active] })
    expect(now.kind).toBe('replace_confirm')
    expect(now.endsOn).toBe('2026-11-26')
    const past = decideActivation({ engagementType: 'rental', startDate: '2026-11-01T00:00:00Z', today, siblings: [active] })
    expect(past.kind).toBe('replace_confirm')
    expect(past.endsOn).toBe('2026-10-31')
  })

  it('ignores other services, non-active engagements and the engagement itself', () => {
    const tax = { ...active, id: 't1', engagement_type: 'tax' } as Engagement
    const closed = { ...active, id: 'c1', status: 'closed' } as Engagement
    const scheduled = { ...active, id: 's1', status: 'scheduled' } as Engagement
    expect(
      decideActivation({ engagementType: 'rental', startDate: today, today, siblings: [tax, closed, scheduled] }).kind
    ).toBe('activate')
    expect(decideActivation({ id: 'a1', engagementType: 'rental', startDate: today, today, siblings: [active] }).kind).toBe(
      'activate'
    )
  })
})

describe('error mapping', () => {
  const KNOWN = [
    'ENGAGEMENT_ALREADY_ACTIVE',
    'ENGAGEMENT_ALREADY_SCHEDULED',
    'ENGAGEMENT_NOT_FOUND',
    'ENGAGEMENT_NOT_SCHEDULED',
    'ENGAGEMENT_START_DATE_REQUIRED',
    'ENGAGEMENT_CANNOT_ACTIVATE',
    'ENGAGEMENT_CANNOT_SCHEDULE',
    'ENGAGEMENT_CANNOT_PAUSE',
    'ENGAGEMENT_CANNOT_CLOSE',
    'ENGAGEMENT_END_BEFORE_START',
    'ENGAGEMENT_CLOSE_DATE_IN_FUTURE',
    'ENGAGEMENT_END_DATE_INVALID',
    'ENGAGEMENT_COMMISSION_TYPE_INVALID',
    'ENGAGEMENT_COMMISSION_RATE_INVALID',
    'ENGAGEMENT_COMMISSION_AMOUNT_INVALID',
    'ENGAGEMENT_COMMISSION_TIERS_REQUIRED',
    'ENGAGEMENT_COMMISSION_TIERS_NOT_ASCENDING',
    'ENGAGEMENT_COMMISSION_TIER_OPEN_NOT_LAST',
    'ENGAGEMENT_COMMISSION_TIER_OPEN_REQUIRED',
    'ENGAGEMENT_COMMISSION_TIER_RATE_INVALID',
    'ENGAGEMENT_COMMISSION_TIER_MODE_INVALID'
  ]

  it('has an English and a French sentence for every known code, never the code itself', () => {
    for (const code of KNOWN) {
      const key = engagementErrorKey(code)
      expect(key).not.toBe('engagements.apiErrors.generic')
      for (const t of [tEn, tFr]) {
        const text = t(key)
        expect(text).not.toBe(key)
        expect(text).not.toMatch(/ENGAGEMENT_|engagement_/)
      }
      expect(tEn(key)).not.toBe(tFr(key))
    }
  })

  it('reads the code from a wrapped or a raw axios error', () => {
    expect(engagementErrorCode({ code: 'ENGAGEMENT_ALREADY_ACTIVE' })).toBe('ENGAGEMENT_ALREADY_ACTIVE')
    expect(engagementErrorCode({ response: { data: { code: 'ENGAGEMENT_NOT_FOUND' } } })).toBe('ENGAGEMENT_NOT_FOUND')
    expect(engagementErrorCode(new Error('boom'))).toBeUndefined()
  })

  it('maps known codes to sentences', () => {
    expect(engagementErrorMessage({ code: 'ENGAGEMENT_COMMISSION_TIERS_NOT_ASCENDING' }, tEn)).toBe(
      'Tier limits must increase from one tier to the next.'
    )
    expect(engagementErrorMessage({ response: { data: { code: 'ENGAGEMENT_ALREADY_SCHEDULED' } } }, tFr)).toBe(
      'Un autre mandat de ce service est déjà planifié pour ce bien.'
    )
  })

  it('never shows unknown codes, SQL or backend messages', () => {
    const generic = tEn('engagements.apiErrors.generic')
    const cases = [
      { code: 'ENGAGEMENT_UNEXPECTED_ERROR', message: 'An unexpected error occurred' },
      { code: 'SOMETHING_NEW', message: 'pq: duplicate key value violates unique constraint' },
      { response: { data: { code: 'X', message: 'SQLSTATE 23505' } }, message: 'Request failed with status code 500' },
      new Error('ERROR: relation "engagement.engagements" does not exist'),
      null,
      undefined
    ]
    for (const err of cases) {
      const msg = engagementErrorMessage(err, tEn)
      expect(msg).toBe(generic)
      expect(msg).not.toMatch(/SQL|pq:|ENGAGEMENT_|relation|status code/i)
    }
    expect(engagementErrorMessage({ code: 'NOPE' }, tFr)).toBe("L'enregistrement n'a pas abouti. Veuillez réessayer.")
  })
})

describe('French locale wording', () => {
  it('uses "mandat" rather than "engagement" in every sentence', () => {
    const bad: string[] = []
    const walk = (n: unknown, path: string) => {
      if (typeof n === 'string') {
        if (/engagement/i.test(n.replace(/ENG-\d+/g, ''))) bad.push(`${path}: ${n}`)
      } else if (n && typeof n === 'object') {
        for (const [k, v] of Object.entries(n)) walk(v, `${path}.${k}`)
      }
    }
    walk(fr, 'fr')
    expect(bad).toEqual([])
    expect(tFr('engagements.createEngagement')).toBe('Nouveau mandat')
    expect(tFr('engagements.editEngagement')).toBe('Modifier le mandat')
    expect(tFr('engagements.byProperty.addEngagement')).toBe('Ajouter un mandat')
  })
})

describe('termsFromRule (commission history)', () => {
  it('reads percentage, fixed (minor units) and tiered rules', () => {
    expect(termsFromRule({ calcType: 'percentage', ratePercent: 8 })).toEqual({ commission_type: 'percent', commission_rate: 8 })
    expect(termsFromRule({ calcType: 'fixed', amount: { amount: 50000, currency: 'XOF' } })).toEqual({
      commission_type: 'fixed',
      commission_amount: 50000
    })
    expect(
      termsFromRule({
        calcType: 'tiered',
        tierMode: 'progressive',
        tiers: [{ upTo: 500000, ratePercent: 8 }, { upTo: null, ratePercent: 5 }]
      })
    ).toEqual({ commission_type: 'tiered', commission_tier_mode: 'progressive', commission_tiers: TIERS })
  })
})

describe('computeYearlyFee', () => {
  it('charges the full year from 1 January when the mandate started earlier', () => {
    const f = computeYearlyFee({ amount: 75000, startDate: '2025-03-01T00:00:00Z', today: '2026-11-27' })
    expect(f).toMatchObject({ amount: 75000, days: 365, daysInYear: 365, from: '2026-01-01', to: '2026-12-31', chargedOn: '2026-01-01' })
  })

  it('prorates from the start date and charges on it', () => {
    const f = computeYearlyFee({ amount: 36500, startDate: '2026-07-01', today: '2026-11-27' })
    expect(f.days).toBe(184)
    expect(f.amount).toBe(18400)
    expect(f.chargedOn).toBe('2026-07-01')
  })

  it('prorates to the end date and uses 366 days in a leap year', () => {
    const f = computeYearlyFee({ amount: 36600, startDate: '2027-01-01', endDate: '2028-06-30', today: '2028-02-10' })
    expect(f.daysInYear).toBe(366)
    expect(f.from).toBe('2028-01-01')
    expect(f.to).toBe('2028-06-30')
    expect(f.days).toBe(182)
    expect(f.amount).toBe(18200)
  })

  it('covers no day when the mandate starts after this year or ended before it', () => {
    expect(computeYearlyFee({ amount: 1000, startDate: '2027-02-01', today: '2026-11-27' }).amount).toBe(0)
    expect(computeYearlyFee({ amount: 1000, endDate: '2025-12-31', today: '2026-11-27' }).days).toBe(0)
  })

  it('keeps a zero fee at zero', () => {
    expect(computeYearlyFee({ amount: 0, today: '2026-11-27' }).amount).toBe(0)
  })
})

describe('estimateLeases', () => {
  const terms: CommissionTerms = { commission_type: 'percent', commission_rate: 10 }
  const leases = [
    { id: 'a', rent: 300000 },
    { id: 'b', rent: 500000 },
    { id: 'c', rent: 200000 }
  ]
  it('sums rent and commission', () => {
    expect(estimateLeases(terms, leases, new Set())).toEqual({ count: 3, totalRent: 1000000, counted: 3, monthlyCommission: 100000 })
  })
  it('leaves out leases that keep their own rate', () => {
    expect(estimateLeases(terms, leases, new Set(['b']))).toEqual({ count: 3, totalRent: 1000000, counted: 2, monthlyCommission: 50000 })
  })
})
