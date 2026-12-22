import type { UnitStatistics } from '../api'
import type { ApiProperty, ApiUnit } from '../types'

/**
 * What the Occupancy card shows. `basis` says where the number comes from:
 * - api: GET /properties/{id}/units/stats (the backend's own figure);
 * - units: counted from the property's unit list (the API had no units, or failed);
 * - status: a single-unit property with no unit rows: its status decides;
 * - none: nothing to show yet (loading) or nothing to measure ("—").
 * `rented` and `lettable` are the units behind the percentage, when known.
 */
export interface OccupancyView {
  percent: number | null
  basis: 'api' | 'units' | 'status' | 'none'
  rented?: number
  lettable?: number
}

const NONE: OccupancyView = { percent: null, basis: 'none' }

/** Units the agency can let: not removed (inactive) and not lived in by the owner. */
export function lettableUnits(stats: UnitStatistics): number {
  return Math.max(0, stats.total_units - stats.inactive_units - stats.owner_occupied_units)
}

const round1 = (value: number) => Math.round(value * 10) / 10

/** Property statuses that mean a single-unit property is let. */
const LET_STATUSES = ['fully_rented', 'rented']

export function resolveOccupancy(input: {
  property: ApiProperty | undefined
  /** The answer of GET /properties/{id}/units/stats, null when it was not usable. */
  stats: UnitStatistics | null | undefined
  /** The property's units, when the page loaded them (multi-unit only). */
  units: readonly ApiUnit[] | undefined
  /** The statistics are still being fetched. */
  loading: boolean
}): OccupancyView {
  const { property, stats, units, loading } = input
  if (!property) return NONE

  // The backend's figure, when it is about this property and has units to measure.
  if (stats && (!stats.property_id || stats.property_id === property.id) && stats.total_units > 0) {
    const lettable = lettableUnits(stats)
    // Every unit removed or lived in by the owner: nothing to let, so no rate.
    if (lettable === 0) return { percent: null, basis: 'api', rented: 0, lettable: 0 }
    const rented = Math.min(stats.rented_units, lettable)
    return {
      percent: stats.occupancy_rate ?? round1((rented / lettable) * 100),
      basis: 'api',
      rented,
      lettable,
    }
  }

  // Do not flash a made-up figure while the real one is on its way.
  if (loading) return NONE

  // The API has no units for this property, or failed: use what the page knows.
  if (property.is_multi_unit) {
    if (!units) return NONE
    const live = units.filter(
      (unit) => unit.status !== 'inactive' && unit.status !== 'owner_occupied',
    )
    if (live.length === 0) return NONE
    const rented = live.filter((unit) => unit.status === 'rented').length
    return {
      percent: round1((rented / live.length) * 100),
      basis: 'units',
      rented,
      lettable: live.length,
    }
  }
  // A draft is not let yet: there is nothing to measure.
  if (property.property_status === 'draft') return NONE
  return {
    percent: LET_STATUSES.includes(property.property_status) ? 100 : 0,
    basis: 'status',
  }
}
