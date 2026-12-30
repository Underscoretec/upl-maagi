import { ref, type Ref } from 'vue'
import { useQueryClient } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { useToast } from '@/composables/useToast'
import { downloadBlob } from '@/lib/download'
import { ownerKeys } from '../api'
import { selectedOwnersCsv } from '../columns'
import type { ApiOwner } from '../types'
import { assignOwnerContact, type AssignContactInput } from './useOwnerBulk'

/**
 * The owners list's actions on the ticked owners: "Export selected" (built
 * here: the server export takes no list of owners) and "Assign a contact".
 */
export function useOwnerSelectionActions(ticked: Ref<ApiOwner[]>, selected: Ref<string[]>) {
  const { t, te } = useI18n()
  const toast = useToast()
  const queryClient = useQueryClient()
  const label = (key: string, value: string) => (te(`${key}.${value}`) ? t(`${key}.${value}`) : value)

  function exportSelected() {
    const owners = ticked.value
    if (!owners.length) return
    const csv = selectedOwnersCsv(owners, {
      header: ['name', 'code', 'type', 'email', 'phone', 'contact', 'contactPhone', 'status'].map((k) =>
        t(`owners.exportSelected.${k}`),
      ),
      type: (code) => label('owners.types', code),
      status: (code) => label('owners.statuses', code),
    })
    // The mark lets spreadsheets read the accents.
    downloadBlob(
      new Blob(['\uFEFF', csv], { type: 'text/csv;charset=utf-8' }),
      `owners_selected_${new Date().toISOString().slice(0, 10)}.csv`,
    )
    toast.success(t('owners.exportSelected.done', { n: owners.length }, owners.length))
  }

  const assignOpen = ref(false)
  const assigning = ref(false)
  async function assignContact(input: AssignContactInput) {
    assigning.value = true
    try {
      const outcome = await assignOwnerContact(ticked.value, input)
      assignOpen.value = false
      const name = input.full_name.trim()
      const say = (key: string, n: number) => t(`owners.assignContact.${key}`, { name, n }, n)
      if (outcome.assigned.length) toast.success(say('done', outcome.assigned.length))
      if (outcome.skipped.length) toast.warning(say('skipped', outcome.skipped.length))
      if (outcome.failed.length) toast.error(say('failed', outcome.failed.length))
      // The owners that failed stay ticked, to try them again.
      selected.value = outcome.failed
      await queryClient.invalidateQueries({ queryKey: ownerKeys.all })
    } finally {
      assigning.value = false
    }
  }
  return { exportSelected, assignOpen, assigning, assignContact }
}
