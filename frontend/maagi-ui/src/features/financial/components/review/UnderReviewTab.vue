<template>
  <div data-testid="under-review-tab">
    <!-- Summary -->
    <div class="grid grid-cols-2 md:grid-cols-4 gap-4 mb-6" data-testid="review-summary">
      <div class="bg-white rounded-lg border p-4">
        <p class="text-2xl font-bold text-amber-600" data-testid="review-total">{{ money(totalOpen, currency) }}</p>
        <p class="text-sm text-gray-500">{{ t('financial.underReview.summary.total') }}</p>
      </div>
      <div class="bg-white rounded-lg border p-4">
        <p class="text-2xl font-bold text-gray-900" data-testid="review-count">{{ countOpen }}</p>
        <p class="text-sm text-gray-500">{{ t('financial.underReview.summary.lines') }}</p>
      </div>
      <div v-for="s in summary" :key="s.reason" class="bg-white rounded-lg border p-4" data-testid="review-reason-card">
        <p class="text-2xl font-bold text-gray-900">{{ money(majorOf(s.total), s.total?.currency ?? currency) }}</p>
        <p class="text-sm text-gray-500">
          {{ reasonLabel(s.reason) }} &middot; {{ t('financial.underReview.summary.lineCount', { count: s.count }) }}
        </p>
      </div>
    </div>

    <!-- Filters -->
    <div class="bg-white rounded-lg border p-4 mb-6">
      <div class="grid grid-cols-1 md:grid-cols-3 gap-4 items-end">
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1" for="review-status-filter">{{ t('financial.underReview.filters.status') }}</label>
          <select id="review-status-filter" v-model="status" class="input w-full" data-testid="review-status-filter">
            <option value="open">{{ t('financial.underReview.status.open') }}</option>
            <option value="pending">{{ t('financial.underReview.status.pending') }}</option>
            <option value="asked">{{ t('financial.underReview.status.asked') }}</option>
            <option value="decided">{{ t('financial.underReview.status.decided') }}</option>
          </select>
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1" for="review-reason-filter">{{ t('financial.underReview.filters.reason') }}</label>
          <select id="review-reason-filter" v-model="reason" class="input w-full" data-testid="review-reason-filter">
            <option value="">{{ t('financial.underReview.filters.allReasons') }}</option>
            <option v-for="r in reasons" :key="r" :value="r">{{ reasonLabel(r) }}</option>
          </select>
        </div>
        <div class="text-right">
          <button v-if="canDecide" type="button" class="btn-primary" data-testid="hold-line-button" @click="showHold = true">
            {{ t('financial.underReview.actions.hold') }}
          </button>
        </div>
      </div>
    </div>

    <!-- Loading -->
    <div v-if="loading && items.length === 0" class="text-center py-12">
      <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600 mx-auto"></div>
      <p class="mt-4 text-gray-600">{{ t('common.loading') }}</p>
    </div>

    <!-- Error -->
    <div v-else-if="loadError" class="text-center py-12 bg-white rounded-lg border">
      <ExclamationTriangleIcon class="h-12 w-12 text-red-400 mx-auto mb-4" />
      <p class="text-gray-600 mb-4" role="alert" data-testid="review-load-error">{{ loadError }}</p>
      <button type="button" class="btn-outline" @click="load">{{ t('common.retry') }}</button>
    </div>

    <div v-else>
      <div class="bg-white rounded-lg border overflow-x-auto">
        <table class="min-w-full divide-y divide-gray-200" :aria-label="t('financial.underReview.title')" data-testid="review-table">
          <thead class="bg-gray-50">
            <tr>
              <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">{{ t('financial.underReview.columns.date') }}</th>
              <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">{{ t('financial.underReview.columns.description') }}</th>
              <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">{{ t('financial.underReview.columns.owner') }}</th>
              <th class="px-4 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">{{ t('financial.underReview.columns.amount') }}</th>
              <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">{{ t('financial.underReview.columns.reason') }}</th>
              <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">{{ t('financial.underReview.columns.status') }}</th>
              <th v-if="canDecide" class="px-4 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">{{ t('common.actionsTitle') }}</th>
            </tr>
          </thead>
          <tbody class="bg-white divide-y divide-gray-200">
            <tr v-if="items.length === 0">
              <td :colspan="canDecide ? 7 : 6">
                <div class="text-center py-16" data-testid="review-empty">
                  <ClipboardDocumentCheckIcon class="h-16 w-16 text-gray-300 mx-auto mb-4" aria-hidden="true" />
                  <h3 class="text-lg font-medium text-gray-900 mb-2">{{ t('financial.underReview.empty.title') }}</h3>
                  <p class="text-gray-500">{{ t('financial.underReview.empty.description') }}</p>
                </div>
              </td>
            </tr>
            <tr v-for="it in items" :key="it.id" class="hover:bg-gray-50" data-testid="review-row">
              <td class="px-4 py-3 text-sm text-gray-600 whitespace-nowrap">{{ formatCalendarDate(it.occurred_on) }}</td>
              <td class="px-4 py-3">
                <div class="text-sm text-gray-900 max-w-xs">{{ it.description }}</div>
                <div v-if="it.status === 'asked' && questionOf(it)" class="mt-0.5 text-xs text-gray-500" data-testid="review-question-text">
                  {{ questionOf(it) }}
                </div>
              </td>
              <td class="px-4 py-3 text-sm whitespace-nowrap" data-testid="review-owner">
                <router-link
                  v-if="it.owner_id"
                  :to="{ name: 'owners-detail', params: { id: it.owner_id } }"
                  class="font-medium text-primary-600 hover:underline"
                >
                  {{ it.owner_name || t('financial.underReview.viewOwner') }}
                </router-link>
                <span v-else class="text-gray-400">{{ t('financial.underReview.noOwner') }}</span>
              </td>
              <td class="px-4 py-3 text-sm font-medium text-gray-900 text-right whitespace-nowrap">{{ money(it.amount.amount_major, it.amount.currency) }}</td>
              <td class="px-4 py-3 text-sm text-gray-600">
                <div>{{ reasonLabel(it.reason) }}</div>
                <div v-if="it.reason_detail" class="text-xs text-gray-500">{{ it.reason_detail }}</div>
              </td>
              <td class="px-4 py-3 whitespace-nowrap">
                <span :class="['inline-flex px-2 py-1 text-xs font-semibold rounded-full', statusClass(it.status)]">{{ t(`financial.underReview.status.${it.status}`) }}</span>
              </td>
              <td v-if="canDecide" class="px-4 py-3 text-right whitespace-nowrap">
                <div v-if="it.status !== 'decided'" class="flex items-center justify-end gap-2">
                  <button type="button" class="btn-primary text-xs" data-testid="review-decide" @click="open(it, 'decide')">{{ t('financial.underReview.actions.decide') }}</button>
                  <button type="button" class="btn-outline text-xs" data-testid="review-move" @click="open(it, 'move')">{{ t('financial.underReview.actions.move') }}</button>
                  <button type="button" class="btn-outline text-xs" data-testid="review-ask" @click="open(it, 'ask')">{{ t('financial.underReview.actions.ask') }}</button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <ListPagination v-model:page="page" :total="total" :limit="limit" />
    </div>

    <ReviewActionDialog v-if="active" :item="active.item" :mode="active.mode" @close="active = null" @done="onDone" />
    <HoldLineDialog v-if="showHold" :currency="currency" @close="showHold = false" @done="onDone" />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { ClipboardDocumentCheckIcon, ExclamationTriangleIcon } from '@heroicons/vue/24/outline'
import { formatMoney, getDefaultCurrency } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import { useRolePermissions } from '@/composables/useRolePermissions'
import { reviewItemApi, reviewErrorCode, type ReviewItem, type ReviewSummaryRow } from '@/services/reviewItemApi'
import ListPagination from '@/components/common/ListPagination.vue'
import ReviewActionDialog from './ReviewActionDialog.vue'
import HoldLineDialog from './HoldLineDialog.vue'

const emit = defineEmits<{ (e: 'changed'): void }>()

const { t, te } = useI18n()
const { hasPermission } = useRolePermissions()
const canDecide = computed(() => hasPermission('financial', 'review_decide'))

const reasons = ['no_rule', 'purpose_conflict', 'outside_period', 'statement_total_mismatch', 'party_mismatch', 'manual']
const STATUS_CLASSES: Record<string, string> = {
  pending: 'bg-yellow-100 text-yellow-800',
  asked: 'bg-blue-100 text-blue-800',
  decided: 'bg-green-100 text-green-800',
}

const limit = 25
const page = ref(1)
const total = ref(0)
const status = ref<'open' | 'pending' | 'asked' | 'decided'>('open')
const reason = ref('')
const items = ref<ReviewItem[]>([])
const summary = ref<ReviewSummaryRow[]>([])
const loading = ref(false)
const loadError = ref('')
const active = ref<{ item: ReviewItem; mode: 'decide' | 'move' | 'ask' } | null>(null)
const showHold = ref(false)

const currency = computed(() => items.value[0]?.amount.currency ?? summary.value[0]?.total?.currency ?? getDefaultCurrency())
const countOpen = computed(() => (summary.value ?? []).reduce((n, s) => n + (s.count ?? 0), 0))
const totalOpen = computed(() => (summary.value ?? []).reduce((n, s) => n + majorOf(s.total), 0))

function majorOf(m: unknown): number {
  const x = m as { amount_major?: number } | null | undefined
  return x?.amount_major ?? 0
}
function money(amount: number, cur: string): string {
  return formatMoney(amount, cur)
}
function reasonLabel(r: string): string {
  const key = `financial.underReview.reason.${r}`
  return te(key) ? t(key) : r
}
function statusClass(s: string): string {
  return STATUS_CLASSES[s] ?? 'bg-gray-100 text-gray-800'
}
function questionOf(it: ReviewItem): string {
  const q = (it.decision as Record<string, unknown> | null | undefined)?.question
  return typeof q === 'string' ? q : ''
}

async function load() {
  loading.value = true
  loadError.value = ''
  try {
    const res = await reviewItemApi.list({
      status: status.value,
      reason: reason.value || undefined,
      page: page.value,
      limit,
    })
    items.value = res.items ?? []
    total.value = res.total
    summary.value = res.summary ?? []
  } catch (err) {
    items.value = []
    total.value = 0
    summary.value = []
    const code = reviewErrorCode(err)
    const key = code ? `financial.underReview.errors.${code}` : ''
    loadError.value = key && te(key) ? t(key) : t('financial.underReview.errors.loadFailed')
  } finally {
    loading.value = false
  }
}

function open(item: ReviewItem, mode: 'decide' | 'move' | 'ask') {
  active.value = { item, mode }
}
function onDone() {
  active.value = null
  showHold.value = false
  load()
  emit('changed')
}

watch([status, reason], () => {
  if (page.value !== 1) page.value = 1
  else load()
})
watch(page, load)

onMounted(load)
</script>
