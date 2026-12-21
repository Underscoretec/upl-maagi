<template>
  <div
    class="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-4"
    role="dialog"
    aria-modal="true"
    :aria-label="t('owner.advances.new.title')"
    data-testid="new-advance-picker"
    @keydown.esc="emit('close')"
  >
    <div class="flex max-h-[90vh] w-full max-w-xl flex-col rounded-lg bg-white shadow-xl">
      <div class="border-b border-gray-200 px-6 py-4">
        <h2 class="text-lg font-semibold text-gray-900">{{ t('owner.advances.new.title') }}</h2>
        <p class="mt-1 text-sm text-gray-500">{{ t('owner.advances.new.subtitle') }}</p>
      </div>

      <div class="flex min-h-0 flex-1 flex-col gap-3 px-6 py-4">
        <p class="rounded-md bg-gray-50 p-3 text-sm text-gray-600" data-testid="new-advance-payout-hint">
          {{ t('owner.advances.new.payoutHint') }}
          <RouterLink :to="{ name: 'payment-center' }" class="font-semibold text-primary-700 underline" @click="emit('close')">{{ t('owner.advances.new.paymentCenter') }}</RouterLink>
        </p>

        <div class="relative">
          <MagnifyingGlassIcon class="pointer-events-none absolute left-2.5 top-2.5 h-4 w-4 text-gray-400" aria-hidden="true" />
          <input
            id="new-advance-search"
            ref="searchInput"
            v-model="query"
            type="search"
            class="input w-full pl-8"
            :placeholder="t('owner.advances.new.search')"
            :aria-label="t('owner.advances.new.search')"
            data-testid="new-advance-search"
          >
        </div>

        <p v-if="loading" class="py-6 text-center text-sm text-gray-500">{{ t('owner.advances.new.loading') }}</p>
        <p v-else-if="loadError" class="py-6 text-center text-sm text-red-600" role="alert">{{ t('owner.advances.new.loadFailed') }}</p>
        <p v-else-if="filtered.length === 0" class="py-6 text-center text-sm text-gray-500" data-testid="new-advance-empty">
          {{ query ? t('owner.advances.new.noMatch') : t('owner.advances.new.noOwners') }}
        </p>
        <ul v-else class="min-h-0 flex-1 divide-y divide-gray-100 overflow-y-auto rounded-md border border-gray-200" role="listbox" :aria-label="t('owner.advances.new.title')" data-testid="new-advance-owners">
          <li v-for="o in filtered" :key="o.ownerId">
            <button
              type="button"
              role="option"
              class="flex w-full items-center gap-3 px-3 py-2.5 text-left"
              :class="o.owes ? 'cursor-not-allowed opacity-60' : 'hover:bg-gray-50'"
              :aria-selected="false"
              :aria-disabled="o.owes || undefined"
              :data-testid="`new-advance-owner-${o.ownerId}`"
              @click="choose(o)"
            >
              <span class="min-w-0 flex-1">
                <span class="block truncate text-sm font-medium text-gray-900">{{ titledName(o.ownerName, o.ownerSalutation, t) }}</span>
                <span v-if="o.toRecover > 0" class="block text-xs text-amber-700" :data-testid="`new-advance-to-recover-${o.ownerId}`">
                  {{ t('owner.advances.new.toRecover', { amount: money(o.toRecover, o.currency) }) }}
                </span>
                <span v-else-if="o.ownerCode" class="block text-xs text-gray-500">{{ o.ownerCode }}</span>
              </span>
              <span class="text-right text-sm font-medium tabular-nums" :class="o.owes ? 'text-red-700' : 'text-gray-900'">
                {{ money(Math.abs(o.owes ? o.balance + o.deferred : o.available), o.currency) }}
                <span class="block text-xs font-normal text-gray-500">{{ o.owes ? t('owner.advances.new.owesAgency') : t('owner.advances.new.available') }}</span>
              </span>
            </button>
          </li>
        </ul>
      </div>

      <div class="flex justify-end border-t border-gray-200 px-6 py-3">
        <button type="button" class="btn-outline text-sm" data-testid="new-advance-cancel" @click="emit('close')">{{ t('owner.advances.new.cancel') }}</button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
/**
 * New advance from the Owner advances page: pick the owner, then the owner page's advance dialog
 * takes over. Each owner shows what they have available and any advance still to recover; an owner
 * who owes the agency cannot be chosen. Paying an owner now is New Disbursement's job.
 */
import { computed, nextTick, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { titledName } from '@/utils/partyName'
import { MagnifyingGlassIcon } from '@heroicons/vue/24/outline'
import { matchesSearch } from '@/utils/searchKey'
import { formatMoney, fromMinorUnits } from '@/utils/currency'
import { ownerFundsApi, type OwnerFundsSummary } from '@/services/ownerFundsApi'
import { ownerAdvanceApi, type OwnerAdvance } from '@/services/ownerAdvanceApi'

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'chosen', owner: { ownerId: string; currency: string }): void
}>()

const { t } = useI18n()

/** Advances paid out and not fully recovered. */
const RECOVERING = ['disbursed', 'partially_recouped']

interface Row extends OwnerFundsSummary {
  owes: boolean
  toRecover: number
}

const owners = ref<OwnerFundsSummary[]>([])
const toRecover = ref(new Map<string, number>())
const loading = ref(true)
const loadError = ref(false)
const query = ref('')
const searchInput = ref<HTMLInputElement | null>(null)

const rows = computed<Row[]>(() => owners.value
  .map(o => ({ ...o, owes: o.status === 'owes_agency', toRecover: toRecover.value.get(o.ownerId) ?? 0 }))
  .sort((a, b) => Number(a.owes) - Number(b.owes) || a.ownerName.localeCompare(b.ownerName)))

const filtered = computed(() => (query.value
  ? rows.value.filter(o => matchesSearch(`${o.ownerName} ${o.ownerCode}`, query.value))
  : rows.value).slice(0, 50))

function money(minor: number, currency: string): string {
  return formatMoney(fromMinorUnits(minor, currency), currency)
}

async function recovering(status: string): Promise<OwnerAdvance[]> {
  const all: OwnerAdvance[] = []
  for (let page = 1; page <= 20; page++) {
    const { items, total } = await ownerAdvanceApi.listAll({ status, page, limit: 100 })
    all.push(...items)
    if (items.length === 0 || all.length >= total) break
  }
  return all
}

async function load(): Promise<void> {
  loading.value = true
  loadError.value = false
  try {
    const [funds, ...lists] = await Promise.all([ownerFundsApi.list(), ...RECOVERING.map(recovering)])
    owners.value = funds.owners ?? []
    const sums = new Map<string, number>()
    for (const a of lists.flat()) sums.set(a.owner_id, (sums.get(a.owner_id) ?? 0) + (a.outstanding_amount?.amount ?? 0))
    toRecover.value = sums
  } catch {
    loadError.value = true
  } finally {
    loading.value = false
  }
}

function choose(o: Row): void {
  if (o.owes) return
  emit('chosen', { ownerId: o.ownerId, currency: o.currency })
}

onMounted(() => {
  void load()
  void nextTick(() => searchInput.value?.focus())
})
</script>
