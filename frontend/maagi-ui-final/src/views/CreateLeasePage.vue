<script setup lang="ts">
import { ref, reactive, onMounted, computed, watch } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { renterApi, type RenterVerifyForLeaseResult } from '@/services/renterApi'
import { propertyApi } from '@/services/propertyApi'
import { engagementApi } from '@/services/engagementApi'
import { leaseApi, type CreateLeaseRequest } from '@/services/leaseApi'
import type { Renter } from '@/types/renter'
import type { Property } from '@/types/property'
import type { Unit } from '@/types/property'
import PageHeader from '@/components/ui/PageHeader.vue'
import FormFixedFooter from '@/components/ui/FormFixedFooter.vue'
import SearchableSelect from '@/components/ui/SearchableSelect.vue'
import Input from '@/components/ui/input/Input.vue'
import DatePicker from '@/components/ui/DatePicker.vue'
import Button from '@/components/ui/Button.vue'
import RequiredField from '@/components/ui/RequiredField.vue'
import { toast } from '@/utils/toast'
import { useOnboardingTourStore } from '@/stores/onboardingTour'
import {
  CheckCircle2,
  ShieldCheck,
  ShieldAlert,
  Droplets,
  Zap,
  Flame,
  Wifi,
  Building2,
  User,
  Calendar,
  CreditCard,
  Home,
  ClipboardList,
  PawPrint,
  Users,
  Wrench,
  Info,
} from 'lucide-vue-next'
import Checkbox from '@/components/ui/checkbox/Checkbox.vue'
import { customConfirm } from '@/utils/confirm'
import { useFeatureFlagsStore } from '@/stores/featureFlags'

const utilityOptions = [
  { value: 'water', icon: Droplets, labelKey: 'leases.form.water' },
  { value: 'electricity', icon: Zap, labelKey: 'leases.form.electricity' },
  { value: 'gas', icon: Flame, labelKey: 'leases.form.gas' },
  { value: 'internet', icon: Wifi, labelKey: 'leases.form.internet' },
] as const

function setUtilityIncluded(value: string, checked: boolean) {
  const arr = formData.lease_terms.utilities_included
  if (checked && !arr.includes(value)) arr.push(value)
  if (!checked) {
    const i = arr.indexOf(value)
    if (i !== -1) arr.splice(i, 1)
  }
}

/** Input style to match property onboarding: no gradient/cards, gray border, gray focus ring. */
const inputClass = 'w-full px-4 py-3 border border-zinc-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary/20 bg-white'

const router = useRouter()
const route = useRoute()
const { t } = useTranslation()
const { prospectManagementEnabled } = useFeatureFlagsStore()

/** When true, renter was pre-selected from URL (e.g. Create Lease from renter detail). Show as fixed and disable changing. */
const preSelectedRenterId = ref<string | null>(null)

// Step management
const currentStep = ref<number>(1)
const totalSteps = 5

// Data loading
const renters = ref<Renter[]>([])
const properties = ref<Property[]>([])
const units = ref<Unit[]>([])
const isLoadingUnits = ref(false)
const isLoading = ref(true)
const isSubmitting = ref(false)
const showSuccess = ref(false)
const createdLeaseId = ref<string | null>(null)

/**
 * Recurring monthly charges (maintenance, utilities, etc.) entered as
 * free-form rows. Each row's amount is captured as a string so the same
 * cleanNumericString helper used for rent/deposit handles spaces & commas.
 * On submit we convert to backend RentalFee shape with fee_type='recurring'
 * and frequency='monthly'.
 */
type RecurringFeeRow = { name: string; amount: string }

// Form data
const formData = reactive({
  renter_id: '',
  property_id: '',
  unit_id: '',
  monthly_rent: '',
  security_deposit: '',
  /** Optional recurring charges; bound to the Recurring Charges section below Security Deposit. */
  recurring_fees: [] as RecurringFeeRow[],
  start_date: '',
  end_date: '',
  currency: 'XOF',
  // Lease terms
  lease_terms: {
    payment_day: 1 as number, // 1-31 required by backend; default 1 avoids sending 0
    grace_period_days: undefined as number | undefined,
    late_fee_percentage: undefined as number | undefined,
    renewal_notice_period: undefined as number | undefined,
    auto_renewal: undefined as boolean | undefined,
    pets_allowed: undefined as boolean | undefined,
    utilities_included: [] as string[],
    tenant_responsibilities: '' as string,
    max_occupants: 1 as number, // Default to 1 (backend requires at least 1)
  },
})

const selectedRenter = computed(() => {
  return renters.value.find(r => r.id === formData.renter_id) || null
})

const selectedProperty = computed(() => {
  return properties.value.find(p => p.id === formData.property_id) || null
})

const selectedUnit = computed(() => {
  return units.value.find(u => u.id === formData.unit_id) || null
})

function humanizeUnitToken(s: string): string {
  return s.replace(/_/g, ' ').replace(/\b\w/g, (c) => c.toUpperCase())
}

/** Adds an empty row to the recurring fees section so the user can fill it in. */
function addRecurringFee(): void {
  formData.recurring_fees.push({ name: '', amount: '' })
}

/** Removes the row at the given index. */
function removeRecurringFee(index: number): void {
  formData.recurring_fees.splice(index, 1)
}

/**
 * Converts the user-entered fee rows into the backend RentalFee shape.
 * Skips blank rows so trailing/incomplete entries do not fail validation.
 */
function buildRecurringFeesPayload(): { name: string; amount: { amount: number; currency: string }; fee_type: 'recurring'; frequency: 'monthly' }[] {
  return formData.recurring_fees
    .map((row) => ({
      name: row.name.trim(),
      amountValue: cleanNumericString(row.amount || '0'),
    }))
    .filter((row) => row.name && row.amountValue > 0)
    .map((row) => ({
      name: row.name,
      amount: { amount: row.amountValue, currency: formData.currency },
      fee_type: 'recurring' as const,
      frequency: 'monthly' as const,
    }))
}

function formatUnitOptionLabel(u: Unit): string {
  const num = u.unit_number?.trim() || '—'
  const rawType = u.unit_type?.trim()
  const typeLabel = rawType
    ? t(`leases.form.unitTypes.${rawType}`, humanizeUnitToken(rawType))
    : t('leases.form.unitTypeGeneric', 'Unit')
  const rawStatus = u.status?.trim()
  const statusLabel = rawStatus
    ? t(`leases.form.unitStatus.${rawStatus}`, humanizeUnitToken(rawStatus))
    : ''
  const parts: string[] = [num, typeLabel]
  if (statusLabel) parts.push(statusLabel)
  if (u.floor_number != null && !Number.isNaN(Number(u.floor_number))) {
    parts.push(t('leases.form.unitFloor', { floor: u.floor_number }))
  }
  return parts.join(' · ')
}

const unitSelectOptions = computed(() =>
  units.value.map((u) => ({
    value: u.id,
    label: formatUnitOptionLabel(u),
  })),
)

// Renter qualification for lease (verify-for-lease)
const verificationResult = ref<RenterVerifyForLeaseResult | null>(null)
const isLoadingVerification = ref(false)

/** True when the selected property has no active engagement — surfaces an
 *  inline warning + CTA on the property step so users don't fill 5 steps
 *  only to be told at submit time that they need to create an engagement. */
const propertyHasActiveEngagement = ref<boolean | null>(null)
const isCheckingEngagement = ref(false)

// Load units when property is selected — also probe engagement state
// so we can warn early.
watch(
  () => formData.property_id,
  async (propertyId) => {
    formData.unit_id = ''
    units.value = []
    propertyHasActiveEngagement.value = null
    if (!propertyId) return
    isLoadingUnits.value = true
    isCheckingEngagement.value = true
    try {
      const [list, engagements] = await Promise.all([
        propertyApi.getAvailableUnits(propertyId),
        engagementApi.getByProperty(propertyId).catch(() => [] as Awaited<ReturnType<typeof engagementApi.getByProperty>>),
      ])
      units.value = list
      const single = list[0]
      if (list.length === 1 && single) formData.unit_id = single.id
      // Engagement is "active" when status is 'active' (rental engagements
      // also have draft/paused/closed). Anything other than active is
      // insufficient to author a new lease.
      propertyHasActiveEngagement.value = engagements.some(
        (e) => (e as { status?: string }).status === 'active',
      )
    } finally {
      isLoadingUnits.value = false
      isCheckingEngagement.value = false
    }
  },
)

// Fetch renter qualification when renter, monthly rent, or currency are set
watch(
  () => [formData.renter_id, formData.monthly_rent, formData.currency],
  async ([renterId, monthlyRent]) => {
    const amount = cleanNumericString(monthlyRent as string)
    if (!renterId || !amount) {
      verificationResult.value = null
      return
    }
    isLoadingVerification.value = true
    verificationResult.value = null
    try {
      verificationResult.value = await renterApi.verifyRenterForLease(
        renterId,
        amount,
        formData.currency,
      )
    } catch {
      verificationResult.value = null
    } finally {
      isLoadingVerification.value = false
    }
  },
  { immediate: false },
)

// Lease terms validation (payment day 1-31, etc.) – used before leaving step 2 and before submit
const validateLeaseTerms = (): { valid: boolean; message?: string } => {
  const d = formData.lease_terms.payment_day
  if (d !== undefined && d !== null && (Number.isNaN(d) || d < 1 || d > 31)) {
    return { valid: false, message: t('leases.create.errors.paymentDayRange', 'Payment day must be between 1 and 31') }
  }
  const grace = formData.lease_terms.grace_period_days
  if (grace !== undefined && grace !== null && (Number.isNaN(grace) || grace < 0)) {
    return { valid: false, message: t('leases.create.errors.gracePeriodNonNegative', 'Grace period cannot be negative') }
  }
  const maxOcc = formData.lease_terms.max_occupants
  if (maxOcc !== undefined && maxOcc !== null && (Number.isNaN(maxOcc) || maxOcc < 1)) {
    return { valid: false, message: t('leases.create.errors.maxOccupantsMin', 'Max occupants must be at least 1') }
  }
  return { valid: true }
}

const paymentDayError = computed(() => {
  const d = formData.lease_terms.payment_day
  if (d === undefined || d === null) return null
  if (Number.isNaN(d) || d < 1 || d > 31) {
    return t('leases.create.errors.paymentDayRange', 'Payment day must be between 1 and 31')
  }
  return null
})

// Step validation (5 steps: Who & Where, Rent & Dates, Payment Terms, Occupancy & Options, Fees & Review)
const validateStep = (step: number): boolean => {
  switch (step) {
    case 1: // Who & Where — property and unit required; renter optional (draft lease)
      return !!(formData.property_id && formData.unit_id)
    case 2: // Rent & Dates
      return !!(
        formData.monthly_rent &&
        parseFloat(formData.monthly_rent.replace(/[,\s-]/g, '')) > 0 &&
        formData.start_date &&
        formData.end_date
      )
    case 3: // Payment Terms (allow proceed only when terms valid, e.g. payment day 1-31)
      return validateLeaseTerms().valid
    case 4: // Occupancy & Options (optional; max_occupants default 1)
      return true
    case 5: // Fees & Review
      return true
    default:
      return true
  }
}

const canProceedToNext = computed(() => {
  return validateStep(currentStep.value)
})

const nextStep = () => {
  if (canProceedToNext.value && currentStep.value < totalSteps) {
    // Additional validation when leaving step 2 (Rent & Dates)
    if (currentStep.value === 2) {
      const startDate = new Date(formData.start_date)
      const endDate = new Date(formData.end_date)
      const today = new Date()
      today.setHours(0, 0, 0, 0)

      if (startDate < today) {
        toast.error({
          key: 'leases.create.errors.startDatePast',
          fallback: 'Start date cannot be in the past',
        })
        return
      }

      if (endDate <= startDate) {
        toast.error({
          key: 'leases.create.errors.endDateBeforeStart',
          fallback: 'End date must be after start date',
        })
        return
      }

      if (formData.renter_id && !selectedRenter.value) {
        toast.error({
          key: 'leases.create.errors.renterNotFound',
          fallback: 'Selected renter not found',
        })
        return
      }

      if (!selectedProperty.value?.owner_id) {
        toast.error({
          key: 'leases.create.errors.noOwner',
          fallback: 'Selected property does not have an owner assigned',
        })
        return
      }
    }
    if (currentStep.value === 3) {
      const terms = validateLeaseTerms()
      if (!terms.valid) {
        toast.error({ key: 'leases.create.errors.leaseTerms', fallback: terms.message ?? 'Invalid lease terms' })
        return
      }
    }
    currentStep.value++
    window.scrollTo({ top: 0, behavior: 'smooth' })
  }
}

const previousStep = () => {
  if (currentStep.value > 1) {
    currentStep.value--
    window.scrollTo({ top: 0, behavior: 'smooth' })
  }
}

const handleCancel = async () => {
  const confirmed = await customConfirm(
    t('common.confirmCancel', 'All progress will be lost.'),
    {
      title: t('common.buttons.cancel', 'Cancel'),
      type: 'warning',
      confirmText: t('common.buttons.leave', 'Leave'),
      cancelText: t('common.buttons.stay', 'Stay'),
    }
  )
  if (confirmed) {
    router.push('/lease-management')
  }
}

const loadData = async () => {
  isLoading.value = true
  try {
    const renterIdFromQuery = route.query.renter_id as string

    const [rentersRes, leasableProperties] = await Promise.all([
      renterApi.getRenters({ page: 1, page_size: 200 }),
      propertyApi.getLeasableProperties(),
    ])
    renters.value = rentersRes.data.renters || []
    properties.value = leasableProperties

    if (renterIdFromQuery) {
      const renterExists = renters.value.find(r => r.id === renterIdFromQuery)
      if (renterExists) {
        formData.renter_id = renterIdFromQuery
        preSelectedRenterId.value = renterIdFromQuery
      }
    }
  } catch (error) {
    console.error('Failed to load data:', error)
    toast.error({
      key: 'leases.create.errors.loadData',
      fallback: 'Failed to load renters and properties',
    })
  } finally {
    isLoading.value = false
  }
}

const cleanNumericString = (value: string | number): number => {
  if (typeof value === 'number') return value
  const cleaned = String(value || '0').replace(/[,\s-]/g, '')
  return parseInt(cleaned, 10) || 0
}

const handleComplete = async () => {
  isSubmitting.value = true
  try {
  const selectedRenterData = selectedRenter.value
  const selectedPropertyData = selectedProperty.value

    if (!selectedPropertyData?.owner_id || !formData.unit_id) {
      toast.error({
        key: 'leases.create.errors.missingFields',
        fallback: 'Please complete all required fields (property, unit, dates, rent)',
      })
      return
    }
    const termsCheck = validateLeaseTerms()
    if (!termsCheck.valid) {
      toast.error({ key: 'leases.create.errors.leaseTerms', fallback: termsCheck.message ?? 'Invalid lease terms' })
      return
    }

    // API service will handle RFC3339 conversion, so we can pass date strings directly
    const monthlyRentAmount = cleanNumericString(formData.monthly_rent)

    const leaseData: CreateLeaseRequest = {
      unit_id: formData.unit_id!,
      property_id: formData.property_id!,
      ...(formData.renter_id && selectedRenterData ? { renter_id: selectedRenterData.id } : {}),
      monthly_rent: {
        amount: monthlyRentAmount,
        currency: formData.currency,
      },
      security_deposit: {
        amount: cleanNumericString(formData.security_deposit || '0'),
        currency: formData.currency,
      },
      // Pass date strings - API service will convert to RFC3339 format
      start_date: formData.start_date,
      end_date: formData.end_date,
      // When a renter is assigned, set status to active; when omitted, API creates draft
      ...(formData.renter_id ? { status: 'active' as const } : {}),
    }

    // Build lease_terms if any fields are provided
    const leaseTerms: CreateLeaseRequest['lease_terms'] = {}
    // Only send payment_day when in valid range 1-31 (backend rejects 0); default to 1 when lease_terms is sent
    const rawPaymentDay = formData.lease_terms.payment_day
    const paymentDay =
      rawPaymentDay !== undefined && rawPaymentDay !== null && !Number.isNaN(rawPaymentDay) && rawPaymentDay >= 1 && rawPaymentDay <= 31
        ? rawPaymentDay
        : 1
    leaseTerms.payment_day = paymentDay
    if (formData.lease_terms.grace_period_days !== undefined) leaseTerms.grace_period_days = formData.lease_terms.grace_period_days
    if (formData.lease_terms.late_fee_percentage !== undefined) leaseTerms.late_fee_percentage = formData.lease_terms.late_fee_percentage
    if (formData.lease_terms.renewal_notice_period !== undefined) leaseTerms.renewal_notice_period = formData.lease_terms.renewal_notice_period
    if (formData.lease_terms.auto_renewal !== undefined) leaseTerms.auto_renewal = formData.lease_terms.auto_renewal
    if (formData.lease_terms.pets_allowed !== undefined) leaseTerms.pets_allowed = formData.lease_terms.pets_allowed
    if (formData.lease_terms.utilities_included.length > 0) {
      leaseTerms.utilities_included = formData.lease_terms.utilities_included
    }
    if (formData.lease_terms.tenant_responsibilities) {
      leaseTerms.tenant_responsibilities = formData.lease_terms.tenant_responsibilities.split(',').map(s => s.trim()).filter(Boolean)
    }
    // Always include max_occupants (backend requires it, defaults to 1)
    if (formData.lease_terms.max_occupants !== undefined && formData.lease_terms.max_occupants > 0) {
      leaseTerms.max_occupants = formData.lease_terms.max_occupants
    } else {
      leaseTerms.max_occupants = 1 // Ensure at least 1
    }

    // Always include lease_terms if any field is set, or if max_occupants is required
    if (Object.keys(leaseTerms).length > 0 || leaseTerms.max_occupants) {
      leaseData.lease_terms = leaseTerms
    }

    // Attach recurring monthly charges (maintenance, utilities, etc.) when the
    // user added any. Backend stores these under rental_conditions.fees and
    // computes total_monthly_charges accordingly.
    const recurringFeesPayload = buildRecurringFeesPayload()
    if (recurringFeesPayload.length > 0) {
      leaseData.rental_conditions = {
        fees: { recurring_fees: recurringFeesPayload },
      }
    }

    const lease = await leaseApi.createLease(leaseData)
    createdLeaseId.value = lease.id
    useOnboardingTourStore().markStepComplete('create-lease')
    showSuccess.value = true
  } catch (error: unknown) {
    console.error('Failed to create lease:', error)
    const err = error as {
      response?: {
        data?: {
          message?: string
          details?: string
          error?: string
        }
      }
      message?: string
    }

    // Extract detailed error message - prioritize details field, then message, then error
    let errorMessage = err?.response?.data?.details ||
                      err?.response?.data?.message ||
                      err?.response?.data?.error ||
                      err?.message ||
                      'Failed to create lease'

    // Clean up error message for better UX
    // Remove "failed to create lease: " prefix if present
    errorMessage = errorMessage.replace(/^failed to create lease:\s*/i, '').trim()

    // Specific UX: a lease can only be created against a property that has an
    // active rental engagement. If the backend reports the engagement is
    // missing, surface a friendly modal with a one-click route to create one
    // (pre-filling the property) instead of dumping the raw error in a toast.
    if (/no active rental engagement/i.test(errorMessage)) {
      const goCreateEngagement = await customConfirm(
        t(
          'leases.create.errors.missingEngagementBody',
          'This property doesn’t have an active rental engagement yet. A rental engagement is the agreement between the agency and the property owner that authorizes lease creation. Create one now?',
        ),
        {
          title: t('leases.create.errors.missingEngagementTitle', 'Rental engagement required'),
          confirmText: t('leases.create.errors.createEngagement', 'Create engagement'),
          cancelText: t('common.buttons.cancel', 'Cancel'),
        },
      )
      if (goCreateEngagement) {
        router.push({
          name: 'engagements-create',
          query: formData.property_id ? { property_id: formData.property_id } : undefined,
        })
      }
      return
    }

    toast.error({
      key: 'leases.create.errors.createFailed',
      fallback: errorMessage,
    })
  } finally {
    isSubmitting.value = false
  }
}

// Step labels (5 steps)
const stepLabels = computed(() => [
  t('leases.create.steps.whoAndWhere', 'Who & Where'),
  t('leases.create.steps.rentAndDates', 'Rent & Dates'),
  t('leases.create.steps.paymentTerms', 'Payment Terms'),
  t('leases.create.steps.occupancyAndOptions', 'Occupancy & Options'),
  t('leases.create.steps.review', 'Review'),
])

onMounted(() => {
  loadData()
})
</script>

<template>
  <div>
    <!-- Header -->
    <div data-tour="create-lease" class="sticky -top-6 z-10 bg-white border-b border-zinc-200 -mx-4 sm:-mx-6 lg:-mx-8 px-4 sm:px-6 lg:px-8 pt-6 pb-4">
      <PageHeader
        :title="t('leases.create.title', 'Create Lease')"
        :breadcrumbs="[{ label: t('leases.title', 'Lease Management'), path: '/lease-management' }, { label: t('leases.create.title', 'Create Lease') }]"
      >
        <template #actions>
          <button
            type="button"
            @click="handleCancel"
            class="px-4 py-2 text-sm font-medium text-zinc-700 bg-zinc-100 rounded-lg hover:bg-zinc-200 transition-colors"
          >
            {{ t('common.buttons.cancel') }}
          </button>
        </template>
      </PageHeader>
    </div>

    <!-- Steps Container -->
    <div class="max-w-4xl mx-auto px-6 py-8 pb-32">
      <Transition name="slide-fade" mode="out-in">
        <div :key="currentStep">
          <!-- Step 1: Who & Where -->
          <div v-if="currentStep === 1" class="space-y-8">
            <h2 class="text-3xl font-bold text-zinc-900">
              {{ t('leases.create.steps.whoAndWhere', 'Who & Where') }}
            </h2>

            <!-- Renter (optional for draft lease; add later from lease detail) -->
            <div>
              <label class="block text-sm font-medium text-zinc-700 mb-2">
                {{ t('leases.form.renter', 'Renter') }}
                <span class="text-zinc-400 font-normal">({{ t('common.optional', 'Optional') }})</span>
              </label>
              <p
                v-if="preSelectedRenterId && selectedRenter"
                class="mb-2 text-xs text-zinc-500"
              >
                {{ t('leases.form.creatingLeaseFor', 'Creating lease for') }} this renter — confirm below.
              </p>
              <div class="flex items-center gap-2 mb-2">
                <SearchableSelect
                  v-model="formData.renter_id"
                  :options="
                    renters.map((r) => ({
                      value: r.id,
                      label: `${r.first_name} ${r.last_name}${r.email ? ` (${r.email})` : ''}`,
                    }))
                  "
                  :placeholder="t('leases.form.selectRenter', 'Select a renter')"
                  :loading="isLoading"
                  class="flex-1"
                />
                <Button
                  v-if="prospectManagementEnabled"
                  type="button"
                  variant="outline"
                  size="sm"
                  @click="router.push('/prospect-management')"
                >
                  {{ t('leases.form.selectFromProspects', 'Select from Prospects') }}
                </Button>
              </div>
              <p class="text-xs text-zinc-500">
                {{ t('leases.form.renterOptionalHint', 'Optional — add a renter later from the lease detail page.') }}
              </p>
            </div>

            <!-- Property -->
            <div>
              <div
                class="mb-4 flex gap-3 rounded-xl border border-sky-200/90 bg-gradient-to-br from-sky-50 to-white px-4 py-3.5 shadow-sm shadow-sky-900/5"
                role="note"
              >
                <Info class="h-5 w-5 shrink-0 text-sky-600 mt-0.5" aria-hidden="true" />
                <p class="text-sm text-slate-700 leading-relaxed">
                  {{ t('leases.create.availablePropertiesHint') }}
                </p>
              </div>
              <label class="block text-sm font-medium text-zinc-700 mb-2">
                {{ t('leases.form.property', 'Property') }}
                <RequiredField :required="true" />
              </label>
              <SearchableSelect
                v-model="formData.property_id"
                :options="
                  properties.map((p) => ({
                    value: p.id,
                    label: `${p.title}${p.property_code ? ` · ${p.property_code}` : ''}${p.address?.city || p.city ? ` · ${p.address?.city || p.city}` : ''}`,
                  }))
                "
                :placeholder="t('leases.form.selectProperty', 'Select a property')"
                :loading="isLoading"
              />

              <!-- Pre-flight engagement check: warn early if the picked
                   property has no active rental engagement. Saves the user
                   from filling 5 steps then hitting the backend rejection. -->
              <div
                v-if="formData.property_id && !isCheckingEngagement && propertyHasActiveEngagement === false"
                class="mt-3 rounded-lg border border-amber-200 bg-amber-50 px-4 py-3 text-sm"
              >
                <p class="font-medium text-amber-900 mb-1">
                  {{ t('leases.create.errors.missingEngagementTitle', 'Rental engagement required') }}
                </p>
                <p class="text-amber-900/80 mb-2">
                  {{ t('leases.create.errors.missingEngagementBody', 'This property doesn\'t have an active rental engagement yet. A rental engagement is the agreement between the agency and the property owner that authorizes lease creation. Create one now?') }}
                </p>
                <button
                  type="button"
                  class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-md bg-amber-600 text-white text-xs font-semibold hover:bg-amber-700 transition-colors"
                  @click="router.push({ name: 'engagements-create', query: { property_id: formData.property_id } })"
                >
                  {{ t('leases.create.errors.createEngagement', 'Create engagement') }}
                </button>
              </div>
            </div>

            <!-- Unit (only shown after property selected) -->
            <div v-if="formData.property_id">
              <label class="block text-sm font-medium text-zinc-700 mb-2">
                {{ t('leases.form.unit', 'Unit') }}
                <RequiredField :required="true" />
              </label>

              <div v-if="selectedProperty" class="mb-3 rounded-lg border border-zinc-200 bg-zinc-50 px-4 py-3 text-sm text-zinc-700">
                <span class="font-semibold text-zinc-900">{{ selectedProperty.title }}</span>
                <span v-if="selectedProperty.property_code" class="text-zinc-500"> · {{ selectedProperty.property_code }}</span>
                <span v-if="selectedProperty.address?.city || selectedProperty.city" class="text-zinc-500"> · {{ selectedProperty.address?.city || selectedProperty.city }}</span>
              </div>

              <div v-if="isLoadingUnits" class="flex items-center gap-2 py-3 text-sm text-zinc-500">
                <span class="inline-block h-4 w-4 animate-spin rounded-full border-2 border-zinc-300 border-t-zinc-900"></span>
                {{ t('leases.form.loadingUnits', 'Loading units...') }}
              </div>

              <p
                v-else-if="units.length === 0"
                class="rounded-lg border border-amber-200 bg-amber-50 px-4 py-3 text-sm text-amber-800"
              >
                {{ t('leases.form.noUnitsAvailable', 'No available units for this property. Add units in the property detail page.') }}
              </p>

              <SearchableSelect
                v-else
                v-model="formData.unit_id"
                :options="unitSelectOptions"
                :placeholder="t('leases.form.selectUnit', 'Select a unit')"
                :search-placeholder="t('leases.form.searchUnits', 'Search by unit number, type, or status…')"
                :loading="isLoadingUnits"
                class="lease-unit-select [&_button]:min-h-[2.875rem] [&_button]:px-4 [&_button]:py-3 [&_button]:rounded-lg [&_button]:border-zinc-300 [&_button]:text-left"
              />
            </div>
          </div>

          <!-- Step 2: Rent & Dates -->
          <div v-if="currentStep === 2" class="space-y-8">
            <h2 class="text-3xl font-bold text-zinc-900">
              {{ t('leases.create.steps.rentAndDates', 'Rent & Dates') }}
            </h2>

            <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
              <!-- Monthly Rent -->
              <div class="md:col-span-2">
                <label class="block text-sm font-medium text-zinc-700 mb-2">
                  {{ t('leases.form.monthlyRent', 'Monthly Rent') }}
                  <RequiredField :required="true" />
                </label>
                <div class="flex gap-3">
                  <Input
                    v-model="formData.monthly_rent"
                    type="text"
                    :placeholder="t('leases.form.enterAmount', 'Enter amount')"
                    :class="[inputClass, 'flex-1']"
                  />
                  <select
                    v-model="formData.currency"
                    class="px-4 py-3 border border-zinc-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary/20 min-w-[100px] bg-white"
                  >
                    <option value="XOF">XOF</option>
                    <option value="USD">USD</option>
                    <option value="EUR">EUR</option>
                  </select>
                </div>

                <!-- Qualification notice (hidden for now) -->
                <div
                  v-if="false && formData.renter_id && formData.monthly_rent && cleanNumericString(formData.monthly_rent) > 0"
                  class="mt-4 p-4 rounded-lg border text-sm"
                  :class="{
                    'border-green-200 bg-green-50 text-zinc-900':
                      verificationResult?.income_qualified && verificationResult?.missing_documents?.length === 0,
                    'border-amber-200 bg-amber-50 text-amber-800': verificationResult && !(verificationResult!.income_qualified && verificationResult!.missing_documents.length === 0),
                    'border-zinc-200 bg-zinc-50 text-zinc-700': !verificationResult
                  }"
                >
                  <div v-if="isLoadingVerification" class="flex items-center gap-2">
                    <span class="animate-spin rounded-full h-4 w-4 border-2 border-current border-t-transparent"></span>
                    {{ t('renters.qualification.checking', 'Checking qualification...') }}
                  </div>
                  <template v-else-if="verificationResult">
                    <div class="flex items-center gap-2 font-medium">
                      <ShieldCheck
                        v-if="verificationResult?.income_qualified && verificationResult?.missing_documents.length === 0"
                        class="h-4 w-4 shrink-0"
                      />
                      <ShieldAlert v-else class="h-4 w-4 shrink-0" />
                      <span>
                        {{
                          verificationResult?.income_qualified && verificationResult?.missing_documents.length === 0
                            ? t('renters.qualification.qualified', 'Renter is qualified for this rent amount.')
                            : t('renters.qualification.review', 'Review qualification before proceeding.')
                        }}
                      </span>
                    </div>
                    <p v-if="(verificationResult?.income_to_rent_ratio ?? 0) > 0" class="mt-1 text-muted-foreground">
                      {{ t('renters.qualification.incomeToRent', 'Income-to-rent ratio') }}: {{ verificationResult?.income_to_rent_ratio.toFixed(2) }}x
                    </p>
                    <ul v-if="(verificationResult?.missing_documents?.length ?? 0) > 0" class="mt-2 list-disc list-inside text-muted-foreground">
                      <li>
                        {{ t('renters.qualification.missingDocs', 'Missing documents') }}: {{ verificationResult?.missing_documents.join(', ') }}
                      </li>
                    </ul>
                  </template>
                </div>
              </div>

              <!-- Security Deposit -->
              <div>
                <label class="block text-sm font-medium text-zinc-700 mb-2">
                  {{ t('leases.form.securityDeposit', 'Security Deposit') }}
                </label>
                <Input
                  v-model="formData.security_deposit"
                  type="text"
                  :placeholder="t('leases.form.enterAmount', 'Enter amount')"
                  :class="inputClass"
                />
              </div>

              <!-- Dates -->
              <div>
                <label class="block text-sm font-medium text-zinc-700 mb-2">
                  {{ t('leases.form.startDate', 'Start Date') }}
                  <RequiredField :required="true" />
                </label>
                <DatePicker
                  v-model="formData.start_date"
                  :disable-past="true"
                  :placeholder="t('leases.form.selectStartDate', 'Select start date')"
                  required
                />
              </div>
              <div>
                <label class="block text-sm font-medium text-zinc-700 mb-2">
                  {{ t('leases.form.endDate', 'End Date') }}
                  <RequiredField :required="true" />
                </label>
                <DatePicker
                  v-model="formData.end_date"
                  :disable-past="true"
                  :min="formData.start_date || undefined"
                  :placeholder="t('leases.form.selectEndDate', 'Select end date')"
                  required
                />
              </div>
            </div>

            <!--
              Recurring monthly charges (maintenance, utilities, etc.).
              Optional — leases without extras can skip this section. Each
              row is converted into a backend RentalFee with fee_type
              'recurring' and frequency 'monthly' on submit.
            -->
            <div class="space-y-3 pt-2">
              <div class="flex items-center justify-between">
                <div>
                  <h3 class="text-sm font-semibold text-zinc-900">
                    {{ t('leases.form.recurringChargesTitle', 'Recurring monthly charges') }}
                  </h3>
                  <p class="text-xs text-zinc-500">
                    {{ t('leases.form.recurringChargesHelp', 'Optional. Maintenance, utilities, parking, etc. — added to monthly rent.') }}
                  </p>
                </div>
                <button
                  type="button"
                  class="inline-flex items-center gap-1.5 h-8 px-3 rounded-md border border-zinc-200 text-xs font-medium text-zinc-700 hover:bg-zinc-50 transition"
                  @click="addRecurringFee"
                >
                  + {{ t('leases.form.addCharge', 'Add charge') }}
                </button>
              </div>

              <div
                v-if="formData.recurring_fees.length === 0"
                class="rounded-md border border-dashed border-zinc-200 bg-zinc-50/50 px-4 py-3 text-xs text-zinc-500"
              >
                {{ t('leases.form.noRecurringCharges', 'No recurring charges. Click "Add charge" to include maintenance, utilities, etc.') }}
              </div>

              <div
                v-for="(fee, idx) in formData.recurring_fees"
                :key="idx"
                class="grid grid-cols-12 gap-2 items-end"
              >
                <div class="col-span-6">
                  <label class="block text-xs font-medium text-zinc-600 mb-1">
                    {{ t('leases.form.chargeName', 'Charge name') }}
                  </label>
                  <Input
                    v-model="fee.name"
                    type="text"
                    :placeholder="t('leases.form.chargeNamePlaceholder', 'e.g. Maintenance')"
                    :class="inputClass"
                  />
                </div>
                <div class="col-span-5">
                  <label class="block text-xs font-medium text-zinc-600 mb-1">
                    {{ t('leases.form.amountPerMonth', 'Amount / month') }}
                  </label>
                  <Input
                    v-model="fee.amount"
                    type="text"
                    :placeholder="t('leases.form.enterAmount', 'Enter amount')"
                    :class="inputClass"
                  />
                </div>
                <div class="col-span-1 flex justify-end">
                  <button
                    type="button"
                    class="inline-flex items-center justify-center h-9 w-9 rounded-md text-zinc-400 hover:bg-red-50 hover:text-red-600 transition"
                    :aria-label="t('leases.form.removeCharge', 'Remove charge')"
                    @click="removeRecurringFee(idx)"
                  >
                    ×
                  </button>
                </div>
              </div>
            </div>
          </div>

          <!-- Step 3: Payment Terms -->
          <div v-if="currentStep === 3" class="space-y-8">
            <h2 class="text-3xl font-bold text-zinc-900">
              {{ t('leases.create.steps.paymentTerms', 'Payment Terms') }}
            </h2>
            <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
              <div>
                <label class="block text-sm font-medium text-zinc-700 mb-2">
                  {{ t('leases.form.paymentDay', 'Payment day (1–31)') }}
                </label>
                <Input
                  v-model.number="formData.lease_terms.payment_day"
                  type="number"
                  min="1"
                  max="31"
                  :placeholder="t('leases.form.paymentDayPlaceholder', 'e.g. 5')"
                  :class="inputClass"
                />
                <p v-if="paymentDayError" class="mt-1 text-sm text-red-600">{{ paymentDayError }}</p>
              </div>
              <div>
                <label class="block text-sm font-medium text-zinc-700 mb-2">
                  {{ t('leases.form.gracePeriodDays', 'Grace period (days)') }}
                </label>
                <Input
                  v-model.number="formData.lease_terms.grace_period_days"
                  type="number"
                  min="0"
                  :placeholder="t('leases.form.gracePeriodPlaceholder', 'e.g. 5')"
                  :class="inputClass"
                />
              </div>
              <div>
                <label class="block text-sm font-medium text-zinc-700 mb-2">
                  {{ t('leases.form.lateFeePercentage', 'Late fee (%)') }}
                </label>
                <Input
                  v-model.number="formData.lease_terms.late_fee_percentage"
                  type="number"
                  min="0"
                  :placeholder="t('leases.form.lateFeePlaceholder', 'e.g. 5')"
                  :class="inputClass"
                />
              </div>
              <div>
                <label class="block text-sm font-medium text-zinc-700 mb-2">
                  {{ t('leases.form.noticePeriodDays', 'Notice period (days)') }}
                </label>
                <Input
                  v-model.number="formData.lease_terms.renewal_notice_period"
                  type="number"
                  min="0"
                  :placeholder="t('leases.form.noticePeriodPlaceholder', 'e.g. 30')"
                  :class="inputClass"
                />
              </div>
              <div class="md:col-span-2 flex items-center gap-2">
                <Checkbox
                  :model-value="formData.lease_terms.auto_renewal === true"
                  @update:model-value="(v: boolean | 'indeterminate') => (formData.lease_terms.auto_renewal = v === true)"
                />
                <label class="text-sm font-medium text-zinc-700">
                  {{ t('leases.form.autoRenewal', 'Auto-renewal at end of term') }}
                </label>
              </div>
            </div>
          </div>

          <!-- Step 4: Occupancy & Options -->
          <div v-if="currentStep === 4" class="space-y-8">
            <h2 class="text-3xl font-bold text-zinc-900">
              {{ t('leases.create.steps.occupancyAndOptions', 'Occupancy & Options') }}
            </h2>
            <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
              <div>
                <label class="block text-sm font-medium text-zinc-700 mb-2">
                  {{ t('leases.form.maxOccupants', 'Max occupants') }}
                </label>
                <Input
                  v-model.number="formData.lease_terms.max_occupants"
                  type="number"
                  min="1"
                  :class="inputClass"
                />
              </div>
              <div class="md:col-span-2 flex items-center gap-2">
                <Checkbox
                  :model-value="formData.lease_terms.pets_allowed === true"
                  @update:model-value="(v: boolean | 'indeterminate') => (formData.lease_terms.pets_allowed = v === true)"
                />
                <label class="text-sm font-medium text-zinc-700">
                  {{ t('leases.form.petAllowed', 'Pets allowed') }}
                </label>
              </div>
              <div class="md:col-span-2">
                <label class="block text-sm font-medium text-zinc-700 mb-2">
                  {{ t('leases.form.utilitiesIncluded', 'Utilities included') }}
                </label>
                <div class="flex flex-wrap gap-4">
                  <label
                    v-for="opt in utilityOptions"
                    :key="opt.value"
                    class="flex items-center gap-2 cursor-pointer"
                  >
                    <Checkbox
                      :model-value="formData.lease_terms.utilities_included.includes(opt.value)"
                      @update:model-value="(v: boolean | 'indeterminate') => setUtilityIncluded(opt.value, v === true)"
                    />
                    <component :is="opt.icon" class="h-4 w-4 text-zinc-500" />
                    <span class="text-sm text-zinc-700">{{ t(opt.labelKey) }}</span>
                  </label>
                </div>
              </div>
              <div class="md:col-span-2">
                <label class="block text-sm font-medium text-zinc-700 mb-2">
                  {{ t('leases.form.maintenanceResponsibilities', 'Maintenance responsibilities') }}
                </label>
                <textarea
                  v-model="formData.lease_terms.tenant_responsibilities"
                  rows="3"
                  :class="inputClass"
                  :placeholder="t('leases.form.maintenancePlaceholder', 'Who handles minor repairs, etc.')"
                />
              </div>
            </div>
          </div>

          <!-- Step 5: Review -->
          <div v-if="currentStep === 5" class="space-y-6">
            <h2 class="text-3xl font-bold text-zinc-900">
              {{ t('leases.create.steps.review', 'Review') }}
            </h2>
            <p class="text-sm text-zinc-500">
              {{ t('leases.create.reviewDescription', 'Please review the lease details below before submitting.') }}
            </p>

            <!-- Property & Unit -->
            <div class="rounded-xl border border-zinc-200 bg-white overflow-hidden">
              <div class="flex items-center gap-3 px-5 py-3.5 bg-zinc-50 border-b border-zinc-200">
                <Building2 class="w-5 h-5 text-zinc-600" />
                <h3 class="text-sm font-semibold text-zinc-900 uppercase tracking-wide">
                  {{ t('leases.form.property', 'Property') }}
                </h3>
              </div>
              <div class="px-5 py-4 space-y-3">
                <div v-if="selectedProperty" class="flex items-start justify-between">
                  <div>
                    <p class="font-medium text-zinc-900">{{ selectedProperty.title }}</p>
                    <p v-if="selectedProperty.property_code" class="text-sm text-zinc-500 mt-0.5">{{ selectedProperty.property_code }}</p>
                  </div>
                </div>
                <div v-if="selectedUnit" class="flex items-center gap-2 text-sm text-zinc-600">
                  <Home class="w-4 h-4 text-zinc-400" />
                  <span>{{ selectedUnit.unit_number }} – {{ selectedUnit.unit_type || 'unit' }}</span>
                </div>
              </div>
            </div>

            <!-- Renter -->
            <div v-if="selectedRenter" class="rounded-xl border border-zinc-200 bg-white overflow-hidden">
              <div class="flex items-center gap-3 px-5 py-3.5 bg-zinc-50 border-b border-zinc-200">
                <User class="w-5 h-5 text-zinc-600" />
                <h3 class="text-sm font-semibold text-zinc-900 uppercase tracking-wide">
                  {{ t('leases.form.renter', 'Renter') }}
                </h3>
              </div>
              <div class="px-5 py-4">
                <p class="font-medium text-zinc-900">{{ selectedRenter.first_name }} {{ selectedRenter.last_name }}</p>
                <p v-if="selectedRenter.email" class="text-sm text-zinc-500 mt-0.5">{{ selectedRenter.email }}</p>
              </div>
            </div>

            <!-- Financial Details -->
            <div class="rounded-xl border border-zinc-200 bg-white overflow-hidden">
              <div class="flex items-center gap-3 px-5 py-3.5 bg-zinc-50 border-b border-zinc-200">
                <CreditCard class="w-5 h-5 text-zinc-600" />
                <h3 class="text-sm font-semibold text-zinc-900 uppercase tracking-wide">
                  {{ t('leases.create.reviewFinancial', 'Financial Details') }}
                </h3>
              </div>
              <div class="px-5 py-4 space-y-4">
                <div class="grid grid-cols-2 gap-4">
                  <div>
                    <p class="text-xs font-medium text-zinc-500 uppercase tracking-wide">{{ t('leases.form.monthlyRent', 'Monthly Rent') }}</p>
                    <p class="text-lg font-semibold text-zinc-900 mt-1">{{ Number(formData.monthly_rent).toString().replace(/\B(?=(\d{3})+(?!\d))/g, ' ') }} {{ formData.currency }}</p>
                  </div>
                  <div>
                    <p class="text-xs font-medium text-zinc-500 uppercase tracking-wide">{{ t('leases.form.securityDeposit', 'Security Deposit') }}</p>
                    <p class="text-lg font-semibold text-zinc-900 mt-1">{{ formData.security_deposit ? `${Number(formData.security_deposit).toString().replace(/\B(?=(\d{3})+(?!\d))/g, ' ')} ${formData.currency}` : '—' }}</p>
                  </div>
                </div>
                <!-- Recurring charges summary on review (only when present) -->
                <div v-if="buildRecurringFeesPayload().length > 0" class="border-t border-zinc-100 pt-4">
                  <p class="text-xs font-medium text-zinc-500 uppercase tracking-wide mb-2">
                    {{ t('leases.form.recurringChargesTitle', 'Recurring monthly charges') }}
                  </p>
                  <ul class="space-y-1.5">
                    <li
                      v-for="(fee, idx) in buildRecurringFeesPayload()"
                      :key="idx"
                      class="flex items-center justify-between text-sm"
                    >
                      <span class="text-zinc-700">{{ fee.name }}</span>
                      <span class="font-medium text-zinc-900 tabular-nums">
                        {{ fee.amount.amount.toString().replace(/\B(?=(\d{3})+(?!\d))/g, ' ') }} {{ fee.amount.currency }}
                      </span>
                    </li>
                  </ul>
                </div>
              </div>
            </div>

            <!-- Lease Period -->
            <div class="rounded-xl border border-zinc-200 bg-white overflow-hidden">
              <div class="flex items-center gap-3 px-5 py-3.5 bg-zinc-50 border-b border-zinc-200">
                <Calendar class="w-5 h-5 text-zinc-600" />
                <h3 class="text-sm font-semibold text-zinc-900 uppercase tracking-wide">
                  {{ t('leases.create.reviewPeriod', 'Lease Period') }}
                </h3>
              </div>
              <div class="px-5 py-4">
                <div class="grid grid-cols-2 gap-4">
                  <div>
                    <p class="text-xs font-medium text-zinc-500 uppercase tracking-wide">{{ t('leases.form.startDate', 'Start Date') }}</p>
                    <p class="text-sm font-medium text-zinc-900 mt-1">{{ formData.start_date }}</p>
                  </div>
                  <div>
                    <p class="text-xs font-medium text-zinc-500 uppercase tracking-wide">{{ t('leases.form.endDate', 'End Date') }}</p>
                    <p class="text-sm font-medium text-zinc-900 mt-1">{{ formData.end_date }}</p>
                  </div>
                </div>
              </div>
            </div>

            <!-- Payment Terms (only if any set) -->
            <div v-if="formData.lease_terms.payment_day || formData.lease_terms.grace_period_days || formData.lease_terms.late_fee_percentage || formData.lease_terms.renewal_notice_period || formData.lease_terms.auto_renewal !== undefined" class="rounded-xl border border-zinc-200 bg-white overflow-hidden">
              <div class="flex items-center gap-3 px-5 py-3.5 bg-zinc-50 border-b border-zinc-200">
                <ClipboardList class="w-5 h-5 text-zinc-600" />
                <h3 class="text-sm font-semibold text-zinc-900 uppercase tracking-wide">
                  {{ t('leases.create.steps.paymentTerms', 'Payment Terms') }}
                </h3>
              </div>
              <div class="px-5 py-4">
                <dl class="grid grid-cols-2 gap-x-4 gap-y-3 text-sm">
                  <div v-if="formData.lease_terms.payment_day">
                    <dt class="text-zinc-500">{{ t('leases.form.paymentDay', 'Payment day') }}</dt>
                    <dd class="font-medium text-zinc-900">{{ formData.lease_terms.payment_day }}</dd>
                  </div>
                  <div v-if="formData.lease_terms.grace_period_days">
                    <dt class="text-zinc-500">{{ t('leases.form.gracePeriod', 'Grace period') }}</dt>
                    <dd class="font-medium text-zinc-900">{{ formData.lease_terms.grace_period_days }} {{ t('common.labels.days', 'days') }}</dd>
                  </div>
                  <div v-if="formData.lease_terms.late_fee_percentage">
                    <dt class="text-zinc-500">{{ t('leases.form.lateFee', 'Late fee') }}</dt>
                    <dd class="font-medium text-zinc-900">{{ formData.lease_terms.late_fee_percentage / 100 }}%</dd>
                  </div>
                  <div v-if="formData.lease_terms.renewal_notice_period">
                    <dt class="text-zinc-500">{{ t('leases.form.noticePeriodDays', 'Notice period') }}</dt>
                    <dd class="font-medium text-zinc-900">{{ formData.lease_terms.renewal_notice_period }} {{ t('common.labels.days', 'days') }}</dd>
                  </div>
                  <div v-if="formData.lease_terms.auto_renewal !== undefined">
                    <dt class="text-zinc-500">{{ t('leases.form.autoRenewal', 'Auto-renewal') }}</dt>
                    <dd class="font-medium text-zinc-900">{{ formData.lease_terms.auto_renewal ? t('common.labels.yes', 'Yes') : t('common.labels.no', 'No') }}</dd>
                  </div>
                </dl>
              </div>
            </div>

            <!-- Occupancy & Options (only if any set) -->
            <div v-if="formData.lease_terms.max_occupants > 1 || formData.lease_terms.pets_allowed !== undefined || formData.lease_terms.utilities_included.length > 0 || formData.lease_terms.tenant_responsibilities" class="rounded-xl border border-zinc-200 bg-white overflow-hidden">
              <div class="flex items-center gap-3 px-5 py-3.5 bg-zinc-50 border-b border-zinc-200">
                <Users class="w-5 h-5 text-zinc-600" />
                <h3 class="text-sm font-semibold text-zinc-900 uppercase tracking-wide">
                  {{ t('leases.create.steps.occupancyAndOptions', 'Occupancy & Options') }}
                </h3>
              </div>
              <div class="px-5 py-4 space-y-4">
                <dl class="grid grid-cols-2 gap-x-4 gap-y-3 text-sm">
                  <div v-if="formData.lease_terms.max_occupants > 1">
                    <dt class="text-zinc-500">{{ t('leases.form.maxOccupants', 'Max occupants') }}</dt>
                    <dd class="font-medium text-zinc-900">{{ formData.lease_terms.max_occupants }}</dd>
                  </div>
                  <div v-if="formData.lease_terms.pets_allowed !== undefined">
                    <dt class="text-zinc-500 flex items-center gap-1.5">
                      <PawPrint class="w-3.5 h-3.5" />
                      {{ t('leases.form.petsAllowed', 'Pets allowed') }}
                    </dt>
                    <dd class="font-medium text-zinc-900">{{ formData.lease_terms.pets_allowed ? t('common.labels.yes', 'Yes') : t('common.labels.no', 'No') }}</dd>
                  </div>
                </dl>
                <div v-if="formData.lease_terms.utilities_included.length > 0">
                  <p class="text-sm text-zinc-500 mb-2">{{ t('leases.form.utilitiesIncluded', 'Utilities included') }}</p>
                  <div class="flex flex-wrap gap-2">
                    <span
                      v-for="util in formData.lease_terms.utilities_included"
                      :key="util"
                      class="inline-flex items-center gap-1.5 px-3 py-1 rounded-full bg-zinc-100 text-sm font-medium text-zinc-700"
                    >
                      <component :is="utilityOptions.find(u => u.value === util)?.icon" v-if="utilityOptions.find(u => u.value === util)" class="w-3.5 h-3.5" />
                      {{ t(`leases.form.${util}`, util) }}
                    </span>
                  </div>
                </div>
                <div v-if="formData.lease_terms.tenant_responsibilities">
                  <p class="text-sm text-zinc-500 mb-1">
                    <Wrench class="w-3.5 h-3.5 inline mr-1" />
                    {{ t('leases.form.maintenanceResponsibilities', 'Maintenance responsibilities') }}
                  </p>
                  <p class="text-sm font-medium text-zinc-900">{{ formData.lease_terms.tenant_responsibilities }}</p>
                </div>
              </div>
            </div>
          </div>

        </div>
      </Transition>
    </div>

    <FormFixedFooter
      :left-label="t('common.buttons.back')"
      :show-left="currentStep > 1"
      :right-label="
        isSubmitting
          ? t('common.buttons.creating', 'Creating...')
          : currentStep === totalSteps
            ? t('leases.create.complete', 'Create Lease')
            : t('common.buttons.next')
      "
      :right-loading="isSubmitting"
      :right-disabled="isSubmitting || (!canProceedToNext && currentStep !== totalSteps)"
      :progress="{ totalSteps, currentStep, stepLabels }"
      progress-variant="center"
      padding="wide"
      @left-click="previousStep"
      @right-click="currentStep === totalSteps ? handleComplete() : nextStep()"
    />

    <!-- Success modal -->
    <Transition name="bounce">
      <div
        v-if="showSuccess"
        class="fixed inset-0 z-50 flex items-center justify-center bg-zinc-900/60 backdrop-blur-sm p-4"
      >
        <div
          class="bg-white rounded-lg shadow-2xl p-8 max-w-md w-full text-center relative overflow-hidden border border-zinc-200"
        >
          <div class="relative w-20 h-20 rounded-lg bg-zinc-900 flex items-center justify-center mx-auto mb-6 shadow-lg">
            <CheckCircle2 class="w-10 h-10 text-white" />
          </div>
          <h3 class="relative text-2xl font-bold text-zinc-900 mb-2 tracking-tight">
            {{ t('leases.create.success.title', 'Lease Created Successfully!') }}
          </h3>
          <p class="relative text-zinc-500 mb-8">
            {{ t('leases.create.success.description', 'Your lease agreement has been created and is ready for review.') }}
          </p>
          <div class="relative space-y-3">
            <button
              v-if="createdLeaseId"
              @click="router.push(`/lease-management/${createdLeaseId}`)"
              class="w-full px-6 py-3.5 bg-zinc-900 text-white rounded-lg font-semibold hover:bg-zinc-800 transition-colors shadow-sm"
            >
              {{ t('leases.create.success.viewLease', 'View Lease') }}
            </button>
            <button
              @click="router.push('/lease-management')"
              class="w-full px-6 py-3 bg-white border border-zinc-300 text-zinc-700 rounded-lg font-medium hover:bg-zinc-50 transition-colors"
            >
              {{ t('leases.create.success.goToLeases', 'Go to Leases List') }}
            </button>
            <button
              @click="router.push('/lease-management/create')"
              class="w-full px-6 py-3 bg-white border border-zinc-300 text-zinc-700 rounded-lg font-medium hover:bg-zinc-50 transition-colors"
            >
              {{ t('leases.create.success.createAnother', 'Create Another Lease') }}
            </button>
          </div>
        </div>
      </div>
    </Transition>
  </div>
</template>

<style scoped>
.slide-fade-enter-active,
.slide-fade-leave-active {
  transition: all 0.3s ease;
}

.slide-fade-enter-from {
  opacity: 0;
  transform: translateX(20px);
}

.slide-fade-leave-to {
  opacity: 0;
  transform: translateX(-20px);
}

.bounce-enter-active {
  animation: bounce-in 0.5s;
}

.bounce-leave-active {
  animation: bounce-in 0.5s reverse;
}

@keyframes bounce-in {
  0% {
    transform: scale(0);
  }
  50% {
    transform: scale(1.05);
  }
  100% {
    transform: scale(1);
  }
}
</style>
