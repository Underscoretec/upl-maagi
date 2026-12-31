import { computed, ref, watch, type Ref } from 'vue'
import { useI18n } from 'vue-i18n'

import { useToast } from '@/composables/useToast'
import { useAuthStore } from '@/features/auth/store'
import type { Paginated } from '@/lib/api'
import type { BulkOwnerStatus } from '../api'
import type { ApiOwner, OwnerListFilters } from '../types'
import {
  bulkStatusErrorKey,
  importErrorKey,
  useBulkOwnerStatus,
  useOwnerExport,
  useOwnerImport,
} from './useOwnerBulk'

/**
 * The owners list's bulk options: export the filtered list to CSV, change the
 * status of the ticked owners (or of one, from its row menu), and import a CSV
 * file. Outcomes are told in toasts.
 */
export function useOwnerListFlows(
  data: Ref<Paginated<ApiOwner> | undefined>,
  selected: Ref<string[]>,
  filters: Ref<OwnerListFilters>,
) {
  const { t } = useI18n()
  const toast = useToast()

  // --- Bulk options: export to CSV, change the status of the ticked owners ------------
  const auth = useAuthStore()
  /** PATCH /owners/bulk-status needs owners:approve. */
  const canChangeStatus = computed(() => auth.can('owners:approve'))

  interface BulkNotice {
    kind: 'success' | 'warning' | 'error'
    /** An i18n key under owners.bulk. */
    key: string
    params?: Record<string, unknown>
    /** Picks the singular or plural wording. */
    count?: number
  }
  const bulkNotice = ref<BulkNotice | null>(null)

  const ownerExport = useOwnerExport(() => filters.value)
  /** Nothing to export when the filtered list is empty. */
  const canExport = computed(() => (data.value?.total ?? 0) > 0)
  function exportOwners() {
    bulkNotice.value = null
    ownerExport.run()
  }
  watch(ownerExport.done, (done) => {
    if (done) bulkNotice.value = { kind: 'success', key: 'owners.bulk.exported' }
  })
  watch(ownerExport.errorKey, (key) => {
    if (key) bulkNotice.value = { kind: 'error', key }
  })

  const bulk = useBulkOwnerStatus()
  /** What the open confirmation will change: the new status and the owners that are not in it yet. */
  const bulkTarget = ref<{ status: BulkOwnerStatus; ids: string[] } | null>(null)
  const bulkErrorKey = ref<string | null>(null)

  function askBulkStatus(status: BulkOwnerStatus) {
    bulkNotice.value = null
    bulkErrorKey.value = null
    bulk.reset()
    const ticked = (data.value?.items ?? []).filter((owner) => selected.value.includes(owner.id))
    if (ticked.length === 0) return
    const ids = ticked.filter((owner) => owner.status !== status).map((owner) => owner.id)
    if (ids.length === 0) {
      bulkNotice.value = {
        kind: 'warning',
        key: `owners.bulk.already.${status}`,
        params: { n: ticked.length },
        count: ticked.length,
      }
      return
    }
    bulkTarget.value = { status, ids }
  }

  async function confirmBulkStatus(reason: string) {
    const target = bulkTarget.value
    if (!target || bulk.isPending.value) return
    bulkErrorKey.value = null
    try {
      const result = await bulk.mutateAsync({ ids: target.ids, status: target.status, reason })
      if (result.processed === 0) {
        // Nothing changed: stay in the dialog, with the owners still ticked.
        bulkErrorKey.value = 'owners.bulk.errors.allFailed'
        return
      }
      bulkTarget.value = null
      // The owners that failed stay ticked, to try them again.
      selected.value = result.failedIds
      bulkNotice.value =
        result.failed === 0
          ? {
              kind: 'success',
              key: `owners.bulk.done.${target.status}`,
              params: { n: result.processed },
              count: result.processed,
            }
          : {
              kind: 'warning',
              key: 'owners.bulk.partial',
              params: { done: result.processed, failed: result.failed },
              count: result.failed,
            }
    } catch (error) {
      bulkErrorKey.value = bulkStatusErrorKey(error)
    }
  }

  // --- Import owners from a CSV file (needs tenant:bulk_import) ----------------------
  const canImport = computed(() => auth.can('tenant:bulk_import'))
  const importOpen = ref(false)
  const ownerImport = useOwnerImport()
  const importError = ref<string | null>(null)

  function openImport() {
    if (!canImport.value) return
    ownerImport.reset()
    importError.value = null
    importOpen.value = true
  }
  async function runImport(file: File) {
    if (ownerImport.isPending.value) return
    importError.value = null
    try {
      await ownerImport.mutateAsync(file)
    } catch (error) {
      importError.value = importErrorKey(error)
    }
  }
  function importAnother() {
    ownerImport.reset()
    importError.value = null
  }

  /** Activate or deactivate one owner from its row menu, through the same confirmation. */
  function askOwnerStatus(owner: ApiOwner, status: BulkOwnerStatus) {
    bulkNotice.value = null
    bulkErrorKey.value = null
    bulk.reset()
    selected.value = [owner.id]
    bulkTarget.value = { status, ids: [owner.id] }
  }

  function cancelBulkStatus() {
    if (bulk.isPending.value) return
    bulkTarget.value = null
    bulkErrorKey.value = null
  }

  toast.follow(
    bulkNotice,
    ({ kind, key, params, count }) => ({
      kind,
      message: t(key, params ?? {}, count ?? 1),
      testId: 'owner-bulk-notice',
    }),
    () => (bulkNotice.value = null),
  )

  return {
    canChangeStatus,
    ownerExport,
    canExport,
    exportOwners,
    bulk,
    bulkTarget,
    bulkErrorKey,
    askBulkStatus,
    confirmBulkStatus,
    askOwnerStatus,
    cancelBulkStatus,
    canImport,
    importOpen,
    ownerImport,
    importError,
    openImport,
    runImport,
    importAnother,
  }
}
