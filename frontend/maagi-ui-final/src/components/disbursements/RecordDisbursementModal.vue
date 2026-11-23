<script setup lang="ts">
/**
 * RecordDisbursementModal — 5-step wizard for creating outbound payments.
 *
 *   1. Type      — owner | vendor | renter | tax_authority | other
 *   2. Payee     — typeahead for known types; free-text name for tax/other
 *   3. Amount    — value + currency (+ optional reference for 'other')
 *   4. Destination + method — pick an existing destination or add a new one,
 *                              then pick the payment method from the catalog
 *   5. Review + notes — confirm summary, optionally add notes, submit
 *
 * Submission goes through `useDisbursementsStore.create`, which refreshes
 * the list and KPIs. Errors are captured into a banner inside the modal.
 */
import { ref, computed, watch, nextTick, onMounted } from 'vue'
import { useTranslation } from 'i18next-vue'
import {
  X,
  ChevronLeft,
  Check,
  Plus,
  Minus,
  Loader2,
  // Step 1 — payee type icons
  Building2,
  Hammer,
  UserRound,
  Landmark,
  MoreHorizontal,
  // Step 4 — method icons
  Banknote,
  ArrowRightLeft,
  ArrowDownToLine,
  Smartphone,
  FileText,
  CreditCard,
  Globe2,
  Wallet,
} from 'lucide-vue-next'
import { useDisbursementsStore } from '@/stores/disbursements'
import { usePaymentDestinationsStore } from '@/stores/paymentDestinations'
import type {
  Disbursement,
  DisbursementPayeeType,
  DisbursementMethod,
} from '@/services/disbursementApi'
import type { PaymentDestination } from '@/services/paymentDestinationApi'
import { ownerApi } from '@/services/ownerApi'
import type { Owner } from '@/types/owner'
import { listPaymentMethods, type PaymentMethodOption } from '@/services/paymentMethodApi'
import { formatAmount } from '@/utils/currency'
import Button from '@/components/ui/Button.vue'
import DestinationKindForm from './DestinationKindForm.vue'
import type { DestinationFormValue } from './destinationKind'

const { t, i18next } = useTranslation()
const disbursementStore = useDisbursementsStore()
const destinationStore = usePaymentDestinationsStore()

// ─── Props / Emits ──────────────────────────────────────────────────────────

const props = withDefaults(
  defineProps<{
    modelValue: boolean
    prefill?: {
      payee_type?: DisbursementPayeeType
      payee_id?: string
    }
  }>(),
  { prefill: undefined },
)

const emit = defineEmits<{
  (e: 'update:modelValue', open: boolean): void
  (e: 'created', disbursement: Disbursement): void
}>()

// ─── Constants ──────────────────────────────────────────────────────────────

/**
 * Map a payment-method catalog code (returned by GET /payments/methods) to
 * the disbursement.method enum the backend stores. Provider-level granularity
 * (Orange/MTN/Wave) is preserved on the destination's `details.provider`.
 */
const CATALOG_TO_DISBURSEMENT: Record<string, DisbursementMethod> = {
  cash: 'cash',
  bank_transfer: 'bank_transfer',
  bank_deposit: 'bank_transfer',
  check: 'check',
  wire_swift: 'wire_swift',
  orange_money: 'mobile_money',
  moov_money: 'mobile_money',
  wave: 'mobile_money',
  mtn_momo: 'mobile_money',
  card: 'other',
  other: 'other',
}

function catalogCodeToDisbursementMethod(code: string): DisbursementMethod {
  return CATALOG_TO_DISBURSEMENT[code] ?? 'other'
}

const PAYEE_TYPES: { value: DisbursementPayeeType; icon: typeof Building2 }[] = [
  // Owner: property owner — uses the building glyph rather than a house so it
  // doesn't read as "the house" in a real-estate context.
  { value: 'owner', icon: Building2 },
  // Vendor: tradesperson / service provider — hammer reads as "trades" more
  // broadly than a wrench (which skews "plumbing-only").
  { value: 'vendor', icon: Hammer },
  // Renter: tenant individual.
  { value: 'renter', icon: UserRound },
  // Tax authority: classic columns/landmark for a government body.
  { value: 'tax_authority', icon: Landmark },
  // Other: the universal "more" glyph instead of an arbitrary clipboard.
  { value: 'other', icon: MoreHorizontal },
]

// Map of payment-method catalog code → lucide icon. The catalog codes come
// from /payments/methods (PR #474 + onwards); any unknown code falls through
// to a generic wallet glyph so a future method still renders.
const METHOD_ICONS: Record<string, typeof Building2> = {
  cash: Banknote,
  bank_transfer: ArrowRightLeft,
  bank_deposit: ArrowDownToLine,
  check: FileText,
  wire_swift: Globe2,
  orange_money: Smartphone,
  moov_money: Smartphone,
  wave: Smartphone,
  mtn_momo: Smartphone,
  card: CreditCard,
  other: MoreHorizontal,
}

function methodIcon(code: string): typeof Building2 {
  return METHOD_ICONS[code] ?? Wallet
}

const STEP_KEYS = [
  'disbursement.modal.step1Title',
  'disbursement.modal.step2Title',
  'disbursement.modal.step3Title',
  'disbursement.modal.step4Title',
  'disbursement.modal.step5Title',
]

// ─── State ──────────────────────────────────────────────────────────────────

const currentStep = ref(1)
const isSubmitting = ref(false)
const isCreatingDestination = ref(false)
const submitError = ref<string | null>(null)
const showNewDestForm = ref(false)
const payeeSearchQuery = ref('')

const payeeNameInput = ref<HTMLInputElement | null>(null)
const payeeSearchInput = ref<HTMLInputElement | null>(null)

interface FormState {
  payee_type: DisbursementPayeeType
  payee_id: string
  payee_name: string
  free_text_payee_name: string
  free_text_reference: string
  amount: number
  currency: string
  destination_id: string | null
  /** Raw catalog value picked by operator (e.g. 'orange_money'). */
  method_code: string
  /** Derived disbursement enum the backend accepts (e.g. 'mobile_money'). */
  method: DisbursementMethod
  notes: string
}

const form = ref<FormState>(initialForm())

function initialForm(): FormState {
  return {
    payee_type: 'owner',
    payee_id: '',
    payee_name: '',
    free_text_payee_name: '',
    free_text_reference: '',
    amount: 0,
    currency: 'XOF',
    destination_id: null,
    method_code: 'bank_transfer',
    method: 'bank_transfer',
    notes: '',
  }
}

const newDestForm = ref<DestinationFormValue>({
  destinationKind: 'bank_transfer',
  displayLabel: '',
  isPrimary: false,
  details: {
    bank_name: '',
    account_number: '',
    account_name: '',
    iban: '',
    swift_code: '',
  },
})

// Payment methods (catalog) — loaded once on mount.
const paymentMethods = ref<PaymentMethodOption[]>([])
const isLoadingMethods = ref(false)
const methodsError = ref<string | null>(null)

const catalogMethodOptions = computed(() => {
  const lang = i18next.language === 'fr' ? 'fr' : 'en'
  return paymentMethods.value.map((m) => ({
    value: m.code,
    label: lang === 'fr' ? m.label_fr : m.label_en,
  }))
})

const selectedMethodLabel = computed(() => {
  const opt = catalogMethodOptions.value.find((o) => o.value === form.value.method_code)
  return opt?.label ?? form.value.method_code
})

function selectMethodCode(code: string): void {
  form.value.method_code = code
  form.value.method = catalogCodeToDisbursementMethod(code)
}

// Owners typeahead source.
const owners = ref<Owner[]>([])
const isLoadingOwners = ref(false)

async function loadOwners(): Promise<void> {
  if (owners.value.length > 0 || isLoadingOwners.value) return
  isLoadingOwners.value = true
  try {
    const res = await ownerApi.getOwners({ page: 1, page_size: 200 })
    owners.value = res.owners ?? []
  } catch {
    // Swallow — typeahead degrades to empty list; user can still cancel.
  } finally {
    isLoadingOwners.value = false
  }
}

function ownerDisplayName(o: Owner): string {
  if (o.owner_type !== 'individual' && o.company_name) return o.company_name
  return `${o.first_name ?? ''} ${o.last_name ?? ''}`.trim() || o.email || o.id.slice(0, 8)
}

// ─── Computed ───────────────────────────────────────────────────────────────

const availablePayees = computed<{ id: string; displayName: string }[]>(() => {
  if (form.value.payee_type === 'owner') {
    return owners.value.map((o) => ({ id: o.id, displayName: ownerDisplayName(o) }))
  }
  // vendor / renter typeahead can be added when those stores arrive.
  return []
})

const filteredPayees = computed(() => {
  if (!payeeSearchQuery.value) return availablePayees.value.slice(0, 15)
  const q = payeeSearchQuery.value.toLowerCase()
  return availablePayees.value
    .filter((p) => p.displayName.toLowerCase().includes(q))
    .slice(0, 15)
})

const existingDestinations = computed<PaymentDestination[]>(() => {
  if (
    !form.value.payee_id &&
    form.value.payee_type !== 'tax_authority' &&
    form.value.payee_type !== 'other'
  ) {
    return []
  }
  return destinationStore.getForPayee(form.value.payee_type, form.value.payee_id)
})

const selectedDestinationLabel = computed(() => {
  if (form.value.destination_id === null) return t('disbursement.modal.noDirect', 'No destination — direct payment')
  const dest = existingDestinations.value.find((d) => d.id === form.value.destination_id)
  return dest ? dest.label : t('paymentCenter.noDestination', 'No destination')
})

const canProceed = computed(() => {
  switch (currentStep.value) {
    case 1:
      return !!form.value.payee_type
    case 2:
      if (form.value.payee_type === 'tax_authority' || form.value.payee_type === 'other') {
        return form.value.free_text_payee_name.trim().length > 0
      }
      return !!form.value.payee_id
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

// ─── Watchers ───────────────────────────────────────────────────────────────

watch(
  () => props.modelValue,
  (open) => {
    if (open) {
      resetForm()
      applyPrefill()
    }
  },
)

watch(
  () => form.value.payee_id,
  async (id) => {
    if (id && form.value.payee_type) {
      await destinationStore.fetchForPayee(form.value.payee_type, id)
      const primary = destinationStore
        .getForPayee(form.value.payee_type, id)
        .find((d) => d.is_primary)
      if (primary) form.value.destination_id = primary.id
    }
  },
)

watch(
  () => form.value.destination_id,
  (destId) => {
    if (destId === null) return
    const dest = existingDestinations.value.find((d) => d.id === destId)
    if (!dest) return
    const kindCodeMap: Record<string, string> = {
      bank_transfer: 'bank_transfer',
      mobile_money: 'mobile_money',
      cash_pickup: 'cash',
      check_to_payee: 'check',
      wire_swift: 'wire_swift',
      other: 'other',
    }
    const code = kindCodeMap[dest.kind]
    if (code) selectMethodCode(code)
  },
)

// ─── Methods ────────────────────────────────────────────────────────────────

function resetForm(): void {
  currentStep.value = 1
  submitError.value = null
  showNewDestForm.value = false
  payeeSearchQuery.value = ''
  form.value = initialForm()
}

function applyPrefill(): void {
  if (!props.prefill) return
  if (props.prefill.payee_type) {
    form.value.payee_type = props.prefill.payee_type
    if (props.prefill.payee_id) {
      form.value.payee_id = props.prefill.payee_id
      currentStep.value = 3
    } else {
      currentStep.value = 2
    }
  }
}

function closeModal(): void {
  if (isSubmitting.value) return
  emit('update:modelValue', false)
}

function selectPayeeType(type: DisbursementPayeeType): void {
  form.value.payee_type = type
  form.value.payee_id = ''
  form.value.payee_name = ''
  form.value.free_text_payee_name = ''
}

function selectPayee(payee: { id: string; displayName: string }): void {
  form.value.payee_id = payee.id
  form.value.payee_name = payee.displayName
  payeeSearchQuery.value = payee.displayName
}

async function nextStep(): Promise<void> {
  if (!canProceed.value) return
  submitError.value = null

  if (currentStep.value === 1 && form.value.payee_type === 'owner' && owners.value.length === 0) {
    await loadOwners()
  }

  if (currentStep.value < STEP_KEYS.length) {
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

async function createNewDestination(): Promise<void> {
  // Destinations are persistent (reusable across disbursements) and the
  // backend keys them by a real UUID payee_id. Tax-authority / other payees
  // don't have one, so destination creation isn't supported for them — the
  // wizard's "No destination" option covers that path.
  if (!form.value.payee_id) {
    submitError.value = t(
      'paymentCenter.errors.payeeRequiredForDestination',
      'Pick a concrete payee before adding a destination. Tax-authority and Other payees can only use the "No destination" option.',
    )
    return
  }
  isCreatingDestination.value = true
  try {
    const payee_name =
      form.value.payee_name ||
      form.value.free_text_payee_name ||
      ''
    const created = await destinationStore.create({
      payee_type: form.value.payee_type,
      payee_id: form.value.payee_id,
      payee_name,
      destination_kind: newDestForm.value.destinationKind,
      display_label: newDestForm.value.displayLabel,
      is_primary: newDestForm.value.isPrimary,
      currency: form.value.currency,
      details: newDestForm.value.details,
    })
    if (created) {
      form.value.destination_id = created.id
      showNewDestForm.value = false
    } else if (destinationStore.error) {
      submitError.value = destinationStore.error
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
    const payee_id =
      form.value.payee_type === 'tax_authority' || form.value.payee_type === 'other'
        ? `synthetic-${Date.now()}`
        : form.value.payee_id

    const created = await disbursementStore.create({
      payee_type: form.value.payee_type,
      payee_id,
      amount: { amount: form.value.amount, currency: form.value.currency },
      method: form.value.method,
      destination_id: form.value.destination_id,
      notes: form.value.notes,
      ...(form.value.free_text_reference ? { linked_artefact_type: 'reference' } : {}),
    })

    if (created) {
      emit('created', created)
      closeModal()
    } else if (disbursementStore.error) {
      const code = disbursementStore.error
      const key = `paymentCenter.errors.${code}`
      const translated = t(key, code)
      submitError.value = translated === key ? code : translated
    }
  } finally {
    isSubmitting.value = false
  }
}

onMounted(async () => {
  isLoadingMethods.value = true
  try {
    paymentMethods.value = await listPaymentMethods()
  } catch (err) {
    methodsError.value = err instanceof Error ? err.message : 'METHODS_LOAD_FAILED'
  } finally {
    isLoadingMethods.value = false
  }
  if (props.modelValue) {
    applyPrefill()
    loadOwners()
  }
})
</script>

<template>
  <Teleport to="body">
    <Transition name="modal">
      <div
        v-if="modelValue"
        class="fixed inset-0 z-[80] overflow-y-auto"
        role="dialog"
        aria-modal="true"
        :aria-label="t('disbursement.modal.title', 'New Disbursement')"
        @keydown.esc="closeModal"
      >
        <!-- Backdrop -->
        <div class="fixed inset-0 bg-black/50 transition-opacity" aria-hidden="true" @click="closeModal" />

        <!-- Panel -->
        <div class="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
          <div
            class="relative z-10 w-full max-w-2xl transform overflow-hidden rounded-xl border border-border bg-card text-left shadow-xl transition-all"
            @click.stop
          >
            <!-- Header -->
            <div class="flex items-center justify-between px-6 py-4 border-b border-border">
              <h2 class="text-base sm:text-lg font-semibold text-foreground">
                {{ t('disbursement.modal.title', 'New Disbursement') }}
              </h2>
              <button
                type="button"
                class="rounded-md text-muted-foreground hover:text-foreground transition-colors focus:outline-none focus:ring-2 focus:ring-ring p-1"
                :aria-label="t('disbursement.modal.cancel', 'Cancel')"
                @click="closeModal"
              >
                <X class="h-5 w-5" />
              </button>
            </div>

            <!-- Step indicator -->
            <div class="flex items-center px-6 py-3 border-b border-border bg-muted/30">
              <div v-for="(key, idx) in STEP_KEYS" :key="idx" class="flex items-center">
                <div
                  class="flex h-7 w-7 items-center justify-center rounded-full text-xs font-semibold"
                  :class="[
                    currentStep > idx + 1
                      ? 'bg-primary text-primary-foreground'
                      : currentStep === idx + 1
                      ? 'bg-primary text-primary-foreground ring-2 ring-primary/30'
                      : 'bg-muted text-muted-foreground',
                  ]"
                >
                  <Check v-if="currentStep > idx + 1" class="h-4 w-4" />
                  <span v-else>{{ idx + 1 }}</span>
                </div>
                <span
                  class="ml-2 text-xs font-medium hidden sm:block whitespace-nowrap"
                  :class="currentStep === idx + 1 ? 'text-foreground' : 'text-muted-foreground'"
                >
                  {{ t(key, '') }}
                </span>
                <div v-if="idx < STEP_KEYS.length - 1" class="mx-3 h-px flex-1 bg-border min-w-[16px]" />
              </div>
            </div>

            <!-- Error banner -->
            <div
              v-if="submitError"
              class="mx-6 mt-4 rounded-md bg-rose-50 px-3 py-2 border border-rose-200 text-sm text-rose-700"
              role="alert"
            >
              {{ submitError }}
            </div>

            <!-- Content -->
            <div class="px-6 py-5 max-h-[60vh] overflow-y-auto">
              <!-- Step 1: Type -->
              <div v-if="currentStep === 1">
                <p class="text-sm text-muted-foreground mb-4">
                  {{ t('disbursement.modal.step1Hint', 'Select the type of recipient') }}
                </p>
                <div class="grid grid-cols-2 sm:grid-cols-3 gap-3">
                  <button
                    v-for="type in PAYEE_TYPES"
                    :key="type.value"
                    type="button"
                    class="flex flex-col items-center gap-2 p-4 rounded-lg border-2 text-sm font-medium transition-colors focus:outline-none focus:ring-2 focus:ring-ring"
                    :class="[
                      form.payee_type === type.value
                        ? 'border-primary bg-primary/5 text-primary'
                        : 'border-border text-foreground hover:border-input hover:bg-muted/30',
                    ]"
                    @click="selectPayeeType(type.value)"
                  >
                    <component :is="type.icon" class="w-6 h-6" />
                    <span>{{ t(`disbursement.payeeType.${type.value}`, type.value) }}</span>
                  </button>
                </div>
              </div>

              <!-- Step 2: Payee -->
              <div v-if="currentStep === 2">
                <p class="text-sm text-muted-foreground mb-4">
                  {{ t('disbursement.modal.step2Hint', 'Search and select the payee') }}
                </p>

                <div
                  v-if="form.payee_type === 'tax_authority' || form.payee_type === 'other'"
                  class="space-y-3"
                >
                  <div>
                    <label class="block text-xs font-medium text-foreground mb-1">
                      {{
                        form.payee_type === 'tax_authority'
                          ? t('disbursement.modal.taxAuthorityName', 'Tax authority name')
                          : t('disbursement.modal.otherPayeeName', 'Payee name')
                      }}
                    </label>
                    <input
                      ref="payeeNameInput"
                      v-model="form.free_text_payee_name"
                      type="text"
                      class="block w-full h-10 px-3 rounded-md border border-input bg-background text-sm focus:outline-none focus:ring-2 focus:ring-ring"
                      @keydown.enter.prevent="nextStep"
                    />
                  </div>
                </div>

                <div v-else class="space-y-3">
                  <div>
                    <label class="block text-xs font-medium text-foreground mb-1">
                      {{ t('disbursement.modal.payeeSearch', 'Search payee…') }}
                    </label>
                    <input
                      ref="payeeSearchInput"
                      v-model="payeeSearchQuery"
                      type="text"
                      :placeholder="t('disbursement.modal.payeeSearchPlaceholder', 'Type to search')"
                      class="block w-full h-10 px-3 rounded-md border border-input bg-background text-sm focus:outline-none focus:ring-2 focus:ring-ring"
                    />
                  </div>
                  <div
                    v-if="isLoadingOwners && form.payee_type === 'owner'"
                    class="flex items-center gap-2 text-xs text-muted-foreground"
                  >
                    <Loader2 class="h-3.5 w-3.5 animate-spin" />
                    {{ t('common.loading', 'Loading…') }}
                  </div>
                  <div
                    v-else-if="filteredPayees.length > 0"
                    class="max-h-48 overflow-y-auto rounded-md border border-border"
                  >
                    <button
                      v-for="payee in filteredPayees"
                      :key="payee.id"
                      type="button"
                      class="w-full px-4 py-2 text-left text-sm hover:bg-muted/40 focus:outline-none focus:bg-muted/40"
                      :class="
                        form.payee_id === payee.id
                          ? 'bg-primary/10 text-primary font-medium'
                          : 'text-foreground'
                      "
                      @click="selectPayee(payee)"
                    >
                      {{ payee.displayName }}
                    </button>
                  </div>
                  <p
                    v-else-if="payeeSearchQuery.length > 0"
                    class="text-sm text-muted-foreground text-center py-4"
                  >
                    {{ t('disbursement.modal.noPayeeResults', 'No results found') }}
                  </p>
                  <div
                    v-if="form.payee_name"
                    class="flex items-center gap-2 p-2 bg-emerald-50 rounded-md border border-emerald-200"
                  >
                    <Check class="h-4 w-4 text-emerald-600 flex-shrink-0" />
                    <span class="text-sm text-emerald-800 font-medium">{{ form.payee_name }}</span>
                  </div>
                </div>
              </div>

              <!-- Step 3: Amount -->
              <div v-if="currentStep === 3">
                <p class="text-sm text-muted-foreground mb-4">
                  {{ t('disbursement.modal.step3Hint', 'Enter the amount and link an artefact (optional)') }}
                </p>
                <div class="space-y-4">
                  <div class="grid grid-cols-2 gap-4">
                    <div>
                      <label class="block text-xs font-medium text-foreground mb-1">
                        {{ t('disbursement.modal.amount', 'Amount') }}
                      </label>
                      <input
                        v-model.number="form.amount"
                        type="number"
                        min="0"
                        step="1"
                        class="block w-full h-10 px-3 rounded-md border border-input bg-background text-sm font-mono tabular-nums focus:outline-none focus:ring-2 focus:ring-ring"
                        @keydown.enter.prevent="nextStep"
                      />
                    </div>
                    <div>
                      <label class="block text-xs font-medium text-foreground mb-1">
                        {{ t('disbursement.modal.currency', 'Currency') }}
                      </label>
                      <select
                        v-model="form.currency"
                        class="block w-full h-10 px-3 rounded-md border border-input bg-background text-sm focus:outline-none focus:ring-2 focus:ring-ring"
                      >
                        <option value="XOF">XOF</option>
                        <option value="EUR">EUR</option>
                        <option value="USD">USD</option>
                        <option value="GBP">GBP</option>
                        <option value="XAF">XAF</option>
                      </select>
                    </div>
                  </div>

                  <div v-if="form.payee_type === 'other'">
                    <label class="block text-xs font-medium text-foreground mb-1">
                      {{ t('disbursement.modal.freeTextReference', 'Reference') }}
                    </label>
                    <input
                      v-model="form.free_text_reference"
                      type="text"
                      :placeholder="
                        t('disbursement.modal.freeTextReferencePlaceholder', 'External reference (optional)')
                      "
                      class="block w-full h-10 px-3 rounded-md border border-input bg-background text-sm focus:outline-none focus:ring-2 focus:ring-ring"
                    />
                  </div>

                  <div>
                    <label class="block text-xs font-medium text-foreground mb-1">
                      {{ t('disbursement.modal.linkedArtefact', 'Linked artefact (optional)') }}
                    </label>
                    <p class="text-xs text-muted-foreground">
                      {{ t('disbursement.modal.noLinkedArtefacts', 'No linked artefacts available') }}
                    </p>
                  </div>
                </div>
              </div>

              <!-- Step 4: Destination + method -->
              <div v-if="currentStep === 4">
                <p class="text-sm text-muted-foreground mb-4">
                  {{ t('disbursement.modal.step4Hint', 'Choose a payment destination and method') }}
                </p>
                <div class="space-y-4">
                  <!-- Existing destinations -->
                  <div v-if="existingDestinations.length > 0">
                    <p class="text-sm font-medium text-foreground mb-2">
                      {{ t('disbursement.destinations.title', 'Payment Destinations') }}
                    </p>
                    <div class="space-y-2">
                      <label
                        v-for="dest in existingDestinations"
                        :key="dest.id"
                        class="flex items-center gap-3 p-3 rounded-lg border cursor-pointer hover:bg-muted/30 transition-colors"
                        :class="
                          form.destination_id === dest.id
                            ? 'border-primary bg-primary/5'
                            : 'border-border'
                        "
                      >
                        <input
                          v-model="form.destination_id"
                          type="radio"
                          :value="dest.id"
                          class="h-4 w-4 text-primary border-input focus:ring-ring"
                        />
                        <div class="flex-1 min-w-0">
                          <div class="flex items-center gap-2 flex-wrap">
                            <span class="text-sm font-medium text-foreground truncate">{{ dest.label }}</span>
                            <span
                              v-if="dest.is_primary"
                              class="inline-flex items-center px-1.5 py-0.5 rounded text-xs font-medium bg-amber-100 text-amber-700"
                            >
                              {{ t('disbursement.destinations.primary', 'Primary') }}
                            </span>
                            <span
                              v-if="dest.verified"
                              class="inline-flex items-center px-1.5 py-0.5 rounded text-xs font-medium bg-emerald-100 text-emerald-700"
                            >
                              {{ t('disbursement.destinations.verified', 'Verified') }}
                            </span>
                          </div>
                          <p class="text-xs text-muted-foreground">
                            {{ t(`disbursement.destinationKind.${dest.kind}`, dest.kind) }}
                          </p>
                        </div>
                      </label>

                      <label
                        class="flex items-center gap-3 p-3 rounded-lg border cursor-pointer hover:bg-muted/30 transition-colors"
                        :class="
                          form.destination_id === null
                            ? 'border-primary bg-primary/5'
                            : 'border-border'
                        "
                      >
                        <input
                          v-model="form.destination_id"
                          type="radio"
                          :value="null"
                          class="h-4 w-4 text-primary border-input focus:ring-ring"
                        />
                        <span class="text-sm text-foreground">
                          {{ t('disbursement.modal.noDirect', 'No destination — direct payment') }}
                        </span>
                      </label>
                    </div>
                  </div>

                  <!-- Add new destination -->
                  <div>
                    <button
                      type="button"
                      class="flex items-center gap-1.5 text-sm text-primary hover:underline font-medium"
                      @click="showNewDestForm = !showNewDestForm"
                    >
                      <component :is="showNewDestForm ? Minus : Plus" class="h-4 w-4" />
                      {{ t('disbursement.destinations.addNew', 'Add new destination') }}
                    </button>
                    <div
                      v-if="showNewDestForm"
                      class="mt-3 p-4 rounded-lg border border-dashed border-border bg-muted/20"
                    >
                      <DestinationKindForm v-model="newDestForm" :default-payee-name="form.payee_name" />
                      <div class="mt-3 flex justify-end">
                        <Button size="sm" :disabled="isCreatingDestination" @click="createNewDestination">
                          {{ t('disbursement.destinations.add', 'Add a destination') }}
                        </Button>
                      </div>
                    </div>
                  </div>

                  <!-- Method -->
                  <div>
                    <label class="block text-xs font-medium text-foreground mb-2">
                      {{ t('paymentCenter.table.method', 'Method') }}
                    </label>
                    <p v-if="isLoadingMethods" class="text-xs text-muted-foreground">
                      {{ t('common.loading', 'Loading…') }}
                    </p>
                    <p v-else-if="methodsError" class="text-xs text-rose-600">{{ methodsError }}</p>
                    <div v-else class="grid grid-cols-2 sm:grid-cols-3 gap-2">
                      <label
                        v-for="opt in catalogMethodOptions"
                        :key="opt.value"
                        class="flex items-center gap-2.5 p-2.5 rounded border cursor-pointer text-sm hover:bg-muted/30 transition-colors"
                        :class="
                          form.method_code === opt.value
                            ? 'border-primary bg-primary/5 text-primary font-medium'
                            : 'border-border text-foreground'
                        "
                      >
                        <input
                          type="radio"
                          :value="opt.value"
                          :checked="form.method_code === opt.value"
                          class="h-4 w-4 text-primary border-input focus:ring-ring shrink-0"
                          @change="selectMethodCode(opt.value)"
                        />
                        <component
                          :is="methodIcon(opt.value)"
                          class="w-4 h-4 text-muted-foreground shrink-0"
                          :class="form.method_code === opt.value ? 'text-primary' : ''"
                        />
                        {{ opt.label }}
                      </label>
                    </div>
                  </div>
                </div>
              </div>

              <!-- Step 5: Review -->
              <div v-if="currentStep === 5">
                <p class="text-sm text-muted-foreground mb-4">
                  {{ t('disbursement.modal.step5Hint', 'Review and confirm the disbursement') }}
                </p>
                <div class="space-y-4">
                  <div class="rounded-lg bg-muted/30 border border-border p-4 space-y-3">
                    <h3 class="text-sm font-semibold text-foreground">
                      {{ t('disbursement.modal.reviewTitle', 'Review') }}
                    </h3>
                    <dl class="grid grid-cols-2 gap-x-4 gap-y-2 text-sm">
                      <div>
                        <dt class="text-muted-foreground">{{ t('paymentCenter.table.type', 'Type') }}</dt>
                        <dd class="font-medium text-foreground">
                          {{ t(`disbursement.payeeType.${form.payee_type}`, form.payee_type) }}
                        </dd>
                      </div>
                      <div>
                        <dt class="text-muted-foreground">
                          {{ t('disbursement.modal.reviewPayee', 'Payee') }}
                        </dt>
                        <dd class="font-medium text-foreground truncate">
                          {{ form.payee_name || form.free_text_payee_name }}
                        </dd>
                      </div>
                      <div>
                        <dt class="text-muted-foreground">
                          {{ t('disbursement.modal.reviewAmount', 'Amount') }}
                        </dt>
                        <dd class="font-medium text-foreground tabular-nums">
                          {{ formatAmount(form.amount, form.currency) }}
                        </dd>
                      </div>
                      <div>
                        <dt class="text-muted-foreground">
                          {{ t('disbursement.modal.reviewMethod', 'Method') }}
                        </dt>
                        <dd class="font-medium text-foreground">{{ selectedMethodLabel }}</dd>
                      </div>
                      <div class="col-span-2">
                        <dt class="text-muted-foreground">
                          {{ t('disbursement.modal.reviewDestination', 'Destination') }}
                        </dt>
                        <dd class="font-medium text-foreground">{{ selectedDestinationLabel }}</dd>
                      </div>
                    </dl>
                  </div>

                  <div>
                    <label class="block text-xs font-medium text-foreground mb-1">
                      {{ t('disbursement.modal.notes', 'Notes') }}
                    </label>
                    <textarea
                      v-model="form.notes"
                      rows="3"
                      :placeholder="
                        t('disbursement.modal.notesPlaceholder', 'Optional notes about this disbursement')
                      "
                      class="block w-full px-3 py-2 rounded-md border border-input bg-background text-sm focus:outline-none focus:ring-2 focus:ring-ring"
                    />
                  </div>
                </div>
              </div>
            </div>

            <!-- Footer -->
            <div class="flex items-center justify-between px-6 py-4 border-t border-border bg-muted/20">
              <div>
                <Button v-if="currentStep > 1" variant="ghost" size="sm" @click="prevStep">
                  <ChevronLeft class="h-4 w-4" />
                  {{ t('common.back', 'Back') }}
                </Button>
              </div>
              <div class="flex gap-2">
                <Button variant="outline" size="sm" @click="closeModal">
                  {{ t('disbursement.modal.cancel', 'Cancel') }}
                </Button>
                <Button
                  v-if="currentStep < STEP_KEYS.length"
                  size="sm"
                  :disabled="!canProceed"
                  @click="nextStep"
                >
                  {{ t('disbursement.modal.continue', 'Continue') }}
                </Button>
                <Button
                  v-else
                  size="sm"
                  :disabled="isSubmitting || !canProceed"
                  @click="submitDisbursement"
                >
                  <Loader2 v-if="isSubmitting" class="h-4 w-4 animate-spin" />
                  {{ t('disbursement.modal.submit', 'Save') }}
                </Button>
              </div>
            </div>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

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
