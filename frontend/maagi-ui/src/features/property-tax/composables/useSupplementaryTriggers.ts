/**
 * The changes that call for a supplementary declaration in a fiscal year (property tax redesign P1.3), named from the
 * country pack in the reader's language.
 */
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import propertyTaxApi from '@/services/propertyTaxApi'
import { packLabel } from '../utils/fiscal'

export interface TriggerOption {
  code: string
  label: string
}

export function useSupplementaryTriggers() {
  const { t, locale } = useI18n()
  const triggers = ref<TriggerOption[]>([])

  async function load(fiscalYear: number): Promise<void> {
    try {
      const summary = (await propertyTaxApi.listTaxRuleSets()).find((r) => r.fiscal_year === fiscalYear)
      if (!summary) return
      const rs = await propertyTaxApi.getTaxRuleSet(summary.id)
      triggers.value = (rs.supplementary_triggers ?? []).map((x) => ({
        code: x.code,
        label: x.labels ? packLabel(x.labels, String(locale.value), x.label || t('tax.declarations.triggers.other')) : x.label || t('tax.declarations.triggers.other')
      }))
    } catch {
      triggers.value = []
    }
  }

  const labelOf = (code: string) => triggers.value.find((x) => x.code === code)?.label ?? t('tax.declarations.triggers.other')

  return { triggers, load, labelOf }
}
