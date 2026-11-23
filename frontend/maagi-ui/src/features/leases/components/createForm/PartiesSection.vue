<template>
  <div data-testid="section-parties">
    <!-- Prospect flow: renter + property / unit cards -->
    <div v-if="ctx.isProspect.value" class="grid gap-3 md:grid-cols-2">
      <div class="flex items-start gap-3 rounded-lg border border-slate-200 bg-white px-4 py-3">
        <span class="rounded-lg bg-blue-50 p-2 text-blue-600"><FormIcon name="user" size="h-6 w-6" /></span>
        <div class="min-w-0 text-sm">
          <span :class="cardKey">{{ t('leases.createForm.prospectRenter') }}</span>
          <p class="truncate text-[15px] font-bold text-slate-900" data-testid="prospect-name">
            {{ prospectName || '…' }}
          </p>
          <p v-if="prospectContact" class="truncate text-[12px] text-slate-600">{{ prospectContact }}</p>
        </div>
      </div>
      <div class="flex items-start gap-3 rounded-xl border border-gray-200 bg-white px-3.5 py-3">
        <span class="rounded-lg bg-blue-50 p-2 text-blue-600"><FormIcon name="home" size="h-6 w-6" /></span>
        <div class="min-w-0 flex-1 text-sm">
          <div class="flex items-start justify-between gap-2">
            <div class="min-w-0">
              <span :class="cardKey">{{ t('leases.createForm.propertyUnit') }}</span>
              <p class="flex min-w-0 text-[15px] font-bold text-slate-900" data-testid="property-name">
                <span class="truncate font-bold">{{ propertyLabel || '…' }}</span>
                <span v-if="unitId && !editingUnit" class="shrink-0 whitespace-pre">{{ ` – ${selectedUnitLabel}` }}</span>
              </p>
              <p v-if="propertyAddress" class="truncate text-[12px] text-slate-600">
                {{ propertyAddress }}
              </p>
            </div>
            <button
              v-if="unitId"
              type="button"
              class="flex shrink-0 items-center gap-1.5 rounded-md border border-slate-200 bg-white px-2.5 py-1 text-[13px] font-semibold text-slate-800 hover:bg-gray-50 focus:outline-none focus-visible:ring-2 focus-visible:ring-blue-500"
              :aria-expanded="editingUnit"
              data-testid="edit-unit"
              @click="editingUnit = !editingUnit"
            >
              <FormIcon name="pencil" size="h-3.5 w-3.5" />
              {{ t('leases.createForm.edit') }}
            </button>
          </div>
          <div v-show="!unitId || editingUnit">
            <label class="sr-only" for="cl-unit">{{ t('leases.createForm.unit') }}</label>
            <select
              id="cl-unit"
              :value="unitId"
              :disabled="loadingUnits || !propertyId"
              :class="[selectCls, 'mt-2']"
              data-testid="unit-select"
              @change="onUnit"
            >
              <option value="">{{ t('leases.createForm.unitPlaceholder') }}</option>
              <option v-for="u in unitOptions" :key="u.id" :value="u.id">{{ unitLabel(u) }}</option>
            </select>
          </div>
          <p
            v-if="propertyId && !loadingUnits && unitOptions.length === 0"
            class="mt-1 text-[11px] text-amber-700"
          >
            {{ t('leases.createForm.noUnits') }}
          </p>
        </div>
      </div>
    </div>

    <!-- Direct flow: renter picker + property / unit selects -->
    <div v-else class="space-y-4">
      <LeasePartiesForm
        :model-value="partyModel"
        @update:model-value="(v: Partial<CreateLeaseRequest>) => emit('party-update', v)"
        @valid="(v: boolean) => emit('party-valid', v)"
      />
      <div class="grid gap-3 sm:grid-cols-2">
        <div>
          <label :class="labelCls" for="cl-property">{{ t('leases.createForm.property') }}</label>
          <select
            id="cl-property"
            :value="propertyId"
            :disabled="loadingProperties"
            :class="selectCls"
            data-testid="property-select"
            @change="onProperty"
          >
            <option value="">{{ t('leases.createForm.propertyPlaceholder') }}</option>
            <option v-for="p in propertyOptions" :key="p.id" :value="p.id">
              {{ p.title || t('leases.unknownProperty') }}
            </option>
          </select>
        </div>
        <div>
          <label :class="labelCls" for="cl-unit-direct">{{ t('leases.createForm.unit') }}</label>
          <select
            id="cl-unit-direct"
            :value="unitId"
            :disabled="!propertyId || loadingUnits"
            :class="selectCls"
            data-testid="unit-select"
            @change="onUnit"
          >
            <option value="">{{ t('leases.createForm.unitPlaceholder') }}</option>
            <option v-for="u in unitOptions" :key="u.id" :value="u.id">{{ unitLabel(u) }}</option>
          </select>
          <p
            v-if="propertyId && !loadingUnits && unitOptions.length === 0"
            class="mt-1 text-[11px] text-amber-700"
          >
            {{ t('leases.createForm.noUnits') }}
          </p>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import type { CreateLeaseRequest } from '@/types/lease'
import type { Property, Unit } from '@/types/property'
import LeasePartiesForm from '../forms/LeasePartiesForm.vue'
import FormIcon from './FormIcon.vue'
import { useCreateLeaseForm } from './createLeaseFormContext'
import { labelCls, selectCls } from './formStyles'

const props = defineProps<{
  prospectName: string
  prospectContact: string
  propertyLabel: string
  propertyAddress: string
  propertyId: string
  unitId: string
  unitOptions: Unit[]
  propertyOptions: Property[]
  loadingUnits: boolean
  loadingProperties: boolean
  partyModel: Partial<CreateLeaseRequest>
}>()

const emit = defineEmits<{
  (e: 'update:propertyId', value: string): void
  (e: 'update:unitId', value: string): void
  (e: 'unit-change'): void
  (e: 'property-change'): void
  (e: 'party-update', value: Partial<CreateLeaseRequest>): void
  (e: 'party-valid', value: boolean): void
}>()

const ctx = useCreateLeaseForm()
const { t } = useI18n()
const editingUnit = ref(false)
const cardKey = 'mb-0.5 block text-[12px] font-semibold text-slate-700'

function unitLabel(u: Unit): string {
  return u.unitNumber || (u as unknown as { name?: string }).name || u.id
}
const selectedUnitLabel = computed(() => {
  const u = props.unitOptions.find((o) => o.id === props.unitId)
  return u ? unitLabel(u) : ''
})

function onUnit(event: Event) {
  emit('update:unitId', (event.target as HTMLSelectElement).value)
  emit('unit-change')
  editingUnit.value = false
}
function onProperty(event: Event) {
  emit('update:propertyId', (event.target as HTMLSelectElement).value)
  emit('property-change')
}
</script>
