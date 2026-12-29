/**
 * Changing an owner's type: confirms what the new type will remove from what is already entered, then applies
 * the change. Shared by the creation wizard and the edit page so both behave the same.
 */
import { useI18n } from 'vue-i18n'
import { confirmDialog } from '@/composables/useConfirmDialog'
import { applyCategoryChange, detailsLostOnCategoryChange, type OwnerWizardForm } from '../utils/ownerWizard'

export function useOwnerCategoryChange(form: OwnerWizardForm, onChanged?: () => void) {
  const { t } = useI18n()

  async function changeType(code: string): Promise<void> {
    if (code === form.ownerType) return
    const lost = detailsLostOnCategoryChange(form, code)
    if (lost.length) {
      const fields = lost.map((group) => t(`owner.create.wizard.lost.${group}`)).join(', ')
      const ok = await confirmDialog({
        title: t('owner.create.wizard.typeChange.title'),
        message: t('owner.create.wizard.typeChange.message', { fields }),
        confirmLabel: t('owner.create.wizard.typeChange.confirm'),
        tone: 'danger',
      })
      if (!ok) return
    }
    applyCategoryChange(form, code)
    onChanged?.()
  }

  return { changeType }
}
