import { ref } from 'vue'
import { uploadFile, type UploadFileOptions } from '@/services/fileUploadService'

export interface UploadQueueItem {
  key: number
  name: string
  /** 0-100. */
  progress: number
  state: 'uploading' | 'done' | 'failed'
  id?: string
  error?: string
}

/** A list of uploads with progress, error and resulting id, for multi-file zones. */
export function useUploadQueue(defaults: Omit<UploadFileOptions, 'onProgress'> = {}) {
  const items = ref<UploadQueueItem[]>([])
  let seq = 0

  /** Uploads one file; never throws (the failure is recorded on the item, which is returned). */
  async function add(file: File, options: Omit<UploadFileOptions, 'onProgress'> = {}): Promise<UploadQueueItem> {
    items.value.unshift({ key: ++seq, name: file.name, progress: 0, state: 'uploading' })
    const item = items.value[0]
    try {
      const { id } = await uploadFile(file, { ...defaults, ...options, onProgress: (p) => { item.progress = p } })
      item.id = id
      item.progress = 100
      item.state = 'done'
    } catch (err) {
      item.state = 'failed'
      item.error = err instanceof Error ? err.message : ''
    }
    return item
  }

  function clear(): void {
    items.value = []
  }

  return { items, add, clear }
}
