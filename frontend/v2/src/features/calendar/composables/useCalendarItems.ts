import { computed, toValue, type MaybeRefOrGetter } from 'vue'
import { keepPreviousData, useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { useAuthStore } from '@/features/auth/store'
import { localDay } from '@/features/schedules/dates'
import { calendarKeys, listCalendarEvents, listExpiringLeases, listMaintenance } from '../api'
import { byStart, daysBetween, fromActivity, fromEvent, fromLease, inRange } from '../events'
import type { CalendarItem, CalendarRange } from '../types'

const MAX_LEASE_DAYS = 400

/**
 * Everything on the calendar between two days: events, preventive maintenance
 * and (with leases:read) lease expiries. Each source fails on its own.
 */
export function useCalendarItems(range: MaybeRefOrGetter<CalendarRange | null>) {
  const { t } = useI18n()
  const auth = useAuthStore()

  /** How far ahead the range reaches; past lease expiries are not listed. */
  const leaseDays = computed(() => {
    const value = toValue(range)
    if (!value) return 0
    return Math.min(Math.max(daysBetween(localDay(new Date()), value.to), 0), MAX_LEASE_DAYS)
  })

  const events = useQuery({
    queryKey: computed(() => calendarKeys.events(toValue(range) ?? { from: '', to: '' })),
    queryFn: ({ signal }) => listCalendarEvents(toValue(range)!, signal),
    enabled: () => !!toValue(range),
    placeholderData: keepPreviousData,
  })
  const maintenance = useQuery({
    queryKey: computed(() => calendarKeys.maintenance(toValue(range) ?? { from: '', to: '' })),
    queryFn: ({ signal }) => listMaintenance(toValue(range)!, signal),
    enabled: () => !!toValue(range),
    placeholderData: keepPreviousData,
  })
  const leases = useQuery({
    queryKey: computed(() => calendarKeys.leases(leaseDays.value)),
    queryFn: ({ signal }) => listExpiringLeases(leaseDays.value, signal),
    enabled: () => leaseDays.value > 0 && auth.can('leases:read'),
    placeholderData: keepPreviousData,
  })

  const items = computed(() => {
    const value = toValue(range)
    if (!value) return []
    const title = (name: string) => t('calendar.leaseTitle', { name })
    return [
      ...(events.data.value ?? []).map(fromEvent),
      ...(maintenance.data.value ?? []).map(fromActivity),
      ...(leases.data.value?.items ?? []).map((l) => fromLease(l, title)),
    ]
      .filter((item): item is CalendarItem => !!item && inRange(item, value))
      .sort(byStart)
  })

  return { items, events, maintenance, leases }
}
