<template>
  <div class="p-6 engagement-form">
    <!-- Header -->
    <div class="mb-6 flex items-center gap-4">
      <button
        type="button"
        class="p-2 rounded-lg hover:bg-gray-100 focus:outline-none focus:ring-2 focus:ring-primary-500"
        :aria-label="t('common.back')"
        @click="goBack"
      >
        <ArrowLeftIcon class="h-6 w-6 text-gray-600" aria-hidden="true" />
      </button>
      <div>
        <h1 class="text-2xl font-bold text-gray-900">
          {{ isEdit ? t('engagements.editEngagement') : t('engagements.createEngagement') }}
          <span v-if="isEdit && original?.reference" class="ml-2 text-base font-mono font-normal text-gray-500">{{ original.reference }}</span>
        </h1>
        <p class="mt-1 text-sm text-gray-500">{{ t('engagements.subtitle') }}</p>
      </div>
    </div>

    <div v-if="loadingEngagement" class="text-center py-12">
      <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600 mx-auto"></div>
      <p class="mt-4 text-gray-600">{{ t('common.loading') }}</p>
    </div>

    <div v-else-if="loadFailed" class="text-center py-12 bg-white rounded-lg border">
      <p class="text-gray-600 mb-4">{{ t('engagements.errors.fetchOneFailed') }}</p>
      <button type="button" class="btn-outline" @click="goBack">{{ t('common.back') }}</button>
    </div>

    <form v-else novalidate @submit.prevent="onSaveDraft">
      <div v-if="isClosed" class="mb-4 rounded-lg border border-gray-200 bg-gray-50 p-3 text-sm text-gray-700" role="status">
        {{ t('engagements.form.closedReadOnly') }}
      </div>

      <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
        <div class="lg:col-span-2 space-y-6">
          <!-- Property and service -->
          <section class="bg-white rounded-lg border p-5" aria-labelledby="eng-section-property">
            <h2 id="eng-section-property" class="text-lg font-semibold text-gray-900 mb-4">{{ t('engagements.form.propertyAndService') }}</h2>

            <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
              <PropertyPicker
                v-model="propertyId"
                :options="propertyOptions"
                :loading="loadingProperties"
                :disabled="isEdit"
                :invalid="submitted && !propertyId"
                @select="onPropertySelect"
              />
              <div>
                <span id="eng-owner-label" class="block text-sm font-medium text-gray-700 mb-1">{{ t('engagements.owner') }}</span>
                <div
                  aria-labelledby="eng-owner-label"
                  class="flex items-center min-h-[2.5rem] px-3 py-2 bg-gray-50 border border-gray-200 rounded-md text-sm text-gray-700"
                >
                  {{ ownerName || '—' }}
                </div>
              </div>
            </div>
            <p v-if="submitted && !propertyId" class="mt-1 text-sm text-red-600" role="alert">{{ t('engagements.form.propertyRequired') }}</p>

            <fieldset class="mt-4" :disabled="isEdit || isClosed">
              <legend class="block text-sm font-medium text-gray-700 mb-1">{{ t('engagements.form.service') }} <span aria-hidden="true">*</span></legend>
              <div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
                <label
                  v-for="kind in services"
                  :key="kind"
                  class="flex items-center gap-2 rounded-lg border px-3 py-3 text-sm focus-within:ring-2 focus-within:ring-primary-500"
                  :class="[
                    service === kind ? 'border-primary-500 bg-primary-50 text-primary-900' : 'border-gray-200 bg-white text-gray-700',
                    isEdit ? 'cursor-default' : 'cursor-pointer hover:bg-gray-50'
                  ]"
                >
                  <input v-model="service" type="radio" name="engagement-service" :value="kind" class="text-primary-600 focus:ring-primary-500" />
                  <component :is="serviceIcons[kind]" class="h-5 w-5 text-gray-500" aria-hidden="true" />
                  <span>{{ t(`engagements.types.${kind}`) }}</span>
                </label>
              </div>
            </fieldset>

            <div class="grid grid-cols-1 md:grid-cols-2 gap-4 mt-4">
              <div>
                <label for="eng-start-date" class="block text-sm font-medium text-gray-700 mb-1">
                  {{ t('engagements.form.effectiveDate') }} <span aria-hidden="true">*</span>
                </label>
                <input
                  id="eng-start-date"
                  v-model="startDate"
                  type="date"
                  :disabled="isClosed"
                  :aria-invalid="(submitted && !startDate) || undefined"
                  class="w-full rounded-md border-gray-300 shadow-sm focus:ring-primary-500 focus:border-primary-500"
                />
                <p v-if="submitted && !startDate" class="mt-1 text-sm text-red-600" role="alert">{{ t('engagements.apiErrors.engagement_start_date_required') }}</p>
              </div>
              <div>
                <label for="eng-end-mode" class="block text-sm font-medium text-gray-700 mb-1">{{ t('engagements.endDate') }}</label>
                <div class="flex flex-wrap gap-2">
                  <select
                    id="eng-end-mode"
                    v-model="endMode"
                    :disabled="isClosed"
                    class="rounded-md border-gray-300 shadow-sm focus:ring-primary-500 focus:border-primary-500"
                  >
                    <option value="open">{{ t('engagements.openEnded') }}</option>
                    <option value="date">{{ t('engagements.form.endOnDate') }}</option>
                  </select>
                  <input
                    v-if="endMode === 'date'"
                    v-model="endDate"
                    type="date"
                    :aria-label="t('engagements.endDate')"
                    :min="startDate || undefined"
                    :disabled="isClosed"
                    :aria-invalid="endDateInvalid || undefined"
                    class="rounded-md border-gray-300 shadow-sm focus:ring-primary-500 focus:border-primary-500"
                  />
                </div>
                <p v-if="submitted && endDateInvalid" class="mt-1 text-sm text-red-600" role="alert">{{ t('engagements.form.endBeforeStart') }}</p>
              </div>
            </div>
          </section>

          <!-- Agency commission -->
          <section class="bg-white rounded-lg border p-5" aria-labelledby="eng-section-commission">
            <h2 id="eng-section-commission" class="text-lg font-semibold text-gray-900 mb-4">{{ t('engagements.form.agencyCommission') }}</h2>
            <CommissionEditor
              v-model="commission"
              :service="service"
              :errors="visibleCommissionErrors"
              :leases="sampleLeases"
              :sample-default="sampleDefault"
              :disabled="isClosed"
            />

            <!-- Edit: commission change on a running engagement applies from a date -->
            <div
              v-if="isEdit && commissionChanged && ['active', 'paused'].includes(original?.status || '')"
              class="mt-4 rounded-md border border-amber-200 bg-amber-50 p-3"
              data-testid="commission-effective-from-block"
            >
              <label for="commission_effective_from" class="block text-sm font-medium text-gray-700 mb-1">
                {{ t('engagements.form.applyFrom') }}
              </label>
              <input
                id="commission_effective_from"
                v-model="effectiveFrom"
                data-testid="commission-effective-from"
                type="date"
                class="w-full sm:w-56 rounded-md border-gray-300 shadow-sm focus:ring-primary-500 focus:border-primary-500"
              />
              <p class="mt-2 text-xs text-gray-600">{{ t('engagements.form.applyFromHint') }}</p>
            </div>

            <div class="mt-5">
              <label for="eng-notes" class="block text-sm font-medium text-gray-700 mb-1">{{ t('engagements.notes') }}</label>
              <textarea
                id="eng-notes"
                v-model="notes"
                rows="2"
                :disabled="isClosed"
                :placeholder="t('engagements.notesPlaceholder')"
                class="w-full rounded-md border-gray-300 shadow-sm focus:ring-primary-500 focus:border-primary-500"
              ></textarea>
            </div>
          </section>

          <!-- Unit market rents (rental engagements on multi-unit properties) -->
          <section v-if="showUnitRents" class="bg-white rounded-lg border p-5" aria-labelledby="eng-section-units" data-testid="unit-rents">
            <h2 id="eng-section-units" class="text-lg font-semibold text-gray-900 mb-1">{{ t('engagements.unitRents.title') }}</h2>
            <p class="text-sm text-gray-500 mb-3">{{ t('engagements.unitRents.description') }}</p>
            <div class="overflow-x-auto rounded-lg border border-gray-200">
              <table class="min-w-full divide-y divide-gray-200 text-sm">
                <thead class="bg-gray-50 text-xs uppercase text-gray-500">
                  <tr>
                    <th scope="col" class="px-3 py-2 text-left font-medium">{{ t('engagements.unitRents.unit') }}</th>
                    <th scope="col" class="px-3 py-2 text-left font-medium">{{ t('engagements.unitRents.type') }}</th>
                    <th scope="col" class="px-3 py-2 text-left font-medium">{{ t('engagements.unitRents.details') }}</th>
                    <th scope="col" class="px-3 py-2 text-left font-medium">{{ t('engagements.unitRents.monthlyRent') }}</th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-gray-100 bg-white">
                  <tr v-for="unit in propertyUnits" :key="unit.id">
                    <td class="px-3 py-2 font-medium text-gray-900">{{ unit.unitNumber }}</td>
                    <td class="px-3 py-2 text-gray-600">{{ formatUnitType(unit.unitType) }}</td>
                    <td class="px-3 py-2 text-gray-500">
                      <span v-if="unit.bedrooms">{{ unit.bedrooms }} {{ t('engagements.unitRents.bed') }}</span>
                      <span v-if="unit.bedrooms && unit.area"> · </span>
                      <span v-if="unit.area">{{ unit.area }} m²</span>
                    </td>
                    <td class="px-3 py-2">
                      <div class="flex items-center gap-2">
                        <label :for="`unit-rent-${unit.id}`" class="sr-only">{{ t('engagements.unitRents.monthlyRent') }} {{ unit.unitNumber }}</label>
                        <input
                          :id="`unit-rent-${unit.id}`"
                          type="number"
                          min="0"
                          step="1000"
                          :value="getUnitRent(unit.id)"
                          :disabled="isClosed"
                          class="w-32 rounded-md border-gray-300 shadow-sm focus:ring-primary-500 focus:border-primary-500 text-sm"
                          placeholder="0"
                          @input="setUnitRent(unit.id, Number(($event.target as HTMLInputElement).value))"
                        />
                        <span class="text-gray-500">{{ currency }}</span>
                      </div>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </section>
          <p v-else-if="isLoadingUnits && service === 'rental'" class="text-sm text-gray-500" role="status">{{ t('engagements.unitRents.loading') }}</p>
        </div>

        <!-- Existing engagements -->
        <aside class="space-y-4" aria-labelledby="eng-section-existing">
          <section class="bg-white rounded-lg border p-5">
            <h2 id="eng-section-existing" class="text-lg font-semibold text-gray-900 mb-4">{{ t('engagements.form.existingEngagements') }}</h2>

            <p v-if="!propertyId" class="text-sm text-gray-500">{{ t('engagements.form.pickPropertyFirst') }}</p>
            <p v-else-if="loadingContext" class="text-sm text-gray-500">{{ t('common.loading') }}</p>
            <p v-else-if="siblings.length === 0" class="text-sm text-gray-500">{{ t('engagements.form.noExisting') }}</p>
            <ul v-else class="space-y-3">
              <li
                v-for="e in siblings"
                :key="e.id"
                class="rounded-lg border border-gray-200 p-3"
                :class="{ 'ring-2 ring-primary-200': e.id === engagementId }"
              >
                <div class="flex items-start justify-between gap-2">
                  <div class="min-w-0">
                    <p class="text-sm font-medium text-gray-900">
                      {{ t(`engagements.types.${e.engagement_type}`) }}
                      <span v-if="e.reference" class="font-mono text-gray-500">· {{ e.reference }}</span>
                    </p>
                    <p class="text-xs text-gray-500 mt-0.5">{{ periodText(e) }}</p>
                    <p class="text-xs text-gray-600 mt-0.5">{{ commissionSummary(e) }}</p>
                  </div>
                  <EngagementStatusBadge :status="e.status" />
                </div>
                <p
                  v-if="leaseOverrides > 0 && e.engagement_type === 'rental' && e.status === 'active'"
                  class="mt-2 rounded bg-amber-50 border border-amber-200 px-2 py-1.5 text-xs text-amber-900"
                >
                  {{ t('engagements.form.leaseOverrides', { count: leaseOverrides }, leaseOverrides) }}
                </p>
              </li>
            </ul>

            <router-link
              v-if="propertyId"
              :to="{ name: 'properties-detail', params: { id: propertyId } }"
              class="mt-4 inline-flex items-center gap-1 text-sm font-medium text-primary-600 hover:text-primary-700"
            >
              <ArrowTopRightOnSquareIcon class="h-4 w-4" aria-hidden="true" />
              {{ t('engagements.form.viewPropertyHistory') }}
            </router-link>
          </section>
        </aside>
      </div>

      <!-- Handover notice -->
      <ActivationNotice
        v-if="!isClosed && canActivate"
        :decision="flow.decision.value"
        :confirming="flow.confirming.value"
        :busy="saving"
        @confirm="onActivate"
        @cancel="flow.reset()"
      />

      <!-- Footer -->
      <div class="mt-6 flex flex-wrap items-center justify-end gap-3 border-t pt-4">
        <button
          v-if="isEdit && original?.status === 'scheduled'"
          type="button"
          class="btn-outline mr-auto"
          :disabled="saving"
          data-testid="unschedule"
          @click="onUnschedule"
        >
          {{ t('engagements.actions.unschedule') }}
        </button>
        <button type="button" class="btn-outline" :disabled="saving" @click="goBack">{{ t('engagements.form.cancel') }}</button>
        <button v-if="!isClosed" type="submit" class="btn-outline" :disabled="saving" data-testid="save">
          {{ isEdit && original?.status !== 'draft' ? t('engagements.form.save') : t('engagements.form.saveDraft') }}
        </button>
        <button
          v-if="!isClosed && canActivate && !flow.confirming.value"
          type="button"
          class="btn-primary"
          :disabled="saving"
          data-testid="activate"
          @click="onActivate"
        >
          <span v-if="saving" class="inline-block animate-spin h-4 w-4 border-2 border-white border-t-transparent rounded-full mr-2" aria-hidden="true"></span>
          {{ t(flow.primaryLabelKey.value) }}
        </button>
      </div>
    </form>
  </div>
</template>

<script setup lang="ts">
import { titledPartyName } from '@/utils/partyName'
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { fetchAllPages } from '@/utils/fetchAllPages'
import { useRoute, useRouter } from 'vue-router'
import { storeToRefs } from 'pinia'
import {
  ArrowLeftIcon,
  ArrowTopRightOnSquareIcon,
  BuildingLibraryIcon,
  HomeIcon,
  TagIcon
} from '@heroicons/vue/24/outline'
import PropertyPicker, { type PropertyOption } from './PropertyPicker.vue'
import CommissionEditor, { type SampleLease } from './CommissionEditor.vue'
import ActivationNotice from './ActivationNotice.vue'
import EngagementStatusBadge from './EngagementStatusBadge.vue'
import { useEngagement } from '../composables/useEngagement'
import { useActivationFlow } from '../composables/useActivationFlow'
import { useEngagementStore } from '@/stores/engagementStore'
import { engagementApi } from '@/services/engagementApi'
import { propertyApi } from '@/services/propertyApi'
import { ownerService } from '@/services/ownerService'
import { leaseApi } from '@/services/leaseApi'
import { unitApi } from '@/services/unitApi'
import { getDefaultCurrency } from '@/utils/currency'
import type { Unit } from '@/types/property'
import { formatCalendarDate, toRFC3339 } from '@/utils/date'
import { todayInputValue } from '@/features/commissions/commissionDisplay'
import {
  allowedCommissionTypes,
  commissionFormFromEngagement,
  commissionTermsFromForm,
  defaultSampleAmount,
  emptyCommissionForm,
  toDay,
  validateCommission,
  type CommissionFormState
} from '../engagementCommission'
import type { CreateEngagementRequest, Engagement, EngagementType, UpdateEngagementRequest } from '@/types/engagement'

const props = defineProps<{ engagementId?: string }>()

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const store = useEngagementStore()
const { currentEngagement } = storeToRefs(store)
const { createEngagement, updateEngagement, activateEngagement, unscheduleEngagement, fetchEngagement, commissionSummary } = useEngagement()

const isEdit = computed(() => !!props.engagementId)
const currency = getDefaultCurrency()
const services: EngagementType[] = ['rental', 'sales', 'tax']
const serviceIcons = { rental: HomeIcon, sales: TagIcon, tax: BuildingLibraryIcon }

// ---- form state ------------------------------------------------------------
const original = ref<Engagement | null>(null)
const propertyId = ref('')
const ownerName = ref('')
const service = ref<EngagementType>('rental')
const startDate = ref(isEdit.value ? '' : todayInputValue())
const endMode = ref<'open' | 'date'>('open')
const endDate = ref('')
const commission = ref<CommissionFormState>(emptyCommissionForm('rental'))
const notes = ref('')
const effectiveFrom = ref(todayInputValue())
const submitted = ref(false)
const saving = ref(false)
const loadingEngagement = ref(isEdit.value)
const loadFailed = ref(false)

const isClosed = computed(() => original.value?.status === 'closed')
const hadEndDate = computed(() => !!original.value?.end_date)
const canActivate = computed(() => !isEdit.value || ['draft', 'paused'].includes(original.value?.status || ''))

// ---- property options ------------------------------------------------------
const propertyOptions = ref<PropertyOption[]>([])
const loadingProperties = ref(false)

function locationText(parts: Array<string | undefined>): string {
  return parts.filter(Boolean).join(' · ')
}

async function loadProperties() {
  loadingProperties.value = true
  try {
    const [properties, owners] = await Promise.all([
      fetchAllPages(async (page, pageSize) => {
        const r = await propertyApi.getProperties({ page, page_size: pageSize } as never)
        return { items: r.properties || [], total: r.total || 0 }
      }),
      fetchAllPages(async (page, pageSize) => {
        const r = await ownerService.getOwners({ page, page_size: pageSize } as never)
        return { items: r.owners || [], total: r.total || 0 }
      })
    ])
    const ownerMap = new Map<string, string>()
    for (const owner of owners as unknown as Array<Record<string, string>>) {
      const name = titledPartyName(owner, t)
      if (name) ownerMap.set(owner.id, name)
    }
    // ?owner_id= (from the owners list) offers only that owner's properties.
    const ownerScope = typeof route.query.owner_id === 'string' ? route.query.owner_id : ''
    propertyOptions.value = (properties as Array<Record<string, any>>)
      .filter(p => {
        const status = String(p.status || '').toLowerCase()
        return status !== 'draft' && status !== 'archived'
      })
      .filter(p => !ownerScope || (p.ownerId || p.owner_id) === ownerScope)
      .map(p => ({
        id: p.id,
        title: p.title || p.name || t('engagements.unnamedProperty'),
        subtitle: locationText([p.neighborhood, p.district || p.city]),
        ownerId: p.ownerId || p.owner_id,
        ownerName: p.ownerName || ownerMap.get(p.ownerId) || ownerMap.get(p.owner_id) || ''
      }))
  } catch {
    propertyOptions.value = []
  } finally {
    loadingProperties.value = false
  }
}

// ---- unit market rents (rental engagements) ---------------------------------
const propertyUnits = ref<Unit[]>([])
const isLoadingUnits = ref(false)
const unitRents = ref<Map<string, number>>(new Map())
const showUnitRents = computed(() => service.value === 'rental' && propertyUnits.value.length > 0)

async function loadPropertyUnits(id: string) {
  isLoadingUnits.value = true
  try {
    const response = await unitApi.getUnits(id, 1, 100)
    propertyUnits.value = response.units
    unitRents.value = new Map(response.units.map(u => [u.id, u.marketRent?.amount || 0]))
  } catch {
    propertyUnits.value = []
    unitRents.value = new Map()
  } finally {
    isLoadingUnits.value = false
  }
}

const getUnitRent = (unitId: string) => unitRents.value.get(unitId) || 0
function setUnitRent(unitId: string, amount: number) {
  const next = new Map(unitRents.value)
  next.set(unitId, amount)
  unitRents.value = next
}
const formatUnitType = (type: string) => (type ? type.charAt(0).toUpperCase() + type.slice(1).replace('_', ' ') : '')

/** Saves the market rents the user changed (same call as before: one update per changed unit). */
async function saveUnitRents() {
  if (service.value !== 'rental') return
  const changed = propertyUnits.value.filter(u => {
    const next = unitRents.value.get(u.id) || 0
    return next > 0 && next !== (u.marketRent?.amount || 0)
  })
  if (changed.length === 0) return
  try {
    await Promise.all(
      changed.map(u =>
        unitApi.updateUnit({
          id: u.id,
          propertyId: u.propertyId,
          unitNumber: u.unitNumber,
          unitType: u.unitType,
          status: u.status,
          bedrooms: u.bedrooms,
          bathrooms: u.bathrooms,
          area: u.area,
          marketRent: { amount: unitRents.value.get(u.id) || 0, currency: u.marketRent?.currency || currency }
        })
      )
    )
  } catch {
    /* the engagement itself is saved; a failed rent update is not blocking */
  }
}

// ---- property context: existing engagements, lease overrides, active leases -
const siblings = ref<Engagement[]>([])
const leaseOverrides = ref(0)
const leases = ref<SampleLease[]>([])
const loadingContext = ref(false)

async function loadContext(id: string, title?: string) {
  loadingContext.value = true
  loadPropertyUnits(id)
  siblings.value = []
  leaseOverrides.value = 0
  leases.value = []
  try {
    const [engagementsResult, leasesResult] = await Promise.allSettled([
      loadEngagementsOfProperty(id),
      leaseApi.getLeases({ propertyId: id, status: 'active', limit: 100 })
    ])
    if (engagementsResult.status === 'fulfilled') {
      siblings.value = engagementsResult.value.engagements
      leaseOverrides.value = engagementsResult.value.overrides
    }
    if (leasesResult.status === 'fulfilled') {
      leases.value = (leasesResult.value.leases || [])
        .filter(l => (l.rentAmount ?? 0) > 0)
        .map(l => ({
          id: l.id,
          label: [l.unitNumber, l.renterName || l.tenantName].filter(Boolean).join(' · ') || l.leaseNumber || l.id,
          rent: l.rentAmount
        }))
    }
  } finally {
    loadingContext.value = false
  }
}

async function loadEngagementsOfProperty(id: string): Promise<{ engagements: Engagement[]; overrides: number }> {
  const res = await engagementApi.getPropertiesWithEngagements({ property_id: id, page_size: 1 })
  const match = res.items.find(item => item.property_id === id)
  return { engagements: match?.engagements ?? [], overrides: match?.lease_overrides ?? 0 }
}

async function onPropertySelect(option: PropertyOption | null) {
  ownerName.value = option?.ownerName || ''
  if (!option) {
    propertyUnits.value = []
    unitRents.value = new Map()
    siblings.value = []
    leases.value = []
    leaseOverrides.value = 0
    return
  }
  await loadContext(option.id, option.title)
}

const sampleLeases = computed(() => (service.value === 'rental' ? leases.value : []))
const sampleDefault = computed(() =>
  defaultSampleAmount(service.value, leases.value.map(l => l.rent))
)

// ---- service switch --------------------------------------------------------
watch(service, s => {
  if (!allowedCommissionTypes(s).includes(commission.value.type)) {
    // Tax only takes a fixed yearly fee; an imported percent stays until the user switches it.
    if (!(s === 'tax' && commission.value.type === 'percent' && isEdit.value)) {
      commission.value.type = s === 'tax' ? 'fixed' : 'percent'
    }
  }
})

// ---- validation ------------------------------------------------------------
const terms = computed(() => commissionTermsFromForm(commission.value))
const commissionErrors = computed(() => validateCommission(terms.value, service.value))
const visibleCommissionErrors = computed(() => (submitted.value ? commissionErrors.value : []))
const endDateInvalid = computed(
  () => endMode.value === 'date' && (!endDate.value || (!!startDate.value && endDate.value < startDate.value))
)
const formValid = computed(
  () => !!propertyId.value && !!startDate.value && !endDateInvalid.value && commissionErrors.value.length === 0
)

const commissionChanged = computed(() => {
  if (!original.value) return false
  return JSON.stringify(terms.value) !== JSON.stringify(commissionTermsFromForm(commissionFormFromEngagement(original.value)))
})

// ---- activation flow -------------------------------------------------------
const flow = useActivationFlow({
  id: computed(() => props.engagementId),
  engagementType: service,
  startDate,
  siblings
})

// ---- helpers ---------------------------------------------------------------
function periodText(e: Engagement): string {
  const fmt = (v?: string) => formatCalendarDate(v, { format: { year: 'numeric', month: 'short', day: 'numeric' } })
  const start = e.start_date ? fmt(e.start_date) : t('engagements.noStartDate')
  return `${start} – ${e.end_date ? fmt(e.end_date) : t('engagements.openEnded')}`
}

function goBack() {
  router.back()
}

function endValue(): string | undefined {
  return endMode.value === 'date' && endDate.value ? (toRFC3339(endDate.value) as string) : undefined
}

/** On update: an open end after the engagement had one sends null, which clears it. */
function endValueForUpdate(): string | null | undefined {
  if (endMode.value === 'open') return hadEndDate.value ? null : undefined
  return endValue()
}

// ---- save / activate -------------------------------------------------------
/** Persists the form (create or update). Returns the saved engagement or null on failure. */
async function persist(): Promise<Engagement | null> {
  try {
    if (!isEdit.value) {
      const data: CreateEngagementRequest = {
        property_id: propertyId.value,
        engagement_type: service.value,
        start_date: toRFC3339(startDate.value) as string,
        end_date: endValue(),
        notes: notes.value || undefined,
        ...terms.value
      }
      return await createEngagement(data)
    }
    const data: UpdateEngagementRequest = {
      start_date: toRFC3339(startDate.value) as string,
      end_date: endValueForUpdate(),
      notes: notes.value
    }
    if (commissionChanged.value) {
      Object.assign(data, terms.value)
      if (['active', 'paused'].includes(original.value?.status || '') && effectiveFrom.value) {
        data.commission_effective_from = toRFC3339(effectiveFrom.value) as string
      }
    }
    return await updateEngagement(props.engagementId as string, data)
  } catch {
    return null // useEngagement already showed a translated message
  }
}

async function onSaveDraft() {
  submitted.value = true
  if (!formValid.value || saving.value) return
  saving.value = true
  try {
    const saved = await persist()
    if (saved) await saveUnitRents()
    if (saved) router.push({ name: 'engagements-detail', params: { id: saved.id } })
  } finally {
    saving.value = false
  }
}

async function onActivate() {
  submitted.value = true
  if (!formValid.value || saving.value) return
  if (!flow.proceed()) return
  const replace = flow.replaceActive.value
  saving.value = true
  try {
    const saved = await persist()
    if (!saved) return
    await saveUnitRents()
    try {
      await activateEngagement(saved.id, { replaceActive: replace, silentErrors: true })
    } catch (err) {
      flow.handleError(err)
      // The engagement itself was saved: continue on its edit screen so nothing is lost.
      if (!isEdit.value) router.replace({ name: 'engagements-edit', params: { id: saved.id } })
      return
    }
    router.push({ name: 'engagements-detail', params: { id: saved.id } })
  } finally {
    saving.value = false
  }
}

async function onUnschedule() {
  if (!props.engagementId || saving.value) return
  saving.value = true
  try {
    const updated = await unscheduleEngagement(props.engagementId)
    original.value = updated
  } catch {
    /* translated toast already shown */
  } finally {
    saving.value = false
  }
}

// ---- load ------------------------------------------------------------------
function applyEngagement(e: Engagement) {
  original.value = e
  propertyId.value = e.property_id
  ownerName.value = e.owner_name || ''
  service.value = e.engagement_type
  startDate.value = toDay(e.start_date)
  endDate.value = toDay(e.end_date)
  endMode.value = e.end_date ? 'date' : 'open'
  commission.value = commissionFormFromEngagement(e)
  notes.value = e.notes || ''
  propertyOptions.value = [
    {
      id: e.property_id,
      title: e.property_title || t('engagements.unnamedProperty'),
      subtitle: locationText([e.property_neighborhood, e.property_district || e.property_city]),
      ownerName: e.owner_name
    }
  ]
}

onMounted(async () => {
  if (isEdit.value) {
    try {
      const e = await fetchEngagement(props.engagementId as string)
      applyEngagement(e ?? (currentEngagement.value as Engagement))
      await loadContext(e.property_id, e.property_title)
    } catch {
      loadFailed.value = true
    } finally {
      loadingEngagement.value = false
    }
    return
  }

  await loadProperties()
  const type = route.query.type as string | undefined
  if (type && (services as string[]).includes(type)) service.value = type as EngagementType
  const preselect = (route.query.property_id || route.query.propertyId) as string | undefined
  const onlyProperty = !preselect && typeof route.query.owner_id === 'string' && propertyOptions.value.length === 1 ? propertyOptions.value[0].id : ''
  if (onlyProperty) {
    propertyId.value = onlyProperty
    const option = propertyOptions.value[0]
    ownerName.value = option.ownerName || ''
    await loadContext(option.id, option.title)
  }
  if (preselect) {
    propertyId.value = preselect
    const option = propertyOptions.value.find(o => o.id === preselect)
    if (option) {
      ownerName.value = option.ownerName || ''
      await loadContext(option.id, option.title)
    } else {
      await loadContext(preselect)
    }
  }
})

</script>
