<template>
  <div class="owner-structure-form">
    <div class="card p-6">
      <h2 class="text-lg font-semibold text-gray-900 mb-1">
        {{ $t('properties.wizard.steps.ownerStructure.title') }}
      </h2>
      <p class="text-sm text-gray-600 mb-6">
        {{ $t('properties.wizard.steps.ownerStructure.description') }}
      </p>

      <div class="space-y-6">
        <!-- Property Structure Section (Multi-Unit Only) - FIRST -->
        <div v-if="isMultiUnit" class="pb-6 border-b border-gray-200">
          <h3 class="text-md font-medium text-gray-900 mb-4 pb-2 border-b border-gray-200">
            {{ $t('properties.wizard.ownerStructure.structureSection') }}
          </h3>

          <!-- Ownership Model -->
          <div>
            <label for="ownership-model" class="label">
              {{ $t('properties.wizard.ownerStructure.ownershipModel') }}
              <span class="text-red-500">*</span>
            </label>
            <select
              id="ownership-model"
              v-model="localData.ownershipModel"
              class="input"
            >
              <option value="single_owner">{{ $t('properties.wizard.ownerStructure.ownershipModels.singleOwner') }}</option>
              <option value="co_ownership">{{ $t('properties.wizard.ownerStructure.ownershipModels.coOwnership') }}</option>
              <option value="unit_ownership">{{ $t('properties.wizard.ownerStructure.ownershipModels.unitOwnership') }}</option>
            </select>
            <p class="mt-1 text-sm text-gray-500">
              {{ getOwnershipModelDescription(localData.ownershipModel) }}
            </p>
          </div>
        </div>

        <!-- Owner Selection Section -->
        <div>
          <h3 class="text-md font-medium text-gray-900 mb-4 pb-2 border-b border-gray-200">
            {{ $t('properties.wizard.ownerStructure.ownerSection') }}
          </h3>

          <!-- Info banner for Unit Ownership model -->
          <div v-if="isUnitOwnership" class="bg-amber-50 border border-amber-200 rounded-lg p-4 mb-4">
            <div class="flex items-start">
              <svg class="h-5 w-5 text-amber-600 mr-2 mt-0.5 flex-shrink-0" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" d="M12 9v3.75m9-.75a9 9 0 1 1-18 0 9 9 0 0 1 18 0Zm-9 3.75h.008v.008H12v-.008Z" />
              </svg>
              <p class="text-sm text-amber-800">
                {{ $t('properties.wizard.ownerStructure.unitOwnershipNote') }}
              </p>
            </div>
          </div>

          <!-- Owner Search -->
          <div>
            <label for="owner-search" class="label">
              {{ $t('properties.wizard.owner.searchOwner') }}
              <span v-if="!isUnitOwnership" class="text-red-500">*</span>
              <span v-else class="text-gray-400 text-xs font-normal ml-1">{{ $t('common.optional') }}</span>
            </label>

            <!-- Search Input with Autocomplete -->
            <div class="relative">
              <input
                id="owner-search"
                v-model="searchQuery"
                type="text"
                class="input pr-10"
                :class="{ 'input-error': formErrors.ownerId }"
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
              v-if="showDropdown && !selectedOwner"
              class="absolute z-10 mt-1 w-full max-w-md bg-white shadow-lg max-h-60 rounded-md py-1 text-base ring-1 ring-black ring-opacity-5 overflow-auto focus:outline-none sm:text-sm"
            >
              <div v-if="ownerStore.isLoading || isSearching" class="px-4 py-2 text-sm text-gray-500">
                {{ $t('properties.wizard.owner.searching') }}
              </div>
              <div v-else-if="filteredOwners.length === 0" class="px-4 py-2 text-sm text-gray-500">
                {{ $t('properties.wizard.owner.noResults') }}
              </div>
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
              </div>
            </div>

            <p v-if="formErrors.ownerId" class="mt-1 text-sm text-red-600">{{ formErrors.ownerId }}</p>
          </div>

          <!-- Selected Owner Display -->
          <div v-if="selectedOwner" class="mt-4 bg-green-50 border border-green-200 rounded-lg p-4">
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

          <!-- Divider and Quick Create -->
          <div class="mt-4 relative">
            <div class="absolute inset-0 flex items-center" aria-hidden="true">
              <div class="w-full border-t border-gray-300"></div>
            </div>
            <div class="relative flex justify-center">
              <span class="px-2 bg-white text-sm text-gray-500">{{ $t('common.or') }}</span>
            </div>
          </div>

          <div class="mt-4">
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

        <!-- Units Section (only shown if isMultiUnit) -->
        <div v-if="isMultiUnit" class="pt-6 border-t border-gray-200">
          <h3 class="text-md font-medium text-gray-900 mb-4 pb-2 border-b border-gray-200">
            {{ $t('properties.wizard.ownerStructure.unitsSection') }}
          </h3>

          <!-- Units List -->
          <div v-if="localUnits.length > 0" class="mb-6">
            <h4 class="text-sm font-medium text-gray-700 mb-3">
              {{ $t('properties.wizard.ownerStructure.unitsAdded', { count: localUnits.length }) }}
            </h4>
            <div class="space-y-3">
              <div
                v-for="(unit, index) in localUnits"
                :key="index"
                class="border border-gray-200 rounded-lg p-4 hover:border-blue-300 transition-colors"
              >
                <div class="flex items-start justify-between">
                  <div class="flex-1 grid grid-cols-1 md:grid-cols-5 gap-3">
                    <div>
                      <p class="text-xs font-medium text-gray-500">{{ $t('properties.units.unitNumber') }}</p>
                      <p class="text-sm text-gray-900">{{ unit.unitNumber }}</p>
                    </div>
                    <div>
                      <p class="text-xs font-medium text-gray-500">{{ $t('properties.units.type') }}</p>
                      <p class="text-sm text-gray-900">{{ $t(`properties.units.types.${unit.unitType}`) }}</p>
                    </div>
                    <div>
                      <p class="text-xs font-medium text-gray-500">{{ $t('properties.units.bedrooms') }} / {{ $t('properties.units.bathrooms') }}</p>
                      <p class="text-sm text-gray-900">{{ unit.bedrooms }} / {{ unit.bathrooms }}</p>
                    </div>
                    <div v-if="localData.ownershipModel === 'unit_ownership'">
                      <p class="text-xs font-medium text-gray-500">{{ $t('properties.wizard.ownerStructure.unitOwner') }}</p>
                      <p class="text-sm text-gray-900">{{ getUnitOwnerName(unit) }}</p>
                    </div>
                  </div>
                  <div class="flex items-center ml-4 space-x-2">
                    <button
                      type="button"
                      @click="editUnit(index)"
                      class="text-blue-600 hover:text-blue-800"
                      :title="$t('common.edit')"
                    >
                      <PencilIcon class="h-4 w-4" />
                    </button>
                    <button
                      type="button"
                      @click="removeUnit(index)"
                      class="text-red-600 hover:text-red-800"
                      :title="$t('common.delete')"
                    >
                      <TrashIcon class="h-4 w-4" />
                    </button>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- Empty State for Units -->
          <div v-else class="text-center py-8 border-2 border-dashed border-gray-300 rounded-lg mb-6">
            <BuildingOfficeIcon class="mx-auto h-10 w-10 text-gray-400" />
            <h4 class="mt-2 text-sm font-medium text-gray-900">{{ $t('properties.units.noUnits') }}</h4>
            <p class="mt-1 text-xs text-gray-500">{{ $t('properties.wizard.ownerStructure.addUnitsHelp') }}</p>
          </div>

          <!-- Add Unit Form -->
          <div class="bg-gray-50 rounded-lg p-4">
            <h4 class="text-sm font-medium text-gray-900 mb-4">
              {{ editingIndex !== null ? $t('properties.units.editUnit') : $t('properties.units.addUnit') }}
            </h4>

            <div class="space-y-4">
              <!-- Row 1: Unit Number, Type, Status -->
              <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
                <div>
                  <label for="unit-number" class="label text-xs">
                    {{ $t('properties.units.unitNumber') }}
                    <span class="text-red-500">*</span>
                  </label>
                  <input
                    id="unit-number"
                    v-model="currentUnit.unitNumber"
                    type="text"
                    class="input input-sm"
                    :class="{ 'input-error': unitErrors.unitNumber }"
                    :placeholder="$t('properties.wizard.units.unitNumberPlaceholder')"
                  />
                  <p v-if="unitErrors.unitNumber" class="mt-1 text-xs text-red-600">{{ unitErrors.unitNumber }}</p>
                </div>

                <div>
                  <label for="unit-type" class="label text-xs">
                    {{ $t('properties.units.type') }}
                    <span class="text-red-500">*</span>
                  </label>
                  <select
                    id="unit-type"
                    v-model="currentUnit.unitType"
                    class="input input-sm"
                    :class="{ 'input-error': unitErrors.unitType }"
                  >
                    <option value="">{{ $t('properties.units.selectType') }}</option>
                    <option v-for="type in unitTypes" :key="type" :value="type">
                      {{ $t(`properties.units.types.${type}`) }}
                    </option>
                  </select>
                  <p v-if="unitErrors.unitType" class="mt-1 text-xs text-red-600">{{ unitErrors.unitType }}</p>
                </div>

                <div>
                  <label for="unit-status" class="label text-xs">
                    {{ $t('properties.units.statusLabel') }}
                  </label>
                  <select
                    id="unit-status"
                    v-model="currentUnit.status"
                    class="input input-sm"
                  >
                    <option v-for="status in unitStatuses" :key="status" :value="status">
                      {{ $t(`properties.units.status.${status}`) }}
                    </option>
                  </select>
                </div>
              </div>

              <!-- Row 2: Floor, Bedrooms, Bathrooms, Area -->
              <div class="grid grid-cols-2 md:grid-cols-4 gap-4">
                <div>
                  <label for="unit-floor" class="label text-xs">{{ $t('properties.units.floor') }}</label>
                  <input
                    id="unit-floor"
                    v-model.number="currentUnit.floor"
                    type="number"
                    class="input input-sm"
                    :placeholder="$t('properties.wizard.units.floorPlaceholder')"
                  />
                </div>
                <div>
                  <label for="unit-bedrooms" class="label text-xs">{{ $t('properties.units.bedrooms') }}</label>
                  <input
                    id="unit-bedrooms"
                    v-model.number="currentUnit.bedrooms"
                    type="number"
                    min="0"
                    class="input input-sm"
                    placeholder="0"
                  />
                </div>
                <div>
                  <label for="unit-bathrooms" class="label text-xs">{{ $t('properties.units.bathrooms') }}</label>
                  <input
                    id="unit-bathrooms"
                    v-model.number="currentUnit.bathrooms"
                    type="number"
                    min="0"
                    step="0.5"
                    class="input input-sm"
                    placeholder="0"
                  />
                </div>
                <div>
                  <label for="unit-area" class="label text-xs">{{ $t('properties.units.area') }} (m²)</label>
                  <input
                    id="unit-area"
                    v-model.number="currentUnit.area"
                    type="number"
                    min="0"
                    step="0.01"
                    class="input input-sm"
                    placeholder="0"
                  />
                </div>
              </div>

              <!-- Unit Owner Selection (only for unit_ownership model) -->
              <div v-if="localData.ownershipModel === 'unit_ownership'" class="grid grid-cols-1 gap-4">
                <div>
                  <label for="unit-owner" class="label text-xs">
                    {{ $t('properties.wizard.ownerStructure.unitOwner') }}
                    <span class="text-gray-400 text-xs font-normal ml-1">{{ $t('properties.wizard.ownerStructure.unitOwnerOptional') }}</span>
                  </label>
                  <select
                    id="unit-owner"
                    v-model="currentUnit.ownerId"
                    class="input input-sm"
                  >
                    <option value="">{{ $t('properties.wizard.ownerStructure.useMainOwner') }}</option>
                    <option v-for="owner in ownerStore.activeOwners" :key="owner.id" :value="owner.id">
                      {{ titledPartyName(owner, t) }}
                      <span v-if="owner.companyName && partyName(owner) !== owner.companyName">({{ owner.companyName }})</span>
                    </option>
                  </select>
                  <p class="mt-1 text-xs text-gray-500">
                    {{ $t('properties.wizard.ownerStructure.unitOwnerHelp') }}
                  </p>
                </div>
              </div>

              <!-- Add/Update Button -->
              <div class="flex justify-end space-x-2">
                <button
                  v-if="editingIndex !== null"
                  type="button"
                  @click="cancelEdit"
                  class="btn-outline btn-sm"
                >
                  {{ $t('common.cancel') }}
                </button>
                <button
                  type="button"
                  @click="addOrUpdateUnit"
                  class="btn-primary btn-sm"
                >
                  {{ editingIndex !== null ? $t('common.update') : $t('properties.wizard.units.addUnitButton') }}
                </button>
              </div>
            </div>
          </div>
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
                      <PartyCategorySelect
                        id="quick-owner-type"
                        v-model="quickCreateForm.ownerType"
                        role="owner"
                        required
                      />
                    </div>

                    <!-- Individual Fields -->
                    <div v-if="isNaturalPersonCategory(quickCreateForm.ownerType)" class="grid grid-cols-2 gap-4">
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
                    <div v-if="isOrganizationCategory(quickCreateForm.ownerType)">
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

                    <LegalFormSelect
                      v-if="isOrganizationCategory(quickCreateForm.ownerType)"
                      id="quick-legal-form"
                      v-model="quickCreateForm.legalForm"
                      data-testid="owner-legal-form"
                    />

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
                        class="h-5 w-5 rounded border-2 border-gray-400 text-blue-600 focus:ring-2 focus:ring-blue-500 focus:ring-offset-1 checked:bg-blue-600 checked:border-blue-600"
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
import PartyCategorySelect from '@/shared/components/PartyCategorySelect.vue'
import LegalFormSelect from '@/shared/components/LegalFormSelect.vue'
import { isNaturalPersonCategory, isOrganizationCategory } from '@/utils/partyCategory'
import { ref, computed, watch, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  MagnifyingGlassIcon,
  UserIcon,
  PlusCircleIcon,
  UserPlusIcon,
  TrashIcon,
  PencilIcon,
  BuildingOfficeIcon
} from '@heroicons/vue/24/outline'
import {
  Dialog,
  DialogPanel,
  DialogTitle,
  TransitionRoot,
  TransitionChild
} from '@headlessui/vue'
import { useOwnerStore, type Owner, type CreateOwnerRequest } from '@/stores/owner'
import type { CreatePropertyRequest, CreateUnitRequest, UnitType, UnitStatus, UnitFurnishing, OwnershipModel, MoneyAmount } from '@/types/property'

interface Props {
  modelValue: Partial<CreatePropertyRequest> & { units?: Partial<CreateUnitRequest>[] }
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

// Computed from parent
const isMultiUnit = computed(() => props.modelValue.isMultiUnit === true)

// Check if unit_ownership model - owner becomes optional since each unit has its own owner
const isUnitOwnership = computed(() =>
  isMultiUnit.value && localData.value.ownershipModel === 'unit_ownership'
)

// Local state
const localData = ref<Partial<CreatePropertyRequest>>({
  ownerId: props.modelValue.ownerId || props.preselectedOwnerId || '',
  ownershipModel: props.modelValue.ownershipModel || 'single_owner'
})
const localUnits = ref<Partial<CreateUnitRequest>[]>(props.modelValue.units || [])

const searchQuery = ref('')
const showDropdown = ref(false)
const isSearching = ref(false)
const formErrors = ref<Record<string, string>>({})
const showCreateModal = ref(false)
const isCreatingOwner = ref(false)

// Unit form state
const editingIndex = ref<number | null>(null)
const unitErrors = ref<Record<string, string>>({})
const currentUnit = ref<Partial<CreateUnitRequest>>({
  unitNumber: '',
  unitType: '' as UnitType,
  status: 'available' as UnitStatus,
  floor: undefined,
  bedrooms: 0,
  bathrooms: 0,
  area: 0,
  furnishing: 'unfurnished' as UnitFurnishing,
  ownerId: '',
})

const quickCreateForm = ref<CreateOwnerRequest>({
  ownerType: 'individual' as any,
  legalForm: '',
  email: '',
  firstName: '',
  lastName: '',
  companyName: '',
  managerName: '',
  phone: '',
  sendInvitation: true
})

// Constants
const unitTypes: UnitType[] = [
  'apartment', 'studio', 'penthouse', 'loft', 'duplex',
  'retail', 'office', 'warehouse', 'parking', 'storage', 'commercial'
]

const unitStatuses: UnitStatus[] = [
  'available', 'rented', 'owner_occupied', 'maintenance', 'renovation', 'reserved', 'inactive'
]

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
  if (isNaturalPersonCategory(form.ownerType)) {
    return form.firstName.trim() !== '' && form.lastName.trim() !== ''
  } else {
    return form.companyName.trim() !== ''
  }
})

// Methods
function handleSearch() {
  isSearching.value = true
  setTimeout(() => {
    isSearching.value = false
  }, 300)
}

function selectOwner(owner: Owner) {
  localData.value.ownerId = owner.id
  searchQuery.value = partyName(owner)
  showDropdown.value = false
  emitUpdate()
  validateForm()
}

function clearSelection() {
  localData.value.ownerId = ''
  searchQuery.value = ''
  emitUpdate()
  validateForm()
}

async function handleQuickCreate() {
  if (!isQuickCreateFormValid.value || isCreatingOwner.value) return

  isCreatingOwner.value = true
  try {
    const newOwner = await ownerStore.createOwner(quickCreateForm.value)
    selectOwner(newOwner)

    quickCreateForm.value = {
      ownerType: 'individual' as any,
      legalForm: '',
      email: '',
      firstName: '',
      lastName: '',
      companyName: '',
      managerName: '',
      phone: '',
      sendInvitation: true
    }
    showCreateModal.value = false
  } catch (error) {
    console.error('Failed to create owner:', error)
  } finally {
    isCreatingOwner.value = false
  }
}

function getOwnershipModelDescription(model: OwnershipModel | undefined): string {
  const descriptions: Record<string, string> = {
    single_owner: t('properties.wizard.ownerStructure.ownershipModelDescriptions.singleOwner'),
    co_ownership: t('properties.wizard.ownerStructure.ownershipModelDescriptions.coOwnership'),
    unit_ownership: t('properties.wizard.ownerStructure.ownershipModelDescriptions.unitOwnership')
  }
  return descriptions[model || 'single_owner'] || ''
}

function getUnitOwnerName(unit: Partial<CreateUnitRequest>): string {
  if (!unit.ownerId) {
    return t('properties.wizard.ownerStructure.mainOwner')
  }
  const owner = ownerStore.owners.find(o => o.id === unit.ownerId)
  return owner ? titledPartyName(owner, t) : t('properties.wizard.ownerStructure.mainOwner')
}

// Unit management
function validateUnit(): boolean {
  unitErrors.value = {}

  if (!currentUnit.value.unitNumber?.trim()) {
    unitErrors.value.unitNumber = t('properties.wizard.units.validation.unitNumberRequired')
  }

  if (!currentUnit.value.unitType) {
    unitErrors.value.unitType = t('properties.wizard.units.validation.unitTypeRequired')
  }

  // Check for duplicate unit numbers
  const isDuplicate = localUnits.value.some(
    (unit, idx) =>
      unit.unitNumber?.trim().toLowerCase() === currentUnit.value.unitNumber?.trim().toLowerCase() &&
      idx !== editingIndex.value
  )

  if (isDuplicate) {
    unitErrors.value.unitNumber = t('properties.wizard.units.validation.unitNumberDuplicate')
  }

  return Object.keys(unitErrors.value).length === 0
}

function addOrUpdateUnit() {
  if (!validateUnit()) return

  if (editingIndex.value !== null) {
    localUnits.value[editingIndex.value] = { ...currentUnit.value }
    editingIndex.value = null
  } else {
    localUnits.value.push({ ...currentUnit.value })
  }

  resetCurrentUnit()
  emitUpdate()
  validateForm()
}

function editUnit(index: number) {
  editingIndex.value = index
  currentUnit.value = { ...localUnits.value[index] }
}

function removeUnit(index: number) {
  localUnits.value.splice(index, 1)
  emitUpdate()
  validateForm()
}

function resetCurrentUnit() {
  currentUnit.value = {
    unitNumber: '',
    unitType: '' as UnitType,
    status: 'available' as UnitStatus,
    floor: undefined,
    bedrooms: 0,
    bathrooms: 0,
    area: 0,
    furnishing: 'unfurnished' as UnitFurnishing,
    ownerId: '',
  }
  unitErrors.value = {}
}

function cancelEdit() {
  editingIndex.value = null
  resetCurrentUnit()
}

function emitUpdate() {
  emit('update:modelValue', {
    ...props.modelValue,
    ...localData.value,
    units: [...localUnits.value]
  })
}

function validateForm() {
  formErrors.value = {}

  // Owner is required except for unit_ownership model (each unit has its own owner)
  const ownerRequired = !isUnitOwnership.value
  if (ownerRequired && !localData.value.ownerId) {
    formErrors.value.ownerId = t('properties.wizard.validation.ownerRequired')
  }

  // For multi-unit properties, at least one unit is required
  let isValid = ownerRequired ? !!localData.value.ownerId : true

  if (isMultiUnit.value && localUnits.value.length === 0) {
    isValid = false
  }

  emit('valid', {
    stepId: 'ownerStructure',
    isValid,
    errors: formErrors.value
  })

  return isValid
}

// Watch for changes
watch(localData, () => {
  emitUpdate()
}, { deep: true })

// Watch for ownership model changes to clear unit-specific owners when switching away from unit_ownership
watch(() => localData.value.ownershipModel, (newModel) => {
  if (newModel !== 'unit_ownership') {
    // Clear individual owner assignments when not in unit_ownership mode
    localUnits.value = localUnits.value.map(unit => ({ ...unit, ownerId: undefined }))
    emitUpdate()
  }
})

// Click outside to close dropdown
function handleClickOutside(event: MouseEvent) {
  const target = event.target as HTMLElement
  if (!target.closest('.owner-structure-form')) {
    showDropdown.value = false
  }
}

// Lifecycle
onMounted(async () => {
  await ownerStore.fetchOwners()

  // If preselected, set it
  if (props.preselectedOwnerId) {
    localData.value.ownerId = props.preselectedOwnerId
    const owner = selectedOwner.value
    if (owner) {
      searchQuery.value = partyName(owner)
    }
  }

  // Initial validation - owner is required except for unit_ownership model
  const ownerRequired = !isUnitOwnership.value
  const ownerValid = ownerRequired ? !!localData.value.ownerId : true
  const isValid = ownerValid && (!isMultiUnit.value || localUnits.value.length > 0)

  emit('valid', {
    stepId: 'ownerStructure',
    isValid,
    errors: {}
  })

  document.addEventListener('click', handleClickOutside)
})
</script>
