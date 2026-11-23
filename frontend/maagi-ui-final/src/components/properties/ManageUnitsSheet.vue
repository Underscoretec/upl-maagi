<script setup lang="ts">
import { ref, computed, watch, onUnmounted } from 'vue'
import { useTranslation } from 'i18next-vue'
import { X, Plus, Edit, Trash2, Layers, Search } from 'lucide-vue-next'
import { Sheet } from '@/components/ui/sheet'
import { getApiErrorMessage } from '@/utils/translateApiError'
import Button from '@/components/ui/Button.vue'
import SearchableSelect from '@/components/ui/SearchableSelect.vue'
import ActionsMenu from '@/components/ui/ActionsMenu.vue'
import type { ActionItem } from '@/components/ui/ActionsMenu.vue'
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogFooter,
  DialogDescription,
} from '@/components/ui/dialog'
import { propertyApi } from '@/services/propertyApi'
import type { Unit, CreateUnitInput, UpdateUnitInput } from '@/types/property'
import type { BulkCreateUnitsPayload } from '@/types/property'
import { toast } from '@/utils/toast'
import { customConfirm } from '@/utils/confirm'

const UNIT_TYPE_KEYS = [
  'whole_property', 'apartment', 'studio', 'office', 'retail', 'warehouse', 'parking', 'storage',
] as const

const BEDROOM_MAX = 9
const BATHROOM_MAX = 8

const props = defineProps<{
  open: boolean
  propertyId: string
  propertyTitle?: string
}>()

const emit = defineEmits<{
  'update:open': [value: boolean]
  saved: []
}>()

const { t } = useTranslation()

const units = ref<Unit[]>([])
const isLoading = ref(false)
const showUnitForm = ref(false)
const showBulkForm = ref(false)
const editingUnit = ref<Unit | null>(null)
const isSaving = ref(false)
const isBulkSaving = ref(false)
const bulkCount = ref(5)
const bulkType = ref('apartment')
const bulkStart = ref(1)
const unitSearchQuery = ref('')
const statusMenuUnitId = ref<string | null>(null)
/** Inline edit state: unit id -> { unit_number?, bedrooms?, bathrooms? } */
const inlineEdits = ref<Record<string, { unit_number?: string; bedrooms?: number; bathrooms?: number }>>({})

const UNIT_TYPE_FALLBACKS: Record<string, string> = {
  whole_property: 'Whole property',
  apartment: 'Apartment',
  studio: 'Studio',
  office: 'Office',
  retail: 'Retail',
  warehouse: 'Warehouse',
  parking: 'Parking',
  storage: 'Storage',
}

const unitTypesOptions = computed(() =>
  UNIT_TYPE_KEYS.map((key) => ({
    value: key,
    label: t(`features.properties.unitTypes.${key}`, UNIT_TYPE_FALLBACKS[key] ?? key),
  })),
)

const filteredUnits = computed(() => {
  const q = unitSearchQuery.value.trim().toLowerCase()
  if (!q) return units.value
  return units.value.filter((u) => u.unit_number?.toLowerCase().includes(q))
})

const hasDirtyEdits = computed(() => Object.keys(inlineEdits.value).length > 0)

function getDisplayUnitNumber(unit: Unit) {
  return inlineEdits.value[unit.id]?.unit_number ?? unit.unit_number ?? ''
}

function getDisplayBedrooms(unit: Unit) {
  const v = inlineEdits.value[unit.id]?.bedrooms
  return v !== undefined ? v : (unit.bedrooms ?? 0)
}

function getDisplayBathrooms(unit: Unit) {
  const v = inlineEdits.value[unit.id]?.bathrooms
  return v !== undefined ? v : (unit.bathrooms ?? 0)
}

function setInlineUnitNumber(unit: Unit, value: string) {
  if (!inlineEdits.value[unit.id]) inlineEdits.value[unit.id] = {}
  inlineEdits.value[unit.id]!.unit_number = value
}

function setInlineBedrooms(unit: Unit, value: number) {
  const n = Math.max(0, Math.min(BEDROOM_MAX, value))
  if (!inlineEdits.value[unit.id]) inlineEdits.value[unit.id] = {}
  inlineEdits.value[unit.id]!.bedrooms = n
}

function setInlineBathrooms(unit: Unit, value: number) {
  const n = Math.max(0, Math.min(BATHROOM_MAX, value))
  if (!inlineEdits.value[unit.id]) inlineEdits.value[unit.id] = {}
  inlineEdits.value[unit.id]!.bathrooms = n
}

async function saveInlineEdits() {
  const ids = Object.keys(inlineEdits.value)
  if (ids.length === 0) return
  for (const id of ids) {
    const patch = inlineEdits.value[id]
    if (!patch) continue
    try {
      const payload: UpdateUnitInput = {}
      if (patch.unit_number !== undefined) payload.unit_number = patch.unit_number.trim() || undefined
      if (patch.bedrooms !== undefined) payload.bedrooms = patch.bedrooms
      if (patch.bathrooms !== undefined) payload.bathrooms = patch.bathrooms
      if (Object.keys(payload).length) await propertyApi.updateUnit(id, payload)
    } catch (error: unknown) {
      toast.error(getApiErrorMessage(error, 'common.errors.saveFailed', 'Save failed'))
      return
    }
  }
  inlineEdits.value = {}
  await fetchUnits()
  emit('saved')
  toast.success(t('features.properties.manageUnits.updated', 'Unit updated'))
}

const form = ref({
  unit_number: '',
  unit_type: 'apartment',
  bedrooms: 0,
  bathrooms: 0,
  market_rent_amount: '' as string | number,
  market_rent_currency: 'XOF',
})

function resetForm() {
  form.value = {
    unit_number: '',
    unit_type: 'apartment',
    bedrooms: 0,
    bathrooms: 0,
    market_rent_amount: '',
    market_rent_currency: 'XOF',
  }
  editingUnit.value = null
}

function openAdd() {
  resetForm()
  showUnitForm.value = true
}

function openBulkAdd() {
  bulkCount.value = 5
  bulkType.value = 'apartment'
  bulkStart.value = units.value.length + 1
  showBulkForm.value = true
}

function closeBulkForm() {
  showBulkForm.value = false
}

async function submitBulkAdd() {
  const count = Math.min(50, Math.max(2, Math.floor(bulkCount.value) || 0))
  const start = Math.max(1, Math.floor(bulkStart.value) || 1)
  const payload: BulkCreateUnitsPayload = {
    units: Array.from({ length: count }, (_, i) => ({
      unit_number: String(start + i),
      unit_type: bulkType.value,
      bedrooms: 0,
      bathrooms: 0,
    })),
  }
  isBulkSaving.value = true
  try {
    const result = await propertyApi.createBulkUnits(props.propertyId, payload)
    if (result.failed?.length) {
      toast.error(
        t('features.properties.manageUnits.bulkPartial', '{{ created }} created, {{ failed }} failed.', {
          created: result.created?.length ?? 0,
          failed: result.failed.length,
        }),
        { timeout: 5000 },
      )
    } else if (result.created?.length) {
      toast.success(
        t('features.properties.manageUnits.bulkCreated', '{{ count }} units added.', {
          count: result.created.length,
        }),
        { timeout: 3000 },
      )
    }
    closeBulkForm()
    await fetchUnits()
    emit('saved')
  } catch (error: unknown) {
    toast.error(getApiErrorMessage(error, 'common.errors.saveFailed', 'Save failed'))
  } finally {
    isBulkSaving.value = false
  }
}

function openEdit(unit: Unit) {
  editingUnit.value = unit
  form.value = {
    unit_number: unit.unit_number,
    unit_type: unit.unit_type || 'apartment',
    bedrooms: unit.bedrooms ?? 0,
    bathrooms: unit.bathrooms ?? 0,
    market_rent_amount: unit.market_rent?.amount ?? '',
    market_rent_currency: unit.market_rent?.currency ?? 'XOF',
  }
  showUnitForm.value = true
}

function closeForm() {
  showUnitForm.value = false
  resetForm()
}

async function fetchUnits() {
  if (!props.propertyId) return
  isLoading.value = true
  try {
    units.value = await propertyApi.getUnitsByProperty(props.propertyId)
  } catch (e) {
    console.error(e)
    units.value = []
    toast.error(t('features.properties.detail.unitsLoadError', 'Failed to load units'))
  } finally {
    isLoading.value = false
  }
}

watch(
  () => [props.open, props.propertyId] as const,
  ([open, id]) => {
    if (open && id) {
      inlineEdits.value = {}
      statusMenuUnitId.value = null
      unitSearchQuery.value = ''
      fetchUnits()
    }
  },
  { immediate: true },
)

async function submitUnit() {
  const { unit_number, unit_type, bedrooms, bathrooms, market_rent_amount, market_rent_currency } =
    form.value
  if (!unit_number?.trim()) {
    toast.error(t('features.properties.createProperty.unitNumberPlaceholder', 'Unit number is required'))
    return
  }
  isSaving.value = true
  try {
    if (editingUnit.value) {
      const payload: UpdateUnitInput = {
        unit_number: unit_number.trim(),
        unit_type,
        bedrooms,
        bathrooms,
      }
      const amount = Number(market_rent_amount)
      if (!Number.isNaN(amount) && amount > 0) {
        payload.market_rent = { amount, currency: market_rent_currency }
      }
      await propertyApi.updateUnit(editingUnit.value.id, payload)
      toast.success(t('features.properties.manageUnits.updated', 'Unit updated'))
    } else {
      const payload: CreateUnitInput = {
        unit_number: unit_number.trim(),
        unit_type,
        bedrooms,
        bathrooms,
      }
      const amount = Number(market_rent_amount)
      if (!Number.isNaN(amount) && amount > 0) {
        payload.market_rent = { amount, currency: market_rent_currency }
      }
      await propertyApi.createUnit(props.propertyId, payload)
      toast.success(t('features.properties.manageUnits.created', 'Unit added'))
    }
    closeForm()
    await fetchUnits()
    emit('saved')
  } catch (error: unknown) {
    toast.error(getApiErrorMessage(error, 'common.errors.saveFailed', 'Save failed'))
  } finally {
    isSaving.value = false
  }
}

async function removeUnit(unit: Unit) {
  const ok = await customConfirm(
    t('features.properties.manageUnits.deleteConfirm', 'Remove this unit? This cannot be undone.'),
    {
      title: t('features.properties.manageUnits.deleteTitle', 'Delete unit'),
      type: 'danger',
      confirmText: t('common.buttons.delete', 'Delete'),
    },
  )
  if (!ok) return
  try {
    await propertyApi.deleteUnit(unit.id)
    toast.success(t('features.properties.manageUnits.deleted', 'Unit removed'))
    await fetchUnits()
    emit('saved')
  } catch (error: unknown) {
    toast.error(getApiErrorMessage(error, 'common.errors.deleteFailed', 'Delete failed'))
  }
}

const canDelete = (unit: Unit) => {
  if (units.value.length <= 1) return false // Cannot delete the last unit
  const s = (unit.status || '').toLowerCase()
  return s !== 'rented' && s !== 'occupied'
}

function formatPrice(amount: number, currency: string) {
  const f = String(Math.round(amount)).replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
  return (currency === 'XOF' || currency === 'XAF') ? f + ' FCFA' : f + ' ' + currency
}

function translateStatus(status?: string) {
  if (!status) return ''
  const statusMap: Record<string, string> = {
    available: 'features.properties.status.available',
    rented: 'features.properties.status.rented',
    occupied: 'features.properties.status.rented',
    reserved: 'features.properties.status.reserved',
    maintenance: 'features.properties.status.underMaintenance',
    renovation: 'features.properties.status.underMaintenance',
  }
  const key = statusMap[status.toLowerCase()]
  return key ? t(key) : status
}

function getStatusPillClass(status?: string) {
  const s = (status || '').toLowerCase()
  if (s === 'rented' || s === 'occupied') return 'bg-primary-50 text-primary-700'
  if (s === 'available') return 'bg-primary-50 text-primary-700'
  if (s === 'reserved') return 'bg-slate-100 text-slate-600'
  if (s === 'maintenance' || s === 'renovation') return 'bg-amber-50 text-amber-700'
  return 'bg-slate-100 text-slate-600'
}

const STATUS_OPTIONS = [
  { value: 'available', labelKey: 'features.properties.status.available' },
  { value: 'reserved', labelKey: 'features.properties.status.reserved' },
  { value: 'maintenance', labelKey: 'features.properties.status.underMaintenance' },
] as const

function getStatusToggleOptions(unit: Unit) {
  const s = (unit.status || '').toLowerCase()
  if (s === 'rented' || s === 'occupied') return []
  return STATUS_OPTIONS.filter((o) => o.value !== s)
}

let statusMenuCloseHandler: (() => void) | null = null

watch(statusMenuUnitId, (id) => {
  if (statusMenuCloseHandler) {
    document.removeEventListener('click', statusMenuCloseHandler)
    statusMenuCloseHandler = null
  }
  if (!id) return
  statusMenuCloseHandler = () => {
    statusMenuUnitId.value = null
    document.removeEventListener('click', statusMenuCloseHandler!)
    statusMenuCloseHandler = null
  }
  requestAnimationFrame(() => {
    requestAnimationFrame(() => document.addEventListener('click', statusMenuCloseHandler!))
  })
})

onUnmounted(() => {
  if (statusMenuCloseHandler) document.removeEventListener('click', statusMenuCloseHandler)
})

async function setUnitStatus(unit: Unit, newStatus: string) {
  statusMenuUnitId.value = null
  try {
    await propertyApi.updateUnitStatus(unit.id, newStatus)
    toast.success(t('features.properties.manageUnits.updated', 'Unit updated'))
    await fetchUnits()
    emit('saved')
  } catch (error: unknown) {
    toast.error(getApiErrorMessage(error, 'common.errors.saveFailed', 'Save failed'))
  }
}

function getRowActions(unit: Unit): ActionItem[] {
  return [
    {
      id: 'edit',
      label: t('common.buttons.edit', 'Edit'),
      icon: Edit,
      onClick: () => openEdit(unit),
    },
    {
      id: 'delete',
      label: t('common.buttons.delete', 'Delete'),
      icon: Trash2,
      variant: 'destructive',
      disabled: !canDelete(unit),
      onClick: () => removeUnit(unit),
    },
  ]
}

const formTitle = computed(() =>
  editingUnit.value
    ? t('features.properties.manageUnits.editUnit', 'Edit unit')
    : t('features.properties.manageUnits.addUnit', 'Add unit'),
)

const bulkAddButtonLabel = computed(() => {
  if (isBulkSaving.value) return t('common.saving', 'Saving...')
  const count = Math.min(50, Math.max(2, Math.floor(bulkCount.value) || 0))
  return t('features.properties.createProperty.addNUnits', 'Add {{count}} units', { count })
})
</script>

<template>
  <Sheet :open="open" @update:open="emit('update:open', $event)" size="half">
    <div class="flex h-full flex-col p-5">
      <!-- Header -->
      <div class="flex shrink-0 items-center justify-between border-b border-[#E2E8F0] pb-4 mb-4">
        <div>
          <h2 class="text-lg font-semibold text-[#0F172A]">
            {{ t('features.properties.manageUnits.title', 'Manage units') }}
          </h2>
          <p v-if="propertyTitle" class="text-xs text-[#64748B] truncate max-w-[240px]">
            {{ propertyTitle }}
          </p>
        </div>
        <button
          type="button"
          class="rounded-lg p-2 text-[#64748B] hover:bg-[#F1F5F9] hover:text-[#0F172A]"
          aria-label="Close"
          @click="emit('update:open', false)"
        >
          <X class="h-5 w-5" />
        </button>
      </div>

      <!-- Content: scrollable table + search -->
      <div class="flex flex-1 flex-col min-h-0">
        <div v-if="isLoading" class="flex flex-1 items-center justify-center py-12">
          <div class="h-8 w-8 animate-spin rounded-full border-2 border-[#E2E8F0] border-t-primary"></div>
        </div>
        <template v-else>
          <!-- Empty state: large illustration + CTA -->
          <div
            v-if="units.length === 0"
            class="flex flex-1 flex-col items-center justify-center px-4 py-12 text-center"
          >
            <div class="rounded-2xl bg-[#F1F5F9] p-8 mb-4">
              <Layers class="h-16 w-16 text-[#94A3B8]" />
            </div>
            <p class="text-base font-semibold text-[#0F172A] mb-1">
              {{ t('features.properties.detail.noUnits', 'No units yet') }}
            </p>
            <p class="text-sm text-[#64748B] mb-6 max-w-[280px]">
              {{ t('features.properties.detail.noUnitsHint', 'Add units here to assign them to leases—no need to go to the edit page.') }}
            </p>
            <Button type="button" size="default" @click="openAdd">
              <Plus class="h-4 w-4 mr-2" />
              {{ t('features.properties.manageUnits.addFirstUnit', "Let's add your first unit") }}
            </Button>
          </div>

          <!-- Table: search + sticky header + inline edit -->
          <template v-else>
            <div class="shrink-0 border-b border-[#E2E8F0] pb-4 mb-4">
              <div class="flex items-center gap-2">
                <div class="relative flex-1 max-w-[220px]">
                  <input
                    v-model="unitSearchQuery"
                    type="search"
                    :placeholder="t('features.properties.manageUnits.searchPlaceholder', 'Search by unit number…')"
                    class="w-full rounded-lg border border-[#E2E8F0] bg-[#F8FAFC] py-2 pl-9 pr-3 text-sm placeholder:text-[#94A3B8] focus:border-primary focus:outline-none focus:ring-2 focus:ring-primary/20"
                  />
                </div>
                <span class="text-sm text-[#64748B] tabular-nums">
                  {{ filteredUnits.length }} {{ filteredUnits.length === 1 ? t('features.properties.manageUnits.unit', 'unit') : t('features.properties.manageUnits.units', 'units') }}
                </span>
              </div>
            </div>

            <div class="flex-1 overflow-auto min-h-0">
              <table class="w-full text-sm border-collapse">
                <thead class="sticky top-0 z-10 bg-[#F8FAFC] border-b border-[#E2E8F0] shadow-[0_1px_0_0_#E2E8F0]">
                  <tr>
                    <th class="px-3 py-2.5 text-left font-semibold text-[#64748B]">
                      {{ t('features.properties.createProperty.unitNumber', 'Unit number') }}
                    </th>
                    <th class="px-3 py-2.5 text-left font-semibold text-[#64748B]">
                      {{ t('features.properties.createProperty.unitType', 'Type') }}
                    </th>
                    <th class="px-3 py-2.5 text-left font-semibold text-[#64748B]">{{ t('common.status') }}</th>
                    <th class="px-3 py-2.5 text-left font-semibold text-[#64748B] w-[100px]">{{ t('common.bedrooms') }}</th>
                    <th class="px-3 py-2.5 text-left font-semibold text-[#64748B] w-[90px]">{{ t('common.bathroom') }}</th>
                    <th class="px-3 py-2.5 text-left font-semibold text-[#64748B]">
                      {{ t('features.properties.detail.marketRent', 'Market rent') }}
                    </th>
                    <th class="w-14 px-2 py-2.5 text-right font-semibold text-[#64748B]">{{ t('common.actions') }}</th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-[#F1F5F9]">
                  <tr
                    v-for="unit in filteredUnits"
                    :key="unit.id"
                    class="hover:bg-[#F8FAFC]/50 transition-colors"
                  >
                    <td class="px-3 py-1.5 align-middle">
                      <input
                        :value="getDisplayUnitNumber(unit)"
                        type="text"
                        class="w-full min-w-0 max-w-[120px] rounded border border-transparent bg-transparent px-2 py-1.5 font-mono text-sm text-[#0F172A] focus:border-[#E2E8F0] focus:bg-white focus:outline-none focus:ring-1 focus:ring-[#E2E8F0]"
                        @input="setInlineUnitNumber(unit, ($event.target as HTMLInputElement).value)"
                      />
                    </td>
                    <td class="px-3 py-2 text-[#64748B] capitalize">
                      {{ unit.unit_type ? t(`features.properties.unitTypes.${unit.unit_type}`, unit.unit_type.replace(/_/g, ' ')) : '—' }}
                    </td>
                    <td class="px-3 py-1.5 align-middle">
                      <div class="relative inline-block">
                        <button
                          v-if="getStatusToggleOptions(unit).length > 0"
                          type="button"
                          :class="[
                            'inline-flex rounded-full px-2.5 py-0.5 text-xs font-medium transition-colors',
                            getStatusPillClass(unit.status),
                          ]"
                          :aria-label="t('features.properties.manageUnits.changeStatus', 'Change status')"
                          @click.stop="statusMenuUnitId = statusMenuUnitId === unit.id ? null : unit.id"
                        >
                          {{ translateStatus(unit.status) || unit.status || '—' }}
                        </button>
                        <span
                          v-else
                          :class="[
                            'inline-flex rounded-full px-2.5 py-0.5 text-xs font-medium',
                            getStatusPillClass(unit.status),
                          ]"
                        >
                          {{ translateStatus(unit.status) || unit.status || '—' }}
                        </span>
                        <!-- Status dropdown -->
                        <div
                          v-if="statusMenuUnitId === unit.id && getStatusToggleOptions(unit).length"
                          class="absolute left-0 top-full z-20 mt-1 min-w-[140px] rounded-lg border border-[#E2E8F0] bg-white py-1 shadow-lg"
                          @click.stop
                        >
                          <button
                            v-for="opt in getStatusToggleOptions(unit)"
                            :key="opt.value"
                            type="button"
                            class="w-full px-3 py-2 text-left text-sm text-[#0F172A] hover:bg-[#F8FAFC]"
                            @click="setUnitStatus(unit, opt.value)"
                          >
                            {{ t(opt.labelKey) }}
                          </button>
                        </div>
                      </div>
                    </td>
                    <td class="px-3 py-1.5 align-middle">
                      <div class="flex items-center gap-0 rounded border border-transparent focus-within:border-[#E2E8F0] focus-within:bg-white">
                        <button
                          type="button"
                          class="flex h-8 w-8 shrink-0 items-center justify-center rounded-l text-[#64748B] hover:bg-[#F1F5F9] disabled:opacity-40"
                          :disabled="getDisplayBedrooms(unit) <= 0"
                          :aria-label="t('common.bedrooms') + ' -'"
                          @click="setInlineBedrooms(unit, getDisplayBedrooms(unit) - 1)"
                        >
                          −
                        </button>
                        <span class="flex h-8 min-w-8 items-center justify-center border-x border-[#F1F5F9] text-sm font-medium tabular-nums text-[#0F172A]">
                          {{ getDisplayBedrooms(unit) }}
                        </span>
                        <button
                          type="button"
                          class="flex h-8 w-8 shrink-0 items-center justify-center rounded-r text-[#64748B] hover:bg-[#F1F5F9] disabled:opacity-40"
                          :disabled="getDisplayBedrooms(unit) >= BEDROOM_MAX"
                          :aria-label="t('common.bedrooms') + ' +'"
                          @click="setInlineBedrooms(unit, getDisplayBedrooms(unit) + 1)"
                        >
                          +
                        </button>
                      </div>
                    </td>
                    <td class="px-3 py-1.5 align-middle">
                      <div class="flex items-center gap-0 rounded border border-transparent focus-within:border-[#E2E8F0] focus-within:bg-white">
                        <button
                          type="button"
                          class="flex h-8 w-8 shrink-0 items-center justify-center rounded-l text-[#64748B] hover:bg-[#F1F5F9] disabled:opacity-40"
                          :disabled="getDisplayBathrooms(unit) <= 0"
                          :aria-label="t('common.bathroom') + ' -'"
                          @click="setInlineBathrooms(unit, getDisplayBathrooms(unit) - 1)"
                        >
                          −
                        </button>
                        <span class="flex h-8 min-w-8 items-center justify-center border-x border-[#F1F5F9] text-sm font-medium tabular-nums text-[#0F172A]">
                          {{ getDisplayBathrooms(unit) }}
                        </span>
                        <button
                          type="button"
                          class="flex h-8 w-8 shrink-0 items-center justify-center rounded-r text-[#64748B] hover:bg-[#F1F5F9] disabled:opacity-40"
                          :disabled="getDisplayBathrooms(unit) >= BATHROOM_MAX"
                          :aria-label="t('common.bathroom') + ' +'"
                          @click="setInlineBathrooms(unit, getDisplayBathrooms(unit) + 1)"
                        >
                          +
                        </button>
                      </div>
                    </td>
                    <td class="px-3 py-2 font-mono text-sm tabular-nums text-[#0F172A]">
                      <template v-if="unit.market_rent?.amount != null">
                        {{ formatPrice(unit.market_rent.amount, unit.market_rent.currency || 'XOF') }}
                      </template>
                      <span v-else>—</span>
                    </td>
                    <td class="px-2 py-1.5 text-right align-middle">
                      <ActionsMenu :actions="getRowActions(unit)" align="right" />
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </template>
        </template>

        <!-- Sticky footer: Save Changes + Bulk add + Add unit (when units exist) -->
        <div
          v-if="!isLoading && units.length > 0"
          class="shrink-0 border-t border-[#E2E8F0] bg-[#F8FAFC] pt-4 mt-4 flex flex-wrap items-center justify-between gap-3"
        >
          <div class="flex items-center gap-2">
            <Button
              v-if="hasDirtyEdits"
              type="button"
              size="sm"
              @click="saveInlineEdits"
            >
              {{ t('features.properties.manageUnits.saveChanges', 'Save changes') }}
            </Button>
          </div>
          <div class="flex items-center gap-2">
            <Button type="button" size="sm" variant="outline" @click="openBulkAdd">
              <Layers class="h-4 w-4" />
              {{ t('features.properties.createProperty.bulkAddUnits', 'Bulk add units') }}
            </Button>
            <Button type="button" size="sm" @click="openAdd">
              <Plus class="h-4 w-4" />
              {{ t('features.properties.createProperty.addUnit', 'Add unit') }}
            </Button>
          </div>
        </div>
      </div>
    </div>
  </Sheet>

  <!-- Add/Edit Unit Dialog -->
  <Dialog :open="showUnitForm" @update:open="(v: boolean) => { showUnitForm = v; if (!v) resetForm() }">
    <DialogContent class="sm:max-w-md">
      <DialogHeader>
        <DialogTitle>{{ formTitle }}</DialogTitle>
        <DialogDescription>
          {{ t('features.properties.createProperty.unitsDescription', 'Add rentable units so you can assign a specific unit when creating a lease.') }}
        </DialogDescription>
      </DialogHeader>
      <form class="space-y-4" @submit.prevent="submitUnit">
        <div>
          <label class="mb-1 block text-sm font-medium text-[#0F172A]">
            {{ t('features.properties.createProperty.unitNumber', 'Unit number') }} *
          </label>
          <input
            v-model="form.unit_number"
            type="text"
            class="w-full rounded-lg border border-[#E2E8F0] px-3 py-2 text-sm focus:border-primary focus:ring-2 focus:ring-primary/20"
            :placeholder="t('features.properties.createProperty.unitNumberPlaceholder', 'e.g. 1, A101')"
          />
        </div>
        <div>
          <label class="mb-1 block text-sm font-medium text-[#0F172A]">
            {{ t('features.properties.createProperty.unitType', 'Type') }}
          </label>
          <SearchableSelect
            v-model="form.unit_type"
            :options="unitTypesOptions"
            :placeholder="t('features.properties.createProperty.unitTypePlaceholder', 'Select type')"
            :search-placeholder="t('common.search', 'Search...')"
            class="h-10"
          />
        </div>
        <div class="grid grid-cols-2 gap-4">
          <div>
            <label class="mb-1 block text-sm font-medium text-[#0F172A]">{{ t('common.bedrooms') }}</label>
            <div class="flex rounded-lg border border-[#E2E8F0] overflow-hidden">
              <button
                type="button"
                class="flex h-10 w-10 items-center justify-center bg-[#F8FAFC] text-[#64748B] hover:bg-[#E2E8F0] disabled:opacity-50"
                :disabled="form.bedrooms <= 0"
                @click="form.bedrooms = Math.max(0, form.bedrooms - 1)"
              >
                −
              </button>
              <span class="flex h-10 min-w-10 items-center justify-center border-x border-[#E2E8F0] text-sm font-medium">
                {{ form.bedrooms }}
              </span>
              <button
                type="button"
                class="flex h-10 w-10 items-center justify-center bg-[#F8FAFC] text-[#64748B] hover:bg-[#E2E8F0] disabled:opacity-50"
                :disabled="form.bedrooms >= BEDROOM_MAX"
                @click="form.bedrooms = Math.min(BEDROOM_MAX, form.bedrooms + 1)"
              >
                +
              </button>
            </div>
          </div>
          <div>
            <label class="mb-1 block text-sm font-medium text-[#0F172A]">{{ t('common.bathroom') }}</label>
            <div class="flex rounded-lg border border-[#E2E8F0] overflow-hidden">
              <button
                type="button"
                class="flex h-10 w-10 items-center justify-center bg-[#F8FAFC] text-[#64748B] hover:bg-[#E2E8F0] disabled:opacity-50"
                :disabled="form.bathrooms <= 0"
                @click="form.bathrooms = Math.max(0, form.bathrooms - 1)"
              >
                −
              </button>
              <span class="flex h-10 min-w-10 items-center justify-center border-x border-[#E2E8F0] text-sm font-medium">
                {{ form.bathrooms }}
              </span>
              <button
                type="button"
                class="flex h-10 w-10 items-center justify-center bg-[#F8FAFC] text-[#64748B] hover:bg-[#E2E8F0] disabled:opacity-50"
                :disabled="form.bathrooms >= BATHROOM_MAX"
                @click="form.bathrooms = Math.min(BATHROOM_MAX, form.bathrooms + 1)"
              >
                +
              </button>
            </div>
          </div>
        </div>
        <div class="grid grid-cols-2 gap-4">
          <div>
            <label class="mb-1 block text-sm font-medium text-[#0F172A]">
              {{ t('features.properties.detail.marketRent', 'Market rent') }} ({{ t('common.optional', 'optional') }})
            </label>
            <input
              v-model="form.market_rent_amount"
              type="number"
              min="0"
              step="1"
              class="w-full rounded-lg border border-[#E2E8F0] px-3 py-2 text-sm focus:border-primary focus:ring-2 focus:ring-primary/20"
              :placeholder="t('common.amount', 'Amount')"
            />
          </div>
          <div>
            <label class="mb-1 block text-sm font-medium text-[#0F172A]">{{ t('common.currency') }}</label>
            <select
              v-model="form.market_rent_currency"
              class="w-full rounded-lg border border-[#E2E8F0] px-3 py-2 text-sm focus:border-primary focus:ring-2 focus:ring-primary/20"
            >
              <option value="XOF">XOF</option>
              <option value="USD">USD</option>
              <option value="EUR">EUR</option>
            </select>
          </div>
        </div>
        <DialogFooter class="gap-2 sm:gap-0">
          <Button type="button" variant="ghost" @click="closeForm">
            {{ t('common.buttons.cancel') }}
          </Button>
          <Button type="submit" :disabled="isSaving">
            {{ isSaving ? t('common.saving', 'Saving...') : (editingUnit ? t('common.buttons.save') : t('features.properties.manageUnits.addUnit', 'Add unit')) }}
          </Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>

  <!-- Bulk add units dialog -->
  <Dialog :open="showBulkForm" @update:open="(v: boolean) => { if (!v) closeBulkForm() }">
    <DialogContent class="sm:max-w-md">
      <DialogHeader>
        <DialogTitle>{{ t('features.properties.createProperty.bulkAddUnits', 'Bulk add units') }}</DialogTitle>
        <DialogDescription>
          {{ t('features.properties.createProperty.bulkAddDescription', 'Add many identical units at once (e.g. 20 studios). They will be numbered sequentially.') }}
        </DialogDescription>
      </DialogHeader>
      <form class="space-y-4" @submit.prevent="submitBulkAdd">
        <div>
          <label class="mb-1 block text-sm font-medium text-[#0F172A]">
            {{ t('features.properties.createProperty.howManyUnits', 'How many units?') }}
          </label>
          <input
            v-model.number="bulkCount"
            type="number"
            min="2"
            max="50"
            class="w-full rounded-lg border border-[#E2E8F0] px-3 py-2 text-sm focus:border-primary focus:ring-2 focus:ring-primary/20"
          />
        </div>
        <div>
          <label class="mb-1 block text-sm font-medium text-[#0F172A]">
            {{ t('features.properties.manageUnits.startingNumber', 'Starting number') }}
          </label>
          <input
            v-model.number="bulkStart"
            type="number"
            min="1"
            class="w-full rounded-lg border border-[#E2E8F0] px-3 py-2 text-sm focus:border-primary focus:ring-2 focus:ring-primary/20"
            :placeholder="String(units.length + 1)"
          />
          <p class="mt-1 text-xs text-[#64748B]">
            {{ t('features.properties.manageUnits.startingNumberHint', 'Units will be numbered from this (e.g. 1 → 1,2,3… or 101 → 101,102,103…).') }}
          </p>
        </div>
        <div>
          <label class="mb-1 block text-sm font-medium text-[#0F172A]">
            {{ t('features.properties.createProperty.sameTypeForAll', 'Same type for all?') }}
          </label>
          <SearchableSelect
            v-model="bulkType"
            :options="unitTypesOptions"
            :placeholder="t('features.properties.createProperty.unitTypePlaceholder', 'Select type')"
            :search-placeholder="t('common.search', 'Search...')"
            class="h-10"
          />
        </div>
        <DialogFooter class="gap-2 sm:gap-0">
          <Button type="button" variant="ghost" @click="closeBulkForm">
            {{ t('common.buttons.cancel') }}
          </Button>
          <Button type="submit" :disabled="isBulkSaving">
            {{ bulkAddButtonLabel }}
          </Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
</template>
