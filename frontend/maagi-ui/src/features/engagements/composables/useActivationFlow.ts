import { computed, ref, type Ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useToast } from '@/composables/useToast'
import { todayInputValue } from '@/features/commissions/commissionDisplay'
import {
  decideActivation,
  engagementErrorMessage,
  isScheduling,
  type ActivationDecision
} from '../engagementCommission'
import type { Engagement, EngagementType } from '@/types/engagement'

interface Options {
  id: Readonly<Ref<string | undefined>>
  engagementType: Readonly<Ref<EngagementType | undefined>>
  startDate: Readonly<Ref<string>>
  siblings: Readonly<Ref<Engagement[]>>
}

/**
 * Shared "activate / schedule / replace now" logic for the form and the detail view.
 * `run` performs the transition through the supplied `activate` callback.
 */
export function useActivationFlow(opts: Options) {
  const { t } = useI18n()
  const toast = useToast()

  const confirming = ref(false)

  const decision = computed<ActivationDecision | null>(() => {
    if (!opts.engagementType.value) return null
    return decideActivation({
      id: opts.id.value,
      engagementType: opts.engagementType.value,
      startDate: opts.startDate.value,
      today: todayInputValue(),
      siblings: opts.siblings.value
    })
  })

  const scheduling = computed(() => (decision.value ? isScheduling(decision.value.kind) : false))
  const primaryLabelKey = computed(() =>
    scheduling.value ? 'engagements.actions.schedule' : 'engagements.actions.activate'
  )

  /**
   * First press on a replace shows the confirm step and returns false; every other case (or the
   * confirmed press) returns true: the caller may send the activation.
   */
  function proceed(): boolean {
    if (decision.value?.kind === 'replace_confirm' && !confirming.value) {
      confirming.value = true
      return false
    }
    return true
  }

  /** Whether the activation request must carry replace_active. */
  const replaceActive = computed(() => decision.value?.kind === 'replace_confirm' && confirming.value)

  function reset() {
    confirming.value = false
  }

  /** Handle an activation failure with a translated sentence (never the code or backend message). */
  function handleError(err: unknown): void {
    confirming.value = false
    toast.error(engagementErrorMessage(err, t))
  }

  return { decision, confirming, scheduling, primaryLabelKey, proceed, replaceActive, reset, handleError }
}
