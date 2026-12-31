import { reactive } from 'vue'
import { useQueryClient } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { useToast } from '@/composables/useToast'
import { patchTask, workKeys } from './api'
import { actionErrorKey } from './display'
import type { TaskPatch } from './types'

/** The one-click changes to a task; one at a time per row. */
export function useTaskActions() {
  const { t } = useI18n()
  const toast = useToast()
  const client = useQueryClient()
  const busy = reactive(new Set<string>())

  async function run(
    id: string,
    patch: TaskPatch & { action: 'start' | 'complete' | 'cancel' | 'snooze' },
  ) {
    if (busy.has(id)) return
    busy.add(id)
    try {
      await patchTask(id, patch)
      toast.success(t(`myWork.done.${patch.action}`))
    } catch (error) {
      toast.error(t(actionErrorKey(error)))
    }
    // Also after a failure: the task may have changed or gone meanwhile.
    await client.invalidateQueries({ queryKey: workKeys.all })
    busy.delete(id)
  }

  return { busy, run }
}
