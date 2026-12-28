import { computed, shallowRef, toValue, type MaybeRefOrGetter } from 'vue'
import { useMutation, useQueries, useQueryClient } from '@tanstack/vue-query'

import { financeKeys } from '../api'
import { detachReceipt, getReceiptFile, receiptErrorKey, uploadReceipt } from '../receipts'

/** The receipts of one expense: their names, adding (one at a time) and removing. */
export function useExpenseReceipts(
  expenseId: MaybeRefOrGetter<string>,
  fileIds: MaybeRefOrGetter<string[]>,
  /** For a page that reads the expense under its own cache key. */
  onChanged?: () => unknown,
) {
  const queryClient = useQueryClient()
  const files = useQueries({
    queries: computed(() =>
      toValue(fileIds).map((id) => ({
        queryKey: financeKeys.receipt(id),
        queryFn: ({ signal }: { signal: AbortSignal }) => getReceiptFile(id, signal),
        staleTime: 5 * 60_000,
        retry: false,
      })),
    ),
  })
  const receipts = computed(() =>
    toValue(fileIds).map((id, index) => ({ id, file: files.value[index]?.data ?? null })),
  )

  const refresh = async () => {
    await queryClient.invalidateQueries({ queryKey: financeKeys.expense(toValue(expenseId)) })
    await onChanged?.()
  }

  const uploading = shallowRef('')
  const failed = shallowRef<{ name: string; errorKey: string }[]>([])
  async function add(list: File[]) {
    if (uploading.value) return
    failed.value = []
    for (const file of list) {
      uploading.value = file.name
      try {
        await uploadReceipt(toValue(expenseId), file)
      } catch (error) {
        failed.value = [...failed.value, { name: file.name, errorKey: receiptErrorKey(error) }]
      }
    }
    await refresh()
    uploading.value = ''
  }

  const removal = useMutation({
    mutationFn: (fileId: string) => detachReceipt(toValue(expenseId), fileId),
    onSettled: refresh,
  })

  return {
    receipts,
    add,
    uploading,
    failed,
    removal,
    removeErrorKey: computed(() =>
      removal.isError.value ? receiptErrorKey(removal.error.value) : null,
    ),
  }
}
