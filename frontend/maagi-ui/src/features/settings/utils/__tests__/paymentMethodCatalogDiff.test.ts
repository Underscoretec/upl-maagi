import { describe, it, expect } from 'vitest'
import {
  buildPaymentMethodCatalogPayload,
  displaySource,
  isRowDirty,
  moveRowDown,
  moveRowUp,
  renumberSortOrder,
  type PaymentMethodCatalogRow,
} from '../paymentMethodCatalogDiff'

function row(overrides: Partial<PaymentMethodCatalogRow> = {}): PaymentMethodCatalogRow {
  return {
    code: 'cash',
    label_en: 'Cash',
    label_fr: 'Espèces',
    sort_order: 10,
    settles_async: false,
    requires_fields: [],
    enabled: true,
    source: 'default',
    ...overrides,
  }
}

function baselineMap(rows: PaymentMethodCatalogRow[]): Map<string, PaymentMethodCatalogRow> {
  return new Map(rows.map((r) => [r.code, { ...r }]))
}

describe('renumberSortOrder', () => {
  it('assigns sort_order in steps of 10 by array position', () => {
    const rows = [row({ code: 'a', sort_order: 99 }), row({ code: 'b', sort_order: 1 }), row({ code: 'c', sort_order: 50 })]
    const result = renumberSortOrder(rows)
    expect(result.map((r) => r.sort_order)).toEqual([10, 20, 30])
  })

  it('does not mutate the input array', () => {
    const rows = [row({ code: 'a', sort_order: 99 })]
    renumberSortOrder(rows)
    expect(rows[0].sort_order).toBe(99)
  })
})

describe('moveRowUp / moveRowDown', () => {
  const rows = [
    row({ code: 'a', sort_order: 10 }),
    row({ code: 'b', sort_order: 20 }),
    row({ code: 'c', sort_order: 30 }),
  ]

  it('moveRowUp swaps with the previous row and renumbers', () => {
    const result = moveRowUp(rows, 1)
    expect(result.map((r) => r.code)).toEqual(['b', 'a', 'c'])
    expect(result.map((r) => r.sort_order)).toEqual([10, 20, 30])
  })

  it('moveRowUp is a no-op at the top of the list', () => {
    const result = moveRowUp(rows, 0)
    expect(result).toBe(rows)
  })

  it('moveRowDown swaps with the next row and renumbers', () => {
    const result = moveRowDown(rows, 0)
    expect(result.map((r) => r.code)).toEqual(['b', 'a', 'c'])
  })

  it('moveRowDown is a no-op at the bottom of the list', () => {
    const result = moveRowDown(rows, rows.length - 1)
    expect(result).toBe(rows)
  })

  it('out-of-range indices are no-ops', () => {
    expect(moveRowUp(rows, -1)).toBe(rows)
    expect(moveRowUp(rows, 99)).toBe(rows)
    expect(moveRowDown(rows, -1)).toBe(rows)
    expect(moveRowDown(rows, 99)).toBe(rows)
  })
})

describe('isRowDirty', () => {
  it('is false when the row matches the baseline exactly', () => {
    const baseline = row()
    expect(isRowDirty(row(), baseline)).toBe(false)
  })

  it('is true when enabled differs', () => {
    const baseline = row({ enabled: true })
    expect(isRowDirty(row({ enabled: false }), baseline)).toBe(true)
  })

  it('is true when label_en differs', () => {
    const baseline = row({ label_en: 'Cash' })
    expect(isRowDirty(row({ label_en: 'Espèces (EN)' }), baseline)).toBe(true)
  })

  it('is true when label_fr differs', () => {
    const baseline = row({ label_fr: 'Espèces' })
    expect(isRowDirty(row({ label_fr: 'Liquide' }), baseline)).toBe(true)
  })

  it('is true when sort_order differs (reorder)', () => {
    const baseline = row({ sort_order: 10 })
    expect(isRowDirty(row({ sort_order: 20 }), baseline)).toBe(true)
  })
})

describe('displaySource', () => {
  it('returns "custom" for custom rows regardless of baseline', () => {
    const r = row({ source: 'custom' })
    expect(displaySource(r, new Map())).toBe('custom')
  })

  it('returns "override" (server-reported) for override rows even if the working copy matches the baseline snapshot', () => {
    const r = row({ source: 'override' })
    const baseline = baselineMap([r])
    expect(displaySource(r, baseline)).toBe('override')
  })

  it('returns "default" for a pristine default row', () => {
    const r = row({ source: 'default' })
    const baseline = baselineMap([r])
    expect(displaySource(r, baseline)).toBe('default')
  })

  it('promotes a default row to "override" the moment it is edited', () => {
    const baseline = baselineMap([row({ source: 'default' })])
    const edited = row({ source: 'default', enabled: false })
    expect(displaySource(edited, baseline)).toBe('override')
  })

  it('falls back to row.source when no baseline entry exists', () => {
    const r = row({ code: 'unknown', source: 'default' })
    expect(displaySource(r, new Map())).toBe('default')
  })
})

describe('buildPaymentMethodCatalogPayload', () => {
  it('excludes pristine default rows', () => {
    const rows = [row({ code: 'cash', source: 'default' })]
    const baseline = baselineMap(rows)
    expect(buildPaymentMethodCatalogPayload(rows, baseline)).toEqual([])
  })

  it('includes a default row the user disabled', () => {
    const original = row({ code: 'cash', source: 'default', enabled: true })
    const baseline = baselineMap([original])
    const edited = [{ ...original, enabled: false }]

    const payload = buildPaymentMethodCatalogPayload(edited, baseline)
    expect(payload).toHaveLength(1)
    expect(payload[0]).toEqual({
      code: 'cash',
      label_en: 'Cash',
      label_fr: 'Espèces',
      sort_order: 10,
      settles_async: false,
      requires_fields: [],
      enabled: false,
    })
    // 'source' must not leak into the wire payload — PaymentMethodDef has no such field.
    expect(payload[0]).not.toHaveProperty('source')
  })

  it('includes a default row the user relabeled', () => {
    const original = row({ code: 'cash', source: 'default' })
    const baseline = baselineMap([original])
    const edited = [{ ...original, label_fr: 'Liquide' }]

    const payload = buildPaymentMethodCatalogPayload(edited, baseline)
    expect(payload).toHaveLength(1)
    expect(payload[0].label_fr).toBe('Liquide')
  })

  it('includes a default row the user reordered', () => {
    const original = row({ code: 'cash', source: 'default', sort_order: 10 })
    const baseline = baselineMap([original])
    const edited = [{ ...original, sort_order: 20 }]

    const payload = buildPaymentMethodCatalogPayload(edited, baseline)
    expect(payload).toHaveLength(1)
    expect(payload[0].sort_order).toBe(20)
  })

  it('always includes override rows, even when unchanged this session', () => {
    const original = row({ code: 'moov_money', source: 'override', enabled: false })
    const baseline = baselineMap([original])

    const payload = buildPaymentMethodCatalogPayload([original], baseline)
    expect(payload).toHaveLength(1)
    expect(payload[0].code).toBe('moov_money')
  })

  it('always includes custom rows, even when there is no baseline for them', () => {
    const custom = row({ code: 'my_wallet', source: 'custom' })
    const payload = buildPaymentMethodCatalogPayload([custom], new Map())
    expect(payload).toHaveLength(1)
    expect(payload[0].code).toBe('my_wallet')
  })

  it('excludes rows flagged for reset regardless of source', () => {
    const original = row({ code: 'moov_money', source: 'override', enabled: false })
    const baseline = baselineMap([original])

    const payload = buildPaymentMethodCatalogPayload([original], baseline, new Set(['moov_money']))
    expect(payload).toEqual([])
  })

  it('mixed scenario: pristine default omitted, edited default + override + custom included, reset override omitted', () => {
    const pristineDefault = row({ code: 'cash', source: 'default' })
    const editedDefault = row({ code: 'wave', source: 'default', label_en: 'Wave', enabled: true, sort_order: 20 })
    const override = row({ code: 'moov_money', source: 'override', enabled: false, sort_order: 30 })
    const resetOverride = row({ code: 'bank_transfer', source: 'override', sort_order: 40 })
    const custom = row({ code: 'agency_wallet', source: 'custom', sort_order: 50 })

    const baseline = baselineMap([pristineDefault, editedDefault, override, resetOverride])
    const editedWave = { ...editedDefault, enabled: false }

    const rows = [pristineDefault, editedWave, override, resetOverride, custom]
    const payload = buildPaymentMethodCatalogPayload(rows, baseline, new Set(['bank_transfer']))

    expect(payload.map((p) => p.code).sort()).toEqual(['agency_wallet', 'moov_money', 'wave'])
  })
})
