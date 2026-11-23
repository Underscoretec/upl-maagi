<template>
  <div class="owner-advances-view p-6">
    <!-- Header -->
    <div class="mb-6">
      <div class="flex items-center justify-between">
        <div>
          <h1 class="text-2xl font-bold text-gray-900">{{ $t('owner.advances.title', 'My Advances') }}</h1>
          <p class="mt-1 text-sm text-gray-500">
            {{ $t('owner.advances.subtitle', 'Request and track advances on future rental income.') }}
          </p>
        </div>
        <div class="flex gap-3">
          <router-link :to="{ name: 'owner-portal-home' }" class="btn-outline text-sm">
            {{ $t('owner.portal.backToDashboard', 'Back to Dashboard') }}
          </router-link>
          <button
            class="btn-primary text-sm"
            :disabled="loading"
            @click="showRequestModal = true"
          >
            {{ $t('owner.advances.requestAdvance', 'Request Advance') }}
          </button>
        </div>
      </div>
    </div>

    <!-- Summary Cards -->
    <div class="grid grid-cols-1 md:grid-cols-3 gap-6 mb-8">
      <div class="card p-6 bg-blue-50 border border-blue-200">
        <p class="text-sm font-medium text-gray-500">{{ $t('owner.advances.stats.total', 'Total Requested') }}</p>
        <p class="text-2xl font-semibold text-gray-900 mt-1">{{ advances.length }}</p>
      </div>
      <div class="card p-6 bg-yellow-50 border border-yellow-200">
        <p class="text-sm font-medium text-gray-500">{{ $t('owner.advances.stats.open', 'Outstanding') }}</p>
        <p class="text-2xl font-semibold text-gray-900 mt-1">{{ openAdvancesCount }}</p>
      </div>
      <div class="card p-6 bg-green-50 border border-green-200">
        <p class="text-sm font-medium text-gray-500">{{ $t('owner.advances.stats.recouped', 'Fully Recouped') }}</p>
        <p class="text-2xl font-semibold text-gray-900 mt-1">{{ fullyRecoupedCount }}</p>
      </div>
    </div>

    <!-- Error Banner -->
    <div v-if="error" class="mb-4 p-4 bg-red-50 border border-red-200 rounded-md text-red-700 text-sm">
      {{ error }}
    </div>

    <!-- Loading State -->
    <div v-if="loading && advances.length === 0" class="flex justify-center py-12">
      <svg class="animate-spin h-8 w-8 text-blue-600" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
        <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
        <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8v8H4z"></path>
      </svg>
    </div>

    <!-- Empty State -->
    <div v-else-if="!loading && advances.length === 0" class="text-center py-12 text-gray-500">
      <p class="text-lg font-medium">{{ $t('owner.advances.empty.title', 'No advances yet') }}</p>
      <p class="text-sm mt-1">{{ $t('owner.advances.empty.description', 'Request an advance to get started.') }}</p>
    </div>

    <!-- Advances Table -->
    <div v-else class="card overflow-hidden">
      <table class="min-w-full divide-y divide-gray-200">
        <thead class="bg-gray-50">
          <tr>
            <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
              {{ $t('owner.advances.table.date', 'Date') }}
            </th>
            <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
              {{ $t('owner.advances.table.amount', 'Amount') }}
            </th>
            <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
              {{ $t('owner.advances.table.outstanding', 'Outstanding') }}
            </th>
            <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
              {{ $t('owner.advances.table.mode', 'Recoupment Mode') }}
            </th>
            <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
              {{ $t('owner.advances.table.status', 'Status') }}
            </th>
            <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
              {{ $t('owner.advances.table.reason', 'Reason') }}
            </th>
          </tr>
        </thead>
        <tbody class="bg-white divide-y divide-gray-200">
          <tr v-for="advance in advances" :key="advance.id" class="hover:bg-gray-50">
            <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
              {{ formatDate(advance.requested_at) }}
            </td>
            <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900 font-medium">
              {{ formatMoneyDisplay(advance.principal) }}
            </td>
            <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-700">
              {{ formatMoneyDisplay(advance.outstanding_balance) }}
            </td>
            <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-700 capitalize">
              {{ advance.recoupment_mode.replace('_', ' ') }}
            </td>
            <td class="px-6 py-4 whitespace-nowrap">
              <span :class="statusBadgeClass(advance.status)" class="px-2 py-0.5 rounded-full text-xs font-semibold capitalize">
                {{ advance.status.replace(/_/g, ' ') }}
              </span>
            </td>
            <td class="px-6 py-4 text-sm text-gray-600 max-w-xs truncate" :title="advance.reason">
              {{ advance.reason }}
            </td>
          </tr>
        </tbody>
      </table>

      <!-- Pagination -->
      <div v-if="total > pageSize" class="px-6 py-4 border-t border-gray-200 flex items-center justify-between">
        <p class="text-sm text-gray-500">
          {{ $t('common.pagination.showing', { from: offset + 1, to: Math.min(offset + pageSize, total), total }) }}
        </p>
        <div class="flex gap-2">
          <button class="btn-outline text-sm" :disabled="offset === 0" @click="prevPage">
            {{ $t('common.pagination.previous', 'Previous') }}
          </button>
          <button class="btn-outline text-sm" :disabled="offset + pageSize >= total" @click="nextPage">
            {{ $t('common.pagination.next', 'Next') }}
          </button>
        </div>
      </div>
    </div>

    <!-- Request Advance Modal -->
    <div v-if="showRequestModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black bg-opacity-40">
      <div class="bg-white rounded-lg shadow-xl w-full max-w-md p-6">
        <h2 class="text-lg font-semibold text-gray-900 mb-4">
          {{ $t('owner.advances.modal.title', 'Request an Advance') }}
        </h2>

        <form @submit.prevent="submitRequest">
          <!-- Amount -->
          <div class="mb-4">
            <label class="block text-sm font-medium text-gray-700 mb-1">
              {{ $t('owner.advances.modal.amount', 'Amount') }}
            </label>
            <div class="flex gap-2">
              <input
                v-model.number="form.amount"
                type="number"
                min="1"
                step="1"
                class="input flex-1"
                required
                :placeholder="$t('owner.advances.modal.amountPlaceholder', 'e.g. 150000')"
              />
              <input
                v-model="form.currency"
                type="text"
                maxlength="3"
                class="input w-20 uppercase"
                required
                placeholder="XOF"
              />
            </div>
          </div>

          <!-- Recoupment Mode -->
          <div class="mb-4">
            <label class="block text-sm font-medium text-gray-700 mb-1">
              {{ $t('owner.advances.modal.recoupmentMode', 'Recoupment Mode') }}
            </label>
            <select v-model="form.recoupment_mode" class="input w-full" required>
              <option value="full">{{ $t('owner.advances.recoupmentModes.full', 'Full (100% of net rent)') }}</option>
              <option value="percentage">{{ $t('owner.advances.recoupmentModes.percentage', 'Percentage of net rent') }}</option>
              <option value="fixed_amount">{{ $t('owner.advances.recoupmentModes.fixed_amount', 'Fixed amount per payment') }}</option>
            </select>
          </div>

          <!-- Percentage Rate (conditional) -->
          <div v-if="form.recoupment_mode === 'percentage'" class="mb-4">
            <label class="block text-sm font-medium text-gray-700 mb-1">
              {{ $t('owner.advances.modal.percentageRate', 'Recoupment Rate (%)') }}
            </label>
            <input
              v-model.number="form.recoupment_rate_percent"
              type="number"
              min="1"
              max="100"
              class="input w-full"
              required
            />
          </div>

          <!-- Fixed Amount (conditional) -->
          <div v-if="form.recoupment_mode === 'fixed_amount'" class="mb-4">
            <label class="block text-sm font-medium text-gray-700 mb-1">
              {{ $t('owner.advances.modal.fixedAmount', 'Fixed Amount per Payment (minor units)') }}
            </label>
            <input
              v-model.number="form.fixed_recoupment_amount"
              type="number"
              min="1"
              class="input w-full"
              required
            />
          </div>

          <!-- Reason -->
          <div class="mb-6">
            <label class="block text-sm font-medium text-gray-700 mb-1">
              {{ $t('owner.advances.modal.reason', 'Reason') }}
            </label>
            <textarea
              v-model="form.reason"
              rows="3"
              class="input w-full"
              minlength="20"
              maxlength="1000"
              required
              :placeholder="$t('owner.advances.modal.reasonPlaceholder', 'Describe the purpose of this advance (min 20 characters)...')"
            ></textarea>
            <p class="text-xs text-gray-400 mt-1">{{ form.reason.length }}/1000</p>
          </div>

          <!-- Modal error -->
          <div v-if="modalError" class="mb-4 p-3 bg-red-50 border border-red-200 rounded text-red-700 text-sm">
            {{ modalError }}
          </div>

          <div class="flex justify-end gap-3">
            <button type="button" class="btn-outline text-sm" :disabled="submitting" @click="closeModal">
              {{ $t('common.cancel', 'Cancel') }}
            </button>
            <button type="submit" class="btn-primary text-sm" :disabled="submitting">
              <span v-if="submitting">{{ $t('common.saving', 'Saving...') }}</span>
              <span v-else>{{ $t('owner.advances.modal.submit', 'Submit Request') }}</span>
            </button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { formatMoney as sharedFormatMoney } from '@/utils/currency'
import { formatTimestamp } from '@/utils/date'

const { t } = useI18n()

// ---------- Types ----------
interface MoneyResponse {
  amount: number
  amount_major: number
  currency: string
}

interface OwnerAdvance {
  id: string
  status: string
  recoupment_mode: string
  recoupment_rate_percent: number | null
  principal: MoneyResponse
  outstanding_balance: MoneyResponse
  reason: string
  requested_at: string
  disbursed_at: string | null
}

interface RequestForm {
  amount: number | null
  currency: string
  recoupment_mode: string
  recoupment_rate_percent: number | null
  fixed_recoupment_amount: number | null
  reason: string
}

// ---------- State ----------
const advances = ref<OwnerAdvance[]>([])
const total = ref(0)
const offset = ref(0)
const pageSize = 20
const loading = ref(false)
const error = ref<string | null>(null)

const showRequestModal = ref(false)
const submitting = ref(false)
const modalError = ref<string | null>(null)

const form = ref<RequestForm>({
  amount: null,
  currency: 'XOF',
  recoupment_mode: 'full',
  recoupment_rate_percent: null,
  fixed_recoupment_amount: null,
  reason: '',
})

// ---------- Computed ----------
const openAdvancesCount = computed(() =>
  advances.value.filter(a => ['disbursed', 'partially_recouped'].includes(a.status)).length,
)
const fullyRecoupedCount = computed(() =>
  advances.value.filter(a => a.status === 'fully_recouped').length,
)

// ---------- Methods ----------
function formatDate(iso: string): string {
  return formatTimestamp(iso)
}

function formatMoneyDisplay(m: MoneyResponse | null | undefined): string {
  if (!m) return '-'
  // Use the shared utility which respects the currency's ISO 4217 exponent.
  // amount_major is the pre-computed display value from the backend; use it
  // when present, fall back to the raw amount for backward compat.
  return sharedFormatMoney(m.amount_major ?? m.amount, m.currency)
}

function statusBadgeClass(status: string): string {
  const map: Record<string, string> = {
    requested: 'bg-blue-100 text-blue-800',
    approved: 'bg-indigo-100 text-indigo-800',
    rejected: 'bg-red-100 text-red-800',
    disbursed: 'bg-yellow-100 text-yellow-800',
    partially_recouped: 'bg-orange-100 text-orange-800',
    fully_recouped: 'bg-green-100 text-green-800',
    written_off: 'bg-gray-100 text-gray-600',
  }
  return map[status] ?? 'bg-gray-100 text-gray-600'
}

async function fetchAdvances() {
  loading.value = true
  error.value = null
  try {
    const params = new URLSearchParams({ limit: String(pageSize), offset: String(offset.value) })
    const res = await fetch(`/api/v1/owners/me/financial/advances?${params}`, {
      headers: { 'Content-Type': 'application/json' },
      credentials: 'include',
    })
    if (!res.ok) throw new Error(`HTTP ${res.status}`)
    const body = await res.json()
    // Support both paginated wrapper and plain array
    if (body.data && Array.isArray(body.data.items)) {
      advances.value = body.data.items
      total.value = body.data.total ?? body.data.items.length
    } else if (body.data && Array.isArray(body.data)) {
      advances.value = body.data
      total.value = body.data.length
    } else {
      advances.value = []
      total.value = 0
    }
  } catch (e: unknown) {
    error.value = e instanceof Error ? e.message : t('common.errors.fetchFailed', 'Failed to load advances.')
  } finally {
    loading.value = false
  }
}

function prevPage() {
  if (offset.value > 0) {
    offset.value = Math.max(0, offset.value - pageSize)
    fetchAdvances()
  }
}

function nextPage() {
  if (offset.value + pageSize < total.value) {
    offset.value += pageSize
    fetchAdvances()
  }
}

function closeModal() {
  showRequestModal.value = false
  modalError.value = null
  form.value = {
    amount: null,
    currency: 'XOF',
    recoupment_mode: 'full',
    recoupment_rate_percent: null,
    fixed_recoupment_amount: null,
    reason: '',
  }
}

async function submitRequest() {
  if (!form.value.amount || form.value.amount <= 0) {
    modalError.value = t('owner.advances.modal.errors.amount', 'Please enter a positive amount.')
    return
  }
  if (form.value.reason.length < 20) {
    modalError.value = t('owner.advances.modal.errors.reason', 'Reason must be at least 20 characters.')
    return
  }
  submitting.value = true
  modalError.value = null
  try {
    const payload: Record<string, unknown> = {
      principal: { amount: form.value.amount, currency: form.value.currency.toUpperCase() },
      recoupment_mode: form.value.recoupment_mode,
      reason: form.value.reason,
    }
    if (form.value.recoupment_mode === 'percentage' && form.value.recoupment_rate_percent != null) {
      payload.recoupment_rate_percent = form.value.recoupment_rate_percent
    }
    if (form.value.recoupment_mode === 'fixed_amount' && form.value.fixed_recoupment_amount != null) {
      payload.fixed_recoupment_amount = {
        amount: form.value.fixed_recoupment_amount,
        currency: form.value.currency.toUpperCase(),
      }
    }
    const res = await fetch('/api/v1/owners/me/financial/advances', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      credentials: 'include',
      body: JSON.stringify(payload),
    })
    if (!res.ok) {
      const body = await res.json().catch(() => ({}))
      throw new Error(body?.error?.message ?? `HTTP ${res.status}`)
    }
    closeModal()
    offset.value = 0
    await fetchAdvances()
  } catch (e: unknown) {
    modalError.value = e instanceof Error ? e.message : t('common.errors.saveFailed', 'Failed to submit request.')
  } finally {
    submitting.value = false
  }
}

// ---------- Lifecycle ----------
onMounted(fetchAdvances)
</script>
