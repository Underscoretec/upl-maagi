import { ref, shallowRef } from 'vue'
import { useQueryClient } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { useToast } from '@/composables/useToast'
import { isApiError } from '@/lib/api'
import { runScheduleAction, scheduleErrorKey, scheduleKeys, type ScheduleAction } from '../api'
import { allowedActions } from '../display'
import type { ApiSchedule } from '../types'

/** These ask first: they cannot be undone, or they send messages for real. */
const CONFIRMED: readonly ScheduleAction[] = ['delete', 'run']
/** Requests at a time in a bulk action. */
const BATCH = 3

/** Pause, resume, run and delete, for one schedule or a selection. */
export function useScheduleActions(
  options: { onDone?: (action: ScheduleAction, done: ApiSchedule[]) => void } = {},
) {
  const queryClient = useQueryClient()
  const toast = useToast()
  const { t } = useI18n()

  const pending = ref(new Set<string>())
  /** Waiting for the user's yes. */
  const confirming = shallowRef<{ action: ScheduleAction; targets: ApiSchedule[] } | null>(null)

  async function send(action: ScheduleAction, targets: ApiSchedule[]) {
    const done: ApiSchedule[] = []
    const failed: { schedule: ApiSchedule; error: unknown }[] = []
    targets.forEach((s) => pending.value.add(s.id))
    for (let i = 0; i < targets.length; i += BATCH) {
      await Promise.all(
        targets.slice(i, i + BATCH).map(async (schedule) => {
          try {
            await runScheduleAction(schedule.id, action)
            done.push(schedule)
          } catch (error) {
            failed.push({ schedule, error })
          }
        }),
      )
    }

    // Success or not, read again: a failure can mean the state changed elsewhere.
    if (action === 'delete') {
      done.forEach((s) => queryClient.removeQueries({ queryKey: scheduleKeys.detail(s.id) }))
    }
    await queryClient.invalidateQueries({ queryKey: scheduleKeys.all })
    targets.forEach((s) => pending.value.delete(s.id))
    confirming.value = null

    const summary = done.length ? t(`schedules.done.${action}`, done.length) : ''
    const [first] = failed
    if (!first) toast.success(summary)
    else {
      // Run now answers 409 when the schedule may not run.
      const reason =
        action === 'run' && isApiError(first.error) && first.error.status === 409
          ? 'schedules.errors.notRunnable'
          : scheduleErrorKey(first.error)
      const names = failed.map((f) => f.schedule.name).join(', ')
      const count = t('schedules.done.failed', failed.length)
      toast.error([summary, `${count} ${names}.`, t(reason)].filter(Boolean).join(' '))
    }
    if (done.length) options.onDone?.(action, done)
  }

  /** Start an action on the schedules it applies to. */
  function start(action: ScheduleAction, schedules: ApiSchedule[]) {
    const targets = schedules.filter(
      (s) => allowedActions(s).includes(action) && !pending.value.has(s.id),
    )
    if (!targets.length) return
    if (CONFIRMED.includes(action)) confirming.value = { action, targets }
    else void send(action, targets)
  }

  return {
    pending,
    confirming,
    start,
    confirm: () => {
      const request = confirming.value
      // A second press while sending does nothing.
      if (request && !request.targets.some((s) => pending.value.has(s.id))) {
        void send(request.action, request.targets)
      }
    },
    cancel: () => {
      confirming.value = null
    },
  }
}
