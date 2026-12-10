<template>
  <div
    class="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-4"
    role="dialog"
    aria-modal="true"
    :aria-label="t('financial.underReview.actions.hold')"
    data-testid="hold-line-dialog"
  >
    <div class="bg-white rounded-lg shadow-xl w-full max-w-xl max-h-[90vh] overflow-y-auto p-6">
      <h2 class="text-lg font-semibold text-gray-900 mb-4">{{ t('financial.underReview.actions.hold') }}</h2>
      <form class="space-y-4" @submit.prevent="submit">
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1" for="hold-amount">{{ t('financial.underReview.hold.amount') }}</label>
          <div class="flex items-center gap-2">
            <input id="hold-amount" v-model.number="amount" type="number" min="0" step="any" class="input flex-1" data-testid="hold-amount" />
            <span class="text-sm text-gray-500">{{ currency }}</span>
          </div>
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1" for="hold-date">{{ t('financial.underReview.hold.date') }}</label>
          <input id="hold-date" v-model="occurredOn" type="date" class="input w-full" data-testid="hold-date" />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1" for="hold-description">{{ t('financial.underReview.hold.description') }}</label>
          <input id="hold-description" v-model="description" type="text" class="input w-full" data-testid="hold-description" />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1" for="hold-detail">{{ t('financial.underReview.hold.detail') }}</label>
          <input id="hold-detail" v-model="detail" type="text" class="input w-full" data-testid="hold-detail" />
        </div>
        <OwnerSearchPicker v-model="ownerId" input-id="hold-owner" :label="t('financial.underReview.hold.owner')" />

        <p v-if="error" class="p-3 bg-red-50 border border-red-200 rounded text-red-700 text-sm" role="alert" data-testid="hold-error">{{ error }}</p>

        <div class="flex justify-end gap-2">
          <button type="button" class="btn-outline" data-testid="hold-cancel" @click="emit('close')">{{ t('common.cancel') }}</button>
          <button type="submit" class="btn-primary" :disabled="busy" data-testid="hold-submit">{{ t('financial.underReview.confirm') }}</button>
        </div>
      </form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { reviewItemApi, reviewErrorCode, type HoldLinePayload } from '@/services/reviewItemApi'
import OwnerSearchPicker from './OwnerSearchPicker.vue'

const props = defineProps<{ currency: string }>()
const emit = defineEmits<{ (e: 'close'): void; (e: 'done'): void }>()

const { t, te } = useI18n()
const amount = ref<number | null>(null)
const occurredOn = ref('')
const description = ref('')
const detail = ref('')
const ownerId = ref('')
const busy = ref(false)
const error = ref('')

async function submit() {
  error.value = ''
  if (!amount.value || amount.value <= 0) {
    error.value = t('financial.underReview.errors.invalid_amount')
    return
  }
  if (!occurredOn.value) {
    error.value = t('financial.underReview.errors.invalid_occurred_on')
    return
  }
  const body: HoldLinePayload = {
    amount: { amount: amount.value, currency: props.currency },
    occurred_on: occurredOn.value,
    description: description.value.trim(),
  }
  if (detail.value.trim()) body.reason_detail = detail.value.trim()
  if (ownerId.value) body.owner_id = ownerId.value
  busy.value = true
  try {
    await reviewItemApi.hold(body)
    emit('done')
  } catch (err) {
    const code = reviewErrorCode(err)
    const key = code ? `financial.underReview.errors.${code}` : ''
    error.value = key && te(key) ? t(key) : t('financial.underReview.errors.generic')
  } finally {
    busy.value = false
  }
}
</script>
