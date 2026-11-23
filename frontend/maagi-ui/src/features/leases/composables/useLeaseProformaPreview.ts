/**
 * Live first-invoice (proforma) preview for the create-lease form: re-composed by the backend
 * from the form's terms, debounced so typing does not flood the API.
 */
import { onBeforeUnmount, ref, watch, type Ref } from 'vue'
import { configApi, type FirstInvoicePreview } from '@/services/configApi'
import type { PreviewOptions } from './createLeaseTerms'

export const PREVIEW_DEBOUNCE_MS = 300

export function useLeaseProformaPreview(
  options: Ref<PreviewOptions | null>,
  debounceMs: number = PREVIEW_DEBOUNCE_MS,
) {
  const preview = ref<FirstInvoicePreview | null>(null)
  const loading = ref(false)
  const failed = ref(false)

  let timer: ReturnType<typeof setTimeout> | null = null
  let seq = 0

  async function run() {
    const opts = options.value
    if (!opts || !(opts.rent > 0)) {
      preview.value = null
      loading.value = false
      failed.value = false
      return
    }
    const mine = ++seq
    loading.value = true
    try {
      const result = await configApi.previewFirstInvoice(opts)
      if (mine !== seq) return // a newer request superseded this one
      preview.value = result
      failed.value = false
    } catch {
      if (mine !== seq) return
      preview.value = null
      failed.value = true
    } finally {
      if (mine === seq) loading.value = false
    }
  }

  function schedule() {
    if (timer) clearTimeout(timer)
    timer = setTimeout(() => void run(), debounceMs)
  }

  watch(options, schedule, { deep: true, immediate: true })
  onBeforeUnmount(() => {
    if (timer) clearTimeout(timer)
    seq += 1
  })

  return { preview, loading, failed, refresh: run }
}
