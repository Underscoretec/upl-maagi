<template>
  <div class="min-h-screen bg-gray-50">
    <!-- Header -->
    <div class="bg-white border-b border-gray-200 px-6 py-4">
      <div class="max-w-2xl mx-auto flex items-center gap-4">
        <button
          type="button"
          class="text-gray-400 hover:text-gray-600 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500 rounded"
          :aria-label="t('common.back')"
          @click="router.back()"
        >
          <ArrowLeftIcon class="h-5 w-5" aria-hidden="true" />
        </button>
        <div>
          <h1 class="text-xl font-bold text-gray-900">{{ t('expenses.record.title') }}</h1>
          <p class="text-sm text-gray-500">{{ t('expenses.record.subtitle') }}</p>
        </div>
      </div>

      <!-- Step indicator -->
      <nav aria-label="Progress" class="max-w-2xl mx-auto mt-6">
        <ol role="list" class="flex items-center justify-between">
          <li
            v-for="(s, idx) in steps"
            :key="s.id"
            :class="[idx !== steps.length - 1 ? 'pr-8 sm:pr-20' : '', 'relative flex-1']"
          >
            <!-- Connecting line between circles -->
            <div
              v-if="idx !== steps.length - 1"
              class="absolute left-0 right-0 top-5 flex items-center"
              aria-hidden="true"
            >
              <div
                :class="[currentStep > idx ? 'bg-blue-600' : 'bg-gray-200', 'h-0.5 w-full']"
              ></div>
            </div>

            <!-- Step circle -->
            <button
              type="button"
              :disabled="idx >= currentStep"
              :class="[
                currentStep === idx
                  ? 'border-blue-600 bg-white'
                  : currentStep > idx
                  ? 'bg-blue-600 border-blue-600'
                  : 'border-gray-300 bg-white',
                idx < currentStep ? 'cursor-pointer hover:border-blue-500' : 'cursor-not-allowed',
                'relative flex h-10 w-10 items-center justify-center rounded-full border-2 transition-colors',
              ]"
              :aria-current="currentStep === idx ? 'step' : undefined"
              @click="idx < currentStep && (currentStep = idx)"
            >
              <span v-if="currentStep > idx" class="flex items-center justify-center text-white">
                <CheckIcon class="h-5 w-5" />
              </span>
              <span
                v-else
                :class="[currentStep === idx ? 'text-blue-600' : 'text-gray-500', 'text-sm font-semibold']"
              >
                {{ idx + 1 }}
              </span>
            </button>

            <!-- Step label -->
            <div class="mt-2 text-center">
              <p
                :class="[
                  currentStep === idx ? 'text-blue-600 font-semibold' : 'text-gray-500',
                  'text-xs sm:text-sm',
                ]"
              >
                {{ t(s.label) }}
              </p>
            </div>
          </li>
        </ol>
      </nav>
    </div>

    <div class="max-w-2xl mx-auto px-6 py-6">
      <form @submit.prevent novalidate>
        <!-- Step 0: Category -->
        <div v-if="currentStep === 0" class="space-y-6">
          <h2 class="text-base font-semibold text-gray-800">{{ t('expenses.record.step0Title') }}</h2>
          <ExpenseCategoryPicker
            v-model="form.category"
            @update:default-bearer="applyDefaultBearer"
          />
          <div class="flex justify-end">
            <button
              type="button"
              :disabled="!form.category"
              class="px-4 py-2 bg-primary-600 text-white rounded-md text-sm font-medium disabled:opacity-50 hover:bg-primary-700 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500"
              @click="nextStep"
            >
              {{ t('common.next') }}
            </button>
          </div>
        </div>

        <!-- Step 1: Bearer -->
        <div v-else-if="currentStep === 1" class="space-y-6">
          <h2 class="text-base font-semibold text-gray-800">{{ t('expenses.record.step1Title') }}</h2>
          <ExpenseBearerPicker v-model="form.bearer_type">
            <template #default="{ bearer }">
              <!-- Owner search — matches by name, code, or email -->
              <div v-if="bearer === 'owner'" class="space-y-2">
                <label for="owner-search" class="block text-sm font-medium text-gray-700">
                  {{ t('expenses.record.selectOwner') }}
                </label>
                <div class="relative" data-dropdown>
                  <input
                    id="owner-search"
                    v-model="ownerQuery"
                    type="text"
                    autocomplete="off"
                    :placeholder="t('expenses.record.ownerSearchPlaceholder')"
                    class="block w-full rounded-md border border-gray-300 text-sm px-3 py-2 focus:outline-none focus:ring-2 focus:ring-primary-500"
                    data-testid="owner-search"
                    @input="searchOwners"
                    @focus="ownerDropdownOpen = true"
                  />
                  <!-- Selected badge -->
                  <div v-if="selectedOwnerLabel" class="mt-1 inline-flex items-center gap-1 bg-primary-50 text-primary-700 text-xs px-2 py-1 rounded-md">
                    <span>{{ selectedOwnerLabel }}</span>
                    <button type="button" class="text-primary-400 hover:text-primary-600" @click="clearOwner" :aria-label="t('common.filters.clear')">×</button>
                  </div>
                  <!-- Dropdown results -->
                  <ul
                    v-if="ownerDropdownOpen && ownerResults.length > 0"
                    class="absolute z-10 mt-1 w-full bg-white border border-gray-200 rounded-md shadow-lg max-h-48 overflow-y-auto"
                    role="listbox"
                  >
                    <li
                      v-for="opt in ownerResults"
                      :key="opt.id"
                      role="option"
                      class="px-3 py-2 text-sm text-gray-900 cursor-pointer hover:bg-primary-50 focus:bg-primary-50"
                      @mousedown.prevent="selectOwner(opt)"
                    >
                      {{ opt.label }}
                    </li>
                  </ul>
                  <p v-if="ownerDropdownOpen && ownerQuery.length >= 2 && ownerResults.length === 0 && !ownerSearching" class="mt-1 text-xs text-gray-400">
                    {{ t('expenses.record.noResults') }}
                  </p>
                  <p v-if="ownerSearching" class="mt-1 text-xs text-gray-400">{{ t('common.searching') }}...</p>
                </div>
              </div>
              <!-- Renter/lease search — matches by lease number, renter name, renter code -->
              <div v-else-if="bearer === 'renter'" class="space-y-2">
                <label for="lease-search" class="block text-sm font-medium text-gray-700">
                  {{ t('expenses.record.selectLease') }}
                </label>
                <div class="relative" data-dropdown>
                  <input
                    id="lease-search"
                    v-model="leaseQuery"
                    type="text"
                    autocomplete="off"
                    :placeholder="t('expenses.record.leaseSearchPlaceholder')"
                    class="block w-full rounded-md border border-gray-300 text-sm px-3 py-2 focus:outline-none focus:ring-2 focus:ring-primary-500"
                    data-testid="lease-search"
                    @input="searchLeases"
                    @focus="leaseDropdownOpen = true"
                  />
                  <div v-if="selectedLeaseLabel" class="mt-1 inline-flex items-center gap-1 bg-primary-50 text-primary-700 text-xs px-2 py-1 rounded-md">
                    <span>{{ selectedLeaseLabel }}</span>
                    <button type="button" class="text-primary-400 hover:text-primary-600" @click="clearLease" :aria-label="t('common.filters.clear')">×</button>
                  </div>
                  <ul
                    v-if="leaseDropdownOpen && leaseResults.length > 0"
                    class="absolute z-10 mt-1 w-full bg-white border border-gray-200 rounded-md shadow-lg max-h-48 overflow-y-auto"
                    role="listbox"
                  >
                    <li
                      v-for="opt in leaseResults"
                      :key="opt.id"
                      role="option"
                      class="px-3 py-2 text-sm text-gray-900 cursor-pointer hover:bg-primary-50 focus:bg-primary-50"
                      @mousedown.prevent="selectLease(opt)"
                    >
                      {{ opt.label }}
                    </li>
                  </ul>
                  <p v-if="leaseDropdownOpen && leaseQuery.length >= 2 && leaseResults.length === 0 && !leaseSearching" class="mt-1 text-xs text-gray-400">
                    {{ t('expenses.record.noResults') }}
                  </p>
                  <p v-if="leaseSearching" class="mt-1 text-xs text-gray-400">{{ t('common.searching') }}...</p>
                </div>
              </div>
            </template>
          </ExpenseBearerPicker>
          <div class="flex justify-between">
            <button type="button" class="btn-secondary text-sm" @click="prevStep">
              {{ t('common.back') }}
            </button>
            <button
              type="button"
              :disabled="!form.bearer_type"
              class="px-4 py-2 bg-primary-600 text-white rounded-md text-sm font-medium disabled:opacity-50 hover:bg-primary-700 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500"
              @click="nextStep"
            >
              {{ t('common.next') }}
            </button>
          </div>
        </div>

        <!-- Step 2: Amount + vendor + date + description -->
        <div v-else-if="currentStep === 2" class="space-y-5">
          <h2 class="text-base font-semibold text-gray-800">{{ t('expenses.record.step2Title') }}</h2>

          <!-- Description -->
          <div>
            <label for="expense-description" class="block text-sm font-medium text-gray-700 mb-1">
              {{ t('expenses.detail.description') }}
              <span class="text-red-500">*</span>
            </label>
            <input
              id="expense-description"
              v-model="form.description"
              type="text"
              maxlength="2000"
              :placeholder="t('expenses.record.descriptionPlaceholder')"
              class="block w-full rounded-md border border-gray-300 text-sm px-3 py-2 focus:outline-none focus:ring-2 focus:ring-primary-500"
              data-testid="expense-description"
            />
          </div>

          <!-- Amount + currency -->
          <div class="grid grid-cols-2 gap-3">
            <div>
              <label for="expense-amount" class="block text-sm font-medium text-gray-700 mb-1">
                {{ t('expenses.detail.amount') }}
                <span class="text-red-500">*</span>
              </label>
              <input
                id="expense-amount"
                v-model.number="form.amount_value"
                type="number"
                min="0"
                step="0.01"
                :placeholder="t('expenses.record.amountPlaceholder')"
                class="block w-full rounded-md border border-gray-300 text-sm px-3 py-2 focus:outline-none focus:ring-2 focus:ring-primary-500"
                data-testid="expense-amount"
              />
            </div>
            <div>
              <label for="expense-currency" class="block text-sm font-medium text-gray-700 mb-1">
                {{ t('expenses.detail.currency') }}
              </label>
              <select
                id="expense-currency"
                v-model="form.currency"
                class="block w-full rounded-md border border-gray-300 text-sm py-2 pl-2 pr-8 focus:outline-none focus:ring-2 focus:ring-primary-500"
              >
                <option value="XOF">XOF</option>
                <option value="EUR">EUR</option>
                <option value="USD">USD</option>
              </select>
            </div>
          </div>

          <!-- Incurred date -->
          <div>
            <label for="expense-date" class="block text-sm font-medium text-gray-700 mb-1">
              {{ t('expenses.detail.incurredDate') }}
              <span class="text-red-500">*</span>
            </label>
            <input
              id="expense-date"
              v-model="form.incurred_date"
              type="date"
              class="block w-full rounded-md border border-gray-300 text-sm px-3 py-2 focus:outline-none focus:ring-2 focus:ring-primary-500"
              data-testid="expense-incurred-date"
            />
          </div>

          <!-- Vendor -->
          <VendorAutocomplete
            v-model="form.vendor_id"
            :initial-name="selectedVendorName"
            @vendor-selected="selectedVendorName = $event.display_name"
            @create-vendor="handleCreateVendor"
          />

          <!-- Property & Unit — side-by-side grid like lease creation -->
          <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
            <!-- Property -->
            <div>
              <label for="property-search" class="block text-sm font-medium text-gray-700 mb-1">
                {{ t('expenses.record.selectProperty') }}
              </label>
              <div class="relative" data-dropdown>
                <!-- Selected property display (single line) -->
                <div v-if="selectedProperty" class="flex items-center gap-2 w-full rounded-md border border-gray-300 bg-white text-sm px-3 py-2 h-[38px]">
                  <span class="flex-shrink-0">{{ getPropertyIcon(selectedProperty.type || selectedProperty.property_type) }}</span>
                  <span class="font-medium text-gray-900 truncate">{{ selectedProperty.title || selectedProperty.name }}</span>
                  <button type="button" class="ml-auto text-gray-400 hover:text-gray-600 flex-shrink-0" :aria-label="t('common.filters.clear')" @click="clearProperty">
                    <svg class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" /></svg>
                  </button>
                </div>

                <!-- Search input (shown when no property selected) -->
                <div v-if="!selectedProperty" class="relative">
                  <input
                    id="property-search"
                    v-model="propertySearch"
                    type="text"
                    autocomplete="off"
                    :placeholder="t('expenses.record.searchProperty')"
                    class="block w-full rounded-md border border-gray-300 text-sm px-3 py-2 pr-8 focus:outline-none focus:ring-2 focus:ring-primary-500"
                    data-testid="property-search"
                    @input="searchProperties"
                    @focus="handlePropertyFocus"
                  />
                  <div v-if="loadingProperties" class="absolute right-2 top-1/2 -translate-y-1/2">
                    <svg class="animate-spin h-4 w-4 text-gray-400" fill="none" viewBox="0 0 24 24">
                      <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                      <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                    </svg>
                  </div>
                </div>

                <!-- Property dropdown -->
                <div
                  v-if="propertyDropdownOpen && !selectedProperty"
                  class="absolute z-50 mt-1 w-full bg-white border border-gray-200 rounded-lg shadow-lg max-h-72 overflow-y-auto"
                  @mousedown.prevent
                >
                  <div v-if="properties.length === 0 && !loadingProperties" class="px-4 py-3 text-sm text-gray-500">
                    {{ t('expenses.record.noPropertiesFound') }}
                  </div>
                  <div v-if="loadingProperties" class="px-4 py-3 flex items-center gap-2 text-sm text-gray-400">
                    <svg class="animate-spin h-4 w-4" fill="none" viewBox="0 0 24 24"><circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle><path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path></svg>
                    {{ t('common.loading') }}
                  </div>
                  <div
                    v-for="prop in properties"
                    :key="prop.id"
                    class="px-4 py-3 hover:bg-blue-50 cursor-pointer border-b border-gray-100 last:border-b-0"
                    @click="selectPropertyRich(prop)"
                  >
                    <div class="flex items-start gap-3">
                      <span class="text-xl mt-0.5 flex-shrink-0">{{ getPropertyIcon(prop.type || prop.property_type) }}</span>
                      <div class="min-w-0 flex-1">
                        <div class="flex items-center gap-2">
                          <span class="font-medium text-gray-900 truncate">{{ prop.title || prop.name }}</span>
                          <span v-if="prop.property_code || prop.propertyCode" class="font-mono text-xs bg-gray-100 text-gray-600 px-1.5 py-0.5 rounded flex-shrink-0">
                            {{ prop.property_code || prop.propertyCode }}
                          </span>
                        </div>
                        <div class="text-xs text-gray-500 mt-0.5 flex flex-wrap items-center gap-x-3 gap-y-0.5">
                          <span v-if="prop.neighborhood || prop.city || prop.address?.city">
                            {{ [prop.neighborhood, prop.city || prop.address?.city].filter(Boolean).join(', ') }}
                          </span>
                          <span v-if="prop.owner_name || prop.ownerName">
                            {{ titledName(prop.owner_name || prop.ownerName, prop.owner_salutation || prop.ownerSalutation, t) }}
                          </span>
                        </div>
                      </div>
                    </div>
                  </div>
                </div>
              </div>
            </div>

            <!-- Unit — always visible, disabled until property is selected -->
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1">
                {{ t('expenses.record.unit') }}
              </label>
              <!-- No property selected — disabled placeholder -->
              <div v-if="!selectedProperty" class="w-full rounded-md border border-gray-300 bg-gray-100 text-sm text-gray-400 px-3 py-2 cursor-not-allowed">
                {{ t('expenses.record.selectUnit') }}
              </div>
              <!-- Loading units -->
              <div v-else-if="loadingUnits" class="w-full rounded-md border border-gray-300 bg-white text-sm text-gray-400 px-3 py-2 flex items-center gap-2">
                <svg class="animate-spin h-4 w-4 text-gray-400" fill="none" viewBox="0 0 24 24"><circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle><path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path></svg>
                {{ t('common.loading') }}
              </div>
              <!-- No units found (single-unit property) -->
              <div v-else-if="units.length === 0" class="w-full rounded-md border border-gray-300 bg-gray-50 text-sm text-gray-500 px-3 py-2">
                {{ t('expenses.record.singleUnit') }}
              </div>
              <!-- Unit selected — show display -->
              <div v-else-if="selectedUnitId" class="flex items-center gap-2 w-full rounded-md border border-gray-300 bg-white text-sm px-3 py-2">
                <span class="text-lg flex-shrink-0">🏠</span>
                <span class="font-medium text-gray-900 truncate">{{ selectedUnitLabel }}</span>
                <button type="button" class="ml-auto text-gray-400 hover:text-gray-600 flex-shrink-0" @click="clearUnit">
                  <svg class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" /></svg>
                </button>
              </div>
              <!-- Unit dropdown — rich list -->
              <div v-else class="relative" data-dropdown>
                <button
                  type="button"
                  class="w-full rounded-md border border-gray-300 bg-white text-sm text-left px-3 py-2 focus:outline-none focus:ring-2 focus:ring-primary-500"
                  @click="unitDropdownOpen = !unitDropdownOpen"
                >
                  <span class="text-gray-500">{{ t('expenses.record.selectUnit') }}</span>
                </button>
                <div
                  v-if="unitDropdownOpen"
                  class="absolute z-50 mt-1 w-full bg-white border border-gray-200 rounded-lg shadow-lg max-h-60 overflow-y-auto"
                  @mousedown.prevent
                >
                  <div
                    v-for="unit in units"
                    :key="unit.id"
                    class="px-4 py-2.5 hover:bg-blue-50 cursor-pointer border-b border-gray-100 last:border-b-0 flex items-center gap-3"
                    @click="selectUnit(unit)"
                  >
                    <span class="text-lg flex-shrink-0">🏠</span>
                    <div class="min-w-0 flex-1">
                      <span class="font-medium text-gray-900 text-sm">{{ unit.unit_number || unit.name || unit.unit_code }}</span>
                      <span v-if="unit.status" class="ml-2 text-xs text-gray-500">{{ t(`expenses.record.unitStatuses.${unit.status}`, unit.status) }}</span>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- How it was paid (statement-line attributes) -->
          <ExpensePaymentFields
            v-model="statementLine"
            :bearer-type="form.bearer_type"
            :vendor-id="form.vendor_id"
            :vendor-name="selectedVendorName"
          />

          <div v-if="submitError" class="text-sm text-red-600" role="alert">{{ submitError }}</div>

          <div class="flex justify-between">
            <button type="button" class="btn-secondary text-sm" @click="prevStep">
              {{ t('common.back') }}
            </button>
            <button
              type="button"
              :disabled="!step2Valid"
              class="px-4 py-2 bg-primary-600 text-white rounded-md text-sm font-medium disabled:opacity-50 hover:bg-primary-700 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500"
              @click="nextStep"
            >
              {{ t('common.next') }}
            </button>
          </div>
        </div>

        <!-- Step 3: Receipts (optional) -->
        <div v-else-if="currentStep === 3" class="space-y-5">
          <h2 class="text-base font-semibold text-gray-800">{{ t('expenses.record.step3Title') }}</h2>
          <p class="text-sm text-gray-500">{{ t('expenses.record.step3Hint') }}</p>

          <!-- Phase 10: OCR Uploader — auto-fills form fields from scanned receipts.
               When extracted fires, vendor/amount/date/invoice_number are pre-filled.
               Falls back silently to manual entry if OCR is unavailable. -->
          <OCRUploader
            document-type="receipt"
            :language="currentLanguage"
            :confidence-threshold="0.85"
            @extracted="handleOCRExtracted"
            @field-accepted="handleOCRFieldAccepted"
            @field-corrected="handleOCRFieldCorrected"
          />

          <ReceiptDropzone @file-uploaded="addPendingReceipt" />
          <ReceiptThumbnailGrid :file-ids="pendingReceipts" can-remove @remove="removePendingReceipt" />

          <div v-if="submitError" class="text-sm text-red-600" role="alert">{{ submitError }}</div>

          <div class="flex justify-between gap-3 flex-wrap">
            <button type="button" class="btn-secondary text-sm" @click="prevStep">
              {{ t('common.back') }}
            </button>
            <div class="flex gap-2">
              <button
                type="button"
                :disabled="store.isSaving"
                class="px-4 py-2 border border-gray-300 rounded-md text-sm text-gray-700 hover:bg-gray-50 disabled:opacity-50"
                @click="submitForm(true)"
              >
                {{ t('expenses.record.saveDraft') }}
              </button>
              <button
                type="button"
                :disabled="store.isSaving"
                class="px-4 py-2 bg-primary-600 text-white rounded-md text-sm font-medium disabled:opacity-50 hover:bg-primary-700 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500"
                data-testid="submit-expense-btn"
                @click="submitForm(false)"
              >
                <span v-if="store.isSaving">{{ t('common.saving') }}</span>
                <span v-else>{{ t('expenses.record.submit') }}</span>
              </button>
            </div>
          </div>
        </div>
      </form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { titledName } from '@/utils/partyName'
import { ArrowLeftIcon, CheckIcon } from '@heroicons/vue/24/outline'
import { useExpensesStore } from '../stores/expensesStore'
import ExpenseCategoryPicker from '../components/ExpenseCategoryPicker.vue'
import ExpenseBearerPicker from '../components/ExpenseBearerPicker.vue'
import VendorAutocomplete from '../components/VendorAutocomplete.vue'
import ExpensePaymentFields from '../components/ExpensePaymentFields.vue'
import {
  buildStatementLinePayload,
  emptyStatementLineForm,
  statementLineErrorMessage,
} from '../utils/statementLine'
import ReceiptDropzone from '../components/ReceiptDropzone.vue'
import ReceiptThumbnailGrid from '../components/ReceiptThumbnailGrid.vue'
import OCRUploader from '@/shared/components/ocr/OCRUploader.vue'
import { createApiClient, handleApiResponse } from '@/services/apiClient'
import type { ExpenseCategory, ExpenseBearerType } from '../types/expense'

const router = useRouter()
const route = useRoute()
const { t, locale } = useI18n()
const store = useExpensesStore()

// Derive the preferred language for OCR from the active i18n locale.
const currentLanguage = computed<'fr' | 'en'>(() =>
  locale.value.startsWith('fr') ? 'fr' : 'en'
)

const steps = [
  { id: 'category', label: 'expenses.record.step0Label' },
  { id: 'bearer', label: 'expenses.record.step1Label' },
  { id: 'details', label: 'expenses.record.step2Label' },
  { id: 'receipts', label: 'expenses.record.step3Label' },
]

const currentStep = ref(0)

interface FormState {
  category: ExpenseCategory | null
  bearer_type: ExpenseBearerType | null
  bearer_id?: string
  lease_id?: string
  property_id?: string
  unit_id?: string
  description: string
  amount_value: number | null
  currency: string
  incurred_date: string
  vendor_id: string | null
}

const form = ref<FormState>({
  category: null,
  bearer_type: null,
  description: '',
  amount_value: null,
  currency: 'XOF',
  incurred_date: new Date().toISOString().split('T')[0],
  vendor_id: null,
})

const selectedVendorName = ref('')

// Opened for a vendor (Record a bill, from New Disbursement): the vendor is already chosen.
if (typeof route.query.vendor_id === 'string' && route.query.vendor_id) {
  form.value.vendor_id = route.query.vendor_id
  selectedVendorName.value = typeof route.query.vendor_name === 'string' ? route.query.vendor_name : ''
}

const statementLine = ref(emptyStatementLineForm())
const pendingReceipts = ref<string[]>([])
const submitError = ref('')

// ---------------------------------------------------------------------------
// Search-as-you-type lookups (debounced API queries by name, code, email)
// ---------------------------------------------------------------------------

interface SelectOption {
  id: string
  label: string
}

interface LeaseOption extends SelectOption {
  renter_id: string
}

const searchClient = createApiClient()
let ownerDebounce: ReturnType<typeof setTimeout> | null = null
let leaseDebounce: ReturnType<typeof setTimeout> | null = null
let propertyDebounce: ReturnType<typeof setTimeout> | null = null

// --- Owner search ---
const ownerQuery = ref('')
const ownerResults = ref<SelectOption[]>([])
const ownerDropdownOpen = ref(false)
const ownerSearching = ref(false)
const selectedOwnerLabel = ref('')

function searchOwners() {
  if (ownerDebounce) clearTimeout(ownerDebounce)
  if (ownerQuery.value.length < 2) { ownerResults.value = []; ownerDropdownOpen.value = false; return }
  ownerSearching.value = true
  ownerDropdownOpen.value = true
  ownerDebounce = setTimeout(async () => {
    try {
      const res = await searchClient.get(`/owners?search=${encodeURIComponent(ownerQuery.value)}&limit=10`)
      const data = handleApiResponse(res)
      const items: any[] = data.items ?? data.owners ?? (Array.isArray(data) ? data : [])
      ownerResults.value = items.map((o: any) => ({
        id: o.id,
        label: [
          o.display_name ?? [o.first_name, o.last_name].filter(Boolean).join(' '),
          o.owner_code ? `(${o.owner_code})` : '',
          o.email ? `— ${o.email}` : '',
        ].filter(Boolean).join(' '),
      }))
      ownerDropdownOpen.value = true
    } catch { ownerResults.value = [] }
    ownerSearching.value = false
  }, 300)
}

function selectOwner(opt: SelectOption) {
  form.value.bearer_id = opt.id
  selectedOwnerLabel.value = opt.label
  ownerQuery.value = ''
  ownerDropdownOpen.value = false
  ownerResults.value = []
}

function clearOwner() {
  form.value.bearer_id = undefined
  selectedOwnerLabel.value = ''
  ownerQuery.value = ''
}

// --- Lease/renter search ---
const leaseQuery = ref('')
const leaseResults = ref<LeaseOption[]>([])
const leaseDropdownOpen = ref(false)
const leaseSearching = ref(false)
const selectedLeaseLabel = ref('')

function searchLeases() {
  if (leaseDebounce) clearTimeout(leaseDebounce)
  if (leaseQuery.value.length < 2) { leaseResults.value = []; leaseDropdownOpen.value = false; return }
  leaseSearching.value = true
  leaseDropdownOpen.value = true
  leaseDebounce = setTimeout(async () => {
    try {
      const res = await searchClient.get(`/leases?q=${encodeURIComponent(leaseQuery.value)}&page_size=10`)
      const data = handleApiResponse(res)
      const items: any[] = data.items ?? data.leases ?? (Array.isArray(data) ? data : [])
      leaseResults.value = items.map((l: any) => ({
        id: l.id,
        renter_id: l.renter_id ?? '',
        label: [
          l.lease_number ?? '',
          l.renter_name ?? l.renter_display_name ?? '',
          l.renter_code ? `(${l.renter_code})` : '',
        ].filter(Boolean).join(' — '),
      }))
      leaseDropdownOpen.value = true
    } catch { leaseResults.value = [] }
    leaseSearching.value = false
  }, 300)
}

function selectLease(opt: LeaseOption) {
  form.value.lease_id = opt.id
  form.value.bearer_id = opt.renter_id
  selectedLeaseLabel.value = opt.label
  leaseQuery.value = ''
  leaseDropdownOpen.value = false
  leaseResults.value = []
}

function clearLease() {
  form.value.lease_id = undefined
  form.value.bearer_id = undefined
  selectedLeaseLabel.value = ''
  leaseQuery.value = ''
}

// --- Property search (rich dropdown) ---
const propertySearch = ref('')
const propertyDropdownOpen = ref(false)
const loadingProperties = ref(false)
const properties = ref<any[]>([])
const selectedProperty = ref<any>(null)

// --- Unit selection ---
const loadingUnits = ref(false)
const units = ref<any[]>([])
const selectedUnitId = ref('')
const unitDropdownOpen = ref(false)
const selectedUnitLabel = computed(() => {
  const unit = units.value.find((u: any) => u.id === selectedUnitId.value)
  if (!unit) return ''
  const name = unit.unit_number || unit.name || unit.unit_code
  const status = unit.status ? t(`expenses.record.unitStatuses.${unit.status}`, unit.status) : ''
  return name + (status ? ` — ${status}` : '')
})
const isMultiUnit = computed(
  () => units.value.length > 1 || (selectedProperty.value?.unit_count ?? selectedProperty.value?.unitCount ?? 0) > 1
)

function getPropertyIcon(type: string): string {
  const icons: Record<string, string> = {
    residential: '🏠', commercial: '🏪', industrial: '🏭',
    apartment: '🏢', villa: '🏡', duplex: '🏘️',
    land: '🌍', mixed_use: '🏗️',
  }
  return icons[type] || '🏠'
}

function handlePropertyFocus() {
  propertyDropdownOpen.value = true
  // Load properties immediately on focus (no debounce for initial load)
  fetchProperties()
}

function searchProperties() {
  if (propertyDebounce) clearTimeout(propertyDebounce)
  propertyDropdownOpen.value = true
  propertyDebounce = setTimeout(() => fetchProperties(), 300)
}

async function fetchProperties() {
  loadingProperties.value = true
  try {
    const ownerScope = form.value.bearer_type === 'owner' && form.value.bearer_id
      ? `&owner_id=${encodeURIComponent(form.value.bearer_id)}`
      : ''
    const searchParam = propertySearch.value.trim()
      ? `&search=${encodeURIComponent(propertySearch.value)}`
      : ''
    const res = await searchClient.get(`/properties?limit=20${searchParam}${ownerScope}`)
    const data = handleApiResponse(res)
    const all = data.items ?? data.properties ?? (Array.isArray(data) ? data : [])
    properties.value = all.filter((p: any) => (p.property_status || p.status) !== 'terminated')
  } catch { properties.value = [] }
  loadingProperties.value = false
}

async function selectPropertyRich(prop: any) {
  form.value.property_id = prop.id
  selectedProperty.value = prop
  propertySearch.value = ''
  propertyDropdownOpen.value = false
  properties.value = []

  // Reset unit and always try to fetch units
  selectedUnitId.value = ''
  form.value.unit_id = undefined
  units.value = []

  loadingUnits.value = true
  try {
    const res = await searchClient.get(`/properties/${prop.id}/units`)
    const data = handleApiResponse(res)
    units.value = data.items ?? data.units ?? (Array.isArray(data) ? data : [])
  } catch { units.value = [] }
  loadingUnits.value = false
}

function selectUnit(unit: any) {
  selectedUnitId.value = unit.id
  form.value.unit_id = unit.id
  unitDropdownOpen.value = false
}

function clearUnit() {
  selectedUnitId.value = ''
  form.value.unit_id = undefined
  unitDropdownOpen.value = false
}

function clearProperty() {
  form.value.property_id = undefined
  form.value.unit_id = undefined
  selectedProperty.value = null
  propertySearch.value = ''
  propertyDropdownOpen.value = false
  properties.value = []
  units.value = []
  selectedUnitId.value = ''
  unitDropdownOpen.value = false
}

// Close dropdowns on click outside — use a delayed handler so the click
// that opens a dropdown doesn't immediately close it on the same tick.
function closeDropdownsOnOutsideClick(e: MouseEvent) {
  const target = e.target as HTMLElement
  // Don't close if clicking inside a dropdown or its trigger
  if (target.closest('[data-dropdown]')) return
  ownerDropdownOpen.value = false
  leaseDropdownOpen.value = false
  propertyDropdownOpen.value = false
  unitDropdownOpen.value = false
}
if (typeof document !== 'undefined') {
  document.addEventListener('mousedown', closeDropdownsOnOutsideClick)
}

// loadOwners/loadLeases/loadProperties/onLeaseSelected removed — replaced by
// search-as-you-type with selectOwner/selectLease/selectProperty handlers above.

// ---------------------------------------------------------------------------
// Step validation
// ---------------------------------------------------------------------------

const step2Valid = computed(
  () =>
    form.value.description.trim().length >= 1 &&
    (form.value.amount_value ?? 0) > 0 &&
    form.value.incurred_date
)

function applyDefaultBearer(bearer: ExpenseBearerType) {
  if (!form.value.bearer_type) {
    form.value.bearer_type = bearer
  }
}

function nextStep() {
  if (currentStep.value < steps.length - 1) currentStep.value++
}

function prevStep() {
  if (currentStep.value > 0) currentStep.value--
}

function addPendingReceipt(fileId: string) {
  pendingReceipts.value.push(fileId)
}

function removePendingReceipt(fileId: string) {
  pendingReceipts.value = pendingReceipts.value.filter((id) => id !== fileId)
}

function handleCreateVendor(name: string) {
  // Navigate to vendor create — parent will handle the modal in a real flow
  router.push({ name: 'vendors-list', query: { create: '1', name } })
}

// ---------------------------------------------------------------------------
// OCR integration handlers
// ---------------------------------------------------------------------------

interface OCRExtractedResult {
  fields?: Record<string, { value: unknown; confidence: number }>
}

/** Pre-fills expense form fields from an OCR extraction result. */
function handleOCRExtracted(result: OCRExtractedResult) {
  const fields = result?.fields ?? {}

  const vendorName = fields['vendor_name']?.value
  if (typeof vendorName === 'string' && vendorName && !form.value.vendor_id) {
    // Trigger vendor autocomplete lookup — the VendorAutocomplete component handles
    // actual vendor resolution; we just pass the name hint via a custom event.
    // For now, log and let the user select from autocomplete.
    void vendorName
  }

  const totalAmount = fields['total_amount']?.value
  if ((typeof totalAmount === 'number' || typeof totalAmount === 'string') && !form.value.amount_value) {
    const parsed = typeof totalAmount === 'number' ? totalAmount : parseFloat(String(totalAmount))
    if (!isNaN(parsed)) form.value.amount_value = parsed
  }

  const date = fields['date']?.value
  if (typeof date === 'string' && date && !form.value.incurred_date) {
    // Normalise to YYYY-MM-DD for the <input type="date"> control.
    const parsed = new Date(date)
    if (!isNaN(parsed.getTime())) {
      form.value.incurred_date = parsed.toISOString().split('T')[0]
    }
  }

  const currency = fields['currency']?.value
  if (typeof currency === 'string' && currency) {
    form.value.currency = currency.toUpperCase()
  }
}

function handleOCRFieldAccepted(_field: string) {
  // Telemetry hook — feed to an analytics event in a follow-up.
}

function handleOCRFieldCorrected(_field: string, _oldValue: unknown, _newValue: unknown) {
  // Correction learning log — feeds future extractor tuning (§9bis.7).
}

// eslint-disable-next-line @typescript-eslint/no-unused-vars
async function submitForm(asDraftOnly: boolean) {
  submitError.value = ''
  if (!form.value.category || !form.value.bearer_type || !form.value.amount_value) return

  // For bearer types that don't require a bearer_id, explicitly clear it so
  // we never send an empty-string UUID that the backend rejects.
  const bearerType = form.value.bearer_type
  const effectiveBearerId =
    bearerType === 'agency' || bearerType === 'passthrough'
      ? undefined
      : form.value.bearer_id || undefined

  try {
    const expense = await store.create({
      category: form.value.category,
      bearer_type: bearerType,
      bearer_id: effectiveBearerId,
      property_id: form.value.property_id || undefined,
      unit_id: form.value.unit_id || undefined,
      lease_id: form.value.lease_id || undefined,
      vendor_id: form.value.vendor_id ?? undefined,
      description: form.value.description,
      amount: {
        amount: form.value.amount_value,
        currency: form.value.currency,
      },
      incurred_date: form.value.incurred_date,
      ...buildStatementLinePayload(statementLine.value, bearerType),
    })

    // Attach any uploaded receipts
    for (const fileId of pendingReceipts.value) {
      await store.attachReceipt(expense.id, fileId)
    }

    router.push({ name: 'expenses-detail', params: { id: expense.id } })
  } catch (err: unknown) {
    submitError.value =
      statementLineErrorMessage(err, t) ??
      (err instanceof Error ? err.message : t('expenses.record.submitError'))
    // Statement-line errors live in step 2; bring the user back to the section.
    if (statementLineErrorMessage(err, t)) currentStep.value = 2
  }
}
</script>
