<template>
  <Teleport to="body">
    <Transition
      enter-active-class="transition-opacity duration-200"
      enter-from-class="opacity-0"
      enter-to-class="opacity-100"
      leave-active-class="transition-opacity duration-150"
      leave-from-class="opacity-100"
      leave-to-class="opacity-0"
    >
      <div
        v-if="modelValue"
        class="fixed inset-0 z-40 bg-black/40"
        data-testid="prepare-wave-backdrop"
        @click="close"
      />
    </Transition>

    <Transition
      enter-active-class="transition-transform duration-200 ease-out"
      enter-from-class="translate-x-full"
      enter-to-class="translate-x-0"
      leave-active-class="transition-transform duration-150 ease-in"
      leave-from-class="translate-x-0"
      leave-to-class="translate-x-full"
    >
      <aside
        v-if="modelValue"
        class="fixed inset-y-0 right-0 z-50 w-full max-w-2xl overflow-y-auto bg-white shadow-2xl flex flex-col"
        role="dialog"
        aria-modal="true"
        :aria-label="t('paymentCenter.wave.title')"
        data-testid="prepare-wave-drawer"
        @keydown.esc="close"
      >
        <!-- Header -->
        <header class="sticky top-0 z-10 flex items-start justify-between gap-3 border-b border-gray-200 bg-white px-6 py-4">
          <div>
            <h2 class="text-lg font-semibold text-gray-900">{{ t('paymentCenter.wave.title') }}</h2>
            <p class="text-sm text-gray-500 mt-1">{{ t('paymentCenter.wave.subtitle') }}</p>
          </div>
          <button
            type="button"
            class="rounded-md p-1.5 text-gray-400 hover:bg-gray-100 hover:text-gray-600 focus:outline-none focus:ring-2 focus:ring-blue-500"
            :aria-label="t('paymentCenter.wave.close')"
            data-testid="prepare-wave-close"
            @click="close"
          >
            <svg class="h-5 w-5" viewBox="0 0 20 20" fill="currentColor">
              <path fill-rule="evenodd" d="M4.293 4.293a1 1 0 011.414 0L10 8.586l4.293-4.293a1 1 0 111.414 1.414L11.414 10l4.293 4.293a1 1 0 01-1.414 1.414L10 11.414l-4.293 4.293a1 1 0 01-1.414-1.414L8.586 10 4.293 5.707a1 1 0 010-1.414z" clip-rule="evenodd" />
            </svg>
          </button>
        </header>

        <!-- Filters -->
        <div class="px-6 py-4 border-b border-gray-100 bg-gray-50 space-y-3">
          <div>
            <label class="block text-xs font-medium text-gray-700 mb-1">
              {{ t('paymentCenter.wave.minAmountLabel') }}
            </label>
            <input
              v-model.number="minAmount"
              type="number"
              min="0"
              step="1000"
              class="block w-full text-sm rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500"
              :placeholder="t('paymentCenter.wave.minAmountPlaceholder')"
              data-testid="wave-min-amount"
            />
          </div>
          <div class="flex items-center justify-between text-xs text-gray-600">
            <span>{{ t('paymentCenter.wave.eligibleCount', { count: eligibleOwners.length }) }}</span>
            <button
              type="button"
              class="text-blue-600 hover:text-blue-700 font-medium"
              :disabled="eligibleOwners.length === 0"
              @click="toggleSelectAll"
            >
              {{ allSelected ? t('paymentCenter.wave.deselectAll') : t('paymentCenter.wave.selectAll') }}
            </button>
          </div>
        </div>

        <!-- Body -->
        <div class="flex-1 overflow-y-auto px-6 py-4">
          <div v-if="loading" class="text-sm text-gray-500 text-center py-8">
            {{ t('common.loading') }}
          </div>

          <div v-else-if="loadError" class="rounded-md bg-red-50 border border-red-200 p-3 text-sm text-red-700">
            {{ loadError }}
          </div>

          <div v-else-if="eligibleOwners.length === 0" class="text-sm text-gray-500 text-center py-8">
            {{ t('paymentCenter.wave.noEligible') }}
          </div>

          <ul v-else class="divide-y divide-gray-100" data-testid="wave-candidate-list">
            <li
              v-for="acc in eligibleOwners"
              :key="acc.id"
              class="flex items-center gap-3 py-3"
              :data-testid="`wave-row-${acc.ownerId}`"
            >
              <input
                type="checkbox"
                :checked="selectedIds.has(acc.ownerId)"
                class="h-4 w-4 rounded border-gray-300 text-blue-600 focus:ring-blue-500"
                :data-testid="`wave-check-${acc.ownerId}`"
                @change="toggleOne(acc.ownerId)"
              />
              <div class="flex-1 min-w-0">
                <p class="text-sm font-medium text-gray-900 truncate">
                  {{ acc.ownerName || acc.ownerId }}
                </p>
                <p class="text-xs text-gray-500">
                  {{ acc.balance.currency }}
                  · {{ acc.primaryBankAccountId ? t('paymentCenter.wave.bankSet') : t('paymentCenter.wave.bankMissing') }}
                </p>
              </div>
              <span class="text-sm font-semibold text-gray-900 whitespace-nowrap">
                {{ formatMoney(acc.balance) }}
              </span>
            </li>
          </ul>
        </div>

        <!-- Footer -->
        <footer class="sticky bottom-0 border-t border-gray-200 bg-white px-6 py-4 space-y-3">
          <!-- Selection summary -->
          <div class="flex items-center justify-between text-sm">
            <span class="text-gray-600">
              {{ t('paymentCenter.wave.selectedCount', { count: selectedIds.size }) }}
            </span>
            <span class="font-semibold text-gray-900">
              {{ formatMoney(selectedTotal) }}
            </span>
          </div>

          <!-- Submit results (after attempt) -->
          <p v-if="submitError" class="text-sm text-red-600" data-testid="wave-error">{{ submitError }}</p>
          <p v-if="submitSuccess" class="text-sm text-green-700" data-testid="wave-success">
            {{ t('paymentCenter.wave.successSummary', { ok: submitSuccess.ok, failed: submitSuccess.failed }) }}
          </p>

          <!-- Owners blocked by the clearance gate (e.g. insufficient cleared funds) -->
          <div
            v-if="blockedOwners.length > 0"
            class="rounded-md bg-amber-50 border border-amber-200 p-3"
            data-testid="wave-blocked-list"
          >
            <p class="text-sm font-medium text-amber-800">
              {{ t('paymentCenter.wave.blockedTitle', { count: blockedOwners.length }) }}
            </p>
            <ul class="mt-1 space-y-0.5">
              <li
                v-for="b in blockedOwners"
                :key="b.ownerId"
                class="text-xs text-amber-700"
                :data-testid="`wave-blocked-${b.ownerId}`"
              >
                {{ b.ownerName }} — {{ blockedReasonText(b.code) }}
              </li>
            </ul>
          </div>

          <div class="flex justify-end gap-2">
            <button
              type="button"
              class="px-3 py-2 text-sm border border-gray-300 rounded-md text-gray-700 bg-white hover:bg-gray-50"
              :disabled="isSubmitting"
              @click="close"
            >
              {{ t('common.cancel') }}
            </button>
            <button
              type="button"
              class="px-3 py-2 text-sm rounded-md text-white bg-blue-600 hover:bg-blue-700 disabled:opacity-50"
              :disabled="selectedIds.size === 0 || isSubmitting"
              data-testid="wave-create-btn"
              @click="createWave"
            >
              {{ isSubmitting
                  ? t('paymentCenter.wave.creating')
                  : t('paymentCenter.wave.createCta', { count: selectedIds.size }) }}
            </button>
          </div>
        </footer>
      </aside>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { accountApi } from '@/services/accountApi'
import { useDisbursementsStore } from '@/stores/disbursements'
import type { OwnerAccount } from '@/types/account'
import type { MoneyLike } from '@/services/disbursementApi'
import { formatMoney } from '@/utils/currency'

interface Props {
  modelValue: boolean
}

const props = defineProps<Props>()
const emit = defineEmits<{
  'update:modelValue': [value: boolean]
  created: [count: number]
}>()

const { t } = useI18n()
const disbursementStore = useDisbursementsStore()

const accounts = ref<OwnerAccount[]>([])
const loading = ref(false)
const loadError = ref<string | null>(null)
const minAmount = ref<number>(0)
const selectedIds = ref<Set<string>>(new Set())
const isSubmitting = ref(false)
const submitError = ref<string | null>(null)
const submitSuccess = ref<{ ok: number; failed: number } | null>(null)

interface BlockedOwner {
  ownerId: string
  ownerName: string
  code: string
}
const blockedOwners = ref<BlockedOwner[]>([])

// Backend codes raised by the per-owner payee clearance gate on POST /disbursements.
// Any other failure stays a generic "failed" count — only these surface a named,
// per-owner reason in the blocked list.
const CLEARANCE_BLOCK_CODES = new Set([
  'INSUFFICIENT_CLEARED_FUNDS',
  'disbursement_cleared_funds_currency_mismatch',
])

/** Maps a backend error code to its localized message, falling back to a generic one. */
function blockedReasonText(code: string): string {
  const key = `paymentCenter.errors.${code}`
  const translated = t(key)
  return translated !== key ? translated : t('paymentCenter.errors.unknown')
}

const eligibleOwners = computed(() => {
  const threshold = Number.isFinite(minAmount.value) ? minAmount.value : 0
  return accounts.value.filter(
    (a) => a.balance.amount > 0 && a.balance.amount >= threshold,
  )
})

const allSelected = computed(
  () =>
    eligibleOwners.value.length > 0 &&
    eligibleOwners.value.every((a) => selectedIds.value.has(a.ownerId)),
)

const selectedTotal = computed<MoneyLike>(() => {
  let total = 0
  let currency = 'XOF'
  for (const acc of eligibleOwners.value) {
    if (selectedIds.value.has(acc.ownerId)) {
      total += acc.balance.amount
      currency = acc.balance.currency
    }
  }
  return { amount: total, currency }
})

function toggleOne(ownerId: string): void {
  const next = new Set(selectedIds.value)
  if (next.has(ownerId)) {
    next.delete(ownerId)
  } else {
    next.add(ownerId)
  }
  selectedIds.value = next
}

function toggleSelectAll(): void {
  if (allSelected.value) {
    selectedIds.value = new Set()
  } else {
    selectedIds.value = new Set(eligibleOwners.value.map((a) => a.ownerId))
  }
}

async function loadCandidates(): Promise<void> {
  loading.value = true
  loadError.value = null
  try {
    // Fetch up to 200 owner accounts (KCRA has ~113 — single page covers it).
    const resp = await accountApi.listOwnerAccounts({ pageSize: 200 })
    accounts.value = resp.accounts.filter((a) => a.balance.amount > 0)
  } catch (err) {
    loadError.value = err instanceof Error ? err.message : 'Failed to load owners'
  } finally {
    loading.value = false
  }
}

async function createWave(): Promise<void> {
  if (selectedIds.value.size === 0 || isSubmitting.value) return
  isSubmitting.value = true
  submitError.value = null
  submitSuccess.value = null
  blockedOwners.value = []
  let ok = 0
  let failed = 0
  for (const acc of eligibleOwners.value) {
    if (!selectedIds.value.has(acc.ownerId)) continue
    try {
      const created = await disbursementStore.create({
        payeeType: 'owner',
        payeeId: acc.ownerId,
        amount: { amount: acc.balance.amount, currency: acc.balance.currency },
        method: 'bank_transfer',
        destinationId: null,
        notes: t('paymentCenter.wave.draftNote'),
      })
      if (created) {
        ok++
      } else {
        failed++
        // disbursementStore.create() is awaited sequentially above, so the
        // store's shared `error` ref still reflects THIS call's outcome —
        // the next iteration hasn't run clearError()/create() yet.
        const code = disbursementStore.error
        if (code && CLEARANCE_BLOCK_CODES.has(code)) {
          blockedOwners.value.push({
            ownerId: acc.ownerId,
            ownerName: acc.ownerName || acc.ownerId,
            code,
          })
        }
      }
    } catch {
      failed++
    }
  }
  submitSuccess.value = { ok, failed }
  isSubmitting.value = false
  if (ok > 0) emit('created', ok)
  // Keep drawer open so operator sees the outcome; auto-close after a short
  // delay only when all succeeded.
  if (ok > 0 && failed === 0) {
    setTimeout(() => close(), 1500)
  }
}

function close(): void {
  emit('update:modelValue', false)
}

watch(
  () => props.modelValue,
  (open) => {
    if (open) {
      // Reset transient state every time the drawer opens.
      selectedIds.value = new Set()
      submitError.value = null
      submitSuccess.value = null
      blockedOwners.value = []
      minAmount.value = 0
      void loadCandidates()
    }
  },
  { immediate: true },
)
</script>
