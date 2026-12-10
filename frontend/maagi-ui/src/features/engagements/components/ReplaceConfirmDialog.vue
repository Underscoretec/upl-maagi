<template>
  <div v-if="decision && decision.replaces" class="fixed inset-0 z-50 flex items-center justify-center p-4" @keydown.esc="$emit('cancel')">
    <div class="absolute inset-0 bg-black/40" aria-hidden="true" @click="$emit('cancel')"></div>
    <div
      ref="dialog"
      role="alertdialog"
      aria-modal="true"
      aria-labelledby="replace-dialog-title"
      aria-describedby="replace-dialog-body"
      class="relative w-full max-w-md rounded-lg bg-white p-5 shadow-xl"
      data-testid="replace-dialog"
    >
      <h2 id="replace-dialog-title" class="text-lg font-semibold text-gray-900">
        {{ t('engagements.handover.replaceTitle', { reference: decision.replaces.reference || t('engagements.handover.currentEngagement') }) }}
      </h2>
      <p id="replace-dialog-body" class="mt-2 text-sm text-gray-600">
        {{ t('engagements.handover.replaceBody', { endDate: formatDay(decision.endsOn) }) }}
      </p>
      <div class="mt-5 flex justify-end gap-2">
        <button type="button" class="btn-outline" :disabled="busy" @click="$emit('cancel')">{{ t('engagements.handover.keepCurrent') }}</button>
        <button ref="confirmButton" type="button" class="btn-primary" :disabled="busy" data-testid="confirm-replace" @click="$emit('confirm')">
          {{ t('engagements.handover.confirmReplace') }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { nextTick, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { formatCalendarDate } from '@/utils/date'
import type { ActivationDecision } from '../engagementCommission'

const props = defineProps<{ decision: ActivationDecision | null; busy?: boolean }>()
defineEmits<{ (e: 'confirm'): void; (e: 'cancel'): void }>()

const { t } = useI18n()
const confirmButton = ref<HTMLButtonElement | null>(null)

watch(
  () => props.decision?.replaces,
  async open => {
    if (open) {
      await nextTick()
      confirmButton.value?.focus()
    }
  },
  { immediate: true, flush: 'post' }
)

const formatDay = (day?: string) => formatCalendarDate(day, { format: { year: 'numeric', month: 'short', day: 'numeric' } })
</script>
