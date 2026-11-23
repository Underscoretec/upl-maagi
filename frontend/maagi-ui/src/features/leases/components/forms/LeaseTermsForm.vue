<template>
  <div class="lease-terms-form">
    <div class="card p-6">
      <h2 class="text-lg font-semibold text-gray-900 mb-1">
        {{ t('leases.wizard.steps.terms.title') }}
      </h2>
      <p class="text-sm text-gray-600 mb-6">
        {{ t('leases.wizard.steps.terms.description') }}
      </p>

      <div class="space-y-6">
        <!-- Auto Renewal & Notice Period -->
        <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
          <!-- Auto Renewal Toggle -->
          <div>
            <label class="flex items-center cursor-pointer">
              <input
                type="checkbox"
                v-model="localTerms.autoRenewal"
                class="rounded border-gray-300 text-blue-600 focus:ring-blue-500 h-5 w-5"
              />
              <span class="ml-3">
                <span class="text-sm font-medium text-gray-900">{{ t('leases.wizard.terms.autoRenewal') }}</span>
                <span class="block text-sm text-gray-500">{{ t('leases.wizard.terms.autoRenewalHelp') }}</span>
              </span>
            </label>
          </div>

          <!-- Notice Period -->
          <div>
            <label for="noticePeriod" class="label">
              {{ t('leases.wizard.terms.noticePeriod') }}
            </label>
            <select
              id="noticePeriod"
              v-model.number="localTerms.noticePeriod"
              class="input"
            >
              <option :value="7">7 {{ t('common.days') }}</option>
              <option :value="14">14 {{ t('common.days') }}</option>
              <option :value="30">30 {{ t('common.days') }}</option>
              <option :value="60">60 {{ t('common.days') }}</option>
              <option :value="90">90 {{ t('common.days') }}</option>
            </select>
            <p class="mt-1 text-sm text-gray-500">{{ t('leases.wizard.terms.noticePeriodHelp') }}</p>
          </div>
        </div>

        <!-- Rent Increase & Late Fees -->
        <div class="border-t border-gray-200 pt-6">
          <h3 class="text-md font-medium text-gray-900 mb-4">{{ t('leases.wizard.terms.financialTerms') }}</h3>

          <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
            <!-- Rent Increase Rate -->
            <div>
              <label for="rentIncreaseRate" class="label">
                {{ t('leases.wizard.terms.rentIncrease') }}
              </label>
              <div class="relative">
                <input
                  id="rentIncreaseRate"
                  v-model.number="localTerms.rentIncreaseRate"
                  type="number"
                  min="0"
                  max="100"
                  step="0.5"
                  class="input pr-8"
                />
                <span class="absolute right-3 top-1/2 -translate-y-1/2 text-gray-500">%</span>
              </div>
              <p class="mt-1 text-sm text-gray-500">{{ t('leases.wizard.terms.rentIncreaseHelp') }}</p>
            </div>

            <!-- Late Fee -->
            <div>
              <label for="lateFeeAmount" class="label">
                {{ t('leases.wizard.terms.lateFee') }}
              </label>
              <div class="relative">
                <input
                  id="lateFeeAmount"
                  v-model.number="localTerms.lateFeeAmount"
                  type="number"
                  min="0"
                  step="1000"
                  class="input pr-16"
                />
                <span class="absolute right-3 top-1/2 -translate-y-1/2 text-gray-500">XOF</span>
              </div>
              <p class="mt-1 text-sm text-gray-500">{{ t('leases.wizard.terms.lateFeeHelp') }}</p>
            </div>

            <!-- Grace Period -->
            <div>
              <label for="gracePeriod" class="label">
                {{ t('leases.wizard.terms.gracePeriod') }}
              </label>
              <select
                id="gracePeriod"
                v-model.number="localTerms.lateFeeGracePeriod"
                class="input"
              >
                <option :value="0">0 {{ t('common.days') }}</option>
                <option :value="3">3 {{ t('common.days') }}</option>
                <option :value="5">5 {{ t('common.days') }}</option>
                <option :value="7">7 {{ t('common.days') }}</option>
                <option :value="10">10 {{ t('common.days') }}</option>
                <option :value="14">14 {{ t('common.days') }}</option>
              </select>
              <p class="mt-1 text-sm text-gray-500">{{ t('leases.wizard.terms.gracePeriodHelp') }}</p>
            </div>
          </div>
        </div>

        <!-- Utilities -->
        <div class="border-t border-gray-200 pt-6">
          <h3 class="text-md font-medium text-gray-900 mb-4">{{ t('leases.wizard.terms.utilitiesIncluded') }}</h3>
          <p class="text-sm text-gray-500 mb-4">{{ t('leases.wizard.terms.utilitiesIncludedHelp') }}</p>

          <div class="grid grid-cols-2 md:grid-cols-4 gap-4">
            <label
              v-for="utility in utilityOptions"
              :key="utility.value"
              class="flex items-center p-3 border rounded-lg cursor-pointer hover:bg-gray-50"
              :class="{ 'border-blue-500 bg-blue-50': localTerms.utilities.included.includes(utility.value) }"
            >
              <input
                type="checkbox"
                :value="utility.value"
                v-model="localTerms.utilities.included"
                class="rounded border-gray-300 text-blue-600 focus:ring-blue-500"
              />
              <span class="ml-2 text-sm">{{ t(`leases.wizard.terms.utilities.${utility.value}`) }}</span>
            </label>
          </div>
        </div>

        <!-- Pets -->
        <div class="border-t border-gray-200 pt-6">
          <h3 class="text-md font-medium text-gray-900 mb-4">{{ t('leases.wizard.terms.petPolicy') }}</h3>

          <div class="space-y-4">
            <!-- Pets Allowed Toggle -->
            <label class="flex items-center cursor-pointer">
              <input
                type="checkbox"
                v-model="localTerms.pets.allowed"
                class="rounded border-gray-300 text-blue-600 focus:ring-blue-500 h-5 w-5"
              />
              <span class="ml-3 text-sm font-medium text-gray-900">{{ t('leases.wizard.terms.petsAllowed') }}</span>
            </label>

            <!-- Pet Details (shown if pets allowed) -->
            <div v-if="localTerms.pets.allowed" class="grid grid-cols-1 md:grid-cols-3 gap-4 pl-8">
              <div>
                <label for="petDeposit" class="label">{{ t('leases.wizard.terms.petsDeposit') }}</label>
                <div class="relative">
                  <input
                    id="petDeposit"
                    v-model.number="localTerms.pets.deposit"
                    type="number"
                    min="0"
                    class="input pr-16"
                  />
                  <span class="absolute right-3 top-1/2 -translate-y-1/2 text-gray-500">XOF</span>
                </div>
              </div>

              <div>
                <label for="petMonthlyFee" class="label">{{ t('leases.wizard.terms.petMonthlyFee') }}</label>
                <div class="relative">
                  <input
                    id="petMonthlyFee"
                    v-model.number="localTerms.pets.monthlyFee"
                    type="number"
                    min="0"
                    class="input pr-16"
                  />
                  <span class="absolute right-3 top-1/2 -translate-y-1/2 text-gray-500">XOF</span>
                </div>
              </div>

              <div>
                <label for="petRestrictions" class="label">{{ t('leases.wizard.terms.petRestrictions') }}</label>
                <input
                  id="petRestrictions"
                  v-model="petRestrictionsText"
                  type="text"
                  class="input"
                  :placeholder="t('leases.wizard.terms.petRestrictionsPlaceholder')"
                />
              </div>
            </div>
          </div>
        </div>

        <!-- Subletting -->
        <div class="border-t border-gray-200 pt-6">
          <h3 class="text-md font-medium text-gray-900 mb-4">{{ t('leases.wizard.terms.sublettingPolicy') }}</h3>

          <div class="space-y-4">
            <label class="flex items-center cursor-pointer">
              <input
                type="checkbox"
                v-model="localTerms.subletting.allowed"
                class="rounded border-gray-300 text-blue-600 focus:ring-blue-500 h-5 w-5"
              />
              <span class="ml-3 text-sm font-medium text-gray-900">{{ t('leases.wizard.terms.sublettingAllowed') }}</span>
            </label>

            <label v-if="localTerms.subletting.allowed" class="flex items-center cursor-pointer pl-8">
              <input
                type="checkbox"
                v-model="localTerms.subletting.requiresApproval"
                class="rounded border-gray-300 text-blue-600 focus:ring-blue-500 h-5 w-5"
              />
              <span class="ml-3 text-sm text-gray-700">{{ t('leases.wizard.terms.sublettingRequiresApproval') }}</span>
            </label>
          </div>
        </div>

        <!-- Parking & Storage -->
        <div class="border-t border-gray-200 pt-6">
          <h3 class="text-md font-medium text-gray-900 mb-4">{{ t('leases.wizard.terms.additionalAmenities') }}</h3>

          <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
            <div>
              <label for="parkingSpaces" class="label">{{ t('leases.wizard.terms.parkingSpaces') }}</label>
              <select
                id="parkingSpaces"
                v-model.number="localTerms.parkingSpaces"
                class="input"
              >
                <option :value="0">0</option>
                <option :value="1">1</option>
                <option :value="2">2</option>
                <option :value="3">3</option>
                <option :value="4">4+</option>
              </select>
              <p class="mt-1 text-sm text-gray-500">{{ t('leases.wizard.terms.parkingSpacesIncluded') }}</p>
            </div>

            <div class="flex items-center">
              <label class="flex items-center cursor-pointer">
                <input
                  type="checkbox"
                  v-model="localTerms.storageUnit"
                  class="rounded border-gray-300 text-blue-600 focus:ring-blue-500 h-5 w-5"
                />
                <span class="ml-3 text-sm font-medium text-gray-900">{{ t('leases.wizard.terms.storageUnit') }}</span>
              </label>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type { LeaseTerms } from '@/types/lease'

const { t } = useI18n()

interface Props {
  modelValue: LeaseTerms
  errors?: Record<string, string>
}

const props = withDefaults(defineProps<Props>(), {
  errors: () => ({})
})

const emit = defineEmits<{
  'update:modelValue': [value: LeaseTerms]
  'valid': [isValid: boolean]
}>()

// Default terms
const defaultTerms: LeaseTerms = {
  duration: 12,
  autoRenewal: false,
  noticePeriod: 30,
  rentIncreaseRate: 0,
  rentIncreaseFrequency: 'annual',
  lateFeeAmount: 0,
  lateFeeGracePeriod: 5,
  utilities: {
    included: [],
    tenantResponsible: []
  },
  maintenance: {
    landlordResponsible: [],
    tenantResponsible: []
  },
  pets: {
    allowed: false,
    deposit: 0,
    monthlyFee: 0,
    restrictions: []
  },
  subletting: {
    allowed: false,
    requiresApproval: true
  },
  parkingSpaces: 0,
  storageUnit: false
}

// Local form data
const localTerms = ref<LeaseTerms>({
  ...defaultTerms,
  ...props.modelValue
})

// Pet restrictions as text (comma separated)
const petRestrictionsText = computed({
  get: () => localTerms.value.pets.restrictions?.join(', ') || '',
  set: (val: string) => {
    localTerms.value.pets.restrictions = val.split(',').map(s => s.trim()).filter(s => s)
  }
})

// Utility options
const utilityOptions = [
  { value: 'water', label: 'Water' },
  { value: 'electricity', label: 'Electricity' },
  { value: 'gas', label: 'Gas' },
  { value: 'internet', label: 'Internet' },
  { value: 'trash', label: 'Trash Collection' },
  { value: 'sewage', label: 'Sewage' },
  { value: 'heating', label: 'Heating' },
  { value: 'cooling', label: 'Air Conditioning' }
]

// Validation
function validate(): boolean {
  // Terms are optional, so always valid
  emit('valid', true)
  return true
}

// Watch for changes and emit
watch(localTerms, (newVal) => {
  emit('update:modelValue', { ...newVal })
  validate()
}, { deep: true })

// Watch for external modelValue changes
watch(() => props.modelValue, (newVal) => {
  const merged = { ...defaultTerms, ...newVal }
  if (JSON.stringify(merged) !== JSON.stringify(localTerms.value)) {
    localTerms.value = merged
  }
}, { deep: true })

// Expose validate method
defineExpose({ validate })
</script>

<style scoped>
.label {
  @apply block text-sm font-medium text-gray-700 mb-1;
}

.input {
  @apply block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm;
}

.card {
  @apply bg-white rounded-lg shadow;
}
</style>
