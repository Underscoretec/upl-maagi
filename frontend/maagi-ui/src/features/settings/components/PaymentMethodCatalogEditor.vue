<template>
  <div data-testid="payment-method-catalog-editor" class="bg-white border border-gray-200 rounded-2xl shadow-sm flex flex-col">
    <div class="px-5 py-4 border-b border-gray-100 flex items-center gap-3">
      <span class="w-9 h-9 rounded-xl bg-blue-50 text-blue-600 flex items-center justify-center flex-shrink-0">
        <svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.7"><rect x="3" y="5" width="18" height="14" rx="2" /><path d="M3 10h18" /></svg>
      </span>
      <div class="min-w-0">
        <h3 class="text-[15px] font-semibold text-gray-900">{{ t('paymentMethodCatalog.title') }}</h3>
        <p class="text-xs text-gray-500">{{ t('paymentMethodCatalog.subtitle') }}</p>
      </div>
      <button v-if="!addingNew && !unavailable" type="button" data-testid="pmc-add-button"
        class="ml-auto inline-flex items-center gap-1 rounded-lg bg-primary-600 px-3 py-2 text-sm font-medium text-white hover:bg-primary-700 flex-shrink-0"
        @click="startAddNew">
        <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2"><path d="M12 5v14M5 12h14" /></svg>
        {{ t('paymentMethodCatalog.addButton') }}
      </button>
    </div>

    <p v-if="unavailable" data-testid="pmc-unavailable" class="text-sm text-gray-500 italic py-10 text-center">{{ t('paymentMethodCatalog.unavailable') }}</p>

    <template v-else>
      <p v-if="loading" data-testid="pmc-loading" class="text-sm text-gray-500 italic py-10 text-center">{{ t('paymentMethodCatalog.loading') }}</p>

      <div v-else class="px-2 py-1">
        <!-- Column header -->
        <div class="grid grid-cols-[1fr_110px_140px_64px_120px_32px] gap-2 items-center px-3 py-2 text-[11px] font-semibold uppercase tracking-wide text-gray-400">
          <span>{{ t('paymentMethodCatalog.columns.method') }}</span>
          <span>{{ t('paymentMethodCatalog.columns.type') }}</span>
          <span>{{ t('paymentMethodCatalog.columns.settlement') }}</span>
          <span class="text-center">{{ t('paymentMethodCatalog.columns.available') }}</span>
          <span>{{ t('paymentMethodCatalog.columns.connection') }}</span>
          <span></span>
        </div>

        <!-- Rows -->
        <div v-for="row in rows" :key="row.code" :data-testid="`pmc-row-${row.code}`"
          class="grid grid-cols-[1fr_110px_140px_64px_120px_32px] gap-2 items-center px-3 py-2.5 border-t border-gray-50"
          :class="{ 'opacity-50': pendingResetCodes.has(row.code) }">
          <!-- Method: icon + name (or rename) + description -->
          <div class="flex items-center gap-3 min-w-0">
            <span class="w-8 h-8 rounded-lg bg-gray-50 text-gray-500 flex items-center justify-center flex-shrink-0" v-html="categoryIcon(row.code)"></span>
            <div class="min-w-0">
              <template v-if="renaming === row.code">
                <div class="flex items-center gap-1.5">
                  <input v-model.trim="renameValue" type="text" :data-testid="`pmc-rename-${row.code}`"
                    class="w-full max-w-[200px] rounded-md border border-gray-300 px-2 py-1 text-sm focus:border-primary-500 focus:ring-primary-500" @keyup.enter="commitRename(row)" />
                  <button type="button" class="text-primary-600 hover:text-primary-800" :data-testid="`pmc-rename-save-${row.code}`" @click="commitRename(row)">
                    <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2"><path d="M5 13l4 4L19 7" /></svg>
                  </button>
                  <button type="button" class="text-gray-400 hover:text-gray-600" @click="renaming = null">
                    <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2"><path d="M6 6l12 12M18 6L6 18" /></svg>
                  </button>
                </div>
              </template>
              <template v-else>
                <div class="text-sm font-medium text-gray-900 truncate">{{ methodLabel(row) }}</div>
                <div class="text-xs text-gray-500 truncate">{{ methodDesc(row.code) }}</div>
              </template>
            </div>
          </div>

          <!-- Type -->
          <span class="inline-flex items-center rounded-md bg-gray-100 px-2 py-0.5 text-xs font-medium text-gray-600 w-fit">{{ t(`paymentMethodCatalog.type.${category(row.code)}`) }}</span>

          <!-- Settlement (read-only, derived from the platform catalog's settles_async) -->
          <span v-if="row.settles_async" :data-testid="`pmc-settlement-${row.code}`"
            class="inline-flex items-center gap-1 rounded-md bg-amber-50 px-2 py-0.5 text-xs font-medium text-amber-700 w-fit"
            :title="t('paymentMethodCatalog.settlement.pendingHelp')">
            <span class="w-1.5 h-1.5 rounded-full bg-amber-500"></span>{{ t('paymentMethodCatalog.settlement.pending') }}
          </span>
          <span v-else :data-testid="`pmc-settlement-${row.code}`"
            class="inline-flex items-center gap-1 text-xs font-medium text-gray-400 w-fit"
            :title="t('paymentMethodCatalog.settlement.immediateHelp')">
            <span class="w-1.5 h-1.5 rounded-full bg-gray-300"></span>{{ t('paymentMethodCatalog.settlement.immediate') }}
          </span>

          <!-- Availability toggle -->
          <div class="flex justify-center">
            <button type="button" role="switch" :aria-checked="row.enabled" :disabled="pendingResetCodes.has(row.code)" :data-testid="`pmc-toggle-${row.code}`"
              :aria-label="t(row.enabled ? 'paymentMethodCatalog.actions.toggleOff' : 'paymentMethodCatalog.actions.toggleOn', { method: methodLabel(row) })"
              class="relative w-10 h-6 rounded-full transition flex-shrink-0 disabled:opacity-40" :class="row.enabled ? 'bg-primary-600' : 'bg-gray-300'"
              @click="toggleEnabled(row)">
              <span class="absolute top-0.5 left-0.5 w-5 h-5 bg-white rounded-full shadow transition" :class="row.enabled ? 'translate-x-4' : ''"></span>
            </button>
          </div>

          <!-- Connection status (where relevant) -->
          <div class="min-w-0">
            <span v-if="connection(row.code) === 'connected'" class="inline-flex items-center gap-1 text-xs font-medium text-emerald-600" :data-testid="`pmc-conn-${row.code}`">
              <span class="w-1.5 h-1.5 rounded-full bg-emerald-500"></span>{{ t('paymentMethodCatalog.connection.connected') }}
            </span>
            <button v-else-if="connection(row.code) === 'notConnected'" type="button" class="inline-flex items-center gap-1 text-xs font-medium text-gray-400 hover:text-primary-600" :data-testid="`pmc-conn-${row.code}`" @click="emit('configure', row.code)">
              <span class="w-1.5 h-1.5 rounded-full bg-gray-300"></span>{{ t('paymentMethodCatalog.connection.setUp') }}
            </button>
            <span v-else class="text-xs text-gray-300">—</span>
          </div>

          <!-- Actions menu -->
          <div class="relative flex justify-end">
            <button type="button" class="w-7 h-7 rounded-md text-gray-400 hover:text-gray-700 hover:bg-gray-50 flex items-center justify-center" :data-testid="`pmc-menu-${row.code}`" @click="openMenu = openMenu === row.code ? null : row.code">
              <svg class="w-5 h-5" fill="currentColor" viewBox="0 0 24 24"><circle cx="5" cy="12" r="1.6" /><circle cx="12" cy="12" r="1.6" /><circle cx="19" cy="12" r="1.6" /></svg>
            </button>
            <div v-if="openMenu === row.code" class="absolute right-0 top-8 z-20 w-48 rounded-lg border border-gray-200 bg-white shadow-lg py-1 text-sm">
              <button type="button" class="w-full text-left px-3 py-2 hover:bg-gray-50 text-gray-700" :data-testid="`pmc-action-rename-${row.code}`" @click="startRename(row)">{{ t('paymentMethodCatalog.menu.rename') }}</button>
              <button v-if="hasProvider(row.code)" type="button" class="w-full text-left px-3 py-2 hover:bg-gray-50 text-gray-700" :data-testid="`pmc-action-configure-${row.code}`" @click="openMenu = null; emit('configure', row.code)">{{ t('paymentMethodCatalog.menu.configure') }}</button>
              <button v-if="rowState(row) === 'override'" type="button" class="w-full text-left px-3 py-2 hover:bg-gray-50 text-gray-700" :data-testid="`pmc-action-reset-${row.code}`" @click="toggleResetPending(row.code); openMenu = null">{{ t(pendingResetCodes.has(row.code) ? 'paymentMethodCatalog.menu.undoReset' : 'paymentMethodCatalog.menu.reset') }}</button>
              <button v-if="row.source === 'custom'" type="button" class="w-full text-left px-3 py-2 hover:bg-red-50 text-red-600" :data-testid="`pmc-action-delete-${row.code}`" @click="deleteRow(row.code); openMenu = null">{{ t('paymentMethodCatalog.menu.delete') }}</button>
            </div>
          </div>
        </div>

        <!-- Add-custom-method row (single display name) -->
        <div v-if="addingNew" data-testid="pmc-row-new" class="border-t border-gray-50 px-3 py-3 flex items-center gap-2">
          <input v-model.trim="newName" type="text" data-testid="pmc-add-name" :placeholder="t('paymentMethodCatalog.addForm.namePlaceholder')"
            class="flex-1 max-w-sm rounded-md border border-gray-300 px-3 py-2 text-sm focus:border-primary-500 focus:ring-primary-500" @keyup.enter="saveNewMethod" />
          <button type="button" data-testid="pmc-add-save" class="rounded-lg bg-primary-600 px-3 py-2 text-sm font-medium text-white hover:bg-primary-700 disabled:opacity-50" :disabled="!newName" @click="saveNewMethod">{{ t('paymentMethodCatalog.addForm.save') }}</button>
          <button type="button" class="rounded-lg border border-gray-300 px-3 py-2 text-sm text-gray-700 hover:bg-gray-50" @click="cancelAddNew">{{ t('paymentMethodCatalog.addForm.cancel') }}</button>
        </div>
      </div>
    </template>

    <div v-if="errorMessage" data-testid="pmc-error" class="mx-5 mb-3 rounded-md bg-red-50 p-3 text-sm text-red-700">{{ errorMessage }}</div>

    <!-- Footer: reset-all + save -->
    <div v-if="!unavailable" class="px-5 py-3 border-t border-gray-100 flex items-center justify-between gap-3">
      <button type="button" class="inline-flex items-center gap-2 rounded-lg border border-gray-300 px-3 py-2 text-sm font-medium text-gray-700 hover:bg-gray-50 disabled:opacity-40"
        :disabled="saving || loading || !hasAnyCustomization" data-testid="pmc-reset-all" @click="resetAll">
        <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8"><path d="M3 12a9 9 0 1 0 2.6-6.4M3 4v4h4" /></svg>
        {{ t('paymentMethodCatalog.resetAll') }}
      </button>
      <div class="flex items-center gap-3">
        <span v-if="justSaved" class="text-sm text-green-600" data-testid="pmc-saved">{{ t('accountingSettings.saveSuccess', 'Saved') }}</span>
        <button type="button" :disabled="saving || loading || addingNew" data-testid="pmc-save"
          class="inline-flex items-center gap-2 rounded-lg bg-primary-600 px-4 py-2 text-sm font-medium text-white hover:bg-primary-700 disabled:opacity-50" @click="handleSave">
          <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8"><path stroke-linecap="round" stroke-linejoin="round" d="M5 13l4 4L19 7" /></svg>
          {{ saving ? t('paymentMethodCatalog.saving') : t('paymentMethodCatalog.saveButton') }}
        </button>
      </div>
    </div>

    <!-- click-away backdrop for the open menu -->
    <div v-if="openMenu" class="fixed inset-0 z-10" @click="openMenu = null"></div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { requestChangeReason } from '@/composables/useChangeReason'
import { MAAGIApiError } from '@/services/apiClient'
import { paymentMethodCatalogApi, type PaymentMethodCatalogSource } from '@/services/paymentMethodCatalogApi'
import { paymentGatewayApi, type PaymentGatewayConfig } from '@/services/paymentGatewayApi'
import {
  buildPaymentMethodCatalogPayload,
  displaySource,
  renumberSortOrder,
  type PaymentMethodCatalogRow,
} from '../utils/paymentMethodCatalogDiff'

const emit = defineEmits<{ (e: 'saved'): void; (e: 'configure', code: string): void }>()
const { t, locale } = useI18n()

const rows = ref<PaymentMethodCatalogRow[]>([])
const baselineByCode = ref<Map<string, PaymentMethodCatalogRow>>(new Map())
const pendingResetCodes = ref<Set<string>>(new Set())
const gateways = ref<PaymentGatewayConfig[]>([])

const loading = ref(false)
const saving = ref(false)
const justSaved = ref(false)
const unavailable = ref(false)
const errorMessage = ref('')
const addingNew = ref(false)
const newName = ref('')
const openMenu = ref<string | null>(null)
const renaming = ref<string | null>(null)
const renameValue = ref('')

// ── Derivations (no backend fields for these; mapped from the stable code) ──
const CATEGORY: Record<string, string> = {
  cash: 'manual', check: 'manual', bank_transfer: 'bank', bank_deposit: 'bank',
  orange_money: 'mobile_money', moov_money: 'mobile_money', wave: 'mobile_money', mtn_momo: 'mobile_money',
  card: 'card', crypto: 'crypto', other: 'other',
}
function category(code: string): string { return CATEGORY[code] || 'other' }
const ICONS: Record<string, string> = {
  manual: '<svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.7"><rect x="2" y="6" width="20" height="12" rx="2"/><circle cx="12" cy="12" r="2.5"/></svg>',
  bank: '<svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.7"><path d="M3 10l9-6 9 6M5 10v9h14v-9M9 19v-5h6v5"/></svg>',
  mobile_money: '<svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.7"><rect x="6" y="3" width="12" height="18" rx="2"/><path d="M11 18h2"/></svg>',
  card: '<svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.7"><rect x="3" y="5" width="18" height="14" rx="2"/><path d="M3 10h18"/></svg>',
  crypto: '<svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.7"><circle cx="12" cy="12" r="9"/><path d="M9 8h4a2 2 0 0 1 0 4H9m0 0h5a2 2 0 0 1 0 4H9m1-10v12"/></svg>',
  other: '<svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.7"><circle cx="5" cy="12" r="1"/><circle cx="12" cy="12" r="1"/><circle cx="19" cy="12" r="1"/></svg>',
}
function categoryIcon(code: string): string { return ICONS[category(code)] || ICONS.other }
function methodDesc(code: string): string {
  const key = `paymentMethodCatalog.desc.${code}`
  const d = t(key)
  return d === key ? '' : d
}
// Availability (this toggle) is independent of the integration gateway connection.
const PROVIDER_CODES = new Set(['orange_money', 'wave', 'mtn_momo'])
function hasProvider(code: string): boolean { return PROVIDER_CODES.has(code) }
function connection(code: string): 'connected' | 'notConnected' | null {
  if (!PROVIDER_CODES.has(code)) return null
  const g = gateways.value.find((x) => x.provider === code)
  return g?.enabled ? 'connected' : 'notConnected'
}

function methodLabel(row: PaymentMethodCatalogRow): string {
  return locale.value === 'fr' ? row.label_fr || row.label_en || row.code : row.label_en || row.label_fr || row.code
}
function rowState(row: PaymentMethodCatalogRow): PaymentMethodCatalogSource {
  if (pendingResetCodes.value.has(row.code)) return 'default'
  return displaySource(row, baselineByCode.value)
}
const hasAnyCustomization = computed(() => rows.value.some((r) => r.source !== 'default' || rowState(r) === 'override'))

async function load() {
  loading.value = true
  errorMessage.value = ''
  unavailable.value = false
  try {
    const data = await paymentMethodCatalogApi.get()
    const sorted = [...data].sort((a, b) => a.sort_order - b.sort_order)
    rows.value = sorted.map((r) => ({ ...r, requires_fields: [...(r.requires_fields ?? [])] }))
    baselineByCode.value = new Map(sorted.map((r) => [r.code, { ...r, requires_fields: [...(r.requires_fields ?? [])] }]))
    pendingResetCodes.value = new Set()
  } catch (err) {
    if (err instanceof MAAGIApiError && err.code === 'TENANT_PAYMENT_METHOD_CATALOG_UNAVAILABLE') unavailable.value = true
    else errorMessage.value = t('paymentMethodCatalog.loadError')
  } finally {
    loading.value = false
  }
  // Connection status is best-effort (needs payment_gateways:read); absence just hides the status.
  try { gateways.value = await paymentGatewayApi.list() } catch { gateways.value = [] }
}
onMounted(load)

function toggleEnabled(row: PaymentMethodCatalogRow) {
  if (pendingResetCodes.value.has(row.code)) return
  row.enabled = !row.enabled
}
function toggleResetPending(code: string) {
  const next = new Set(pendingResetCodes.value)
  if (next.has(code)) next.delete(code)
  else next.add(code)
  pendingResetCodes.value = next
}
function deleteRow(code: string) {
  rows.value = renumberSortOrder(rows.value.filter((r) => r.code !== code))
  const next = new Set(pendingResetCodes.value)
  next.delete(code)
  pendingResetCodes.value = next
}
function startRename(row: PaymentMethodCatalogRow) {
  renaming.value = row.code
  renameValue.value = methodLabel(row)
  openMenu.value = null
}
// Edit only the agency's language label; MAAGI keeps the other locale's built-in label.
function commitRename(row: PaymentMethodCatalogRow) {
  const v = renameValue.value.trim()
  if (v) {
    if (locale.value === 'fr') row.label_fr = v
    else row.label_en = v
  }
  renaming.value = null
}
function startAddNew() { addingNew.value = true; newName.value = '' }
function cancelAddNew() { addingNew.value = false; newName.value = '' }
function saveNewMethod() {
  const name = newName.value.trim()
  if (!name) return
  const base = name.toLowerCase().replace(/[^a-z0-9]+/g, '_').replace(/^_+|_+$/g, '') || 'method'
  let code = base
  let i = 2
  const taken = new Set(rows.value.map((r) => r.code))
  while (taken.has(code)) code = `${base}_${i++}`
  const maxSort = rows.value.reduce((max, r) => Math.max(max, r.sort_order), 0)
  rows.value = [...rows.value, { code, label_en: name, label_fr: name, sort_order: maxSort + 10, settles_async: false, requires_fields: [], enabled: true, source: 'custom' }]
  addingNew.value = false
  newName.value = ''
}

function resetAll() {
  // Queue every customized/custom method for removal → inherit the platform/country defaults on save.
  const next = new Set<string>()
  for (const r of rows.value) {
    if (r.source === 'custom') continue // custom rows are dropped by exclusion below
    if (rowState(r) === 'override') next.add(r.code)
  }
  rows.value = rows.value.filter((r) => r.source !== 'custom')
  pendingResetCodes.value = next
}

async function handleSave() {
  const reason = await requestChangeReason({
    kind: 'save',
    summary: t('changeReason.summary.paymentMethods'),
  })
  if (!reason) return
  saving.value = true
  errorMessage.value = ''
  try {
    const payload = buildPaymentMethodCatalogPayload(rows.value, baselineByCode.value, pendingResetCodes.value)
    await paymentMethodCatalogApi.replace(payload, reason)
    await load()
    justSaved.value = true
    emit('saved')
    setTimeout(() => { justSaved.value = false }, 3000)
  } catch (err) {
    const code = err instanceof MAAGIApiError ? err.code : undefined
    const i18nKey = code ? `paymentMethodCatalog.errors.${code}` : undefined
    const localized = i18nKey ? t(i18nKey) : undefined
    errorMessage.value = localized && localized !== i18nKey ? localized : t('paymentMethodCatalog.save.error')
  } finally {
    saving.value = false
  }
}
</script>
