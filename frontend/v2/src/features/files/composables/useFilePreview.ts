import { shallowRef, watch } from 'vue'
import { useQueryClient } from '@tanstack/vue-query'

import { isApiError } from '@/lib/api/errors'
import { fetchFileContent, fileKeys, type ApiFile } from '../api'

/**
 * Only types a browser shows without running anything in our origin. HTML, SVG
 * and everything else are download only.
 */
const PREVIEWABLE = new Map<string, 'pdf' | 'image'>([
  ['application/pdf', 'pdf'],
  ['image/jpeg', 'image'],
  ['image/png', 'image'],
  ['image/gif', 'image'],
  ['image/webp', 'image'],
])

const MAX_PREVIEW_BYTES = 20 * 1024 * 1024

export type PreviewStatus =
  'loading' | 'ready' | 'unsupported' | 'tooLarge' | 'noViewer' | 'gone' | 'forbidden' | 'error'

/**
 * Loads a file into an object URL for showing on screen. The URL is revoked and
 * the request aborted when the file changes or the owner unmounts; the content
 * is never cached.
 */
export function useFilePreview(file: () => ApiFile) {
  const queryClient = useQueryClient()
  const status = shallowRef<PreviewStatus>('loading')
  const kind = shallowRef<'pdf' | 'image'>('pdf')
  const url = shallowRef<string | null>(null)
  const attempt = shallowRef(0)

  watch(
    [file, attempt],
    async ([target], _previous, onCleanup) => {
      const controller = new AbortController()
      let objectUrl: string | null = null
      onCleanup(() => {
        controller.abort()
        if (objectUrl) URL.revokeObjectURL(objectUrl)
        url.value = null
      })

      const type = (target.mime_type || target.content_type || '')
        .split(';')[0]!
        .trim()
        .toLowerCase()
      const previewAs = PREVIEWABLE.get(type)
      if (!previewAs) return void (status.value = 'unsupported')
      if (target.file_size > MAX_PREVIEW_BYTES) return void (status.value = 'tooLarge')
      // Most phones have no inline PDF viewer and would show an empty frame.
      if (previewAs === 'pdf' && navigator.pdfViewerEnabled === false)
        return void (status.value = 'noViewer')

      kind.value = previewAs
      status.value = 'loading'
      try {
        const content = await fetchFileContent(target, controller.signal)
        if (controller.signal.aborted) return
        if (!content.size) return void (status.value = 'error')
        // The type is ours, not the response's: mislabelled HTML can't run.
        objectUrl = URL.createObjectURL(new Blob([content], { type }))
        url.value = objectUrl
        status.value = 'ready'
      } catch (error) {
        if (controller.signal.aborted) return
        const code = isApiError(error) ? error.status : 0
        status.value = code === 404 ? 'gone' : code === 403 ? 'forbidden' : 'error'
        if (code === 404) void queryClient.invalidateQueries({ queryKey: fileKeys.all })
      }
    },
    { immediate: true },
  )

  return {
    status,
    kind,
    url,
    retry: () => {
      attempt.value++
    },
    /** The browser could not draw what it was given (a damaged image). */
    fail: () => {
      status.value = 'error'
    },
  }
}
