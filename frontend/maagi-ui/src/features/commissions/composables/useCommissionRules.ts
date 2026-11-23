import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  commissionRuleApi,
  CommissionRuleApiError,
  type CommissionRule,
  type CommissionRuleInput,
  type CommissionScope,
} from '@/services/commissionRuleApi'
import { sortRulesNewestFirst } from '../commissionDisplay'

export interface CommissionTarget {
  scope: CommissionScope
  scopeId?: string
}

/**
 * Loads and edits the management-commission rules of one target (an agency default, lease, unit,
 * property or engagement). History is returned newest first and includes expired periods.
 */
export function useCommissionRules(getTarget: () => CommissionTarget) {
  const { t, te } = useI18n()

  const rules = ref<CommissionRule[]>([])
  const loading = ref(false)
  const saving = ref(false)
  const error = ref('')

  function localizeError(err: unknown): string {
    if (err instanceof CommissionRuleApiError) {
      const key = `commissions.errors.${err.code}`
      return te(key) ? t(key) : err.message
    }
    return (err as Error)?.message || t('commissions.errors.UNKNOWN')
  }

  async function load() {
    const target = getTarget()
    if (target.scope !== 'tenant' && !target.scopeId) {
      rules.value = []
      return
    }
    loading.value = true
    error.value = ''
    try {
      const list = await commissionRuleApi.list({
        scope: target.scope,
        scopeId: target.scopeId,
        kind: 'management',
        includeExpired: true,
      })
      rules.value = sortRulesNewestFirst(list ?? [])
    } catch (err) {
      error.value = localizeError(err)
    } finally {
      loading.value = false
    }
  }

  /** Sets a rate for the target. The server closes the earlier period just before effectiveFrom. */
  async function save(input: CommissionRuleInput): Promise<boolean> {
    const target = getTarget()
    saving.value = true
    error.value = ''
    try {
      await commissionRuleApi.create({
        ...input,
        scope: target.scope,
        scopeId: target.scope === 'tenant' ? null : target.scopeId,
        kind: 'management',
      })
      await load()
      return true
    } catch (err) {
      error.value = localizeError(err)
      return false
    } finally {
      saving.value = false
    }
  }

  async function remove(id: string): Promise<boolean> {
    error.value = ''
    try {
      await commissionRuleApi.remove(id)
      await load()
      return true
    } catch (err) {
      error.value = localizeError(err)
      return false
    }
  }

  return { rules, loading, saving, error, load, save, remove }
}
