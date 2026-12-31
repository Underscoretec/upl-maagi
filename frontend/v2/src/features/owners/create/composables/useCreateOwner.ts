import { ref } from 'vue'
import { useQueryClient } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { useToast } from '@/composables/useToast'

import { createOwner, createOwnerBankAccount, ownerKeys, saveOwnerSuccession } from '../../api'
import { ownerDisplayName } from '../../display'
import {
  invitationOutcome,
  type CreatedOwner,
  type CreateOwnerBankAccountPayload,
} from '../../types'
import type { OwnerWizardValues } from '../schema'
import { toSuccessionPayload, toWizardOwnerPayload } from '../wizard'

/** What went wrong after the owner was created (i18n keys with their values). */
export interface CreateOwnerWarning {
  key: string
  params?: Record<string, unknown>
}

/**
 * Creates the owner (maagi-ui's wizard submit): POST /owners, then the estate's
 * succession case and the payout accounts. Once the owner exists the rest is
 * best effort and only warned about: a retry must never create a second owner.
 * Only a failed POST /owners throws.
 */
export function useCreateOwner() {
  const queryClient = useQueryClient()
  const pending = ref(false)
  const { t } = useI18n()
  const toast = useToast()

  async function create(form: OwnerWizardValues, accounts: CreateOwnerBankAccountPayload[]) {
    pending.value = true
    try {
      const owner: CreatedOwner = await createOwner(toWizardOwnerPayload(form))
      const warnings: CreateOwnerWarning[] = []
      const succession = toSuccessionPayload(form)
      if (succession) {
        try {
          await saveOwnerSuccession(owner.id, succession)
        } catch {
          warnings.push({ key: 'owners.wizard.errors.successionFailed' })
        }
      }
      let failed = 0
      for (const account of accounts) {
        try {
          await createOwnerBankAccount(owner.id, account)
        } catch {
          failed++
        }
      }
      if (failed)
        warnings.push({ key: 'owners.wizard.errors.bankPartial', params: { count: failed } })
      await queryClient.invalidateQueries({ queryKey: ownerKeys.all })
      return { owner, warnings }
    } finally {
      pending.value = false
    }
  }

  /** Tells that the owner was created, how the portal invitation went, and any warning. */
  function announce(owner: CreatedOwner, warnings: CreateOwnerWarning[]) {
    const name = ownerDisplayName(owner)
    const invitation = invitationOutcome(owner)
    const created = owner.owner_code
      ? t('owners.created.withCode', { name, code: owner.owner_code })
      : t('owners.created.plain', { name })
    if (invitation === 'failed') {
      toast.warning(
        `${created} ${t('owners.created.invitationFailed')} ${t('owners.created.inviteLater')}`,
      )
    } else {
      toast.success(
        invitation === 'sent' ? `${created} ${t('owners.created.invitationSent')}` : created,
      )
    }
    warnings.forEach((warning) => toast.warning(t(warning.key, warning.params ?? {})))
  }

  return { create, announce, pending }
}
