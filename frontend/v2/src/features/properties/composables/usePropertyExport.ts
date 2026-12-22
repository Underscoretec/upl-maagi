import { computed } from 'vue'
import { useMutation } from '@tanstack/vue-query'

import { isApiError } from '@/lib/api'
import { downloadBlob } from '@/lib/download'
import { exportPropertiesCsv, type PropertyExportFile } from '../api'

/** The i18n key of a failed export, in the user's words (never the server's). */
export function propertyExportErrorKey(error: unknown): string {
  if (!isApiError(error)) return 'properties.export.errors.generic'
  if (error.status === 403) return 'properties.export.errors.forbidden'
  if (error.code === 'network_error') return 'properties.export.errors.network'
  if (error.code === 'export_invalid') return 'properties.export.errors.invalid'
  return 'properties.export.errors.failed'
}

const today = () => new Date().toISOString().slice(0, 10)

/**
 * "Export all": the properties as `properties-YYYY-MM-DD.csv`. One export at a
 * time (`run` does nothing while one is under way). Nothing is downloaded when
 * the agency has no property to export: `result.rows` is then 0.
 */
export function usePropertyExport() {
  const mutation = useMutation({
    mutationFn: (includeAll: boolean) => exportPropertiesCsv({ includeAll }),
    onSuccess: (result: PropertyExportFile) => {
      if (result.rows > 0) downloadBlob(result.file, `properties-${today()}.csv`)
    },
  })
  return {
    exporting: mutation.isPending,
    result: computed(() => mutation.data.value ?? null),
    errorKey: computed(() =>
      mutation.isError.value ? propertyExportErrorKey(mutation.error.value) : null,
    ),
    run: (includeAll: boolean) => {
      if (!mutation.isPending.value) mutation.mutate(includeAll)
    },
    reset: mutation.reset,
  }
}
