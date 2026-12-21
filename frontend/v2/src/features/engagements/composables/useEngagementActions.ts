import { ref, shallowRef } from 'vue'
import { useQueryClient } from '@tanstack/vue-query'

import { isApiError } from '@/lib/api'
import { propertyKeys } from '@/features/properties/api'
import { engagementErrorKey, engagementKeys, runEngagementAction } from '../api'
import { engagementReference, type EngagementActionId } from '../display'
import type { ApiEngagement } from '../types'

/** What happened, for the page's confirmation or error line. */
export interface ActionOutcome {
  kind: 'success' | 'error'
  /** i18n key and its parameters. */
  key: string
  params: Record<string, string>
}

/**
 * The status changes of an engagement (activate, unschedule, pause, close),
 * shared by the list and the form:
 * - close first asks for the end date (CloseEngagementDialog: `closing`);
 * - activate, when another engagement of the service is active on the
 *   property (409 ENGAGEMENT_ALREADY_ACTIVE), asks before replacing it
 *   (ReplaceActiveDialog: `replacing`), then sends replace_active.
 * Afterwards the engagement lists, counts and property pages reload.
 */
export function useEngagementActions(options: { onDone?: (e: ApiEngagement) => void } = {}) {
  const queryClient = useQueryClient()

  /** The engagement whose change is being sent. */
  const busyId = ref<string | null>(null)
  const outcome = shallowRef<ActionOutcome | null>(null)
  /** Asking for the close date. */
  const closing = shallowRef<ApiEngagement | null>(null)
  /** Asking whether to replace the active engagement. */
  const replacing = shallowRef<ApiEngagement | null>(null)
  /** An error inside an open dialog (it stays open to try again). */
  const dialogError = ref<string | null>(null)

  async function send(
    e: ApiEngagement,
    change: Parameters<typeof runEngagementAction>[1],
  ): Promise<ApiEngagement | null> {
    busyId.value = e.id
    outcome.value = null
    dialogError.value = null
    try {
      const updated = await runEngagementAction(e.id, change)
      const done =
        change.action === 'activate' && updated.status === 'scheduled' ? 'scheduled' : change.action
      outcome.value = {
        kind: 'success',
        key: `engagements.notice.${done}`,
        params: { reference: engagementReference(e) },
      }
      closing.value = null
      replacing.value = null
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: engagementKeys.all }),
        queryClient.invalidateQueries({ queryKey: propertyKeys.all }),
      ])
      options.onDone?.(updated)
      return updated
    } catch (error) {
      if (
        change.action === 'activate' &&
        !change.replaceActive &&
        isApiError(error) &&
        error.code === 'ENGAGEMENT_ALREADY_ACTIVE'
      ) {
        replacing.value = e
        return null
      }
      const key = engagementErrorKey(error)
      if (closing.value || replacing.value) dialogError.value = key
      else outcome.value = { kind: 'error', key, params: { reference: engagementReference(e) } }
      return null
    } finally {
      busyId.value = null
    }
  }

  /** Start a status change; close and a contested activation ask first. */
  function start(e: ApiEngagement, action: EngagementActionId) {
    outcome.value = null
    dialogError.value = null
    if (action === 'close') {
      closing.value = e
      return Promise.resolve(null)
    }
    return send(e, { action })
  }

  return {
    busyId,
    outcome,
    closing,
    replacing,
    dialogError,
    start,
    /** CloseEngagementDialog confirmed: close on that day. */
    confirmClose: (endDate: string) =>
      closing.value ? send(closing.value, { action: 'close', endDate }) : Promise.resolve(null),
    /** ReplaceActiveDialog confirmed: activate, ending the active one. */
    confirmReplace: () =>
      replacing.value
        ? send(replacing.value, { action: 'activate', replaceActive: true })
        : Promise.resolve(null),
    cancelDialogs() {
      closing.value = null
      replacing.value = null
      dialogError.value = null
    },
  }
}
