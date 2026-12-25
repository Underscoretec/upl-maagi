import { api } from '@/lib/api'
import { scheduleKeys } from '../api'

/**
 * Upcoming runs, run-due and the scheduler status. The API docs describe no
 * response for the last two, so nothing here depends on their fields.
 */

export interface ApiUpcomingRun {
  schedule_id: string
  schedule_name: string
  next_run_at: string
}

/** Under `scheduleKeys.all`: an action on a schedule reads them again. */
export const operationKeys = {
  upcoming: (hours: number) => [...scheduleKeys.all, 'upcoming', hours] as const,
  cronStatus: () => [...scheduleKeys.all, 'cron-status'] as const,
}

export async function listUpcomingRuns(hours: number, signal?: AbortSignal) {
  const data = await api.get<{ schedules: ApiUpcomingRun[] | null }>('/schedules/upcoming', {
    query: { hours },
    signal,
  })
  return data.schedules ?? []
}

/** Without `force`: only what the server itself considers due. */
export const runDueSchedules = () => api.post('/schedules/run-due')

export const getCronStatus = (signal?: AbortSignal) =>
  api.get<Record<string, unknown> | null>('/admin/scheduling/cron-status', { signal })
