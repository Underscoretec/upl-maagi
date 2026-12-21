<template>
  <div class="owner-assignment-form">
    <div class="card p-6">
      <h2 class="text-lg font-semibold text-gray-900 mb-1">
        {{ $t('properties.wizard.steps.owner.title') }}
      </h2>
      <p class="text-sm text-gray-600 mb-6">
        {{ $t('properties.wizard.steps.owner.description') }}
      </p>

      <div class="space-y-6">
        <!-- Owner Search -->
        <div>
          <label for="owner-search" class="label">
            {{ $t('properties.wizard.owner.searchOwner') }}
            <span class="text-red-500">*</span>
          </label>

          <!-- Search Input with Autocomplete -->
          <div class="relative">
            <input
              id="owner-search"
              v-model="searchQuery"
              type="text"
              class="input pr-10"
              :class="{ 'input-error': errors.ownerId }"
              :placeholder="$t('properties.wizard.owner.searchPlaceholder')"
              @input="handleSearch"
              @focus="showDropdown = true"
            />
            <div class="absolute inset-y-0 right-0 flex items-center pr-3 pointer-events-none">
              <MagnifyingGlassIcon class="h-5 w-5 text-gray-400" />
            </div>
          </div>

          <!-- Search Results Dropdown -->
          <div
            v-if="showDropdown"
            class="absolute z-10 mt-1 w-full bg-white shadow-lg max-h-60 rounded-md py-1 text-base ring-1 ring-black ring-opacity-5 overflow-auto focus:outline-none sm:text-sm"
          >
            <!-- Loading State -->
            <div v-if="ownerStore.isLoading || isSearching" class="px-4 py-2 text-sm text-gray-500">
              {{ $t('properties.wizard.owner.searching') }}
            </div>

            <!-- No Results -->
            <div v-else-if="filteredOwners.length === 0" class="px-4 py-2 text-sm text-gray-500">
              {{ $t('properties.wizard.owner.noResults') }}
            </div>

            <!-- Owner List -->
            <div
              v-for="owner in filteredOwners"
              :key="owner.id"
              @click="selectOwner(owner)"
              class="cursor-pointer select-none relative py-2 pl-3 pr-9 hover:bg-blue-50"
            >
              <div class="flex items-center">
                <div class="flex-shrink-0">
                  <div class="h-10 w-10 rounded-full bg-blue-100 flex items-center justify-center">
                    <UserIcon class="h-6 w-6 text-blue-600" />
                  </div>
                </div>
                <div class="ml-3">
                  <p class="text-sm font-medium text-gray-900">
                    {{ titledPartyName(owner, t) }}
                    <span v-if="owner.companyName && partyName(owner) !== owner.companyName" class="text-gray-500">({{ owner.companyName }})</span>
                  </p>
                  <p class="text-xs text-gray-500">{{ owner.email }}</p>
                </div>
              </div>
              <span
                v-if="localData.ownerId === owner.id"
                class="absolute inset-y-0 right-0 flex items-center pr-4 text-blue-600"
              >
                <CheckIcon class="h-5 w-5" />
              </span>
            </div>
          </div>

          <p v-if="errors.ownerId" class="mt-1 text-sm text-red-600">{{ errors.ownerId }}</p>
        </div>

        <!-- Selected Owner Display -->
        <div v-if="selectedOwner" class="bg-green-50 border border-green-200 rounded-lg p-4">
          <div class="flex items-start">
            <div class="flex-shrink-0">
              <div class="h-12 w-12 rounded-full bg-green-100 flex items-center justify-center">
                <UserIcon class="h-7 w-7 text-green-600" />
              </div>
            </div>
            <div class="ml-4 flex-1">
              <h4 class="text-sm font-semibold text-green-900">
                {{ $t('properties.wizard.owner.selectedOwner') }}
              </h4>
              <div class="mt-2 space-y-1 text-sm text-green-800">
                <p>
                  <span class="font-medium">{{ $t('properties.wizard.owner.name') }}:</span>
                  {{ titledPartyName(selectedOwner, t) }}
                </p>
                <p v-if="selectedOwner.companyName">
                  <span class="font-medium">{{ $t('properties.wizard.owner.company') }}:</span>
                  {{ selectedOwner.companyName }}
                </p>
                <p>
                  <span class="font-medium">{{ $t('properties.wizard.owner.email') }}:</span>
                  {{ selectedOwner.email }}
                </p>
                <p v-if="selectedOwner.phone">
                  <span class="font-medium">{{ $t('properties.wizard.owner.phone') }}:</span>
                  {{ selectedOwner.phone }}
                </p>
                <p>
                  <span class="font-medium">{{ $t('properties.wizard.owner.type') }}:</span>
                  {{ $t(`properties.wizard.owner.types.${selectedOwner.ownerType}`) }}
                </p>
              </div>
              <button
                type="button"
                @click="clearSelection"
                class="mt-3 text-sm text-green-700 hover:text-green-900 font-medium"
              >
                {{ $t('properties.wizard.owner.changeOwner') }}
              </button>
            </div>
          </div>
        </div>

        <!-- Divider -->
        <div class="relative">
          <div class="absolute inset-0 flex items-center" aria-hidden="true">
            <div class="w-full border-t border-gray-300"></div>
          </div>
          <div class="relative flex justify-center">
            <span class="px-2 bg-white text-sm text-gray-500">
              {{ $t('common.or') }}
            </span>
          </div>
        </div>

        <!-- Quick Create Owner Button -->
        <div>
          <button
            type="button"
            @click="showCreateModal = true"
            class="w-full flex items-center justify-center px-4 py-3 border-2 border-dashed border-gray-300 rounded-lg hover:border-blue-400 hover:bg-blue-50 transition-colors"
          >
            <PlusCircleIcon class="h-6 w-6 text-gray-400 mr-2" />
            <span class="text-sm font-medium text-gray-700">
              {{ $t('properties.wizard.owner.createNew') }}
            </span>
          </button>
        </div>
      </div>
    </div>

    <!-- Quick Create Owner Modal -->
    <TransitionRoot :show="showCreateModal" as="template">
      <Dialog as="div" class="relative z-50" @close="showCreateModal = false">
        <TransitionChild
          as="template"
          enter="ease-out duration-300"
          enter-from="opacity-0"
          enter-to="opacity-100"
          leave="ease-in duration-200"
          leave-from="opacity-100"
          leave-to="opacity-0"
        >
          <div class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity" />
        </TransitionChild>

        <div class="fixed inset-0 z-10 overflow-y-auto">
          <div class="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
            <TransitionChild
              as="template"
              enter="ease-out duration-300"
              enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
              enter-to="opacity-100 translate-y-0 sm:scale-100"
              leave="ease-in duration-200"
              leave-from="opacity-100 translate-y-0 sm:scale-100"
              leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
            >
              <DialogPanel class="relative transform overflow-hidden rounded-lg bg-white px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-lg sm:p-6">
                <div>
                  <div class="flex items-center mb-4">
                    <div class="mx-auto flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-full bg-blue-100">
                      <UserPlusIcon class="h-6 w-6 text-blue-600" aria-hidden="true" />
                    </div>
                    <DialogTitle as="h3" class="ml-4 text-lg font-semibold leading-6 text-gray-900">
                      {{ $t('properties.wizard.owner.quickCreateTitle') }}
                    </DialogTitle>
                  </div>

                  <form @submit.prevent="handleQuickCreate" class="space-y-4">
                    <!-- Owner Type -->
                    <div>
                      <label for="quick-owner-type" class="label">
                        {{ $t('properties.wizard.owner.ownerType') }}
                        <span class="text-red-500">*</span>
                      </label>
                      <select
                        id="quick-owner-type"
                        v-model="quickCreateForm.ownerType"
                        class="input"
                        required
                      >
                        <option value="">{{ $t('properties.wizard.owner.selectOwnerType') }}</option>
                        <option value="individual">{{ $t('properties.wizard.owner.types.individual') }}</option>
                        <option value="corporate">{{ $t('properties.wizard.owner.types.corporate') }}</option>
                      </select>
                    </div>

                    <!-- Individual Fields -->
                    <div v-if="quickCreateForm.ownerType === 'individual'" class="grid grid-cols-2 gap-4">
                      <div>
                        <label for="quick-first-name" class="label">
                          {{ $t('properties.wizard.owner.firstName') }}
                          <span class="text-red-500">*</span>
                        </label>
                        <input
                          id="quick-first-name"
                          v-model="quickCreateForm.firstName"
                          type="text"
                          class="input"
                          required
                        />
                      </div>
                      <div>
                        <label for="quick-last-name" class="label">
                          {{ $t('properties.wizard.owner.lastName') }}
                          <span class="text-red-500">*</span>
                        </label>
                        <input
                          id="quick-last-name"
                          v-model="quickCreateForm.lastName"
                          type="text"
                          class="input"
                          required
                        />
                      </div>
                    </div>

                    <!-- Corporate Fields -->
                    <div v-if="quickCreateForm.ownerType === 'corporate'">
                      <label for="quick-company-name" class="label">
                        {{ $t('properties.wizard.owner.companyName') }}
                        <span class="text-red-500">*</span>
                      </label>
                      <input
                        id="quick-company-name"
                        v-model="quickCreateForm.companyName"
                        type="text"
                        class="input"
                        required
                      />
                    </div>

                    <!-- Email -->
                    <div>
                      <label for="quick-email" class="label">
                        {{ $t('properties.wizard.owner.email') }}
                        <span class="text-red-500">*</span>
                      </label>
                      <input
                        id="quick-email"
                        v-model="quickCreateForm.email"
                        type="email"
                        class="input"
                        required
                      />
                    </div>

                    <!-- Phone -->
                    <div>
                      <label for="quick-phone" class="label">
                        {{ $t('properties.wizard.owner.phone') }}
                        <span class="text-red-500">*</span>
                      </label>
                      <PhoneInput
                        id="quick-phone"
                        v-model="quickCreateForm.phone"
                        required
                        @update:valid="quickPhoneValid = $event"
                      />
                    </div>

                    <!-- Send Invitation -->
                    <div class="flex items-center">
                      <input
                        id="send-invitation"
                        v-model="quickCreateForm.sendInvitation"
                        type="checkbox"
                        class="h-4 w-4 rounded border-gray-300 text-blue-600 focus:ring-blue-500"
                      />
                      <label for="send-invitation" class="ml-2 text-sm text-gray-700">
                        {{ $t('properties.wizard.owner.sendInvitation') }}
                      </label>
                    </div>
                  </form>
                </div>

                <div class="mt-5 sm:mt-6 sm:grid sm:grid-flow-row-dense sm:grid-cols-2 sm:gap-3">
                  <button
                    type="button"
                    @click="handleQuickCreate"
                    :disabled="!isQuickCreateFormValid || isCreatingOwner"
                    class="inline-flex w-full justify-center rounded-md bg-blue-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-blue-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-600 sm:col-start-2 disabled:opacity-50 disabled:cursor-not-allowed"
                  >
                    <span v-if="!isCreatingOwner">{{ $t('properties.wizard.owner.create') }}</span>
                    <span v-else class="flex items-center">
                      <svg class="animate-spin h-4 w-4 mr-2" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                        <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                        <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                      </svg>
                      {{ $t('properties.wizard.owner.creating') }}
                    </span>
                  </button>
                  <button
                    type="button"
                    @click="showCreateModal = false"
                    :disabled="isCreatingOwner"
                    class="mt-3 inline-flex w-full justify-center rounded-md bg-white px-3 py-2 text-sm font-semibold text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 hover:bg-gray-50 sm:col-start-1 sm:mt-0"
                  >
                    {{ $t('common.cancel') }}
                  </button>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>
  </div>
</template>

<script setup lang="ts">
import { partyName, titledPartyName } from '@/utils/partyName'
import { matchesSearch } from '@/utils/searchKey'
import PhoneInput from '@/shared/components/PhoneInput.vue'
import { ref, computed, watch, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  MagnifyingGlassIcon,
  UserIcon,
  CheckIcon,
  PlusCircleIcon,
  UserPlusIcon
} from '@heroicons/vue/24/outline'
import {
  Dialog,
  DialogPanel,
  DialogTitle,
  TransitionRoot,
  TransitionChild
} from '@headlessui/vue'
import { useOwnerStore, type Owner, type CreateOwnerRequest } from '@/stores/owner'
import type { CreatePropertyRequest } from '@/types/property'

interface Props {
  modelValue: Partial<CreatePropertyRequest>
  errors?: Record<string, string>
  preselectedOwnerId?: string
}

interface Emits {
  (e: 'update:modelValue', value: Partial<CreatePropertyRequest>): void
  (e: 'valid', payload: { stepId: string; isValid: boolean; errors?: Record<string, string> }): void
}

const props = defineProps<Props>()
const emit = defineEmits<Emits>()

const { t } = useI18n()
const ownerStore = useOwnerStore()

// Local state
const localData = ref<Partial<CreatePropertyRequest>>({
  ownerId: props.modelValue.ownerId || props.preselectedOwnerId || ''
})

const searchQuery = ref('')
const showDropdown = ref(false)
const isSearching = ref(false)
const errors = ref<Record<string, string>>({})
const showCreateModal = ref(false)
const isCreatingOwner = ref(false)

const quickCreateForm = ref<CreateOwnerRequest>({
  ownerType: '' as any,
  email: '',
  firstName: '',
  lastName: '',
  companyName: '',
  managerName: '',
  phone: '',
  sendInvitation: true
})

// Computed
const filteredOwners = computed(() => {
  if (!searchQuery.value) {
    return ownerStore.activeOwners
  }

  const query = searchQuery.value.toLowerCase()
  return ownerStore.activeOwners.filter(owner =>
    matchesSearch(owner.firstName, query) ||
    matchesSearch(owner.lastName, query) ||
    matchesSearch(owner.email, query) ||
    (owner.companyName && matchesSearch(owner.companyName, query))
  )
})

const selectedOwner = computed(() => {
  return ownerStore.owners.find(o => o.id === localData.value.ownerId) || null
})

// PhoneInput reports whether the number fits the chosen country.
const quickPhoneValid = ref(true)

const isQuickCreateFormValid = computed(() => {
  const form = quickCreateForm.value
  if (!form.ownerType || !form.email || !form.phone || !quickPhoneValid.value) return false

  if (form.ownerType === 'individual') {
    return form.firstName.trim() !== '' && form.lastName.trim() !== ''
  } else {
    return form.companyName.trim() !== ''
  }
})

// Methods
function handleSearch() {
  isSearching.value = true
  // Debounce search
  setTimeout(() => {
    isSearching.value = false
  }, 300)
}

function selectOwner(owner: Owner) {
  localData.value.ownerId = owner.id
  searchQuery.value = partyName(owner)
  showDropdown.value = false
  validateForm()
}

function clearSelection() {
  localData.value.ownerId = ''
  searchQuery.value = ''
  validateForm()
}

async function handleQuickCreate() {
  if (!isQuickCreateFormValid.value || isCreatingOwner.value) return

  isCreatingOwner.value = true
  try {
    const newOwner = await ownerStore.createOwner(quickCreateForm.value)

    // Select the newly created owner
    selectOwner(newOwner)

    // Reset form and close modal
    quickCreateForm.value = {
      ownerType: '' as any,
      email: '',
      firstName: '',
      lastName: '',
      companyName: '',
      managerName: '',
      phone: '',
      sendInvitation: true
    }
    showCreateModal.value = false

    // Show success notification
    // TODO: Add notification system
    console.log('Owner created successfully')
  } catch (error) {
    console.error('Failed to create owner:', error)
    // TODO: Show error notification
  } finally {
    isCreatingOwner.value = false
  }
}

function validateForm() {
  if (!localData.value.ownerId) {
    errors.value.ownerId = t('properties.wizard.validation.ownerRequired')
  } else {
    delete errors.value.ownerId
  }

  const isValid = !!localData.value.ownerId

  emit('valid', {
    stepId: 'owner',
    isValid,
    errors: errors.value
  })

  return isValid
}

// Watch for changes
watch(localData, (newValue) => {
  // Merge with existing modelValue to preserve data from other steps
  emit('update:modelValue', { ...props.modelValue, ...newValue })
  validateForm()
}, { deep: true })

// Click outside to close dropdown
function handleClickOutside(event: MouseEvent) {
  const target = event.target as HTMLElement
  if (!target.closest('.owner-assignment-form')) {
    showDropdown.value = false
  }
}

// Lifecycle
onMounted(async () => {
  // Fetch owners
  await ownerStore.fetchOwners()

  // If preselected, set it
  if (props.preselectedOwnerId) {
    localData.value.ownerId = props.preselectedOwnerId
    const owner = selectedOwner.value
    if (owner) {
      searchQuery.value = partyName(owner)
    }
  }

  // Check if form is valid without setting error messages
  // This ensures buttons are properly disabled but errors don't show until user interacts
  const isValid = !!localData.value.ownerId

  emit('valid', {
    stepId: 'owner',
    isValid,
    errors: {}  // Empty errors object - no messages shown
  })

  // Add click outside listener
  document.addEventListener('click', handleClickOutside)
})
</script>
