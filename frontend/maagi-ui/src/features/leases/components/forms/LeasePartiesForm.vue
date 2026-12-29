<template>
  <div class="lease-parties-form">
    <div class="card p-6">
      <h2 class="text-lg font-semibold text-gray-900 mb-1">
        {{ t('leases.wizard.steps.parties.title') }}
      </h2>
      <p class="text-sm text-gray-600 mb-6">
        {{ t('leases.wizard.steps.parties.description') }}
      </p>

      <div class="space-y-6">
        <!-- Edit Mode: read-only renter name -->
        <div v-if="isEditMode">
          <label class="label">
            {{ t('leases.wizard.parties.primaryRenter') }}
            <span class="text-gray-400 text-xs font-normal ml-1">({{ t('common.readOnly') }})</span>
          </label>
          <input
            type="text"
            :value="renterName || t('common.unknown')"
            class="input bg-gray-100 cursor-not-allowed"
            disabled
            readonly
          />
          <p class="mt-1 text-sm text-gray-500">{{ t('leases.wizard.parties.renterCannotChange') }}</p>
        </div>

        <template v-else>
          <!-- Draft Mode Toggle -->
          <div class="bg-amber-50 border border-amber-200 rounded-lg p-4">
            <label class="flex items-start cursor-pointer">
              <input
                type="checkbox"
                v-model="createAsDraft"
                class="rounded border-gray-300 text-amber-600 focus:ring-amber-500 h-5 w-5 mt-0.5"
              />
              <span class="ml-3">
                <span class="text-sm font-medium text-amber-900">{{ t('leases.wizard.parties.createAsDraft') }}</span>
                <span class="block text-sm text-amber-700">{{ t('leases.wizard.parties.createAsDraftHelp') }}</span>
              </span>
            </label>
          </div>

          <!-- Party mode selector -->
          <div v-if="!createAsDraft">
            <span class="label">{{ t('leases.wizard.parties.mode.label') }}</span>
            <div class="grid grid-cols-1 sm:grid-cols-3 gap-2" role="radiogroup">
              <button
                v-for="m in partyModes"
                :key="m"
                type="button"
                role="radio"
                :aria-checked="partyMode === m"
                :data-testid="`party-mode-${m}`"
                class="text-sm font-medium rounded-lg border px-3 py-2.5 transition-colors"
                :class="partyMode === m
                  ? 'border-blue-500 bg-blue-50 text-blue-700'
                  : 'border-gray-300 text-gray-600 hover:bg-gray-50'"
                @click="setMode(m)"
              >
                {{ t(`leases.wizard.parties.mode.${m}`) }}
              </button>
            </div>
          </div>

          <!-- Mode A: existing renter -->
          <div v-if="!createAsDraft && partyMode === 'existing'">
            <label for="renterSearch" class="label">
              {{ t('leases.wizard.parties.primaryRenter') }} <span class="text-red-500">*</span>
            </label>
            <div class="relative">
              <input
                id="renterSearch"
                v-model="renterSearch"
                type="text"
                class="input"
                :class="{ 'input-error': errors.renterId }"
                :placeholder="t('leases.wizard.parties.searchRenters')"
                @focus="showRenterDropdown = true"
                @input="searchRenters"
              />
              <div v-if="isLoadingRenters" class="absolute right-3 top-1/2 -translate-y-1/2">
                <div class="animate-spin h-4 w-4 border-2 border-blue-500 border-t-transparent rounded-full"></div>
              </div>

              <div
                v-if="selectedRenter"
                class="mt-2 flex items-center justify-between p-3 bg-blue-50 border border-blue-200 rounded-lg"
              >
                <div>
                  <p class="font-medium text-gray-900">{{ renterLabel(selectedRenter) }}</p>
                  <p class="text-sm text-gray-600">{{ selectedRenter.email }}</p>
                </div>
                <button type="button" @click="clearRenter" class="text-red-600 hover:text-red-800">
                  <XMarkIcon class="h-5 w-5" />
                </button>
              </div>

              <div
                v-if="showRenterDropdown && !selectedRenter && (renters.length > 0 || renterSearch.length > 0)"
                class="absolute z-10 mt-1 w-full max-w-lg bg-white rounded-md shadow-lg border border-gray-200 max-h-60 overflow-auto"
              >
                <ul class="py-1">
                  <li
                    v-for="renter in filteredRenters"
                    :key="renter.id"
                    @click="selectRenter(renter)"
                    class="px-4 py-2 hover:bg-gray-100 cursor-pointer"
                  >
                    <p class="font-medium text-gray-900">{{ renterLabel(renter) }}</p>
                    <p class="text-sm text-gray-500">{{ renter.email }}</p>
                  </li>
                  <li v-if="filteredRenters.length === 0" class="px-4 py-2 text-gray-500">
                    {{ t('leases.wizard.parties.noRentersFound') }}
                  </li>
                </ul>
              </div>
            </div>
            <p v-if="errors.renterId" class="mt-1 text-sm text-red-600">{{ errors.renterId }}</p>
          </div>

          <!-- Mode B: new renter inline -->
          <div v-if="!createAsDraft && partyMode === 'new'" class="space-y-4" data-testid="new-renter-form">
            <div>
              <label class="label">{{ t('party_categories.label') }} <span class="text-red-500">*</span></label>
              <PartyCategorySelect
                v-model="newRenter.renterType"
                role="renter"
                data-testid="new-renter-category"
              />
            </div>

            <div v-if="isNaturalPersonCategory(newRenter.renterType)" class="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <div class="flex gap-4">
                <div class="w-32 shrink-0">
                  <label for="new-renter-salutation" class="label">{{ t('salutation.label') }}</label>
                  <SalutationSelect id="new-renter-salutation" v-model="newRenter.salutation" class="input" data-testid="new-renter-salutation" />
                </div>
                <div class="min-w-0 flex-1">
                  <label class="label">{{ t('leases.wizard.parties.firstName') }} <span class="text-red-500">*</span></label>
                  <input v-model="newRenter.firstName" type="text" class="input" />
                </div>
              </div>
              <div>
                <label class="label">{{ t('leases.wizard.parties.lastName') }} <span class="text-red-500">*</span></label>
                <input v-model="newRenter.lastName" type="text" class="input" />
              </div>
            </div>

            <div v-else class="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <div class="sm:col-span-2">
                <label class="label">{{ t('leases.wizard.parties.companyName') }} <span class="text-red-500">*</span></label>
                <input v-model="newRenter.companyName" type="text" class="input" />
              </div>
              <div>
                <label class="label">{{ t('leases.wizard.parties.registrationNumber') }}</label>
                <input v-model="newRenter.registrationNumber" type="text" class="input" />
              </div>
              <LegalFormSelect
                id="new-renter-legal-form"
                v-model="newRenter.legalForm"
                data-testid="renter-legal-form"
              />
              <div class="sm:col-span-2 flex gap-4">
                <div class="w-32 shrink-0">
                  <label for="new-renter-contact-salutation" class="label">{{ t('salutation.label') }}</label>
                  <SalutationSelect id="new-renter-contact-salutation" v-model="newRenter.salutation" class="input" data-testid="new-renter-contact-salutation" />
                </div>
                <div class="flex-1">
                  <label class="label">{{ t('leases.wizard.parties.contactPersonName') }}</label>
                  <input v-model="newRenter.contactPersonName" type="text" class="input" />
                </div>
              </div>
            </div>

            <div v-if="newRenterHasTaxNumber" class="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <TaxNumberInput id="new-renter-tax-number" v-model="newRenter.taxNumber" testid="renter-tax-number" />
            </div>

            <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <div>
                <label class="label">{{ t('leases.wizard.parties.email') }} <span class="text-red-500">*</span></label>
                <input v-model="newRenter.email" type="email" class="input" />
              </div>
              <div>
                <label for="new-renter-phone" class="label">{{ t('leases.wizard.parties.phone') }} <span class="text-red-500">*</span></label>
                <PhoneInput id="new-renter-phone" v-model="newRenter.phone" required @update:valid="newRenterPhoneValid = $event" />
              </div>
            </div>

            <div v-if="newRenterAsksPostal" data-testid="new-renter-postal-address">
              <PostalAddressInput v-model="newRenter.postalAddress" />
            </div>

            <!-- Identification (feedback #4) -->
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <div>
                <label class="label">{{ t('leases.wizard.parties.idType') }}</label>
                <select v-model="newRenter.idType" class="input" data-testid="new-renter-id-type">
                  <option value="">{{ t('leases.wizard.parties.idTypes.unspecified') }}</option>
                  <option value="national_id">{{ t('leases.wizard.parties.idTypes.national_id') }}</option>
                  <option value="passport">{{ t('leases.wizard.parties.idTypes.passport') }}</option>
                  <option value="drivers_license">{{ t('leases.wizard.parties.idTypes.drivers_license') }}</option>
                  <option value="residence_permit">{{ t('leases.wizard.parties.idTypes.residence_permit') }}</option>
                  <option value="other">{{ t('leases.wizard.parties.idTypes.other') }}</option>
                </select>
              </div>
              <div>
                <label class="label">{{ t('leases.wizard.parties.idNumber') }}</label>
                <input v-model="newRenter.idNumber" type="text" class="input" data-testid="new-renter-id-number" />
              </div>
            </div>
          </div>

          <!-- Mode C: approved prospect -->
          <div v-if="!createAsDraft && partyMode === 'prospect'" data-testid="prospect-picker">
            <label for="prospectSelect" class="label">
              {{ t('leases.wizard.parties.prospect.label') }} <span class="text-red-500">*</span>
            </label>
            <select id="prospectSelect" v-model="selectedProspectId" class="input">
              <option value="">{{ t('leases.wizard.parties.prospect.placeholder') }}</option>
              <option v-for="p in approvedProspects" :key="p.id" :value="p.id">
                {{ prospectLabel(p) }}
              </option>
            </select>
            <p v-if="!isLoadingProspects && approvedProspects.length === 0" class="mt-1 text-sm text-gray-500">
              {{ t('leases.wizard.parties.prospect.none') }}
            </p>
          </div>

          <!-- Portal Invite -->
          <div class="border-t border-gray-200 pt-6">
            <label class="flex items-center cursor-pointer">
              <input
                type="checkbox"
                v-model="localData.sendPortalInvite"
                class="rounded border-gray-300 text-blue-600 focus:ring-blue-500 h-5 w-5"
              />
              <span class="ml-3">
                <span class="text-sm font-medium text-gray-900">{{ t('leases.wizard.parties.sendPortalInvite') }}</span>
                <span class="block text-sm text-gray-500">{{ t('leases.wizard.parties.sendPortalInviteHelp') }}</span>
              </span>
            </label>
          </div>

          <!-- Additional Parties -->
          <div class="border-t border-gray-200 pt-6">
            <div class="flex items-center justify-between mb-4">
              <h3 class="text-md font-medium text-gray-900">{{ t('leases.wizard.parties.additionalParties') }}</h3>
              <button type="button" @click="addParty" class="btn-outline text-sm">
                + {{ t('leases.wizard.parties.addParty') }}
              </button>
            </div>

            <div v-if="additionalParties.length === 0" class="text-center py-8 text-gray-500">
              <UsersIcon class="h-12 w-12 mx-auto mb-2 text-gray-300" />
              <p>{{ t('leases.wizard.parties.noAdditionalParties') }}</p>
            </div>

            <div v-else class="space-y-4">
              <div
                v-for="(party, index) in additionalParties"
                :key="index"
                class="border border-gray-200 rounded-lg p-4"
              >
                <div class="flex items-start justify-between mb-4">
                  <h4 class="font-medium text-gray-900">{{ t('leases.wizard.parties.partyNumber', { number: index + 1 }) }}</h4>
                  <button type="button" @click="removeParty(index)" class="text-red-600 hover:text-red-800 text-sm">
                    {{ t('leases.wizard.parties.removeParty') }}
                  </button>
                </div>

                <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                  <div>
                    <label class="label">{{ t('leases.wizard.parties.selectRenter') }}</label>
                    <select v-model="party.renterId" class="input">
                      <option value="">{{ t('leases.wizard.parties.selectRenter') }}</option>
                      <option
                        v-for="renter in renters.filter(r => r.id !== localData.renterId)"
                        :key="renter.id"
                        :value="renter.id"
                      >
                        {{ renterLabel(renter) }}
                      </option>
                    </select>
                  </div>

                  <div>
                    <label class="label">{{ t('leases.wizard.parties.partyRole') }}</label>
                    <select v-model="party.role" class="input">
                      <option value="co_renter">{{ t('leases.wizard.parties.roles.co_renter') }}</option>
                      <option value="occupant">{{ t('leases.wizard.parties.roles.occupant') }}</option>
                      <option value="guarantor">{{ t('leases.wizard.parties.roles.guarantor') }}</option>
                      <option value="cosigner">{{ t('leases.wizard.parties.roles.cosigner') }}</option>
                      <option value="authorized_agent">{{ t('leases.wizard.parties.roles.authorized_agent') }}</option>
                    </select>
                  </div>

                  <div class="md:col-span-2 flex flex-wrap gap-4">
                    <label class="flex items-center cursor-pointer">
                      <input type="checkbox" v-model="party.isFinanciallyResponsible" class="rounded border-gray-300 text-blue-600 focus:ring-blue-500" />
                      <span class="ml-2 text-sm text-gray-700">{{ t('leases.wizard.parties.financiallyResponsible') }}</span>
                    </label>
                    <label class="flex items-center cursor-pointer">
                      <input type="checkbox" v-model="party.isOccupant" class="rounded border-gray-300 text-blue-600 focus:ring-blue-500" />
                      <span class="ml-2 text-sm text-gray-700">{{ t('leases.wizard.parties.willOccupy') }}</span>
                    </label>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </template>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { titledPartyName } from '@/utils/partyName'
import PhoneInput from '@/shared/components/PhoneInput.vue'
import PostalAddressInput from '@/shared/components/PostalAddressInput.vue'
import { usePostalAddressSchema } from '@/composables/usePostalAddressSchema'
import SalutationSelect from '@/components/common/SalutationSelect.vue'
import { ref, computed, watch, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  XMarkIcon,
  UsersIcon
} from '@heroicons/vue/24/outline'
import type { CreateLeaseRequest, AddLeasePartyRequest, PartyRole, NewRenterInput } from '@/types/lease'
import { createApiClient, handleApiResponse } from '@/services/apiClient'
import PartyCategorySelect from '@/shared/components/PartyCategorySelect.vue'
import LegalFormSelect from '@/shared/components/LegalFormSelect.vue'
import { isNaturalPersonCategory, isOrganizationCategory, normalizePartyCategory } from '@/utils/partyCategory'
import TaxNumberInput from '@/shared/components/TaxNumberInput.vue'
import { normalizeTaxNumber, useTaxNumberField } from '@/composables/useTaxNumberField'
import { prospectApi } from '@/services/prospectApi'
import type { Prospect } from '@/types/prospect'

const { t } = useI18n()

interface Props {
  modelValue: Partial<CreateLeaseRequest>
  errors?: Record<string, string>
  isEditMode?: boolean
  renterName?: string
}

const props = withDefaults(defineProps<Props>(), {
  errors: () => ({}),
  isEditMode: false,
  renterName: ''
})

const emit = defineEmits<{
  'update:modelValue': [value: Partial<CreateLeaseRequest>]
  'valid': [isValid: boolean]
}>()

type PartyMode = 'existing' | 'new' | 'prospect'
const partyModes: PartyMode[] = ['existing', 'new', 'prospect']

const localData = ref<Partial<CreateLeaseRequest>>({
  renterId: '',
  sendPortalInvite: false,
  parties: [],
  ...props.modelValue
})

const createAsDraft = ref(false)
const partyMode = ref<PartyMode>(props.modelValue.prospectId ? 'prospect' : props.modelValue.newRenter ? 'new' : 'existing')

// Mode A — renter search
const renterSearch = ref('')
const showRenterDropdown = ref(false)
const renters = ref<any[]>([])
const isLoadingRenters = ref(false)

const taxNumberField = useTaxNumberField()
// Never for a private individual; every other category (sole proprietors included) may carry one.
const { asks: asksPostal } = usePostalAddressSchema()
const newRenterAsksPostal = computed(() => asksPostal('renter', !isNaturalPersonCategory(newRenter.value.renterType)))
const newRenterHasTaxNumber = computed(() => normalizePartyCategory(newRenter.value.renterType) !== 'individual')

// Mode B — inline new renter
const newRenter = ref<NewRenterInput>({
  renterType: 'individual',
  legalForm: '',
  firstName: '',
  lastName: '',
  companyName: '',
  registrationNumber: '',
  taxNumber: '',
  contactPersonName: '',
  salutation: '',
  email: '',
  phone: '',
  postalAddress: null,
  idType: '',
  idNumber: ''
})

// Mode C — approved prospect
const approvedProspects = ref<Prospect[]>([])
const isLoadingProspects = ref(false)
const selectedProspectId = ref<string>(props.modelValue.prospectId || '')

const additionalParties = ref<AddLeasePartyRequest[]>([])

const selectedRenter = computed(() => renters.value.find(r => r.id === localData.value.renterId))

const filteredRenters = computed(() => {
  if (!renterSearch.value) return renters.value.slice(0, 10)
  const search = renterSearch.value.toLowerCase()
  return renters.value.filter(r => {
    const name = (r.full_name || `${r.first_name} ${r.last_name}`).toLowerCase()
    const email = (r.email || '').toLowerCase()
    return name.includes(search) || email.includes(search)
  }).slice(0, 10)
})

// Renter as shown: a person with their title, a company by its name.
function renterLabel(r: any): string {
  return titledPartyName(r, t) || r.full_name || ''
}

function prospectLabel(p: Prospect): string {
  const name = titledPartyName(p, t) || p.email
  return p.email && p.email !== name ? `${name} · ${p.email}` : name
}

async function loadRenters(search = '') {
  isLoadingRenters.value = true
  try {
    const client = createApiClient()
    const params = new URLSearchParams({ page_size: search ? '20' : '100' })
    if (search) params.set('search', search)
    const response = await client.get(`/renters?${params.toString()}`)
    // The list payload keys the array under `renter_profiles`
    // (EnrichedRenterProfilesResponse); keep `renters` as a defensive fallback.
    const data = handleApiResponse(response) as { renter_profiles?: any[]; renters?: any[] }
    renters.value = data.renter_profiles || data.renters || []
  } catch (error) {
    console.error('Failed to load renters:', error)
  } finally {
    isLoadingRenters.value = false
  }
}

// Debounced server-side search so renters beyond the first page are findable.
// The backend ILIKEs name/company/email/phone/renter_code (search aliases to q).
let renterSearchTimeout: ReturnType<typeof setTimeout> | null = null
function searchRenters() {
  showRenterDropdown.value = true
  if (renterSearchTimeout) clearTimeout(renterSearchTimeout)
  renterSearchTimeout = setTimeout(() => { void loadRenters(renterSearch.value.trim()) }, 300)
}

async function loadApprovedProspects() {
  if (approvedProspects.value.length || isLoadingProspects.value) return
  isLoadingProspects.value = true
  try {
    const res = await prospectApi.listProspects({ status: 'approved', limit: 100 })
    approvedProspects.value = res?.data?.prospects ?? []
  } catch (error) {
    console.error('Failed to load approved prospects:', error)
  } finally {
    isLoadingProspects.value = false
  }
}

function setMode(mode: PartyMode) {
  if (partyMode.value === mode) return
  partyMode.value = mode
  // Clear the other modes' party fields so exactly one reaches the backend.
  if (mode !== 'existing') clearRenter()
  if (mode !== 'prospect') selectedProspectId.value = ''
  if (mode === 'prospect') loadApprovedProspects()
  syncParty()
}

function selectRenter(renter: any) {
  localData.value.renterId = renter.id
  renterSearch.value = renter.full_name || `${renter.first_name} ${renter.last_name}`
  showRenterDropdown.value = false
  syncParty()
}

function clearRenter() {
  localData.value.renterId = ''
  renterSearch.value = ''
}

function addParty() {
  additionalParties.value.push({
    renterId: '',
    role: 'co_renter' as PartyRole,
    isFinanciallyResponsible: false,
    isOccupant: true
  })
}

function removeParty(index: number) {
  additionalParties.value.splice(index, 1)
}

// Build the single active party field into localData and emit.
function syncParty() {
  const base: Partial<CreateLeaseRequest> = { ...localData.value }
  delete base.renterId
  delete base.newRenter
  delete base.prospectId
  let renterDisplayName = ''
  let renterType = ''

  if (createAsDraft.value) {
    base.status = 'draft'
  } else if (partyMode.value === 'existing') {
    base.renterId = localData.value.renterId || undefined
    const r = renters.value.find(x => x.id === localData.value.renterId)
    renterDisplayName = r ? renterLabel(r) : ''
    renterType = r?.renter_type || r?.renterType || ''
  } else if (partyMode.value === 'new') {
    base.newRenter = {
      ...newRenter.value,
      legalForm: isOrganizationCategory(newRenter.value.renterType) ? newRenter.value.legalForm : '',
      taxNumber: newRenterHasTaxNumber.value ? normalizeTaxNumber(newRenter.value.taxNumber || '') : '',
      postalAddress: newRenterAsksPostal.value ? newRenter.value.postalAddress : null,
    }
    renterDisplayName = titledPartyName(newRenter.value, t)
    renterType = newRenter.value.renterType
  } else if (partyMode.value === 'prospect') {
    base.prospectId = selectedProspectId.value || undefined
    const p = approvedProspects.value.find(x => x.id === selectedProspectId.value)
    renterDisplayName = p ? prospectLabel(p) : ''
  }

  localData.value = base
  emit('update:modelValue', { ...base, parties: additionalParties.value.filter(p => p.renterId), _renterName: renterDisplayName, _renterType: renterType } as any)
  validate()
}

// PhoneInput reports whether the number fits the chosen country.
const newRenterPhoneValid = ref(true)
watch(newRenterPhoneValid, () => validate())

function validate(): boolean {
  let isValid: boolean
  if (props.isEditMode || createAsDraft.value) {
    isValid = true
  } else if (partyMode.value === 'existing') {
    isValid = !!localData.value.renterId
  } else if (partyMode.value === 'new') {
    const n = newRenter.value
    const identity = isNaturalPersonCategory(n.renterType)
      ? !!(n.firstName && n.lastName)
      : !!n.companyName
    const taxOk = !newRenterHasTaxNumber.value || taxNumberField.isValid(n.taxNumber || '')
    isValid = !!(n.renterType && n.email && n.phone && newRenterPhoneValid.value && identity && taxOk)
  } else {
    isValid = !!selectedProspectId.value
  }
  emit('valid', isValid)
  return isValid
}

watch(additionalParties, () => syncParty(), { deep: true })
watch(newRenter, () => { if (partyMode.value === 'new') syncParty() }, { deep: true })
watch(selectedProspectId, () => { if (partyMode.value === 'prospect') syncParty() })
watch(createAsDraft, () => syncParty())

function handleClickOutside(event: MouseEvent) {
  const target = event.target as HTMLElement
  if (!target.closest('.lease-parties-form')) {
    showRenterDropdown.value = false
  }
}

onMounted(async () => {
  if (props.isEditMode) {
    validate()
    return
  }
  await loadRenters()
  document.addEventListener('click', handleClickOutside)

  if (localData.value.renterId) {
    const preSelected = renters.value.find(r => r.id === localData.value.renterId)
    if (preSelected) renterSearch.value = preSelected.full_name || `${preSelected.first_name} ${preSelected.last_name}`
  }
  if (partyMode.value === 'prospect') await loadApprovedProspects()
  syncParty()
})

defineExpose({ validate })
</script>

<style scoped>
.label {
  @apply block text-sm font-medium text-gray-700 mb-1;
}
.input {
  @apply block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm;
}
.input-error {
  @apply border-red-300 focus:border-red-500 focus:ring-red-500;
}
.card {
  @apply bg-white rounded-lg shadow;
}
.btn-outline {
  @apply px-3 py-1.5 border border-gray-300 rounded-md text-gray-700 hover:bg-gray-50;
}
</style>
