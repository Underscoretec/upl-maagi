import { FALLBACK_CURRENCY } from '@/features/agency/useAgencyCurrency'
import type { ApiUnit, CreateUnitPayload, UpdateUnitPayload } from '../types'

/** UnitType in property/domain/unit.go. */
export const UNIT_TYPES = [
  'apartment',
  'studio',
  'penthouse',
  'loft',
  'duplex',
  'retail',
  'office',
  'warehouse',
  'commercial',
  'parking',
  'storage',
  'whole_property',
  'land',
  'land_parcel',
  'parking_space',
  'storage_unit',
  'agricultural',
] as const
export type UnitType = (typeof UNIT_TYPES)[number]

/** The unit type most units of a property type have: a new row's default. */
const DEFAULT_UNIT_TYPE: Record<string, UnitType> = {
  building: 'apartment',
  residential: 'apartment',
  apartment: 'apartment',
  studio: 'studio',
  house: 'whole_property',
  villa: 'whole_property',
  concession: 'whole_property',
  commercial: 'commercial',
  venue: 'commercial',
  office: 'office',
  retail: 'retail',
  warehouse: 'warehouse',
  land: 'land_parcel',
}
export const defaultUnitType = (propertyType: string): UnitType =>
  DEFAULT_UNIT_TYPE[propertyType] ?? 'apartment'

/** POST /properties/{id}/units/bulk takes at most this many units. */
export const BULK_LIMIT = 100
/** The most rows the table holds (a few bulk requests). */
export const MAX_UNITS = 500

/** Currency used before the agency's own is known; screens read the real one with useAgencyCurrency(). */
export const DEFAULT_CURRENCY = FALLBACK_CURRENCY

/**
 * One unit in the table, as typed (numbers stay text until sent). `id` is set
 * once the unit exists on the server; `error` is the server's reason when it
 * could not be created.
 */
export interface UnitRow {
  key: string
  id?: string
  unit_number: string
  unit_type: string
  floor: string
  bedrooms: string
  bathrooms: string
  area: string
  /** In major units ("150000", "1250.50"). */
  rent: string
  /** A saved unit's status: a rented unit cannot be deleted. */
  status?: string
  error?: string
}

let nextKey = 0
export const newRowKey = () => `unit-${nextKey++}`

export function emptyRow(values: Partial<UnitRow> = {}): UnitRow {
  return {
    key: newRowKey(),
    unit_number: '',
    unit_type: 'apartment',
    floor: '',
    bedrooms: '',
    bathrooms: '',
    area: '',
    rent: '',
    ...values,
  }
}

/** Decimal places of a currency's minor unit: XOF 0, EUR 2. */
export function currencyDigits(currency: string): number {
  try {
    return (
      new Intl.NumberFormat('en', { style: 'currency', currency }).resolvedOptions()
        .maximumFractionDigits ?? 2
    )
  } catch {
    return 2
  }
}

const parse = (value: string) => Number(value.trim().replace(/\s/g, '').replace(',', '.'))

/** "1 250,50" in EUR → 125050 (minor units); "" → undefined. */
export function toMinorUnits(value: string, currency: string): number | undefined {
  if (!value.trim()) return undefined
  return Math.round(parse(value) * 10 ** currencyDigits(currency))
}

export function fromMinorUnits(amount: number, currency: string): string {
  return String(amount / 10 ** currencyDigits(currency))
}

/** A saved unit as a table row. */
export function unitToRow(unit: ApiUnit): UnitRow {
  const text = (value: number | null | undefined) =>
    value === null || value === undefined ? '' : String(value)
  return {
    key: newRowKey(),
    id: unit.id,
    unit_number: unit.unit_number,
    unit_type: unit.unit_type,
    floor: text(unit.floor_number),
    bedrooms: text(unit.bedrooms),
    bathrooms: text(unit.bathrooms),
    area: text(unit.total_area),
    rent: unit.market_rent
      ? fromMinorUnits(unit.market_rent.amount, unit.market_rent.currency)
      : '',
    status: unit.status,
  }
}

/** The fields of a row as the API takes them (CreateUnitRequest / UpdateUnitRequest). */
export function rowToPayload(row: UnitRow, currency: string): CreateUnitPayload {
  const int = (value: string) => (value.trim() ? Math.trunc(parse(value)) : undefined)
  const rent = toMinorUnits(row.rent, currency)
  const area = row.area.trim() ? parse(row.area) : undefined
  return {
    unit_number: row.unit_number.trim(),
    unit_type: row.unit_type,
    ...(int(row.floor) !== undefined ? { floor_number: int(row.floor) } : {}),
    ...(area !== undefined ? { total_area: area } : {}),
    bedrooms: int(row.bedrooms) ?? 0,
    bathrooms: int(row.bathrooms) ?? 0,
    ...(rent !== undefined ? { market_rent: { amount: rent, currency } } : {}),
  }
}

/** What changed on a saved unit, for PUT /units/{id}; null when nothing did. */
export function rowChanges(
  row: UnitRow,
  before: UnitRow,
  currency: string,
): UpdateUnitPayload | null {
  const now = rowToPayload(row, currency)
  const then = rowToPayload(before, currency)
  return JSON.stringify(now) === JSON.stringify(then) ? null : now
}

/** The next free sequential number after the highest numeric one: for "Add unit" and duplicates. */
export function nextUnitNumber(rows: readonly UnitRow[]): string {
  const numbers = rows.map((row) => Number(row.unit_number)).filter(Number.isInteger)
  return String((numbers.length ? Math.max(...numbers) : 0) + 1)
}

// ---------------------------------------------------------------------------
// Validation

const V = 'properties.units.validation'
/** The cells of a row the form checks (each one a field `units[i].<cell>`). */
export const UNIT_FIELDS = [
  'unit_number',
  'unit_type',
  'floor',
  'bedrooms',
  'bathrooms',
  'area',
  'rent',
] as const
export type RowErrors = Partial<
  Record<'unit_number' | 'unit_type' | 'floor' | 'bedrooms' | 'bathrooms' | 'area' | 'rent', string>
>

const isNumber = (value: string) => value.trim() !== '' && Number.isFinite(parse(value))

/** Per-row errors (i18n keys), keyed by row key; empty when every row is fine. */
export function validateUnits(rows: readonly UnitRow[], currency: string) {
  const errors: Record<string, RowErrors> = {}
  const counts = new Map<string, number>()
  for (const row of rows) {
    const number = row.unit_number.trim().toLowerCase()
    if (number) counts.set(number, (counts.get(number) ?? 0) + 1)
  }
  const digits = currencyDigits(currency)
  for (const row of rows) {
    const e: RowErrors = {}
    const number = row.unit_number.trim()
    if (!number) e.unit_number = `${V}.numberRequired`
    else if (number.length > 50) e.unit_number = `${V}.tooLong`
    else if ((counts.get(number.toLowerCase()) ?? 0) > 1) e.unit_number = `${V}.duplicate`
    if (!(UNIT_TYPES as readonly string[]).includes(row.unit_type))
      e.unit_type = `${V}.typeRequired`
    if (row.floor.trim() && !/^-?\d+$/.test(row.floor.trim())) e.floor = `${V}.wholeNumber`
    for (const field of ['bedrooms', 'bathrooms'] as const) {
      const value = row[field].trim()
      if (value && !(/^\d+$/.test(value) && Number(value) <= 100)) e[field] = `${V}.wholeNumber`
    }
    if (row.area.trim() && !(isNumber(row.area) && parse(row.area) > 0)) e.area = `${V}.area`
    if (row.rent.trim()) {
      const value = parse(row.rent)
      const decimals = (row.rent.trim().replace(',', '.').split('.')[1] ?? '').length
      if (!Number.isFinite(value) || value < 0 || decimals > digits) e.rent = `${V}.rent`
    }
    if (Object.keys(e).length) errors[row.key] = e
  }
  return errors
}

/** Split into batches the bulk endpoint accepts. */
export function chunk<T>(items: readonly T[], size = BULK_LIMIT): T[][] {
  const batches: T[][] = []
  for (let i = 0; i < items.length; i += size) batches.push(items.slice(i, i + size))
  return batches
}
