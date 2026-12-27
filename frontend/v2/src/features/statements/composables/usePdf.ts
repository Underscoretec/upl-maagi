import { shallowRef, watch } from 'vue'

import { isApiError } from '@/lib/api/errors'

export type PdfStatus = 'idle' | 'loading' | 'ready' | 'noViewer' | 'forbidden' | 'error'

/**
 * Loads a PDF into an object URL for an on-screen frame (as files' preview
 * does): the type is forced to application/pdf so nothing else can run, the
 * URL is revoked and the request aborted when the source changes or the owner
 * unmounts, and nothing is cached. `source` returns the loader, or null when
 * there is nothing to show.
 */
export function usePdf(source: () => ((signal: AbortSignal) => Promise<Blob>) | null) {
  const status = shallowRef<PdfStatus>('idle')
  const url = shallowRef<string | null>(null)
  /** The last PDF loaded, for downloading it without fetching it again. */
  const blob = shallowRef<Blob | null>(null)
  const attempt = shallowRef(0)

  watch(
    [source, attempt],
    async ([load], _previous, onCleanup) => {
      const controller = new AbortController()
      let objectUrl: string | null = null
      onCleanup(() => {
        controller.abort()
        if (objectUrl) URL.revokeObjectURL(objectUrl)
        url.value = null
        blob.value = null
      })
      if (!load) return void (status.value = 'idle')
      // Most phones have no inline PDF viewer and would show an empty frame.
      if (typeof navigator !== 'undefined' && navigator.pdfViewerEnabled === false)
        return void (status.value = 'noViewer')

      status.value = 'loading'
      try {
        const content = await load(controller.signal)
        if (controller.signal.aborted) return
        if (!content.size) return void (status.value = 'error')
        const pdf = new Blob([content], { type: 'application/pdf' })
        objectUrl = URL.createObjectURL(pdf)
        blob.value = pdf
        url.value = objectUrl
        status.value = 'ready'
      } catch (error) {
        if (controller.signal.aborted) return
        status.value = isApiError(error) && error.status === 403 ? 'forbidden' : 'error'
      }
    },
    { immediate: true },
  )

  return {
    status,
    url,
    blob,
    retry: () => {
      attempt.value++
    },
  }
}
