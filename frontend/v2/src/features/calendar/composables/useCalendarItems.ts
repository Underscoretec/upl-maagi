import { computed, toValue, type MaybeRefOrGetter } from 'vue'
import { keepPreviousData, useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { useAuthStore } from '@/features/auth/store'
import { localDay } from '@/features/schedules/dates'
import { calendarKeys, listCalendarEvents, listExpiringLeases, listMaintenance } from '../api'
import { byStart, daysBetween, fromActivity, fromEvent, fromLease, inRange } from '../events'
import type { CalendarItem, CalendarRange, EventType } from '../types'

const MAX_LEASE_DAYS = 400

/**
 * Everything on the calendar between two days: events, preventive maintenance
 * and (with leases:read) lease expiries. Each source fails on its own.
 * With an event type chosen, maintenance is left out and lease expiries count
 * as deadlines.
 */
export function useCalendarItems(
  range: MaybeRefOrGetter<CalendarRange | null>,
  options: {
    type?: MaybeRefOrGetter<EventType | null>
    maintenance?: MaybeRefOrGetter<boolean>
  } = {},
) {
  const { t } = useI18n()
  const auth = useAuthStore()

  const type = computed(() => toValue(options.type) ?? null)
  const withMaintenance = computed(() => (toValue(options.maintenance) ?? true) && !type.value)
  const withLeases = computed(() => !type.value || type.value === 'deadline')

  /** How far ahead the range reaches; past lease expiries are not listed. */
  const leaseDays = computed(() => {
    const value = toValue(range)
    if (!value) return 0
    return Math.min(Math.max(daysBetween(localDay(new Date()), value.to), 0), MAX_LEASE_DAYS)
  })

  const events = useQuery({
    queryKey: computed(() =>
      calendarKeys.events(toValue(range) ?? { from: '', to: '' }, type.value),
    ),
    queryFn: ({ signal }) => listCalendarEvents(toValue(range)!, signal, type.value),
    enabled: () => !!toValue(range),
    placeholderData: keepPreviousData,
  })
  const maintenance = useQuery({
    queryKey: computed(() => calendarKeys.maintenance(toValue(range) ?? { from: '', to: '' })),
    queryFn: ({ signal }) => listMaintenance(toValue(range)!, signal),
    enabled: () => !!toValue(range) && withMaintenance.value,
    placeholderData: keepPreviousData,
  })
  const leases = useQuery({
    queryKey: computed(() => calendarKeys.leases(leaseDays.value)),
    queryFn: ({ signal }) => listExpiringLeases(leaseDays.value, signal),
    enabled: () => leaseDays.value > 0 && withLeases.value && auth.can('leases:read'),
    placeholderData: keepPreviousData,
  })

  const items = computed(() => {
    const value = toValue(range)
    if (!value) return []
    const title = (name: string) => t('calendar.leaseTitle', { name })
    return [
      ...(events.data.value ?? []).map(fromEvent),
      ...(withMaintenance.value ? (maintenance.data.value ?? []) : []).map(fromActivity),
      ...(withLeases.value ? (leases.data.value?.items ?? []) : []).map((l) => fromLease(l, title)),
    ]
      .filter((item): item is CalendarItem => !!item && inRange(item, value))
      .sort(byStart)
  })

  return { items, events, maintenance, leases }
}
