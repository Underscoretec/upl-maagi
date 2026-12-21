<!--
  PaymentCenterStatementPanel — right-side panel to prepare and send an owner's
  statement without leaving the Payment Center. Pick an owner (or open it for
  one), then use the owner's statements area: preview, save, approve, send, PDF.
-->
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
      <div v-if="open" class="fixed inset-0 z-40 bg-black/40" data-testid="statement-panel-backdrop" @click="close" />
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
        v-if="open"
        ref="panelEl"
        tabindex="-1"
        class="fixed inset-y-0 right-0 z-50 w-full max-w-4xl overflow-y-auto bg-white shadow-2xl focus:outline-none"
        role="dialog"
        aria-modal="true"
        :aria-label="t('paymentCenter.statementPanel.ariaLabel')"
        data-testid="statement-panel"
        @keydown.esc="close"
      >
        <header class="sticky top-0 z-10 flex items-start justify-between gap-3 border-b border-gray-200 bg-white px-6 py-4">
          <div class="min-w-0 flex-1">
            <p class="text-xs uppercase tracking-wide text-gray-500">{{ t('paymentCenter.statementPanel.title') }}</p>
            <h2 class="truncate text-lg font-semibold text-gray-900" data-testid="statement-panel-heading">
              {{ selected ? selected.name : t('paymentCenter.statementPanel.ariaLabel') }}
            </h2>
          </div>
          <button
            type="button"
            class="rounded-md p-1.5 text-gray-400 hover:bg-gray-100 hover:text-gray-600 focus:outline-none focus:ring-2 focus:ring-blue-500"
            :aria-label="t('paymentCenter.statementPanel.close')"
            data-testid="statement-panel-close"
            @click="close"
          >
            <svg class="h-5 w-5" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true">
              <path fill-rule="evenodd" d="M4.293 4.293a1 1 0 011.414 0L10 8.586l4.293-4.293a1 1 0 111.414 1.414L11.414 10l4.293 4.293a1 1 0 01-1.414 1.414L10 11.414l-4.293 4.293a1 1 0 01-1.414-1.414L8.586 10 4.293 5.707a1 1 0 010-1.414z" clip-rule="evenodd" />
            </svg>
          </button>
        </header>

        <div class="space-y-6 px-6 py-6">
          <!-- Party type. Only owners for now; more kinds slot into PARTY_TYPES. -->
          <div>
            <label class="mb-1 block text-sm font-medium text-gray-700" for="statement-party-type">{{ t('paymentCenter.statementPanel.partyType') }}</label>
            <select
              id="statement-party-type"
              v-model="partyType"
              class="input w-full sm:w-64"
              data-testid="statement-party-type"
            >
              <option v-for="p in PARTY_TYPES" :key="p" :value="p">{{ t(`paymentCenter.statementPanel.${p}`) }}</option>
            </select>
          </div>

          <!-- Owner picked -->
          <template v-if="partyType === 'owner'">
            <div v-if="selected" class="flex items-center justify-between gap-3 rounded-md border border-gray-200 px-4 py-3" data-testid="statement-owner-picked">
              <div class="min-w-0">
                <p class="text-xs uppercase tracking-wide text-gray-500">{{ t('paymentCenter.statementPanel.selected') }}</p>
                <p class="truncate text-sm font-medium text-gray-900">
                  {{ selected.name }}<template v-if="selected.code"> · {{ selected.code }}</template>
                </p>
              </div>
              <button
                type="button"
                class="shrink-0 text-sm font-medium text-primary-700 hover:underline focus:outline-none focus:ring-2 focus:ring-blue-500"
                data-testid="statement-owner-change"
                @click="changeOwner"
              >{{ t('paymentCenter.statementPanel.change') }}</button>
            </div>

            <!-- Owner search -->
            <div v-else>
              <label class="mb-1 block text-sm font-medium text-gray-700" for="statement-owner-search">{{ t('paymentCenter.statementPanel.searchLabel') }}</label>
              <input
                id="statement-owner-search"
                ref="searchEl"
                v-model="query"
                type="search"
                autocomplete="off"
                class="input w-full"
                :placeholder="t('paymentCenter.statementPanel.searchPlaceholder')"
                data-testid="statement-owner-search"
                @input="onInput"
              />
              <p v-if="searchError" class="mt-2 text-sm text-red-700" role="alert">{{ t('paymentCenter.statementPanel.searchError') }}</p>
              <ul v-else-if="results.length" class="mt-2 max-h-72 divide-y divide-gray-100 overflow-y-auto rounded-md border border-gray-200 text-sm" data-testid="statement-owner-results">
                <li v-for="o in results" :key="o.id">
                  <button
                    type="button"
                    class="flex w-full items-center justify-between gap-3 px-3 py-2 text-left hover:bg-gray-50 focus:bg-gray-50 focus:outline-none"
                    data-testid="statement-owner-result"
                    @click="pick(o)"
                  >
                    <span class="truncate text-gray-900">{{ o.name }}</span>
                    <span v-if="o.code" class="shrink-0 text-xs text-gray-500">{{ o.code }}</span>
                  </button>
                </li>
              </ul>
              <p v-else-if="searched" class="mt-2 text-sm text-gray-500">{{ t('paymentCenter.statementPanel.noResults') }}</p>
            </div>

            <OwnerStatementsTab
              v-if="selected"
              :key="`${selected.id}-${period || ''}`"
              :owner-id="selected.id"
              :period="period"
            />
          </template>
        </div>
      </aside>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { ownerService } from '@/services/ownerService'
import { titledPartyName } from '@/utils/partyName'
import OwnerStatementsTab from '@/features/owners/components/statements/OwnerStatementsTab.vue'
import type { Owner } from '@/types/owner'

const props = withDefaults(defineProps<{ open: boolean; ownerId?: string | null; period?: string | null }>(), {
  ownerId: null,
  period: null,
})
const emit = defineEmits<{ (e: 'close'): void }>()
const { t } = useI18n()

// Add 'vendor' here once vendor statements exist.
const PARTY_TYPES = ['owner'] as const
const partyType = ref<(typeof PARTY_TYPES)[number]>('owner')

interface OwnerChoice { id: string; name: string; code: string }

const panelEl = ref<HTMLElement | null>(null)
const searchEl = ref<HTMLInputElement | null>(null)
const query = ref('')
const results = ref<OwnerChoice[]>([])
const searched = ref(false)
const searchError = ref(false)
const selected = ref<OwnerChoice | null>(null)
let timer: ReturnType<typeof setTimeout> | undefined
let searchSeq = 0
let opener: HTMLElement | null = null

function toChoice(o: Owner): OwnerChoice {
  return {
    id: o.id,
    name: titledPartyName(o, t) || ownerService.computeOwnerName(o) || o.email || '',
    code: o.owner_code ?? '',
  }
}

function onInput(): void {
  if (timer) clearTimeout(timer)
  timer = setTimeout(search, 250)
}

async function search(): Promise<void> {
  const q = query.value.trim()
  const seq = ++searchSeq
  if (q.length < 2) {
    results.value = []
    searched.value = false
    searchError.value = false
    return
  }
  try {
    const res = await ownerService.getOwners({ search: q, limit: 10 })
    if (seq !== searchSeq) return
    results.value = (res?.owners ?? []).map(toChoice)
    searchError.value = false
  } catch {
    if (seq !== searchSeq) return
    results.value = []
    searchError.value = true
  }
  searched.value = true
}

function pick(o: OwnerChoice): void {
  selected.value = o
  results.value = []
}

function changeOwner(): void {
  selected.value = null
  query.value = ''
  results.value = []
  searched.value = false
  searchError.value = false
  void nextTick(() => searchEl.value?.focus())
}

async function openFor(ownerId: string | null): Promise<void> {
  selected.value = null
  query.value = ''
  results.value = []
  searched.value = false
  searchError.value = false
  if (ownerId) {
    // Show the statements straight away; the owner's name fills in once known.
    selected.value = { id: ownerId, name: '', code: '' }
    try {
      const owner = await ownerService.getOwner(ownerId)
      if (selected.value?.id === ownerId) selected.value = toChoice(owner)
    } catch {
      // The statements still work; the heading stays generic.
    }
  }
}

watch(
  () => [props.open, props.ownerId] as const,
  async ([isOpen, ownerId]) => {
    if (!isOpen) {
      opener?.focus?.()
      opener = null
      return
    }
    opener = document.activeElement instanceof HTMLElement ? document.activeElement : null
    void openFor(ownerId ?? null)
    await nextTick()
    if (!ownerId) searchEl.value?.focus()
    else panelEl.value?.focus()
  },
  { immediate: true },
)

function close(): void {
  emit('close')
}

onBeforeUnmount(() => {
  if (timer) clearTimeout(timer)
})
</script>
