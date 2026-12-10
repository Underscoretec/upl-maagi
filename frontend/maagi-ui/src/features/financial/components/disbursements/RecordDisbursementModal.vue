<template>
  <Teleport to="body">
    <Transition name="modal">
      <div
        v-if="modelValue"
        class="fixed inset-0 z-50 overflow-y-auto"
        role="dialog"
        aria-modal="true"
        :aria-label="t('disbursement.modal.title')"
        @keydown.esc="closeModal"
      >
        <!-- Backdrop -->
        <div
          class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity"
          aria-hidden="true"
          @click="closeModal"
        />

        <!-- Modal panel -->
        <div class="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
          <div
            class="relative z-10 w-full max-w-2xl transform overflow-hidden rounded-lg bg-white text-left shadow-xl transition-all"
            @click.stop
          >
            <!-- Header -->
            <div class="flex items-center justify-between px-6 py-4 border-b border-gray-200">
              <h2 class="text-lg font-semibold text-gray-900">
                {{ t('disbursement.modal.title') }}
              </h2>
              <button
                type="button"
                class="rounded-md text-gray-400 hover:text-gray-500 focus:outline-none focus:ring-2 focus:ring-blue-500"
                @click="closeModal"
              >
                <span class="sr-only">{{ t('disbursement.modal.cancel') }}</span>
                <svg class="h-5 w-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
                </svg>
              </button>
            </div>

            <!-- Step indicator -->
            <div class="flex items-center px-6 py-3 border-b border-gray-100 bg-gray-50">
              <div
                v-for="(step, idx) in STEPS"
                :key="idx"
                class="flex items-center"
              >
                <div
                  class="flex h-7 w-7 items-center justify-center rounded-full text-xs font-medium"
                  :class="[
                    currentStep > idx + 1 ? 'bg-blue-600 text-white' :
                    currentStep === idx + 1 ? 'bg-blue-600 text-white ring-2 ring-blue-300' :
                    'bg-gray-200 text-gray-500'
                  ]"
                >
                  <svg v-if="currentStep > idx + 1" class="h-4 w-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 13l4 4L19 7" />
                  </svg>
                  <span v-else>{{ idx + 1 }}</span>
                </div>
                <span
                  class="ml-2 text-xs font-medium hidden sm:block whitespace-nowrap"
                  :class="currentStep === idx + 1 ? 'text-blue-600' : 'text-gray-500'"
                >
                  {{ t(step.titleKey) }}
                </span>
                <div
                  v-if="idx < STEPS.length - 1"
                  class="mx-3 h-px flex-1 bg-gray-300 min-w-[16px]"
                />
              </div>
            </div>

            <!-- Error banner -->
            <div
              v-if="submitError"
              class="mx-6 mt-4 rounded-md bg-red-50 p-3 border border-red-200"
              role="alert"
            >
              <div class="flex">
                <svg class="h-5 w-5 text-red-400 mr-2 flex-shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-2.5L13.732 4c-.77-.833-1.732-.833-2.502 0L3.732 16.5C2.962 18.333 3.924 20 5.464 20z" />
                </svg>
                <p class="text-sm text-red-700">{{ submitError }}</p>
              </div>
            </div>

            <!-- Step content -->
            <div class="px-6 py-5 max-h-[60vh] overflow-y-auto">

              <!-- Step 1: Type -->
              <div v-if="currentStep === 1">
                <p class="text-sm text-gray-500 mb-4">{{ t('disbursement.modal.step1Hint') }}</p>
                <div class="grid grid-cols-2 sm:grid-cols-3 gap-3">
                  <button
                    v-for="type in PAYEE_TYPES"
                    :key="type.value"
                    type="button"
                    class="flex flex-col items-center p-4 rounded-lg border-2 text-sm font-medium transition-colors focus:outline-none focus:ring-2 focus:ring-blue-500"
                    :class="[
                      form.payeeType === type.value
                        ? 'border-blue-500 bg-blue-50 text-blue-700'
                        : 'border-gray-200 text-gray-700 hover:border-gray-300 hover:bg-gray-50'
                    ]"
                    @click="selectPayeeType(type.value)"
                    :data-testid="`payee-type-${type.value}`"
                  >
                    <span class="text-2xl mb-1">{{ type.icon }}</span>
                    <span>{{ t(`disbursement.payeeType.${type.value}`) }}</span>
                  </button>
                </div>
              </div>

              <!-- Step 2: Payee -->
              <div v-if="currentStep === 2">
                <p class="text-sm text-gray-500 mb-4">{{ t('disbursement.modal.step2Hint') }}</p>

                <!-- Free-text payees (tax_authority, other) -->
                <div v-if="form.payeeType === 'tax_authority' || form.payeeType === 'other'" class="space-y-3">
                  <div>
                    <label class="block text-sm font-medium text-gray-700 mb-1">
                      {{ form.payeeType === 'tax_authority' ? t('disbursement.modal.taxAuthorityName') : t('disbursement.modal.otherPayeeName') }}
                    </label>
                    <input
                      ref="payeeNameInput"
                      v-model="form.freeTextPayeeName"
                      data-testid="free-text-payee-name"
                      type="text"
                      class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                      @keydown.enter.prevent="nextStep"
                    />
                    <p v-if="form.payeeType === 'tax_authority'" class="mt-1 text-xs text-amber-600">
                      <!-- TODO: Wire to actual tax notice list API in Phase 3 -->
                    </p>
                  </div>
                </div>

                <!-- Typeahead for known payee types -->
                <div v-else class="space-y-3">
                  <div>
                    <label class="block text-sm font-medium text-gray-700 mb-1">
                      {{ t('disbursement.modal.payeeSearch') }}
                    </label>
                    <input
                      ref="payeeSearchInput"
                      v-model="payeeSearchQuery"
                      data-testid="payee-search"
                      type="text"
                      :placeholder="t('disbursement.modal.payeeSearchPlaceholder')"
                      class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                    />
                  </div>
                  <div
                    v-if="filteredPayees.length > 0"
                    class="max-h-48 overflow-y-auto rounded-md border border-gray-200"
                    data-testid="payee-search-results"
                  >
                    <button
                      v-for="payee in filteredPayees"
                      :key="payee.id"
                      type="button"
                      class="w-full px-4 py-2 text-left text-sm hover:bg-blue-50 focus:outline-none focus:bg-blue-50"
                      :class="form.payeeId === payee.id ? 'bg-blue-50 text-blue-700 font-medium' : 'text-gray-900'"
                      @click="selectPayee(payee)"
                    >
                      {{ payee.displayName }}
                    </button>
                  </div>
                  <p v-else-if="payeeSearchQuery.length > 0" class="text-sm text-gray-500 text-center py-4">
                    {{ t('disbursement.modal.noPayeeResults') }}
                  </p>
                  <div v-if="form.payeeName" class="flex items-center gap-2 p-2 bg-green-50 rounded-md border border-green-200">
                    <svg class="h-4 w-4 text-green-600 flex-shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 13l4 4L19 7" />
                    </svg>
                    <span class="text-sm text-green-800 font-medium">{{ form.payeeName }}</span>
                  </div>
                </div>
              </div>

              <!-- Step 3: Amount + linked artefact -->
              <div v-if="currentStep === 3">
                <p class="text-sm text-gray-500 mb-4">{{ t('disbursement.modal.step3Hint') }}</p>
                <div class="space-y-4">
                  <div class="grid grid-cols-2 gap-4">
                    <div>
                      <label class="block text-sm font-medium text-gray-700 mb-1">
                        {{ t('disbursement.modal.amount') }}
                      </label>
                      <input
                        type="number"
                        min="0"
                        step="1"
                        v-model.number="form.amount"
                        data-testid="disbursement-amount"
                        class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                        @keydown.enter.prevent="nextStep"
                      />
                    </div>
                    <div>
                      <label class="block text-sm font-medium text-gray-700 mb-1">
                        {{ t('disbursement.modal.currency') }}
                      </label>
                      <select
                        v-model="form.currency"
                        class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                      >
                        <option value="XOF">XOF</option>
                        <option value="EUR">EUR</option>
                        <option value="USD">USD</option>
                        <option value="GBP">GBP</option>
                        <option value="XAF">XAF</option>
                      </select>
                    </div>
                  </div>

                  <!-- Free-text reference for 'other' payee type -->
                  <div v-if="form.payeeType === 'other'">
                    <label class="block text-sm font-medium text-gray-700 mb-1">
                      {{ t('disbursement.modal.freeTextReference') }}
                    </label>
                    <input
                      type="text"
                      v-model="form.freeTextReference"
                      :placeholder="t('disbursement.modal.freeTextReferencePlaceholder')"
                      class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                    />
                  </div>

                  <!-- Linked artefact (optional, type-aware) -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700 mb-1">
                      {{ t('disbursement.modal.linkedArtefact') }}
                    </label>
                    <p class="text-xs text-gray-500 mt-1">
                      {{ t('disbursement.modal.noLinkedArtefacts') }}
                      <!-- TODO: Wire to source APIs per payee type in a later phase -->
                    </p>
                  </div>
                </div>
              </div>

              <!-- Step 4: Destination + method -->
              <div v-if="currentStep === 4">
                <p class="text-sm text-gray-500 mb-4">{{ t('disbursement.modal.step4Hint') }}</p>
                <div class="space-y-4">

                  <!-- Existing destinations -->
                  <div v-if="existingDestinations.length > 0">
                    <p class="text-sm font-medium text-gray-700 mb-2">
                      {{ t('disbursement.destinations.title') }}
                    </p>
                    <div class="space-y-2">
                      <label
                        v-for="dest in existingDestinations"
                        :key="dest.id"
                        class="flex items-center gap-3 p-3 rounded-lg border cursor-pointer hover:bg-gray-50"
                        :class="form.destinationId === dest.id ? 'border-blue-500 bg-blue-50' : 'border-gray-200'"
                        :data-testid="`destination-option-${dest.id}`"
                      >
                        <input
                          type="radio"
                          :value="dest.id"
                          v-model="form.destinationId"
                          class="h-4 w-4 text-blue-600 border-gray-300 focus:ring-blue-500"
                        />
                        <div class="flex-1 min-w-0">
                          <div class="flex items-center gap-2">
                            <span class="text-sm font-medium text-gray-900 truncate">{{ dest.displayLabel }}</span>
                            <span v-if="dest.isPrimary" class="inline-flex items-center px-1.5 py-0.5 rounded text-xs font-medium bg-yellow-100 text-yellow-700">
                              {{ t('disbursement.destinations.primary') }}
                            </span>
                            <span v-if="dest.isVerified" class="inline-flex items-center px-1.5 py-0.5 rounded text-xs font-medium bg-green-100 text-green-700">
                              {{ t('disbursement.destinations.verified') }}
                            </span>
                          </div>
                          <p class="text-xs text-gray-500">{{ t(`disbursement.destinationKind.${dest.destinationKind}`) }}</p>
                        </div>
                      </label>

                      <!-- No destination option -->
                      <label
                        class="flex items-center gap-3 p-3 rounded-lg border cursor-pointer hover:bg-gray-50"
                        :class="form.destinationId === null ? 'border-blue-500 bg-blue-50' : 'border-gray-200'"
                      >
                        <input
                          type="radio"
                          :value="null"
                          v-model="form.destinationId"
                          class="h-4 w-4 text-blue-600 border-gray-300 focus:ring-blue-500"
                        />
                        <span class="text-sm text-gray-700">{{ t('disbursement.modal.noDirect') }}</span>
                      </label>
                    </div>
                  </div>

                  <!-- Add new destination toggle -->
                  <div>
                    <button
                      type="button"
                      class="flex items-center gap-2 text-sm text-blue-600 hover:text-blue-700 font-medium"
                      data-testid="add-destination-toggle"
                      @click="showNewDestForm = !showNewDestForm"
                    >
                      <svg class="h-4 w-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" :d="showNewDestForm ? 'M20 12H4' : 'M12 4v16m8-8H4'" />
                      </svg>
                      {{ t('disbursement.destinations.addNew') }}
                    </button>

                    <div v-if="showNewDestForm" class="mt-3 p-4 rounded-lg border border-dashed border-gray-300 bg-gray-50">
                      <DestinationKindForm
                        v-model="newDestForm"
                        :default-payee-name="destinationPayeeName"
                        data-testid="new-destination-form"
                        @update:valid="newDestValid = $event"
                      />
                      <p v-if="newDestError" class="mt-3 text-sm text-red-600" role="alert" data-testid="new-destination-error">
                        {{ newDestErrorMessage }}
                      </p>
                      <div class="mt-3 flex justify-end">
                        <button
                          type="button"
                          class="inline-flex items-center px-3 py-1.5 border border-transparent text-sm font-medium rounded-md shadow-sm text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 disabled:opacity-50"
                          :disabled="isCreatingDestination || !newDestValid"
                          data-testid="create-destination-btn"
                          @click="createNewDestination"
                        >
                          {{ t('disbursement.destinations.add') }}
                        </button>
                      </div>
                    </div>
                  </div>

                  <!-- Method selector — driven by the same agency-level
                       catalog (GET /payments/methods) that the lease-payment
                       modal uses, so both surfaces stay consistent. -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700 mb-2">
                      {{ t('paymentCenter.table.method') }}
                    </label>
                    <p v-if="paymentMethodsStore.loading" class="text-xs text-gray-500">
                      {{ t('common.loading') }}
                    </p>
                    <p v-else-if="paymentMethodsStore.error" class="text-xs text-red-600">
                      {{ paymentMethodsStore.error }}
                    </p>
                    <div v-else class="grid grid-cols-2 sm:grid-cols-3 gap-2" data-testid="method-selector">
                      <label
                        v-for="opt in catalogMethodOptions"
                        :key="opt.value"
                        class="flex items-center gap-2 p-2 rounded border cursor-pointer text-sm hover:bg-gray-50"
                        :class="form.methodCode === opt.value ? 'border-blue-500 bg-blue-50 text-blue-700 font-medium' : 'border-gray-200 text-gray-700'"
                      >
                        <input
                          type="radio"
                          :value="opt.value"
                          :checked="form.methodCode === opt.value"
                          class="h-4 w-4 text-blue-600 border-gray-300 focus:ring-blue-500"
                          @change="selectMethodCode(opt.value)"
                        />
                        {{ opt.label }}
                      </label>
                    </div>
                  </div>
                </div>
              </div>

              <!-- Step 5: Notes + confirm -->
              <div v-if="currentStep === 5">
                <p class="text-sm text-gray-500 mb-4">{{ t('disbursement.modal.step5Hint') }}</p>
                <div class="space-y-4">
                  <!-- Review card -->
                  <div class="rounded-lg bg-gray-50 border border-gray-200 p-4 space-y-3">
                    <h3 class="text-sm font-medium text-gray-900">{{ t('disbursement.modal.reviewTitle') }}</h3>
                    <dl class="grid grid-cols-2 gap-x-4 gap-y-2 text-sm">
                      <div>
                        <dt class="text-gray-500">{{ t('paymentCenter.table.type') }}</dt>
                        <dd class="font-medium text-gray-900">{{ t(`disbursement.payeeType.${form.payeeType}`) }}</dd>
                      </div>
                      <div>
                        <dt class="text-gray-500">{{ t('disbursement.modal.reviewPayee') }}</dt>
                        <dd class="font-medium text-gray-900 truncate">{{ form.payeeName || form.freeTextPayeeName }}</dd>
                      </div>
                      <div>
                        <dt class="text-gray-500">{{ t('disbursement.modal.reviewAmount') }}</dt>
                        <dd class="font-medium text-gray-900">{{ formatMoney({ amount: form.amount, currency: form.currency }) }}</dd>
                      </div>
                      <div>
                        <dt class="text-gray-500">{{ t('disbursement.modal.reviewMethod') }}</dt>
                        <dd class="font-medium text-gray-900">{{ selectedMethodLabel }}</dd>
                      </div>
                      <div class="col-span-2">
                        <dt class="text-gray-500">{{ t('disbursement.modal.reviewDestination') }}</dt>
                        <dd class="font-medium text-gray-900">
                          {{ selectedDestinationLabel }}
                        </dd>
                      </div>
                    </dl>
                  </div>

                  <!-- Notes -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700 mb-1">
                      {{ t('disbursement.modal.notes') }}
                    </label>
                    <textarea
                      v-model="form.notes"
                      rows="3"
                      :placeholder="t('disbursement.modal.notesPlaceholder')"
                      class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                    />
                  </div>
                </div>
              </div>
            </div>

            <!-- Footer actions -->
            <div class="flex items-center justify-between px-6 py-4 border-t border-gray-200 bg-gray-50">
              <div class="flex gap-2">
                <button
                  v-if="currentStep > 1"
                  type="button"
                  class="inline-flex items-center px-3 py-2 text-sm font-medium text-gray-700 hover:text-gray-900 focus:outline-none focus:ring-2 focus:ring-blue-500 rounded-md"
                  @click="prevStep"
                >
                  <svg class="h-4 w-4 mr-1" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 19l-7-7 7-7" />
                  </svg>
                  {{ t('common.back') }}
                </button>
              </div>
              <div class="flex gap-3">
                <button
                  type="button"
                  class="inline-flex items-center px-4 py-2 border border-gray-300 text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
                  @click="closeModal"
                >
                  {{ t('disbursement.modal.cancel') }}
                </button>
                <button
                  v-if="currentStep < STEPS.length"
                  type="button"
                  class="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md shadow-sm text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 disabled:opacity-50 disabled:cursor-not-allowed"
                  :disabled="!canProceed"
                  @click="nextStep"
                  data-testid="continue-btn"
                >
                  {{ t('disbursement.modal.continue') }}
                </button>
                <button
                  v-else
                  type="button"
                  class="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md shadow-sm text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 disabled:opacity-50 disabled:cursor-not-allowed"
                  :disabled="isSubmitting || !canProceed"
                  @click="submitDisbursement"
                  data-testid="submit-disbursement-btn"
                >
                  <svg v-if="isSubmitting" class="animate-spin -ml-1 mr-2 h-4 w-4 text-white" fill="none" viewBox="0 0 24 24">
                    <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" />
                    <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 12 0 12 12h4a8 8 0 01-8 8v-4a8 8 0 01-8-8H4z" />
                  </svg>
                  {{ t('disbursement.modal.submit') }}
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { matchesSearch } from '@/utils/searchKey'
import { ref, computed, watch, nextTick, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useDisbursementsStore } from '@/stores/disbursements'
import { usePaymentDestinationsStore, payeeKey } from '@/stores/paymentDestinations'
import { useOwnerStore } from '@/stores/owner'
import { usePaymentMethodsStore } from '@/stores/paymentMethods'
import { useMobileMoneyGateways } from '@/features/renters/composables/useMobileMoneyGateways'
import { isMobileMoneyMethodCode } from '@/utils/mobileMoneyMethod'
import { formatMoney } from '@/utils/currency'
import DestinationKindForm from './DestinationKindForm.vue'
import { defaultDestinationForm, type DestinationFormValue } from './destinationKind'
import type { DisbursementPayeeType, DisbursementMethod } from '@/services/disbursementApi'
import type { PaymentDestination } from '@/services/paymentDestinationApi'
import type { Disbursement } from '@/stores/disbursements'

const { t, te, locale } = useI18n()
const disbursementStore = useDisbursementsStore()
const destinationStore = usePaymentDestinationsStore()
const ownerStore = useOwnerStore()
const paymentMethodsStore = usePaymentMethodsStore()
// Mobile money is a selectable, non-default payout method — but only once the
// tenant actually has a mobile-money gateway enabled (Surface 3). This reuses
// the same renter-portal composable/endpoint (payments:read, no secrets) that
// gates "Pay with mobile money" on the renter side, so both surfaces agree on
// what "mobile money is available" means for this tenant.
const mobileMoneyGateways = useMobileMoneyGateways()

// ─── Props / Emits ────────────────────────────────────────────────────────────

const props = withDefaults(defineProps<{
  modelValue: boolean
  prefill?: {
    payeeType?: DisbursementPayeeType
    payeeId?: string
  }
}>(), {
  prefill: undefined,
})

const emit = defineEmits<{
  (e: 'update:modelValue', open: boolean): void
  (e: 'created', disbursement: Disbursement): void
}>()

// ─── Constants ────────────────────────────────────────────────────────────────

/**
 * Maps a payment-method catalog code (returned by GET /api/v1/payments/methods)
 * to the disbursement.method enum the backend accepts (CHECK-constrained to
 * the 6 values below). The catalog is broader than the disbursement enum
 * because (a) some catalog codes are display-only conveniences (orange_money,
 * mtn_momo, wave, …) that should still be persisted as `mobile_money` in the
 * disbursement table, and (b) others (card, bank_deposit) don't have a 1:1
 * disbursement equivalent.
 *
 * Provider-level granularity (Orange vs MTN vs Wave) is preserved on the
 * destination via `destination.details.provider` — that's where consumers
 * looking for the specific channel should read.
 */
const CATALOG_TO_DISBURSEMENT: Record<string, DisbursementMethod> = {
  cash:          'cash',
  bank_transfer: 'bank_transfer',
  bank_deposit:  'bank_transfer',
  check:         'check',
  wire_swift:    'wire_swift',
  orange_money:  'mobile_money',
  moov_money:    'mobile_money',
  wave:          'mobile_money',
  mtn_momo:      'mobile_money',
  card:          'other',
  other:         'other',
}

function catalogCodeToDisbursementMethod(code: string): DisbursementMethod {
  return CATALOG_TO_DISBURSEMENT[code] ?? 'other'
}

const PAYEE_TYPES: { value: DisbursementPayeeType; icon: string }[] = [
  { value: 'owner', icon: '🏠' },
  { value: 'vendor', icon: '🔧' },
  { value: 'renter', icon: '👤' },
  { value: 'tax_authority', icon: '🏛️' },
  { value: 'other', icon: '📋' },
]

const STEPS = [
  { titleKey: 'disbursement.modal.step1Title' },
  { titleKey: 'disbursement.modal.step2Title' },
  { titleKey: 'disbursement.modal.step3Title' },
  { titleKey: 'disbursement.modal.step4Title' },
  { titleKey: 'disbursement.modal.step5Title' },
]

// ─── State ────────────────────────────────────────────────────────────────────

const currentStep = ref(1)
const isSubmitting = ref(false)
const isCreatingDestination = ref(false)
const submitError = ref<string | null>(null)
const showNewDestForm = ref(false)
const payeeSearchQuery = ref('')

// Payee input refs
const payeeNameInput = ref<HTMLInputElement | null>(null)
const payeeSearchInput = ref<HTMLInputElement | null>(null)

interface FormState {
  payeeType: DisbursementPayeeType
  payeeId: string
  payeeName: string
  freeTextPayeeName: string
  freeTextReference: string
  amount: number
  currency: string
  destinationId: string | null
  // methodCode is the raw catalog value the operator picked (e.g. 'orange_money');
  // method is the derived disbursement enum (e.g. 'mobile_money') the backend stores.
  methodCode: string
  method: DisbursementMethod
  notes: string
}

const form = ref<FormState>({
  payeeType: 'owner',
  payeeId: '',
  payeeName: '',
  freeTextPayeeName: '',
  freeTextReference: '',
  amount: 0,
  currency: 'XOF',
  destinationId: null,
  methodCode: 'bank_transfer',
  method: 'bank_transfer',
  notes: '',
})

// Catalog options bound to the locale. Same data source as
// RecordPaymentModal (lease payments) so both surfaces stay consistent.
//
// Surface 3 (mobile money as a non-default payout method): the country-level
// catalog can list provider-specific mobile-money codes (orange_money, wave,
// mtn_momo, moov_money) independent of whether this tenant has actually
// configured a gateway for any of them. Hide those entries here unless the
// tenant has >= 1 enabled gateway — showing "Orange Money" as a payout
// channel when no gateway is wired up would be misleading. Note this only
// gates the ability to LABEL a disbursement as mobile money for record-
// keeping; no outbound mobile-money transfer is triggered by this modal.
const catalogMethodOptions = computed(() => {
  const all = paymentMethodsStore.options(locale.value === 'fr' ? 'fr' : 'en')
  if (mobileMoneyGateways.isEnabled.value) return all
  return all.filter((opt) => !isMobileMoneyMethodCode(opt.value))
})

// Label of the currently-selected method, sourced from the catalog so the
// review step shows the granular provider name (e.g. "Orange Money") rather
// than the coarse disbursement enum bucket ("Mobile money").
const selectedMethodLabel = computed(() => {
  const opt = catalogMethodOptions.value.find(o => o.value === form.value.methodCode)
  return opt?.label ?? form.value.methodCode
})

function selectMethodCode(code: string): void {
  form.value.methodCode = code
  form.value.method = catalogCodeToDisbursementMethod(code)
}

const newDestForm = ref<DestinationFormValue>(defaultDestinationForm())
const newDestValid = ref(false)
const newDestError = ref<string | null>(null)
// Known error codes get their own sentence; anything else a plain one. The
// code and the backend's English text never reach the screen.
const newDestErrorMessage = computed(() => {
  if (!newDestError.value) return ''
  const key = `disbursement.destinations.errors.${newDestError.value.toLowerCase()}`
  return te(key) ? t(key) : t('disbursement.destinations.saveFailed')
})
const destinationPayeeName = computed(() => (form.value.payeeName || form.value.freeTextPayeeName).trim())

// ─── Computed ─────────────────────────────────────────────────────────────────

/** Payees loaded for typeahead based on selected type */
const availablePayees = computed<{ id: string; displayName: string }[]>(() => {
  switch (form.value.payeeType) {
    case 'owner':
      return ownerStore.owners.map(o => ({
        id: o.id,
        displayName: o.ownerType !== 'individual' && o.companyName
          ? o.companyName
          : `${o.firstName} ${o.lastName}`.trim(),
      }))
    case 'vendor':
    case 'renter':
      // TODO: integrate vendor/renter stores when available
      return []
    default:
      return []
  }
})

/** Filtered list based on typeahead query */
const filteredPayees = computed(() => {
  if (!payeeSearchQuery.value) return availablePayees.value.slice(0, 15)
  const q = payeeSearchQuery.value.toLowerCase()
  return availablePayees.value.filter(p => matchesSearch(p.displayName, q)).slice(0, 15)
})

/** Existing destinations for the selected payee */
const existingDestinations = computed<PaymentDestination[]>(() => {
  if (!form.value.payeeId && form.value.payeeType !== 'tax_authority' && form.value.payeeType !== 'other') {
    return []
  }
  return destinationStore.getForPayee(form.value.payeeType, form.value.payeeId)
})

/** Label for the selected destination in the review card */
const selectedDestinationLabel = computed(() => {
  if (form.value.destinationId === null) return t('disbursement.modal.noDirect')
  const dest = existingDestinations.value.find(d => d.id === form.value.destinationId)
  return dest ? dest.displayLabel : t('paymentCenter.table.noDestination')
})

/** Gate for the Continue / Submit button */
const canProceed = computed(() => {
  switch (currentStep.value) {
    case 1:
      return !!form.value.payeeType
    case 2:
      if (form.value.payeeType === 'tax_authority' || form.value.payeeType === 'other') {
        return form.value.freeTextPayeeName.trim().length > 0
      }
      return !!form.value.payeeId
    case 3:
      return form.value.amount > 0
    case 4:
      return !!form.value.method
    case 5:
      return true
    default:
      return false
  }
})

// ─── Watchers ─────────────────────────────────────────────────────────────────

/** When modal opens, apply prefill and reset state */
watch(() => props.modelValue, (open) => {
  if (open) {
    resetForm()
    applyPrefill()
  }
})

/** When payeeId changes, fetch destinations */
watch(() => form.value.payeeId, async (id) => {
  if (id && form.value.payeeType) {
    await destinationStore.fetchForPayee(form.value.payeeType, id)
    // Pre-select primary destination if available
    const primary = destinationStore.getForPayee(form.value.payeeType, id).find(d => d.isPrimary)
    if (primary) form.value.destinationId = primary.id
  }
})

/** Auto-derive method + catalog code from destination kind */
watch(() => form.value.destinationId, (destId) => {
  if (destId === null) return
  const dest = existingDestinations.value.find(d => d.id === destId)
  if (!dest) return
  const kindCodeMap: Record<string, string> = {
    bank_transfer:  'bank_transfer',
    mobile_money:   'mobile_money',
    cash_pickup:    'cash',
    check_to_payee: 'check',
    wire_swift:     'wire_swift',
    other:          'other',
  }
  const code = kindCodeMap[dest.destinationKind]
  if (code) selectMethodCode(code)
})

// ─── Methods ──────────────────────────────────────────────────────────────────

function resetForm(): void {
  currentStep.value = 1
  submitError.value = null
  showNewDestForm.value = false
  payeeSearchQuery.value = ''
  form.value = {
    payeeType: 'owner',
    payeeId: '',
    payeeName: '',
    freeTextPayeeName: '',
    freeTextReference: '',
    amount: 0,
    currency: 'XOF',
    destinationId: null,
    methodCode: 'bank_transfer',
    method: 'bank_transfer',
    notes: '',
  }
}

function applyPrefill(): void {
  if (!props.prefill) return
  if (props.prefill.payeeType) {
    form.value.payeeType = props.prefill.payeeType
    // If both type and ID are prefilled, skip step 1 and step 2
    if (props.prefill.payeeId) {
      form.value.payeeId = props.prefill.payeeId
      currentStep.value = 3
    } else {
      currentStep.value = 2
    }
  }
}

function closeModal(): void {
  emit('update:modelValue', false)
}

function selectPayeeType(type: DisbursementPayeeType): void {
  form.value.payeeType = type
  form.value.payeeId = ''
  form.value.payeeName = ''
  form.value.freeTextPayeeName = ''
}

function selectPayee(payee: { id: string; displayName: string }): void {
  form.value.payeeId = payee.id
  form.value.payeeName = payee.displayName
  payeeSearchQuery.value = payee.displayName
}

async function nextStep(): Promise<void> {
  if (!canProceed.value) return
  submitError.value = null

  // Load owners for typeahead on step 1→2 if not yet fetched
  if (currentStep.value === 1 && form.value.payeeType === 'owner' && ownerStore.owners.length === 0) {
    await ownerStore.fetchOwners()
  }

  if (currentStep.value < STEPS.length) {
    currentStep.value++
    nextTick(() => {
      if (currentStep.value === 2) {
        payeeSearchInput.value?.focus()
        payeeNameInput.value?.focus()
      }
    })
  }
}

function prevStep(): void {
  if (currentStep.value > 1) currentStep.value--
  submitError.value = null
}

// A new destination starts from the payee's name (account holder, name on the cheque).
watch(showNewDestForm, (open) => {
  if (!open) return
  newDestForm.value = defaultDestinationForm(destinationPayeeName.value)
  newDestError.value = null
})

async function createNewDestination(): Promise<void> {
  if (!form.value.payeeId && form.value.payeeType !== 'tax_authority' && form.value.payeeType !== 'other') return
  if (!newDestValid.value) return
  isCreatingDestination.value = true
  newDestError.value = null
  try {
    // The API binds payee_id as a UUID; synthetic payees have no record to point at.
    const payeeId = form.value.payeeId || crypto.randomUUID()
    const created = await destinationStore.create({
      payeeType: form.value.payeeType,
      payeeId,
      payeeName: destinationPayeeName.value,
      destinationKind: newDestForm.value.destinationKind,
      displayLabel: newDestForm.value.displayLabel.trim(),
      isPrimary: newDestForm.value.isPrimary,
      details: newDestForm.value.details,
    })
    if (created) {
      form.value.destinationId = created.id
      showNewDestForm.value = false
      newDestForm.value = defaultDestinationForm(destinationPayeeName.value)
    } else {
      newDestError.value = destinationStore.error ?? 'UNKNOWN_ERROR'
    }
  } finally {
    isCreatingDestination.value = false
  }
}

async function submitDisbursement(): Promise<void> {
  if (isSubmitting.value || !canProceed.value) return
  isSubmitting.value = true
  submitError.value = null

  try {
    // Synthetic payees (tax_authority / other) don't have an entity record
    // to resolve against — we still need a valid UUID for payee_id because
    // the backend DTO binds it as such. Use crypto.randomUUID() so the row
    // passes validation, and pass the operator-typed free-text name as
    // payee_name_hint so the snapshot.name field carries something
    // human-readable (instead of falling back to the UUID in the list).
    const isSyntheticPayee = form.value.payeeType === 'tax_authority' || form.value.payeeType === 'other'
    const payeeId = isSyntheticPayee
      ? (typeof crypto?.randomUUID === 'function' ? crypto.randomUUID() : `00000000-0000-4000-8000-${Date.now().toString().padStart(12, '0')}`)
      : form.value.payeeId

    // Hint is forwarded for ALL payee types — the backend uses it ONLY when
    // its resolver couldn't produce a name (resolver-supplied names win).
    const payeeNameHint = (form.value.freeTextPayeeName || form.value.payeeName || '').trim() || undefined

    const created = await disbursementStore.create({
      payeeType: form.value.payeeType,
      payeeId,
      amount: { amount: form.value.amount, currency: form.value.currency },
      method: form.value.method,
      destinationId: form.value.destinationId,
      notes: form.value.notes,
      payeeNameHint,
      ...(form.value.freeTextReference ? { linkedArtefactType: 'reference' } : {}),
    })

    if (created) {
      emit('created', created)
      closeModal()
    } else if (disbursementStore.error) {
      // Map backend error code to i18n key
      const code = disbursementStore.error
      const key = `paymentCenter.errors.${code}`
      submitError.value = t(key) !== key ? t(key) : t('paymentCenter.errors.unknown')
    }
  } finally {
    isSubmitting.value = false
  }
}

// Focus trap — on mount, load owners + the payment-method catalog lazily.
// paymentMethodsStore.load() is idempotent (returns immediately if already
// loaded) so calling it from every modal mount is cheap.
onMounted(() => {
  paymentMethodsStore.load().catch(() => { /* surfaced via store.error */ })
  mobileMoneyGateways.load().catch(() => { /* fails closed — mobile money stays hidden */ })
  if (props.modelValue) {
    applyPrefill()
    ownerStore.fetchOwners().catch(() => { /* silent */ })
  }
})
</script>

<style scoped>
.modal-enter-active,
.modal-leave-active {
  transition: opacity 0.2s ease;
}
.modal-enter-from,
.modal-leave-to {
  opacity: 0;
}
</style>
