<template>
  <div v-if="decision && decision.replaces" class="mt-4" data-testid="activation-notice">
    <!-- Future start: handover is scheduled -->
    <div
      v-if="decision.kind === 'schedule_handover'"
      role="status"
      class="rounded-lg border border-blue-200 bg-blue-50 p-3 flex gap-3"
    >
      <InformationCircleIcon class="h-5 w-5 text-blue-600 shrink-0 mt-0.5" aria-hidden="true" />
      <p class="text-sm text-blue-900">
        {{
          t('engagements.handover.scheduleInfo', {
            reference: decision.replaces.reference || t('engagements.handover.currentEngagement'),
            endDate: formatDay(decision.endsOn),
            startDate: formatDay(decision.startDay)
          })
        }}
      </p>
    </div>

    <!-- Start today or earlier: replace now, with a confirm step -->
    <div
      v-else-if="decision.kind === 'replace_confirm'"
      role="alert"
      class="rounded-lg border border-amber-300 bg-amber-50 p-3"
    >
      <div class="flex gap-3">
        <ExclamationTriangleIcon class="h-5 w-5 text-amber-600 shrink-0 mt-0.5" aria-hidden="true" />
        <div class="text-sm text-amber-900">
          <p class="font-medium">
            {{
              t('engagements.handover.replaceTitle', {
                reference: decision.replaces.reference || t('engagements.handover.currentEngagement')
              })
            }}
          </p>
          <p class="mt-1">
            {{ t('engagements.handover.replaceBody', { endDate: formatDay(decision.endsOn) }) }}
          </p>
        </div>
      </div>
      <div v-if="confirming" class="mt-3 flex flex-wrap justify-end gap-2">
        <button type="button" class="btn-outline" :disabled="busy" @click="$emit('cancel')">
          {{ t('engagements.handover.keepCurrent') }}
        </button>
        <button
          type="button"
          class="btn-primary"
          :disabled="busy"
          data-testid="confirm-replace"
          @click="$emit('confirm')"
        >
          {{ t('engagements.handover.confirmReplace') }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { ExclamationTriangleIcon, InformationCircleIcon } from '@heroicons/vue/24/outline'
import { formatCalendarDate } from '@/utils/date'
import type { ActivationDecision } from '../engagementCommission'

defineProps<{
  decision: ActivationDecision | null
  /** The user pressed the primary button on a replace: show the confirm step. */
  confirming?: boolean
  busy?: boolean
}>()

defineEmits<{
  (e: 'confirm'): void
  (e: 'cancel'): void
}>()

const { t } = useI18n()

function formatDay(day?: string): string {
  return formatCalendarDate(day, { format: { year: 'numeric', month: 'short', day: 'numeric' } })
}
</script>
