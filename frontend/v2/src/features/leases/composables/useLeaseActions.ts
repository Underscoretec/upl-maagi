import { useMutation, useQueryClient } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { useToast } from '@/composables/useToast'
import { fileKeys } from '@/features/files/api'
import {
  activateLease,
  getLease,
  leaseKeys,
  signLease,
  updateLease,
  uploadSignedContract,
} from '../api'
import { isEditable, NotEditableError } from '../edit'
import type { LeaseChanges } from '../types'
import { activateErrorKey, NotSignableError } from '../sign'

/** Reload after success and failure alike: a failure often means the page is out of date. */
function useReloadLeases() {
  const queryClient = useQueryClient()
  return () =>
    Promise.all([
      queryClient.invalidateQueries({ queryKey: leaseKeys.all }),
      queryClient.invalidateQueries({ queryKey: fileKeys.all }),
    ])
}

/** Uploads the signed contract, then marks the lease signed. Failures reject. */
export function useSignLease() {
  const { t } = useI18n()
  const toast = useToast()
  const reload = useReloadLeases()
  /** So that trying again does not upload the same contract twice. */
  const uploaded = new WeakMap<File, string>()

  return useMutation({
    mutationFn: async ({ leaseId, file }: { leaseId: string; file: File }) => {
      // The API would sign a pending lease a second time: look first.
      const current = await getLease(leaseId)
      if (current.signed_date || !['draft', 'pending'].includes(current.status))
        throw new NotSignableError()
      const fileId = uploaded.get(file) ?? (await uploadSignedContract(leaseId, file))
      uploaded.set(file, fileId)
      await signLease(leaseId, fileId)
    },
    onSuccess: async () => {
      await reload()
      toast.success(t('leases.detail.sign.success'), { testId: 'lease-signed' })
    },
    onError: reload,
  })
}

export function useActivateLease() {
  const { t } = useI18n()
  const toast = useToast()
  const reload = useReloadLeases()

  return useMutation({
    mutationFn: (leaseId: string) => activateLease(leaseId),
    onSuccess: async () => {
      await reload()
      toast.success(t('leases.detail.activate.success'), { testId: 'lease-activated' })
    },
    onError: async (error) => {
      await reload()
      toast.error(t(activateErrorKey(error)))
    },
  })
}

/** Saves edited terms, if the lease is still unsigned. Failures reject. */
export function useEditLease() {
  const { t } = useI18n()
  const toast = useToast()
  const reload = useReloadLeases()

  return useMutation({
    mutationFn: async ({ leaseId, changes }: { leaseId: string; changes: LeaseChanges }) => {
      if (!isEditable(await getLease(leaseId))) throw new NotEditableError()
      await updateLease(leaseId, changes)
    },
    onSuccess: async () => {
      await reload()
      toast.success(t('leases.detail.edit.success'), { testId: 'lease-updated' })
    },
    onError: reload,
  })
}
