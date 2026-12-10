<template>
  <div v-if="engagement" class="fixed inset-0 z-50 flex items-center justify-center p-4" data-testid="close-dialog" @keydown.esc="$emit('cancel')">
    <div class="absolute inset-0 bg-black/40" aria-hidden="true" @click="$emit('cancel')"></div>
    <div
      role="dialog"
      aria-modal="true"
      aria-labelledby="close-dialog-title"
      aria-describedby="close-dialog-body"
      class="relative w-full max-w-md rounded-lg bg-white p-5 shadow-xl"
    >
      <h2 id="close-dialog-title" class="text-lg font-semibold text-gray-900">
        {{ t('engagements.closeDialog.title', { reference: engagement.reference || t('engagements.handover.currentEngagement') }) }}
      </h2>
      <p id="close-dialog-body" class="mt-2 text-sm text-gray-600">{{ t('engagements.closeDialog.body') }}</p>
      <div v-if="pickable" class="mt-4">
        <label for="close-end-date" class="block text-sm font-medium text-gray-700">{{ t('engagements.endDate') }}</label>
        <input
          id="close-end-date"
          ref="dateInput"
          v-model="endDate"
          type="date"
          :min="minDate"
          :max="today"
          class="mt-1 w-full rounded-md border-gray-300 shadow-sm focus:ring-primary-500 focus:border-primary-500"
          data-testid="close-end-date"
        />
      </div>
      <div class="mt-5 flex justify-end gap-2">
        <button type="button" class="btn-outline" :disabled="busy" data-testid="close-cancel" @click="$emit('cancel')">
          {{ t('engagements.closeDialog.keep') }}
        </button>
        <button type="button" class="btn-primary" :disabled="busy || !valid" data-testid="close-confirm" @click="confirm">
          {{ t('engagements.closeDialog.confirm') }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { todayInputValue } from '@/features/commissions/commissionDisplay'
import type { Engagement } from '@/types/engagement'

const props = defineProps<{ engagement: Pick<Engagement, 'reference' | 'start_date'> | null; busy?: boolean }>()
const emit = defineEmits<{ (e: 'confirm', endDate: string | undefined): void; (e: 'cancel'): void }>()

const { t } = useI18n()
const today = todayInputValue()
const endDate = ref(today)
const dateInput = ref<HTMLInputElement | null>(null)

const minDate = computed(() => (props.engagement?.start_date || '').slice(0, 10) || undefined)
// An engagement that starts in the future has no past day to end on: the server ends it at its start.
const pickable = computed(() => !minDate.value || minDate.value <= today)
const valid = computed(() => !pickable.value || (!!endDate.value && endDate.value <= today && (!minDate.value || endDate.value >= minDate.value)))

watch(
  () => props.engagement,
  async open => {
    if (open) {
      endDate.value = today
      await nextTick()
      dateInput.value?.focus()
    }
  },
  { immediate: true, flush: 'post' }
)

function confirm() {
  emit('confirm', pickable.value ? endDate.value : undefined)
}
</script>
