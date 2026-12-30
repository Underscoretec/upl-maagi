import { ref } from 'vue'
import { useQueryClient } from '@tanstack/vue-query'

import { createOwner, createOwnerBankAccount, ownerKeys, saveOwnerSuccession } from '../../api'
import type { CreatedOwner, CreateOwnerBankAccountPayload } from '../../types'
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
      if (failed) warnings.push({ key: 'owners.wizard.errors.bankPartial', params: { count: failed } })
      await queryClient.invalidateQueries({ queryKey: ownerKeys.all })
      return { owner, warnings }
    } finally {
      pending.value = false
    }
  }

  return { create, pending }
}
