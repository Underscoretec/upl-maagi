import { computed } from 'vue'
import { useMutation, useQueryClient } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { useToast } from '@/composables/useToast'
import { isApiError } from '@/lib/api/errors'
import { deleteFile, fileKeys, type ApiFile } from '../api'

/** Deletes a document, says how it went and reloads the document lists. */
export function useDeleteFile() {
  const { t } = useI18n()
  const toast = useToast()
  const queryClient = useQueryClient()
  const reload = () => queryClient.invalidateQueries({ queryKey: fileKeys.all })

  const mutation = useMutation({
    mutationFn: (file: ApiFile) => deleteFile(file.id),
    onSuccess: async () => {
      await reload()
      toast.success(t('files.deleted'), { testId: 'file-deleted' })
    },
    onError: async (error) => {
      const status = isApiError(error) ? error.status : 0
      if (status === 404) {
        await reload()
        toast.warning(t('files.alreadyDeleted'))
      } else {
        toast.error(t(status === 403 ? 'files.deleteForbidden' : 'files.deleteError'))
      }
    },
  })

  return {
    pending: computed(() => mutation.isPending.value),
    /** Never rejects: failures are reported by the toast. */
    remove: (file: ApiFile) => mutation.mutateAsync(file).catch(() => undefined),
  }
}
