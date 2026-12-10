<template>
  <div
    class="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-4"
    role="dialog"
    aria-modal="true"
    :aria-label="title"
    data-testid="review-action-dialog"
  >
    <div class="bg-white rounded-lg shadow-xl w-full max-w-xl max-h-[90vh] overflow-y-auto p-6">
      <h2 class="text-lg font-semibold text-gray-900 mb-1">{{ title }}</h2>
      <p class="text-sm text-gray-600 mb-4">{{ item.description }} · {{ money }}</p>

      <form class="space-y-4" @submit.prevent="submit">
        <fieldset v-if="mode === 'decide'">
          <legend class="block text-sm font-medium text-gray-700 mb-1">{{ t('financial.underReview.decide.outcome') }}</legend>
          <div class="space-y-1">
            <label v-for="o in outcomes" :key="o" class="flex items-center gap-2 text-sm">
              <input v-model="outcome" type="radio" :value="o" :data-testid="`outcome-${o}`" />
              {{ t(`financial.underReview.outcome.${o}`) }}
            </label>
          </div>
        </fieldset>

        <OwnerSearchPicker
          v-if="needsOwner"
          v-model="ownerId"
          input-id="review-owner"
          :label="t('financial.underReview.decide.owner')"
        />

        <div v-if="mode === 'decide' && outcome !== 'owner_advance'">
          <label class="block text-sm font-medium text-gray-700 mb-1" for="review-category">{{ t('financial.underReview.decide.category') }}</label>
          <select id="review-category" v-model="category" class="input w-full" data-testid="review-category">
            <option value="">{{ t('financial.underReview.decide.noCategory') }}</option>
            <option v-for="c in categories" :key="c" :value="c">{{ t(`expenses.category.${c}`) }}</option>
          </select>
        </div>

        <div v-if="mode === 'ask'">
          <label class="block text-sm font-medium text-gray-700 mb-1" for="review-question">{{ t('financial.underReview.ask.question') }}</label>
          <textarea id="review-question" v-model="question" rows="3" class="input w-full" data-testid="review-question"></textarea>
        </div>
        <div v-else>
          <label class="block text-sm font-medium text-gray-700 mb-1" for="review-note">{{ t('financial.underReview.decide.note') }}</label>
          <textarea id="review-note" v-model="note" rows="2" class="input w-full" data-testid="review-note"></textarea>
        </div>

        <p v-if="error" class="p-3 bg-red-50 border border-red-200 rounded text-red-700 text-sm" role="alert" data-testid="review-error">{{ error }}</p>

        <div class="flex justify-end gap-2">
          <button type="button" class="btn-outline" data-testid="review-cancel" @click="emit('close')">{{ t('common.cancel') }}</button>
          <button type="submit" class="btn-primary" :disabled="busy" data-testid="review-submit">{{ t('financial.underReview.confirm') }}</button>
        </div>
      </form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { formatMoney } from '@/utils/currency'
import { reviewItemApi, reviewErrorCode, type ReviewItem, type ReviewOutcome, type ReviewPatch } from '@/services/reviewItemApi'
import OwnerSearchPicker from './OwnerSearchPicker.vue'

const props = defineProps<{ item: ReviewItem; mode: 'decide' | 'move' | 'ask' }>()
const emit = defineEmits<{ (e: 'close'): void; (e: 'done'): void }>()

const { t, te } = useI18n()
const outcomes: ReviewOutcome[] = ['owner_cost', 'agency_cost', 'owner_advance']
const categories = ['maintenance', 'repairs', 'cleaning', 'utilities', 'insurance', 'property_tax', 'security', 'improvements', 'other']

const outcome = ref<ReviewOutcome>('owner_cost')
const ownerId = ref(props.item.owner_id ?? '')
const category = ref('')
const note = ref('')
const question = ref('')
const busy = ref(false)
const error = ref('')

const title = computed(() => t(`financial.underReview.actions.${props.mode}`))
const money = computed(() => formatMoney(props.item.amount.amount_major, props.item.amount.currency))
const needsOwner = computed(
  () => props.mode === 'move' || (props.mode === 'decide' && outcome.value !== 'agency_cost')
)

function errorMessage(err: unknown): string {
  const code = reviewErrorCode(err)
  const key = code ? `financial.underReview.errors.${code}` : ''
  return key && te(key) ? t(key) : t('financial.underReview.errors.generic')
}

function build(): ReviewPatch | null {
  if (props.mode === 'ask') {
    const q = question.value.trim()
    if (!q) {
      error.value = t('financial.underReview.errors.question_required')
      return null
    }
    return { action: 'ask', question: q }
  }
  if (needsOwner.value && !ownerId.value.trim()) {
    error.value = t('financial.underReview.errors.review_owner_required')
    return null
  }
  const n = note.value.trim() || undefined
  if (props.mode === 'move') return { action: 'move', owner_id: ownerId.value.trim(), note: n }
  const body: ReviewPatch = { action: 'decide', outcome: outcome.value, note: n }
  if (needsOwner.value) body.owner_id = ownerId.value.trim()
  if (outcome.value !== 'owner_advance' && category.value) body.category = category.value
  return body
}

async function submit() {
  error.value = ''
  const body = build()
  if (!body) return
  busy.value = true
  try {
    await reviewItemApi.patch(props.item.id, body)
    emit('done')
  } catch (err) {
    error.value = errorMessage(err)
  } finally {
    busy.value = false
  }
}
</script>
