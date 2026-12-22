import type { BadgeVariants } from '@/components/ui/badge'
import type { Money } from '@/lib/format'
import type { ApiUnit, ApiUnitLease } from './types'

/**
 * A unit with what the units table shows from its current lease (the unit's
 * `current_lease`, sent with it): the tenant, the dates, the rent and what is
 * due. "Notice" is a rented unit whose lease has an early end date
 * (termination_date): the tenant is leaving.
 */
export interface UnitRow {
  unit: ApiUnit
  lease: ApiUnitLease | null
  /** A unit status, or "notice". */
  status: string
  tenant: string | null
  /** The lease's rent when there is one, else the unit's asking rent. */
  rent: Money | null
  /** What the renter owes now; null without a lease or when the API sent no balance. */
  due: Money | null
}

const OCCUPIED = new Set(['rented', 'owner_occupied'])

const isAmount = (value: unknown): value is number =>
  typeof value === 'number' && Number.isFinite(value)

/**
 * The rows of the units table. `fallbackCurrency` (the agency's) applies to a
 * lease that came without its currency, never to the unit's own asking rent.
 */
export function unitRows(units: readonly ApiUnit[], fallbackCurrency: string): UnitRow[] {
  return units.map((unit) => {
    const lease = unit.current_lease ?? null
    const currency = lease?.currency || unit.market_rent?.currency || fallbackCurrency
    const notice =
      OCCUPIED.has(unit.status) && lease?.status === 'active' && !!lease.termination_date
    return {
      unit,
      lease,
      status: notice ? 'notice' : unit.status,
      tenant: lease?.renter_name?.trim() || null,
      rent: isAmount(lease?.monthly_rent)
        ? { amount: lease.monthly_rent, currency }
        : (unit.market_rent ?? null),
      due: lease && isAmount(lease.balance) ? { amount: lease.balance, currency } : null,
    }
  })
}

export type UnitSortKey = 'number' | 'status' | 'tenant' | 'moveIn'
export interface UnitSort {
  key: UnitSortKey
  dir: 'asc' | 'desc'
}

/** Occupied first, then leaving, then the ones to let, then the rest. */
const STATUS_ORDER = [
  'rented',
  'owner_occupied',
  'notice',
  'reserved',
  'available',
  'renovation',
  'maintenance',
  'inactive',
]

const collator = new Intl.Collator(undefined, { numeric: true, sensitivity: 'base' })

/** Sorted copy; rows without a value (no tenant, no move-in) go last either way. */
export function sortUnitRows(rows: readonly UnitRow[], sort: UnitSort): UnitRow[] {
  const sign = sort.dir === 'asc' ? 1 : -1
  const value = (row: UnitRow): string | number | null => {
    switch (sort.key) {
      case 'number':
        return row.unit.unit_number
      case 'status': {
        const i = STATUS_ORDER.indexOf(row.status)
        return i < 0 ? STATUS_ORDER.length : i
      }
      case 'tenant':
        return row.tenant
      case 'moveIn':
        return row.lease?.move_in_date ?? null
    }
  }
  return [...rows].sort((a, b) => {
    const x = value(a)
    const y = value(b)
    if (x === null || y === null) {
      if (x === y) return collator.compare(a.unit.unit_number, b.unit.unit_number)
      return x === null ? 1 : -1
    }
    const order =
      typeof x === 'number' && typeof y === 'number'
        ? x - y
        : collator.compare(String(x), String(y))
    return order * sign || collator.compare(a.unit.unit_number, b.unit.unit_number)
  })
}

/** The table's outlined status pills: occupied green, works orange (the mockup's colours). */
const ROW_STATUS_VARIANT: Record<string, BadgeVariants['variant']> = {
  rented: 'success',
  owner_occupied: 'success',
  notice: 'success',
  available: 'info',
  reserved: 'violet',
  renovation: 'warning',
  maintenance: 'warning',
}
export const rowStatusVariant = (status: string) => ROW_STATUS_VARIANT[status] ?? 'muted'

/** A rented unit can be neither archived nor deleted (DELETE /units/{id} refuses it). */
export const canRemoveUnit = (unit: ApiUnit) => unit.status !== 'rented'

/**
 * Ids from the anchor to the target, in table order: Shift+Click selects the
 * range. Without an anchor in the list, the target alone.
 */
export function rangeIds(order: readonly string[], anchor: string | null, target: string) {
  const from = anchor ? order.indexOf(anchor) : -1
  const to = order.indexOf(target)
  if (from < 0 || to < 0) return [target]
  const [start, end] = from < to ? [from, to] : [to, from]
  return order.slice(start, end + 1)
}
