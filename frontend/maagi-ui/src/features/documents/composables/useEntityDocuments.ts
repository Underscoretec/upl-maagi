import { ref, computed } from 'vue'
import { entityFileApi } from '@/services/entityFileApi'
import type { DocumentEntityType, FileCategory, EntityFile, FileSearchParams } from '@/services/entityFileApi'

/**
 * Files of one entity, or (no entity) one page of all the agency's files.
 * pageQuery gives the page, search, filters and sort for the second case;
 * the server applies them and `total` is the number of files matching.
 */
export function useEntityDocuments(
  entityType?: DocumentEntityType,
  entityId?: string,
  excludeCategories?: FileCategory[],
  nameFilter?: string,
  excludeNamePrefixes?: string[],
  pageQuery?: () => FileSearchParams,
) {
  const files = ref<EntityFile[]>([])
  const total = ref(0)
  let latestRequest = 0
  const isLoading = ref(false)
  const error = ref<string | null>(null)
  const selectedCategory = ref<FileCategory | null>(null)
  const sortBy = ref<'name' | 'date' | 'size'>('date')
  const sortDirection = ref<'asc' | 'desc'>('desc')

  const filteredFiles = computed(() => {
    let result = [...files.value]

    // Exclude specified categories (e.g., images from documents tab)
    if (excludeCategories && excludeCategories.length > 0) {
      result = result.filter((f) => !excludeCategories.includes(f.file_category))
    }

    // Filter by file name prefix (e.g., "INV-" or "REC-")
    if (nameFilter) {
      result = result.filter((f) => {
        const name = f.original_name || f.file_name
        return name.startsWith(nameFilter)
      })
    }

    // Exclude files matching any of the specified name prefixes
    if (excludeNamePrefixes && excludeNamePrefixes.length > 0) {
      result = result.filter((f) => {
        const name = f.original_name || f.file_name
        return !excludeNamePrefixes.some((prefix) => name.startsWith(prefix))
      })
    }

    // Filter by category
    if (selectedCategory.value) {
      result = result.filter((f) => f.file_category === selectedCategory.value)
    }

    // Deduplicate: if multiple files share the same base name (document number),
    // keep only the most recent one. This handles the case where GenerateDocument
    // registers the PDF in both documents and files tables.
    const seen = new Map<string, (typeof result)[0]>()
    for (const file of result) {
      const baseName = (file.original_name || file.file_name).replace(/\.[^.]+$/, '')
      const existing = seen.get(baseName)
      if (!existing || new Date(file.created_at) > new Date(existing.created_at)) {
        seen.set(baseName, file)
      }
    }
    result = Array.from(seen.values())

    // Sort
    result.sort((a, b) => {
      let comparison = 0
      switch (sortBy.value) {
        case 'name':
          comparison = a.file_name.localeCompare(b.file_name)
          break
        case 'date':
          comparison = new Date(a.created_at).getTime() - new Date(b.created_at).getTime()
          break
        case 'size':
          comparison = a.file_size - b.file_size
          break
      }
      return sortDirection.value === 'asc' ? comparison : -comparison
    })

    return result
  })

  async function fetchFiles() {
    const request = ++latestRequest
    isLoading.value = true
    error.value = null
    try {
      if (entityType && entityId) {
        const list = await entityFileApi.getFilesByEntity(entityType, entityId)
        if (request !== latestRequest) return
        files.value = list
        total.value = list.length
      } else {
        const page = await entityFileApi.searchFiles(pageQuery ? pageQuery() : { limit: 50, offset: 0 })
        // A newer request (the user typed on, or changed page) wins.
        if (request !== latestRequest) return
        files.value = page.files
        total.value = page.total
      }
    } catch (err) {
      if (request !== latestRequest) return
      error.value = err instanceof Error ? err.message : 'Failed to load documents'
      files.value = []
      total.value = 0
    } finally {
      if (request === latestRequest) isLoading.value = false
    }
  }

  async function downloadFile(fileId: string) {
    try {
      const url = await entityFileApi.getDownloadUrl(fileId)
      window.open(url, '_blank')
    } catch (err) {
      error.value = err instanceof Error ? err.message : 'Failed to get download URL'
    }
  }

  async function deleteFile(fileId: string) {
    try {
      await entityFileApi.deleteFile(fileId)
      files.value = files.value.filter((f) => f.id !== fileId)
      total.value = Math.max(0, total.value - 1)
    } catch (err) {
      error.value = err instanceof Error ? err.message : 'Failed to delete file'
      throw err
    }
  }

  function getFileIcon(contentType: string): string {
    if (contentType.startsWith('image/')) return 'photo'
    if (contentType === 'application/pdf') return 'document-text'
    if (
      contentType.includes('spreadsheet') ||
      contentType.includes('excel') ||
      contentType.includes('.sheet')
    )
      return 'table-cells'
    if (
      contentType.includes('word') ||
      contentType.includes('document') ||
      contentType.includes('.document')
    )
      return 'document'
    return 'paper-clip'
  }

  function formatFileSize(bytes: number): string {
    if (bytes === 0) return '0 B'
    const units = ['B', 'KB', 'MB', 'GB']
    const k = 1024
    const i = Math.floor(Math.log(bytes) / Math.log(k))
    const size = bytes / Math.pow(k, i)
    return `${size.toFixed(i > 0 ? 1 : 0)} ${units[i]}`
  }

  function toggleSort(field: 'name' | 'date' | 'size') {
    if (sortBy.value === field) {
      sortDirection.value = sortDirection.value === 'asc' ? 'desc' : 'asc'
    } else {
      sortBy.value = field
      sortDirection.value = field === 'name' ? 'asc' : 'desc'
    }
  }

  return {
    files,
    total,
    isLoading,
    error,
    selectedCategory,
    sortBy,
    sortDirection,
    filteredFiles,
    fetchFiles,
    downloadFile,
    deleteFile,
    getFileIcon,
    formatFileSize,
    toggleSort,
  }
}
