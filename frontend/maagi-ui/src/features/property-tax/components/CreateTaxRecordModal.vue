<template>
  <TransitionRoot appear :show="isOpen" as="template">
    <Dialog as="div" @close="handleClose" class="relative z-50">
      <TransitionChild
        as="template"
        enter="duration-300 ease-out"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="duration-200 ease-in"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="fixed inset-0 bg-black/30 backdrop-blur-sm" aria-hidden="true" />
      </TransitionChild>

      <div class="fixed inset-0 overflow-y-auto">
        <div class="flex min-h-full items-center justify-center p-4">
          <TransitionChild
            as="template"
            enter="duration-300 ease-out"
            enter-from="opacity-0 scale-95"
            enter-to="opacity-100 scale-100"
            leave="duration-200 ease-in"
            leave-from="opacity-100 scale-100"
            leave-to="opacity-0 scale-95"
          >
            <DialogPanel class="w-full max-w-2xl transform overflow-hidden rounded-2xl bg-white shadow-2xl transition-all create-tax-record-modal">
              <!-- Header -->
              <div class="border-b border-gray-200 px-6 py-4">
                <div class="flex items-center justify-between">
                  <DialogTitle class="text-xl font-semibold text-gray-900">
                    {{ t('propertyTax.createRecord.title') }}
                  </DialogTitle>
                  <button
                    type="button"
                    @click="handleClose"
                    class="text-gray-400 hover:text-gray-500 transition-colors focus:outline-none focus:ring-2 focus:ring-blue-500 rounded"
                  >
                    <XMarkIcon class="h-6 w-6" />
                  </button>
                </div>
                <p class="mt-1 text-sm text-gray-500">
                  {{ t('propertyTax.createRecord.subtitle') }}
                </p>
              </div>

              <!-- Form -->
              <form @submit.prevent="submitForm" class="p-6">
                <div class="space-y-6">
                  <!-- Owner & Property Selection (Searchable) -->
                  <div>
                    <label class="label">{{ t('propertyTax.createRecord.ownerProperty') }} *</label>
                    <div class="relative">
                      <div class="relative">
                        <input
                          type="text"
                          v-model="ownerSearch"
                          class="input w-full pr-10"
                          :class="{ 'input-error': errors.ownerId }"
                          :placeholder="t('propertyTax.createRecord.searchOwnerProperty')"
                          @focus="showOwnerDropdown = true"
                          @input="showOwnerDropdown = true"
                          autocomplete="off"
                        />
                        <!-- Clear button -->
                        <button
                          v-if="form.ownerId"
                          type="button"
                          class="absolute right-2 top-1/2 -translate-y-1/2 text-gray-400 hover:text-gray-600"
                          @click="clearOwnerSelection"
                        >
                          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
                          </svg>
                        </button>
                        <!-- Loading indicator -->
                        <div v-if="isLoadingData" class="absolute right-2 top-1/2 -translate-y-1/2">
                          <svg class="animate-spin h-5 w-5 text-gray-400" fill="none" viewBox="0 0 24 24">
                            <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                            <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                          </svg>
                        </div>
                      </div>

                      <!-- Owner/Property Dropdown -->
                      <div
                        v-if="showOwnerDropdown"
                        class="absolute z-50 mt-1 w-full bg-white border border-gray-200 rounded-lg shadow-lg max-h-72 overflow-y-auto"
                        @mousedown.prevent
                      >
                        <div v-if="filteredOwnerProperties.length === 0" class="px-4 py-3 text-sm text-gray-500">
                          {{ ownerSearch ? t('common.noResults') : t('common.typeToSearch') }}
                        </div>
                        <div
                          v-for="item in filteredOwnerProperties"
                          :key="`${item.ownerId}-${item.propertyId || 'no-prop'}`"
                          class="px-4 py-3 hover:bg-blue-50 cursor-pointer border-b border-gray-100 last:border-b-0"
                          :class="{ 'bg-blue-50': form.ownerId === item.ownerId && form.propertyId === item.propertyId }"
                          @click="selectOwnerProperty(item)"
                        >
                          <!-- Row 1: Owner Name + Owner Code -->
                          <div class="font-medium text-gray-900 flex items-center gap-2 truncate">
                            <span class="text-base">👤</span>
                            <span class="truncate">{{ item.ownerName }}</span>
                            <span class="font-mono text-xs bg-gray-100 px-1.5 py-0.5 rounded flex-shrink-0">
                              {{ item.ownerCode }}
                            </span>
                          </div>
                          <!-- Row 2: Property Name + Property Code (if property exists) -->
                          <div v-if="item.propertyName" class="text-sm text-gray-500 mt-1 flex items-center gap-2 truncate">
                            <span class="text-base">🏠</span>
                            <span class="truncate">{{ item.propertyName }}</span>
                            <span v-if="item.propertyCode" class="font-mono text-xs bg-gray-100 px-1.5 py-0.5 rounded flex-shrink-0">
                              {{ item.propertyCode }}
                            </span>
                          </div>
                          <!-- Row 2 alternate: No property -->
                          <div v-else class="text-sm text-gray-400 mt-1 flex items-center gap-2 italic">
                            <span class="text-base">📋</span>
                            <span>{{ t('propertyTax.createRecord.noPropertyLinked') }}</span>
                          </div>
                        </div>
                      </div>
                    </div>
                    <p v-if="errors.ownerId" class="mt-1 text-sm text-red-600">{{ errors.ownerId }}</p>
                  </div>

                  <!-- Tax Center -->
                  <div>
                    <label class="label">{{ t('propertyTax.createRecord.taxCenter') }} *</label>
                    <select
                      v-model="form.taxCenterId"
                      class="input w-full"
                      :class="{ 'input-error': errors.taxCenterId }"
                      required
                    >
                      <option value="">{{ t('propertyTax.createRecord.selectTaxCenter') }}</option>
                      <option v-for="center in taxCenters" :key="center.id" :value="center.id">
                        {{ center.name }} ({{ center.code }})
                      </option>
                    </select>
                    <p v-if="errors.taxCenterId" class="mt-1 text-sm text-red-600">{{ errors.taxCenterId }}</p>
                  </div>

                  <!-- Tax Year -->
                  <div class="grid grid-cols-2 gap-4">
                    <div>
                      <label class="label">{{ t('propertyTax.createRecord.taxYear') }} *</label>
                      <select
                        v-model="form.taxYear"
                        class="input w-full"
                        :class="{ 'input-error': errors.taxYear }"
                        required
                      >
                        <option v-for="year in availableYears" :key="year" :value="year">
                          {{ year }}
                        </option>
                      </select>
                      <p v-if="errors.taxYear" class="mt-1 text-sm text-red-600">{{ errors.taxYear }}</p>
                    </div>

                    <!-- Tax Account Reference -->
                    <div>
                      <label class="label">{{ t('propertyTax.createRecord.taxAccountReference') }}</label>
                      <input
                        v-model="form.taxAccountReference"
                        type="text"
                        :placeholder="t('propertyTax.createRecord.taxAccountReferencePlaceholder')"
                        class="input w-full"
                      >
                    </div>
                  </div>

                  <!-- Annual Tax Amount -->
                  <div>
                    <label class="label">{{ t('propertyTax.createRecord.annualTaxAmount') }} *</label>
                    <div class="relative">
                      <input
                        v-model.number="form.annualTaxAmount"
                        type="number"
                        min="0"
                        step="1"
                        :placeholder="t('propertyTax.createRecord.enterAmount')"
                        class="input w-full pr-16"
                        :class="{ 'input-error': errors.annualTaxAmount }"
                        required
                      >
                      <span class="absolute right-3 top-1/2 -translate-y-1/2 text-gray-500 text-sm">XOF</span>
                    </div>
                    <p v-if="errors.annualTaxAmount" class="mt-1 text-sm text-red-600">{{ errors.annualTaxAmount }}</p>
                  </div>

                  <!-- Previous Arrears & Penalties -->
                  <div class="grid grid-cols-2 gap-4">
                    <div>
                      <label class="label">{{ t('propertyTax.createRecord.previousArrears') }}</label>
                      <div class="relative">
                        <input
                          v-model.number="form.previousArrears"
                          type="number"
                          min="0"
                          step="1"
                          placeholder="0"
                          class="input w-full pr-16"
                        >
                        <span class="absolute right-3 top-1/2 -translate-y-1/2 text-gray-500 text-sm">XOF</span>
                      </div>
                    </div>

                    <div>
                      <label class="label">{{ t('propertyTax.createRecord.penalties') }}</label>
                      <div class="relative">
                        <input
                          v-model.number="form.penalties"
                          type="number"
                          min="0"
                          step="1"
                          placeholder="0"
                          class="input w-full pr-16"
                        >
                        <span class="absolute right-3 top-1/2 -translate-y-1/2 text-gray-500 text-sm">XOF</span>
                      </div>
                    </div>
                  </div>

                  <!-- Total Due (Computed) -->
                  <div class="bg-blue-50 rounded-lg p-4">
                    <div class="flex items-center justify-between">
                      <span class="text-sm font-medium text-gray-700">{{ t('propertyTax.createRecord.totalDue') }}</span>
                      <span class="text-lg font-semibold text-blue-700">{{ formatMoney(totalDue) }} XOF</span>
                    </div>
                    <p class="mt-1 text-xs text-gray-500">
                      {{ t('propertyTax.createRecord.totalDueExplanation') }}
                    </p>
                  </div>

                  <!-- Notes -->
                  <div>
                    <label class="label">{{ t('propertyTax.createRecord.notes') }}</label>
                    <textarea
                      v-model="form.notes"
                      rows="2"
                      :placeholder="t('propertyTax.createRecord.notesPlaceholder')"
                      class="input w-full"
                    ></textarea>
                  </div>
                </div>

                <!-- Actions -->
                <div class="mt-8 flex justify-end space-x-3">
                  <button
                    type="button"
                    @click="handleClose"
                    class="btn-outline"
                    :disabled="isSubmitting"
                  >
                    {{ t('common.cancel') }}
                  </button>
                  <button
                    type="submit"
                    class="btn-primary"
                    :disabled="isSubmitting || !isFormValid"
                  >
                    <span v-if="isSubmitting" class="flex items-center">
                      <svg class="animate-spin -ml-1 mr-2 h-4 w-4" fill="none" viewBox="0 0 24 24">
                        <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                        <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                      </svg>
                      {{ t('common.creating') }}
                    </span>
                    <span v-else>{{ t('propertyTax.createRecord.createButton') }}</span>
                  </button>
                </div>
              </form>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { getDefaultCurrency } from '@/utils/currency'
import {
  Dialog,
  DialogPanel,
  DialogTitle,
  TransitionRoot,
  TransitionChild,
} from '@headlessui/vue'
import { XMarkIcon } from '@heroicons/vue/24/outline'
import { usePropertyTaxAccount } from '@/composables/usePropertyTaxAccount'
import { ownerService } from '@/services/ownerService'
import { propertyApi } from '@/services/propertyApi'
import { propertyTaxApi, type CreateTaxDeclarationRequest } from '@/services/propertyTaxApi'
import { formatMoney } from '@/utils/currency'

interface OwnerPropertyItem {
  ownerId: string
  ownerName: string
  ownerCode: string
  propertyId?: string
  propertyName?: string
  propertyCode?: string
}

interface TaxCenter {
  id: string
  name: string
  code: string
}

const props = defineProps<{
  isOpen: boolean
}>()

const emit = defineEmits<{
  (e: 'update:isOpen', value: boolean): void
  (e: 'created'): void
}>()

const { t } = useI18n()
const { createAccount } = usePropertyTaxAccount()

// State
const isSubmitting = ref(false)
const isLoadingData = ref(false)
const ownerPropertyItems = ref<OwnerPropertyItem[]>([])
const taxCenters = ref<TaxCenter[]>([])

// Search state
const ownerSearch = ref('')
const showOwnerDropdown = ref(false)

// Form state
const form = ref({
  ownerId: '',
  propertyId: '',
  taxCenterId: '',
  taxYear: new Date().getFullYear(),
  taxAccountReference: '',
  annualTaxAmount: 0,
  previousArrears: 0,
  penalties: 0,
  notes: '',
})

const errors = ref<Record<string, string>>({})

// Computed
const availableYears = computed(() => {
  const currentYear = new Date().getFullYear()
  return Array.from({ length: 5 }, (_, i) => currentYear - i + 1)
})

const totalDue = computed(() => {
  return (form.value.annualTaxAmount || 0) +
         (form.value.previousArrears || 0) +
         (form.value.penalties || 0)
})

const isFormValid = computed(() => {
  return form.value.ownerId &&
         form.value.taxCenterId &&
         form.value.taxYear &&
         form.value.annualTaxAmount > 0
})

// Filtered owner-property items based on search
const filteredOwnerProperties = computed(() => {
  const search = ownerSearch.value.toLowerCase().trim()

  // If no search and no selection, show first 15 items
  if (!search && !form.value.ownerId) {
    return ownerPropertyItems.value.slice(0, 15)
  }

  // If no search but has selection, show selected + first 14
  if (!search) {
    const selected = ownerPropertyItems.value.find(
      item => item.ownerId === form.value.ownerId && item.propertyId === form.value.propertyId
    )
    const others = ownerPropertyItems.value
      .filter(item => !(item.ownerId === form.value.ownerId && item.propertyId === form.value.propertyId))
      .slice(0, 14)
    return selected ? [selected, ...others] : others
  }

  // Filter by search term across multiple fields
  return ownerPropertyItems.value.filter(item => {
    const ownerName = item.ownerName.toLowerCase()
    const ownerCode = item.ownerCode.toLowerCase()
    const propertyName = (item.propertyName || '').toLowerCase()
    const propertyCode = (item.propertyCode || '').toLowerCase()

    return ownerName.includes(search) ||
           ownerCode.includes(search) ||
           propertyName.includes(search) ||
           propertyCode.includes(search)
  }).slice(0, 20) // Limit results for performance
})

// Methods
// formatMoney imported from @/utils/currency

function handleClose() {
  if (!isSubmitting.value) {
    resetForm()
    emit('update:isOpen', false)
  }
}

function resetForm() {
  form.value = {
    ownerId: '',
    propertyId: '',
    taxCenterId: '',
    taxYear: new Date().getFullYear(),
    taxAccountReference: '',
    annualTaxAmount: 0,
    previousArrears: 0,
    penalties: 0,
    notes: '',
  }
  ownerSearch.value = ''
  showOwnerDropdown.value = false
  errors.value = {}
}

function selectOwnerProperty(item: OwnerPropertyItem) {
  form.value.ownerId = item.ownerId
  form.value.propertyId = item.propertyId || ''

  // Build display text for search field
  let displayText = item.ownerName
  if (item.propertyName) {
    displayText += ` - ${item.propertyName}`
  }
  ownerSearch.value = displayText
  showOwnerDropdown.value = false
  errors.value.ownerId = ''
}

function clearOwnerSelection() {
  form.value.ownerId = ''
  form.value.propertyId = ''
  ownerSearch.value = ''
  showOwnerDropdown.value = false
}

// Click outside handler
function handleClickOutside(event: MouseEvent) {
  const target = event.target as HTMLElement
  if (!target.closest('.create-tax-record-modal')) {
    showOwnerDropdown.value = false
  }
}

function validateForm(): boolean {
  errors.value = {}

  if (!form.value.ownerId) {
    errors.value.ownerId = t('propertyTax.createRecord.errors.ownerRequired')
  }
  if (!form.value.taxCenterId) {
    errors.value.taxCenterId = t('propertyTax.createRecord.errors.taxCenterRequired')
  }
  if (!form.value.taxYear) {
    errors.value.taxYear = t('propertyTax.createRecord.errors.taxYearRequired')
  }
  if (!form.value.annualTaxAmount || form.value.annualTaxAmount <= 0) {
    errors.value.annualTaxAmount = t('propertyTax.createRecord.errors.amountRequired')
  }

  return Object.keys(errors.value).length === 0
}

async function submitForm() {
  if (!validateForm()) return

  isSubmitting.value = true

  try {
    // Find the selected tax center
    const selectedTaxCenter = taxCenters.value.find(tc => tc.id === form.value.taxCenterId)

    // Step 1: Create the property tax account
    // This is the registration record linking owner to tax authority
    const accountResponse = await createAccount({
      owner_id: form.value.ownerId,
      jurisdiction_code: selectedTaxCenter?.code || 'CI',
      account_number: form.value.taxAccountReference || undefined,
    })

    // Step 2: Create the tax declaration with financial data
    // This stores the actual annual tax assessment, arrears, and penalties
    const taxAccountId = accountResponse?.id
    if (taxAccountId) {
      const declarationRequest: CreateTaxDeclarationRequest = {
        taxAccountId: taxAccountId,
        taxYear: form.value.taxYear,
        declaredAmount: {
          amount: Math.round(form.value.annualTaxAmount), // XOF doesn't use cents
          currency: getDefaultCurrency()
        },
        previousArrears: form.value.previousArrears > 0 ? {
          amount: Math.round(form.value.previousArrears),
          currency: getDefaultCurrency()
        } : undefined,
        penalties: form.value.penalties > 0 ? {
          amount: Math.round(form.value.penalties),
          currency: getDefaultCurrency()
        } : undefined,
        notes: form.value.notes || undefined,
      }

      await propertyTaxApi.createTaxDeclaration(declarationRequest)
      console.log('Tax declaration created successfully for account:', taxAccountId)
    } else {
      console.warn('No tax account ID returned, skipping declaration creation')
    }

    emit('created')
    handleClose()
  } catch (error) {
    console.error('Failed to create tax record:', error)
    errors.value.submit = t('propertyTax.createRecord.errors.createFailed')
  } finally {
    isSubmitting.value = false
  }
}

async function loadOwnersAndProperties() {
  isLoadingData.value = true
  try {
    // Fetch owners and properties in parallel
    const [ownersResponse, propertiesResponse] = await Promise.all([
      ownerService.getOwners({ page: 1, limit: 500 }),
      propertyApi.getProperties({ limit: 500 } as any)
    ])

    // Build owner lookup map
    const ownerMap = new Map<string, { name: string; code: string }>()
    for (const owner of ownersResponse.owners || []) {
      const firstName = owner.first_name || ''
      const lastName = owner.last_name || ''
      const companyName = owner.company_name || ''
      const displayName = companyName || `${lastName} ${firstName}`.trim() || 'Unknown Owner'
      const ownerCode = owner.owner_code || owner.id.slice(0, 8)
      ownerMap.set(owner.id, { name: displayName, code: ownerCode })
    }

    // Build properties by owner map
    const propertiesByOwner = new Map<string, Array<{ id: string; name: string; code: string }>>()
    for (const property of propertiesResponse.properties || []) {
      const ownerId = property.ownerId
      if (!ownerId) continue

      if (!propertiesByOwner.has(ownerId)) {
        propertiesByOwner.set(ownerId, [])
      }
      propertiesByOwner.get(ownerId)!.push({
        id: property.id,
        name: property.title || 'Unnamed Property',
        code: property.propertyCode || property.id.slice(0, 8)
      })
    }

    // Create combined owner-property items
    const items: OwnerPropertyItem[] = []

    for (const [ownerId, ownerInfo] of ownerMap) {
      const ownerProperties = propertiesByOwner.get(ownerId) || []

      if (ownerProperties.length === 0) {
        // Owner without properties - still add them
        items.push({
          ownerId,
          ownerName: ownerInfo.name,
          ownerCode: ownerInfo.code,
        })
      } else {
        // Add one entry per property
        for (const property of ownerProperties) {
          items.push({
            ownerId,
            ownerName: ownerInfo.name,
            ownerCode: ownerInfo.code,
            propertyId: property.id,
            propertyName: property.name,
            propertyCode: property.code,
          })
        }
      }
    }

    // Sort alphabetically by owner name, then property name
    items.sort((a, b) => {
      const nameCompare = a.ownerName.localeCompare(b.ownerName, 'fr')
      if (nameCompare !== 0) return nameCompare
      return (a.propertyName || '').localeCompare(b.propertyName || '', 'fr')
    })

    ownerPropertyItems.value = items
    console.log('Loaded owner-property items:', items.length)
  } catch (error) {
    console.error('Failed to load owners and properties:', error)
  } finally {
    isLoadingData.value = false
  }
}

function loadTaxCentersData() {
  // Use default tax centers for Côte d'Ivoire
  // TODO: Fetch from API when endpoint is available
  taxCenters.value = [
    { id: 'ci-abidjan-plateau', name: 'CI Abidjan Plateau', code: 'CI-ABJ-PLT' },
    { id: 'ci-abidjan-cocody', name: 'CI Abidjan Cocody', code: 'CI-ABJ-COC' },
    { id: 'ci-abidjan-marcory', name: 'CI Abidjan Marcory', code: 'CI-ABJ-MAR' },
    { id: 'ci-abidjan-yopougon', name: 'CI Abidjan Yopougon', code: 'CI-ABJ-YOP' },
    { id: 'ci-abidjan-koumassi', name: 'CI Abidjan Koumassi', code: 'CI-ABJ-KOU' },
    { id: 'ci-abidjan-port-bouet', name: 'CI Abidjan Port-Bouët', code: 'CI-ABJ-PBT' },
  ]
}

// Watch for modal open to load data
watch(() => props.isOpen, async (isOpen) => {
  if (isOpen) {
    loadTaxCentersData()
    await loadOwnersAndProperties()
  }
})

onMounted(() => {
  // Add click outside listener
  document.addEventListener('click', handleClickOutside)

  if (props.isOpen) {
    loadTaxCentersData()
    loadOwnersAndProperties()
  }
})

onUnmounted(() => {
  document.removeEventListener('click', handleClickOutside)
})
</script>

<style scoped>
.input {
  @apply block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm;
}

.input-error {
  @apply border-red-300 focus:border-red-500 focus:ring-red-500;
}

.label {
  @apply block text-sm font-medium text-gray-700 mb-1;
}

.btn-primary {
  @apply inline-flex items-center px-4 py-2 text-sm font-medium text-white bg-blue-600 hover:bg-blue-700 disabled:opacity-50 disabled:cursor-not-allowed rounded-md transition-colors focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-2;
}

.btn-outline {
  @apply inline-flex items-center px-4 py-2 text-sm font-medium text-gray-700 bg-white border border-gray-300 hover:bg-gray-50 rounded-md transition-colors focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-2;
}
</style>
