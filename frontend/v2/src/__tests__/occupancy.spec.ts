import { describe, expect, it } from 'vitest'

import { parseUnitStatistics, propertyKeys, type UnitStatistics } from '../features/properties/api'
import { lettableUnits, resolveOccupancy } from '../features/properties/detail/occupancy'
import type { ApiProperty, ApiUnit } from '../features/properties/types'

const stats = (extra: Partial<UnitStatistics> = {}): UnitStatistics => ({
  property_id: 'property-1',
  total_units: 4,
  available_units: 1,
  rented_units: 3,
  owner_occupied_units: 0,
  maintenance_units: 0,
  renovation_units: 0,
  reserved_units: 0,
  inactive_units: 0,
  occupancy_rate: 75,
  ...extra,
})

const property = (extra: Partial<ApiProperty> = {}) =>
  ({
    id: 'property-1',
    title: 'Résidence Test',
    property_type: 'villa',
    property_status: 'available',
    is_multi_unit: false,
    ...extra,
  }) as ApiProperty

const unit = (n: number, status: string) =>
  ({ id: `u${n}`, unit_number: `${n}`, status }) as unknown as ApiUnit

describe('parseUnitStatistics', () => {
  it('reads the API answer', () => {
    expect(
      parseUnitStatistics({
        property_id: 'property-1',
        total_units: 24,
        available_units: 6,
        rented_units: 18,
        occupancy_rate: 75,
      }),
    ).toMatchObject({
      total_units: 24,
      rented_units: 18,
      owner_occupied_units: 0,
      occupancy_rate: 75,
    })
  })

  it('refuses an answer it cannot trust, so the card falls back', () => {
    for (const bad of [
      null,
      undefined,
      'stats',
      [],
      {},
      { total_units: '4' },
      { total_units: -1 },
      { total_units: 4.5 },
      { total_units: Number.NaN },
      { total_units: 4, rented_units: -2 },
      { total_units: 4, rented_units: '3' },
      { total_units: 4, inactive_units: Infinity },
    ]) {
      expect(parseUnitStatistics(bad)).toBeNull()
    }
  })

  it('drops a rate outside 0–100 but keeps the counts', () => {
    for (const rate of [-5, 101, Number.NaN, '75', null, undefined]) {
      expect(
        parseUnitStatistics({ total_units: 4, occupancy_rate: rate })?.occupancy_rate,
      ).toBeNull()
    }
    expect(parseUnitStatistics({ total_units: 4, occupancy_rate: 0 })?.occupancy_rate).toBe(0)
    expect(parseUnitStatistics({ total_units: 4, occupancy_rate: 100 })?.occupancy_rate).toBe(100)
  })

  it('refreshes with the property queries when units change', () => {
    expect(propertyKeys.unitStats('property-1').slice(0, propertyKeys.all.length)).toEqual([
      ...propertyKeys.all,
    ])
    expect(propertyKeys.unitStats('a')).not.toEqual(propertyKeys.unitStats('b'))
  })
})

describe('lettable units', () => {
  it('leaves out removed and owner-occupied units, never below zero', () => {
    expect(
      lettableUnits(stats({ total_units: 10, inactive_units: 2, owner_occupied_units: 3 })),
    ).toBe(5)
    expect(
      lettableUnits(stats({ total_units: 2, inactive_units: 2, owner_occupied_units: 2 })),
    ).toBe(0)
  })
})

describe('resolveOccupancy', () => {
  const base = { units: undefined, loading: false }

  it('uses the backend’s figure and the units behind it', () => {
    expect(resolveOccupancy({ ...base, property: property(), stats: stats() })).toEqual({
      percent: 75,
      basis: 'api',
      rented: 3,
      lettable: 4,
    })
  })

  it('works out the rate from the counts when the API’s rate is unusable', () => {
    const view = resolveOccupancy({
      ...base,
      property: property(),
      stats: stats({ occupancy_rate: null, rented_units: 2, total_units: 3 }),
    })
    expect(view).toMatchObject({ percent: 66.7, basis: 'api', rented: 2, lettable: 3 })
  })

  it('keeps owner-occupied and removed units out of both sides, like the backend', () => {
    const view = resolveOccupancy({
      ...base,
      property: property(),
      stats: stats({
        total_units: 5,
        rented_units: 3,
        owner_occupied_units: 1,
        available_units: 1,
        occupancy_rate: 75,
      }),
    })
    expect(view).toMatchObject({ percent: 75, rented: 3, lettable: 4 })
  })

  it('shows no rate, and says why, when no unit can be let', () => {
    const view = resolveOccupancy({
      ...base,
      property: property({ is_multi_unit: true }),
      stats: stats({ total_units: 2, rented_units: 0, owner_occupied_units: 2, occupancy_rate: 0 }),
    })
    expect(view).toEqual({ percent: null, basis: 'api', rented: 0, lettable: 0 })
  })

  it('never shows more rented units than can be let', () => {
    const view = resolveOccupancy({
      ...base,
      property: property(),
      stats: stats({ rented_units: 9, total_units: 4, occupancy_rate: null }),
    })
    expect(view).toMatchObject({ percent: 100, rented: 4, lettable: 4 })
  })

  it('ignores statistics that belong to another property', () => {
    const view = resolveOccupancy({
      ...base,
      property: property({ property_status: 'fully_rented' }),
      stats: stats({ property_id: 'property-OTHER', rented_units: 0, occupancy_rate: 0 }),
    })
    expect(view.basis).toBe('status')
  })

  it('waits for the API instead of flashing a guess', () => {
    expect(
      resolveOccupancy({
        ...base,
        property: property({ property_status: 'rented' }),
        stats: undefined,
        loading: true,
      }),
    ).toEqual({ percent: null, basis: 'none' })
  })

  it('says nothing without a property', () => {
    expect(resolveOccupancy({ ...base, property: undefined, stats: stats() }).percent).toBeNull()
  })

  describe('when the API has nothing for the property (failed, or no unit rows)', () => {
    it('counts a multi-unit property from its units, the way the backend does', () => {
      const units = [
        unit(1, 'rented'),
        unit(2, 'rented'),
        unit(3, 'available'),
        unit(4, 'owner_occupied'),
        unit(5, 'inactive'),
      ]
      expect(
        resolveOccupancy({
          property: property({ is_multi_unit: true }),
          stats: null,
          units,
          loading: false,
        }),
      ).toEqual({ percent: 66.7, basis: 'units', rented: 2, lettable: 3 })
    })

    it('has no figure for a multi-unit property without letting units, or before its units load', () => {
      const multi = property({ is_multi_unit: true })
      expect(
        resolveOccupancy({ property: multi, stats: null, units: [], loading: false }).percent,
      ).toBeNull()
      expect(
        resolveOccupancy({ property: multi, stats: null, units: undefined, loading: false })
          .percent,
      ).toBeNull()
      expect(
        resolveOccupancy({
          property: multi,
          stats: null,
          units: [unit(1, 'owner_occupied')],
          loading: false,
        }).percent,
      ).toBeNull()
    })

    it('treats a single-unit property as let or not by its status', () => {
      const of = (property_status: string) =>
        resolveOccupancy({ ...base, property: property({ property_status }), stats: null })
      expect(of('fully_rented')).toEqual({ percent: 100, basis: 'status' })
      expect(of('rented')).toEqual({ percent: 100, basis: 'status' })
      expect(of('available')).toEqual({ percent: 0, basis: 'status' })
      // A draft is not let yet: nothing to measure.
      expect(of('draft')).toEqual({ percent: null, basis: 'none' })
    })

    it('falls back when the API says the property has no units at all', () => {
      expect(
        resolveOccupancy({
          ...base,
          property: property({ property_status: 'rented' }),
          stats: stats({ total_units: 0 }),
        }).basis,
      ).toBe('status')
    })
  })
})
