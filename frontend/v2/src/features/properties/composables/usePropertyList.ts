import { computed } from 'vue'
import { keepPreviousData, useQuery } from '@tanstack/vue-query'
import { useRoute, useRouter, type LocationQueryRaw } from 'vue-router'

import { listProperties, propertyKeys } from '../api'
import {
  FILTER_STATUSES,
  PROPERTY_SORTS,
  PROPERTY_TYPES,
  DEFAULT_PROPERTY_SORT,
  type FilterStatus,
  type PropertyListFilters,
  type PropertySort,
  type PropertyType,
} from '../types'

const first = (value: unknown) => (Array.isArray(value) ? value[0] : value)
const text = (value: unknown) =>
  typeof value === 'string' && value.trim() ? value.trim() : undefined

/** The longest city the API is asked for: the filter box allows 100. */
const MAX_TEXT = 100
/** Upper bounds that keep numbers exact and the request sane. */
const MAX_AMOUNT = Number.MAX_SAFE_INTEGER
const MAX_BEDROOMS = 100
const MAX_AREA = 1_000_000_000

/** A whole number from 0 to `max`, or nothing (also for "abc", "-1", "1.5", "1e3"). */
function wholeNumber(value: unknown, max: number): number | undefined {
  if (typeof value !== 'string' || !/^\d{1,16}$/.test(value)) return undefined
  const n = Number(value)
  return n <= max ? n : undefined
}

/** A number from 0 to `max` with an optional decimal part, or nothing. */
function amount(value: unknown, max: number): number | undefined {
  if (typeof value !== 'string' || !/^\d{1,12}(\.\d{1,4})?$/.test(value)) return undefined
  const n = Number(value)
  return n <= max ? n : undefined
}

/**
 * A range from two URL values: each end is kept when valid, and when both are
 * given but upside down (from > to) the "to" end is dropped, not the whole filter.
 */
function range(min: number | undefined, max: number | undefined) {
  return {
    ...(min !== undefined ? { min } : {}),
    ...(max !== undefined && (min === undefined || max >= min) ? { max } : {}),
  }
}

/**
 * Read the filters from the URL; anything invalid falls back to the default
 * (a wrong value is dropped, never sent: the API answers 400 to it).
 * Every filter combines with the others.
 */
export function filtersFromQuery(query: Record<string, unknown>): PropertyListFilters {
  const page = Number(first(query.page))
  const status = first(query.status)
  const type = first(query.type)
  const sort = first(query.sort)
  const ownerId = text(first(query.owner))
  const search = text(first(query.search))?.slice(0, MAX_TEXT)
  const city = text(first(query.city))?.slice(0, MAX_TEXT)
  const value = range(
    wholeNumber(first(query.value_min), MAX_AMOUNT),
    wholeNumber(first(query.value_max), MAX_AMOUNT),
  )
  const area = range(
    amount(first(query.area_min), MAX_AREA),
    amount(first(query.area_max), MAX_AREA),
  )
  const bedrooms = wholeNumber(first(query.bedrooms), MAX_BEDROOMS)
  return {
    page: Number.isInteger(page) && page > 0 ? page : 1,
    ...(ownerId ? { ownerId } : {}),
    ...((FILTER_STATUSES as readonly unknown[]).includes(status)
      ? { status: status as FilterStatus }
      : {}),
    ...(search ? { search } : {}),
    ...((PROPERTY_TYPES as readonly unknown[]).includes(type)
      ? { type: type as PropertyType }
      : {}),
    ...(value.min !== undefined ? { minValue: value.min } : {}),
    ...(value.max !== undefined ? { maxValue: value.max } : {}),
    ...(bedrooms ? { minBedrooms: bedrooms } : {}),
    ...(area.min !== undefined ? { minArea: area.min } : {}),
    ...(area.max !== undefined ? { maxArea: area.max } : {}),
    ...(city ? { city } : {}),
    ...(typeof sort === 'string' &&
    sort !== DEFAULT_PROPERTY_SORT &&
    Object.prototype.hasOwnProperty.call(PROPERTY_SORTS, sort)
      ? { sort: sort as PropertySort }
      : {}),
  }
}

/**
 * The properties list: filters live in the URL query (shareable, survive
 * reload, back button), the page of properties comes from TanStack Query.
 */
export function usePropertyList() {
  const route = useRoute()
  const router = useRouter()

  const filters = computed(() => filtersFromQuery(route.query))

  const query = useQuery({
    queryKey: computed(() => propertyKeys.list(filters.value)),
    queryFn: ({ signal }) => listProperties(filters.value, signal),
    // Keep showing the current page while the next one loads.
    placeholderData: keepPreviousData,
  })

  /** A new filter starts again from page 1. */
  function setQuery(changes: LocationQueryRaw) {
    void router.replace({ query: { ...route.query, ...changes, page: undefined } })
  }
  const num = (value: number | undefined) => (value === undefined ? undefined : String(value))

  return {
    filters,
    query,
    /** null shows every status. */
    setStatus: (status: FilterStatus | null) => setQuery({ status: status ?? undefined }),
    /** null shows every owner. Status and owner apply together. */
    setOwner: (ownerId: string | null) => setQuery({ owner: ownerId ?? undefined }),
    setType: (type: PropertyType | null) => setQuery({ type: type ?? undefined }),
    /** Minor units. */
    setValueRange: (range: { min?: number; max?: number }) =>
      setQuery({ value_min: num(range.min), value_max: num(range.max) }),
    /** At least this many bedrooms; null for any. */
    setBedrooms: (bedrooms: number | null) =>
      setQuery({ bedrooms: bedrooms ? String(bedrooms) : undefined }),
    setAreaRange: (range: { min?: number; max?: number }) =>
      setQuery({ area_min: num(range.min), area_max: num(range.max) }),
    setCity: (city: string | null) => setQuery({ city: city ?? undefined }),
    /** '' shows every property. Starts again from page 1. */
    setSearch: (search: string) =>
      setQuery({ search: search.trim().slice(0, MAX_TEXT) || undefined }),
    /** null for the default order. */
    setSort: (sort: PropertySort | null) => setQuery({ sort: sort ?? undefined }),
    setPage: (page: number) =>
      void router.replace({ query: { ...route.query, page: page > 1 ? String(page) : undefined } }),
  }
}
