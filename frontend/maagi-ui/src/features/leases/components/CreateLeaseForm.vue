<template>
  <div
    class="overflow-hidden rounded-xl border border-gray-200 bg-white shadow-sm"
    data-testid="create-lease-form"
  >
    <!-- Header -->
    <header class="flex items-start gap-4 px-6 pb-1 pt-5">
      <span class="rounded-xl bg-blue-50 p-3 text-blue-600"><FormIcon name="document" size="h-7 w-7" /></span>
      <div class="min-w-0">
        <h1 class="text-[22px] font-bold leading-tight text-slate-900" data-testid="form-title">
          {{ t('leases.createForm.title.create', { type: t(`leases.createForm.${form.type}`) }) }}
        </h1>
        <p class="mt-1 text-[13px] text-slate-600">
          {{ isProspect ? t('leases.createForm.subtitle.prospect') : t('leases.createForm.subtitle.direct') }}
        </p>
      </div>
      <button
        type="button"
        class="ml-auto rounded-md p-1.5 text-lg text-slate-500 hover:bg-slate-100 hover:text-slate-800 focus:outline-none focus-visible:ring-2 focus-visible:ring-blue-500"
        :aria-label="t('common.cancel')"
        @click="emit('cancel')"
      >
        <span aria-hidden="true">&#10005;</span>
      </button>
    </header>

    <CreateLeaseStepper :steps="steps" />

    <!-- Proforma lock / returned banner (prospect flow) -->
    <div
      v-if="lockBanner"
      class="flex items-start gap-2 border-y px-5 py-2.5 text-xs"
      :class="
        lockBanner.tone === 'good'
          ? 'border-green-200 bg-green-50 text-green-800'
          : lockBanner.tone === 'warn'
            ? 'border-amber-200 bg-amber-50 text-amber-800'
            : 'border-blue-200 bg-blue-50 text-blue-800'
      "
      role="status"
      data-testid="lock-banner"
    >
      <span aria-hidden="true">{{ lockBanner.tone === 'good' ? '✓' : '■' }}</span>
      <span>{{ lockBanner.text }}</span>
    </div>

    <div class="grid gap-4 bg-slate-50/40 px-6 pb-5 pt-2 lg:grid-cols-[minmax(0,1fr)_26rem]">
      <!-- ── Left: editable terms (locked while the proforma is sent / agreed) ── -->
      <fieldset
        :disabled="isProspect && proforma.locked.value"
        class="m-0 min-w-0 space-y-3 border-0 p-0"
        data-testid="terms-fieldset"
      >
        <PartiesSection
          v-model:property-id="propertyId"
          v-model:unit-id="unitId"
          :prospect-name="prospectName"
          :prospect-contact="prospectContact"
          :property-label="propertyLabel"
          :property-address="propertyAddress"
          :unit-options="unitOptions"
          :property-options="propertyOptions"
          :loading-units="loadingUnits"
          :loading-properties="loadingProperties"
          :party-model="partyModel"
          @unit-change="onUnitChange"
          @property-change="onPropertyChange"
          @party-update="onPartyUpdate"
          @party-valid="onPartyValid"
        />

        <LeaseTypeTermsSection />
        <!-- Residential: payment terms right after the lease terms; commercial: payment schedule last. -->
        <PaymentTermsSection v-if="form.type === 'residential'" />
        <FinancialTermsSection
          :deposit-default="defaults.depositMonths"
          :selected-fee-codes="selectedFeeCodes"
        />
        <FeesChargesSection />
        <FormalitiesSection v-if="isProspect" />
        <PaymentTermsSection v-if="form.type === 'commercial'" />
        <AdditionalTermsSection />
      </fieldset>

      <!-- ── Right: sticky proforma preview ───────────────────────────── -->
      <div class="min-w-0">
        <CreateLeaseSummaryPanel
          :mode="mode"
          :currency="currency"
          :rent="Number(form.rent) || 0"
          :lease-type="form.type"
          :start-date="form.startDate"
          :advance-months="form.advanceMonths"
          :grace-days="typeof form.graceDays === 'number' ? form.graceDays : null"
          :service-charges="serviceCharges"
          :recurring-rows="recurringRows"
          :commission-amount="commissionAmount"
          :frequency-label="t(`leases.createForm.frequency.${form.frequency}`)"
          :basis-label="t(`leases.createForm.basis.${form.basis}`)"
          :billed-per-period="billedPerPeriod"
          :timeline="timeline"
          :hint="hint"
          :server-approval="serverApproval"
          :preview="preview"
          :preview-loading="previewLoading"
          :preview-failed="previewFailed"
          :status="panelStatus"
          :validity-days="proforma.validityDays.value"
          :approval-link="prospectId ? { name: 'lease-approval-prospect', params: { prospectId } } : null"
          :doc-number="isProspect ? proforma.docNumber.value : null"
          :valid-until="proforma.validUntil.value"
          :extended-from="proforma.extendedFrom.value"
          :extend-reason="proforma.extendReason.value"
          :snapshot="isProspect ? proforma.snapshot.value : null"
          :versions="isProspect ? proforma.versions.value : []"
          :show-justification="showJustification"
          v-model:justification="proforma.justification.value"
          :justification-error="proforma.justificationError.value"
          :busy="working"
          @extend="onExtend"
          :version="proforma.version.value"
          @withdraw="proforma.withdraw()"
        >
          <template #proforma-actions><slot name="proforma-actions" /></template>
        </CreateLeaseSummaryPanel>
      </div>
    </div>

    <!-- Footer -->
    <footer class="flex flex-wrap items-center gap-3 border-t border-slate-200 px-6 py-4">
      <button
        type="button"
        :class="btnSecondary"
        data-testid="cancel"
        @click="emit('cancel')"
      >
        <span aria-hidden="true">&larr;</span>
        {{ t('leases.createForm.actions.back') }}
      </button>
      <div class="min-w-[10rem] flex-1">
        <p
          v-if="isProspect && errorMessage"
          class="text-xs font-semibold text-red-700"
          role="alert"
          data-testid="proforma-error"
        >
          {{ errorMessage }}
        </p>
      </div>
      <div class="flex flex-wrap gap-2.5">
        <template v-if="isProspect">
          <button
            type="button"
            :disabled="secondaryDisabled"
            :class="btnSecondary"
            data-testid="secondary-action"
            @click="onSecondaryAction"
          >
            <FormIcon :name="proforma.actions.value.secondary.id === 'saveDraft' ? 'save' : 'pencil'" size="h-4 w-4" />
            {{ actionLabel(proforma.actions.value.secondary.id) }}
          </button>
          <template v-if="proforma.actions.value.primary.id === 'send'">
            <button
              type="button"
              :disabled="primaryDisabled"
              :class="btnSecondary"
              :title="footerText"
              data-testid="submit"
              @click="onPrimaryAction"
            >
              <FormIcon name="document" size="h-4 w-4" />
              {{ working ? t('leases.wizard.submitting') : actionLabel('send') }}
            </button>
            <button
              type="button"
              disabled
              :class="btnPrimary"
              :title="t('leases.createForm.actions.continueHint')"
              data-testid="continue-contract"
            >
              {{ t('leases.createForm.actions.continueToContract') }}
              <span aria-hidden="true">&rarr;</span>
            </button>
          </template>
          <button
            v-else
            type="button"
            :disabled="primaryDisabled"
            :class="btnPrimary"
            :title="footerText"
            data-testid="submit"
            @click="onPrimaryAction"
          >
            {{ working ? t('leases.wizard.submitting') : actionLabel(proforma.actions.value.primary.id) }}
            <span aria-hidden="true">&rarr;</span>
          </button>
        </template>
        <button
          v-else
          type="button"
          :disabled="!canSubmit"
          :class="btnPrimary"
          :title="t('leases.createForm.footer.direct')"
          data-testid="submit"
          @click="submit"
        >
          {{ submitting ? t('leases.wizard.submitting') : t('leases.createForm.actions.createDirect') }}
          <span aria-hidden="true">&rarr;</span>
        </button>
      </div>
    </footer>
  </div>
</template>

<script setup lang="ts">
import { titledPartyName } from '@/utils/partyName'
import { normalizePartyCategory } from '@/utils/partyCategory'
import { currencyLabelOf, formatFormMoney } from './createForm/formMoney'
import { computed, nextTick, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import AdditionalTermsSection from './createForm/AdditionalTermsSection.vue'
import CreateLeaseStepper, { type StepperStep } from './createForm/CreateLeaseStepper.vue'
import CreateLeaseSummaryPanel, {
  type ProformaStatus,
} from './createForm/CreateLeaseSummaryPanel.vue'
import FeesChargesSection from './createForm/FeesChargesSection.vue'
import FinancialTermsSection from './createForm/FinancialTermsSection.vue'
import FormIcon from './createForm/FormIcon.vue'
import FormalitiesSection from './createForm/FormalitiesSection.vue'
import LeaseTypeTermsSection from './createForm/LeaseTypeTermsSection.vue'
import PartiesSection from './createForm/PartiesSection.vue'
import PaymentTermsSection from './createForm/PaymentTermsSection.vue'
import { provideCreateLeaseForm } from './createForm/createLeaseFormContext'
import {
  buildCreateLeaseRequest,
  buildPreviewOptions,
  buildTimeline,
  cadenceMonths,
  defaultFormState,
  effectiveRecurrence,
  isLegalizationAllowed,
  newFeeRow,
  resolveEndDate,
  signedAmount,
  activeFees,
  addMonthsIso,
  STAMP_DUTY_CODE,
  type CreateLeaseMode,
  type CreateLeaseFormState,
} from '../composables/createLeaseTerms'
import { resolveCommissionDefault } from '../composables/commissionDefault'
import { deriveLeaseSteps } from '../composables/createLeaseSteps'
import {
  useCreateLeaseApproval,
  serverApprovalChanges,
  type ApprovalDefaults,
} from '../composables/useCreateLeaseApproval'
import {
  buildCatalogFeeRows,
  isCodeOffered,
} from '../composables/feeCatalogRows'
import { useLeaseProformaPreview } from '../composables/useLeaseProformaPreview'
import { draftLeaseToForm } from '../composables/draftLeaseHydration'
import { useProspectProforma, type FooterActionId } from '../composables/useProspectProforma'
import { proformaApi } from '@/services/proformaApi'
import { apiErrorMessage } from '@/utils/apiErrorMessage'
import {
  leaseDefaultsApi,
  type EffectiveFee,
  type PaymentFrequency,
} from '@/services/leaseDefaultsApi'
import { propertyApi } from '@/services/propertyApi'
import { configApi } from '@/services/configApi'
import { prospectApi } from '@/services/prospectApi'
import { commissionRuleApi } from '@/services/commissionRuleApi'
import { fromMinorUnits, getDefaultCurrency } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import type { CreateLeaseRequest, LeaseTerms, RentWithholdingRule } from '@/types/lease'
import { leaseApi } from '@/services/leaseApi'
import type { Property, Unit } from '@/types/property'

const props = withDefaults(
  defineProps<{
    mode: CreateLeaseMode
    prospectId?: string
    propertyId?: string
    unitId?: string
    renterId?: string
    submitting?: boolean
  }>(),
  {
    prospectId: undefined,
    propertyId: undefined,
    unitId: undefined,
    renterId: undefined,
    submitting: false,
  },
)

const emit = defineEmits<{
  /** Direct mode: the lease payload. Prospect mode: emitted from the agreed stage, with no payload
   *  when the prospect has a proforma (the backend finalizes the agreed draft lease as-is). */
  (e: 'submit', payload?: CreateLeaseRequest): void
  (e: 'cancel'): void
}>()

const { t, locale } = useI18n()

const isProspect = computed(() => props.mode === 'prospect')
const currency = getDefaultCurrency()
const currencyLabel = computed(() => currencyLabelOf(currency))

// ── Form state ──────────────────────────────────────────────────────────────
function todayIso(): string {
  const d = new Date()
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`
}

const form = reactive<CreateLeaseFormState>({ ...defaultFormState(), startDate: todayIso() })
const terms = ref<LeaseTerms>({
  duration: 12,
  autoRenewal: false,
  noticePeriod: 30,
  rentIncreaseRate: 0,
  rentIncreaseFrequency: 'annual',
  lateFeeAmount: 0,
  lateFeeGracePeriod: 5,
  utilities: { included: [], tenantResponsible: [] },
  maintenance: { landlordResponsible: [], tenantResponsible: [] },
  pets: { allowed: false, deposit: 0, monthlyFee: 0, restrictions: [] },
  subletting: { allowed: false, requiresApproval: true },
  parkingSpaces: 0,
  storageUnit: false,
})

const rentDirty = ref(false)
const custodyDirty = ref(false)
const commissionDirty = ref(false)
/** The commission lookup finished (so "not set" can be told apart from "still loading"). */
const commissionLoaded = ref(false)

// Defaults the "needs approval" hint compares against.
const defaults = ref<ApprovalDefaults>({
  rent: null,
  depositMonths: 2,
  advanceMonths: 1,
  commission: null,
})
// Tenant's effective fee catalog + selected fee codes + grace days (agency defaults).
const feeCatalog = ref<EffectiveFee[]>([])
const selectedFeeCodes = ref<string[] | null>(null)
const graceDefault = ref<number | null>(null)

// ── Parties / property / unit ───────────────────────────────────────────────
const propertyId = ref(props.propertyId || '')
const unitId = ref(props.unitId || '')
const units = ref<Unit[]>([])
const loadingUnits = ref(false)
const propertyOptions = ref<Property[]>([])
const loadingProperties = ref(false)
const propertyLabel = ref('')
const propertyAddress = ref('')
const prospectName = ref('')
/** Prospect's budget (max, else min) in whole currency units; 0 when unknown. */
const budgetRent = ref(0)
const rentSeededFromBudget = ref(false)
const prospectContact = ref('')

// Direct-mode party (renter picker, reused from the wizard's Parties form).
const partyModel = ref<Partial<CreateLeaseRequest>>({
  renterId: props.renterId || '',
  prospectId: undefined,
  parties: [],
})
const partyValid = ref(false)

// The chosen renter's type (existing or new renter); empty when unknown (prospect flow, no renter yet).
const renterType = ref('')

function onPartyUpdate(value: Partial<CreateLeaseRequest> & Record<string, unknown>) {
  const { _renterName, _renterType, ...rest } = value as Record<string, unknown>
  void _renterName
  renterType.value = typeof _renterType === 'string' ? _renterType : ''
  partyModel.value = rest as Partial<CreateLeaseRequest>
}

// ── Renter withholding at source (country rule) ─────────────────────────────
const withholdingRule = ref<RentWithholdingRule | null>(null)
const withholdingRuleYear = ref(0)
async function loadWithholdingRule(day: string) {
  const year = Number((day || new Date().toISOString()).slice(0, 4))
  if (year === withholdingRuleYear.value) return
  withholdingRuleYear.value = year
  try {
    withholdingRule.value = await leaseApi.getRentWithholdingRule(day || undefined)
  } catch {
    withholdingRule.value = null
  }
}
const withholdingRenterId = computed(() => partyModel.value.renterId || null)

const withholdingAllowed = computed(() => {
  const rule = withholdingRule.value
  if (!rule || !renterType.value) return false
  if (!rule.renter_types.map(normalizePartyCategory).includes(normalizePartyCategory(renterType.value))) return false
  return rule.lease_types.length === 0 || rule.lease_types.includes(form.type)
})
watch(
  () => form.startDate,
  (day) => void loadWithholdingRule(day),
  { immediate: true },
)
// A renter or lease type the rule refuses turns the switch off, so nothing is sent.
watch(withholdingAllowed, (ok) => {
  if (!ok) form.withholds = false
})
function onPartyValid(valid: boolean) {
  partyValid.value = valid
}

const unitOptions = computed(() => {
  const eligible = units.value.filter(
    (u) => u.status === 'available' || (u.status as string) === 'vacant',
  )
  // Keep an explicitly requested unit selectable even when it is no longer listed as available.
  const requested = units.value.find((u) => u.id === unitId.value)
  return requested && !eligible.includes(requested) ? [...eligible, requested] : eligible
})

function listingRentOf(u: Unit | undefined): number {
  if (!u) return 0
  if (u.marketRent?.amount)
    return fromMinorUnits(u.marketRent.amount, u.marketRent.currency || currency)
  return u.rentAmount || 0
}

const selectedUnit = computed(() => units.value.find((u) => u.id === unitId.value))
const listingRent = computed(() => listingRentOf(selectedUnit.value))

async function loadUnits(pid: string) {
  if (!pid) {
    units.value = []
    return
  }
  loadingUnits.value = true
  try {
    units.value = (await propertyApi.getPropertyUnits(pid)) ?? []
  } finally {
    loadingUnits.value = false
  }
  // Prospect flow: pre-select the first eligible unit (by unit number) of the interested property; the
  // agent can change it from the property card. Direct flow: only when there is a single one.
  if (!unitId.value && unitOptions.value.length > 0 && (isProspect.value || unitOptions.value.length === 1)) {
    const sorted = [...unitOptions.value].sort((a, b) =>
      String(a.unitNumber ?? '').localeCompare(String(b.unitNumber ?? ''), undefined, { numeric: true }),
    )
    unitId.value = sorted[0].id
  }
  onUnitChange()
}

function onUnitChange() {
  const listing = listingRent.value
  defaults.value = { ...defaults.value, rent: isProspect.value && listing > 0 ? listing : null }
  // Rent seed: the unit's listing rent, else the prospect's budget (max, then min) like the backend's
  // sample proforma. Only the listing rent is an agency default (a budget seed is not a deviation).
  const seed = listing > 0 ? listing : isProspect.value ? budgetRent.value : 0
  rentSeededFromBudget.value = listing <= 0 && seed > 0
  if (!rentDirty.value && seed > 0) form.rent = seed
  void loadCommissionDefault()
}

async function onPropertyChange() {
  unitId.value = ''
  units.value = []
  await loadUnits(propertyId.value)
}

async function loadProspectContext() {
  if (!props.prospectId) return
  try {
    const prospect = await prospectApi.getProspect(props.prospectId)
    prospectName.value = titledPartyName(prospect, t) || prospect.email
    prospectContact.value = [prospect.email, prospect.phone_number].filter(Boolean).join(' · ')
    const budget = prospect.budget_range?.max?.amount ? prospect.budget_range.max : prospect.budget_range?.min
    budgetRent.value = budget?.amount ? fromMinorUnits(budget.amount, budget.currency || currency) : 0
    if (!propertyId.value) propertyId.value = prospect.interested_properties?.[0] || ''
  } catch (error) {
    console.error('Failed to load prospect:', error)
  }
  if (!propertyId.value) return
  // Fetch the interested property BY ID: it can be outside any picker's filtered list.
  try {
    const property = await propertyApi.getProperty(propertyId.value)
    propertyLabel.value = property.title || (property as unknown as { name?: string }).name || ''
    propertyAddress.value = [property.address, property.city].filter(Boolean).join(', ')
  } catch (error) {
    console.error('Failed to load property:', error)
  }
  await loadUnits(propertyId.value)
}

async function loadPropertyOptions() {
  loadingProperties.value = true
  try {
    // Same filters as the wizard's picker: only properties that can actually take a lease.
    const filters = { limit: 200, has_active_engagement: 'rental', has_available_unit: true }
    const res = await propertyApi.getProperties(
      filters as Parameters<typeof propertyApi.getProperties>[0],
    )
    propertyOptions.value = res.properties ?? []
  } catch (error) {
    console.error('Failed to load properties:', error)
  } finally {
    loadingProperties.value = false
  }
  // A pre-selected property can be outside the filtered list: fetch it by id so the select shows it.
  if (propertyId.value && !propertyOptions.value.some((p) => p.id === propertyId.value)) {
    try {
      propertyOptions.value = [
        ...propertyOptions.value,
        await propertyApi.getProperty(propertyId.value),
      ]
    } catch (error) {
      console.error('Failed to load property:', error)
    }
  }
  if (propertyId.value) await loadUnits(propertyId.value)
}

// ── Agency defaults ─────────────────────────────────────────────────────────
/** Who holds a new lease's deposit by default (agency setting, else the country's). */
const agencyCustodyDefault = ref<'held_by_agency' | 'held_by_owner'>('held_by_agency')

async function loadDepositCustodyDefault() {
  try {
    const eff = await configApi.getEffective()
    const v = eff.knobs.find((k) => k.key === 'leasing.deposit_custody_default')?.value
    if (v === 'held_by_owner' || v === 'held_by_agency') agencyCustodyDefault.value = v
  } catch {
    // Keep the agency-held default; the server applies the configured one anyway.
  }
}

async function loadAgencyDefaults() {
  await loadDepositCustodyDefault()
  if (!custodyDirty.value && form.depositMonths > 0) form.depositCustody = agencyCustodyDefault.value
  try {
    const eff = await leaseDefaultsApi.getFinancialEffective()
    const fp = eff.firstPayment.effective
    const pp = eff.paymentProfile.effective
    if (typeof pp.frequency === 'string' && pp.frequency)
      form.frequency = pp.frequency as PaymentFrequency
    if (pp.basis === 'advance' || pp.basis === 'arrears') form.basis = pp.basis
    if (typeof pp.due_day === 'number' && pp.due_day > 0) form.dueDay = Math.min(28, pp.due_day)
    if (typeof pp.grace_days === 'number') {
      graceDefault.value = pp.grace_days
      form.graceDays = pp.grace_days
    }
    feeCatalog.value = eff.feeCatalog ?? []
    selectedFeeCodes.value = Array.isArray(fp.fee_codes)
      ? (fp.fee_codes as unknown[]).filter((c): c is string => typeof c === 'string')
      : null
    const deposit = typeof fp.deposit_months === 'number' ? fp.deposit_months : 2
    // A blank prepaid value means "one cadence period"; an explicit 0 means waived by default.
    const advance =
      typeof fp.prepaid_rent_months === 'number'
        ? fp.prepaid_rent_months
        : cadenceMonths(form.frequency)
    form.depositMonths = deposit
    form.advanceMonths = advance
    defaults.value = { ...defaults.value, depositMonths: deposit, advanceMonths: advance }
  } catch (error) {
    console.error('Failed to load agency defaults:', error)
  }
}

/** Authored rule first, then the active rental engagement's commission (what billing posts with). */
async function loadCommissionDefault() {
  if (!propertyId.value) return
  const resolved = await resolveCommissionDefault({
    propertyId: propertyId.value,
    unitId: unitId.value || undefined,
    currency,
  })
  commissionLoaded.value = true
  defaults.value = {
    ...defaults.value,
    commission: resolved ? { type: resolved.type, value: resolved.value } : null,
  }
  if (resolved && !commissionDirty.value) {
    form.commissionType = resolved.type
    form.commissionValue = resolved.value
  }
}

function onCommissionEdit() {
  commissionDirty.value = true
}
const commissionUnset = computed(
  () => commissionLoaded.value && !defaults.value.commission && !(Number(form.commissionValue) > 0),
)

// ── Derived ─────────────────────────────────────────────────────────────────
const legalizationAllowed = computed(() => isLegalizationAllowed(form.type, Number(form.rent) || 0))
const endDate = computed(() => resolveEndDate(form))
const endDateInvalid = computed(
  () =>
    form.durationChoice === 'custom' &&
    (!form.customEndDate || form.customEndDate <= form.startDate),
)

function formatIso(iso: string): string {
  return formatCalendarDate(`${iso}T00:00:00Z`, { locale: String(locale.value) })
}
function money(amount: number): string {
  return formatFormMoney(amount, String(locale.value), currency)
}

const recurringRows = computed(() =>
  activeFees(form.fees)
    .filter((f) => effectiveRecurrence(f, props.mode) === 'recurring')
    .map((f) => ({
      key: f.id,
      label:
        f.label.trim() ||
        (f.kind === 'discount'
          ? t('leases.createForm.fees.discount')
          : t('leases.createForm.fees.fee')),
      amount: signedAmount(f),
    })),
)
const recurringTotal = computed(() => recurringRows.value.reduce((s, r) => s + r.amount, 0))
const serviceCharges = computed(() => Math.max(0, Number(form.chargesPerMonth) || 0))
const billedPerPeriod = computed(
  () =>
    ((Number(form.rent) || 0) + serviceCharges.value + recurringTotal.value) *
    cadenceMonths(form.frequency),
)
const commissionAmount = computed<number | null>(() => {
  if (!(form.commissionValue > 0)) return null
  return form.commissionType === 'percent'
    ? Math.round(((Number(form.rent) || 0) * form.commissionValue) / 100)
    : form.commissionValue
})
const timeline = computed(() =>
  buildTimeline(props.mode, form.startDate, form.advanceMonths, form.frequency, form.basis),
)

const approvalTerms = computed(() => ({
  rent: Number(form.rent) || 0,
  depositMonths: form.depositMonths,
  advanceMonths: form.advanceMonths,
  commissionType: form.commissionType,
  commissionValue: Number(form.commissionValue) || 0,
  fees: form.fees,
  feeOverrides: form.feeOverrides,
}))
const { hint } = useCreateLeaseApproval(
  approvalTerms,
  defaults,
  computed(() => props.mode),
)

// ── Request / dirty tracking ────────────────────────────────────────────────
const savedFingerprint = ref<string | null>(null)

function buildRequest(): CreateLeaseRequest {
  const party = isProspect.value
    ? { prospectId: props.prospectId }
    : {
        renterId: partyModel.value.renterId,
        newRenter: partyModel.value.newRenter,
        prospectId: partyModel.value.prospectId,
        parties: partyModel.value.parties,
      }
  return buildCreateLeaseRequest({
    state: form,
    mode: props.mode,
    propertyId: propertyId.value,
    unitId: unitId.value,
    party,
    terms: terms.value,
    defaultCommission: defaults.value.commission,
    defaultGraceDays: graceDefault.value,
    labels: {
      fee: t('leases.createForm.fees.fee'),
      discount: t('leases.createForm.fees.discount'),
    },
  })
}
const fingerprint = computed(() => (isProspect.value ? JSON.stringify(buildRequest()) : ''))
const dirty = computed(() => savedFingerprint.value !== fingerprint.value)

// ── Server approval evaluation (saved draft lease, unchanged since the last save) ──
const serverApproval = computed(() =>
  isProspect.value && proforma.leaseId.value && !dirty.value ? proforma.approval.value : null,
)
const approvalNeeded = computed(() =>
  serverApproval.value ? serverApproval.value.required : hint.value.required,
)
const serverChanges = computed(() =>
  serverApproval.value ? serverApprovalChanges(serverApproval.value.diff) : null,
)
const badges = computed(() => {
  const sc = serverChanges.value
  return sc
    ? {
        rent: sc.rent,
        deposit: sc.deposit,
        advance: sc.advance,
        commission: sc.commission,
        customFees: sc.customFees,
      }
    : { ...hint.value.changed, customFees: activeFees(form.fees).length > 0 }
})
function feeNeedsApproval(code: string): boolean {
  return serverChanges.value
    ? serverChanges.value.feeCodes.includes(code)
    : hint.value.feeOverrideCodes.includes(code)
}

// ── Proforma lifecycle (prospect flow) ──────────────────────────────────────
const proforma = useProspectProforma(() => props.prospectId, approvalNeeded)

// Live proforma (prospect flow only)
const previewOptions = computed(() => {
  if (!isProspect.value) return null
  // A locked version shows its issued snapshot instead of a live preview.
  if (proforma.snapshot.value) return null
  const sample = buildPreviewOptions(form, currency, {
    fee: t('leases.createForm.fees.fee'),
    discount: t('leases.createForm.fees.discount'),
  })
  // Saved and unchanged: the backend previews the draft lease from its own terms.
  const saved = proforma.leaseId.value
  return saved && !dirty.value ? { ...sample, leaseId: saved } : sample
})
const {
  preview,
  loading: previewLoading,
  failed: previewFailed,
} = useLeaseProformaPreview(previewOptions)

// ── Fee catalog rows / stamp price (driven by the tenant's catalog and the preview rules) ──
const catalogRows = computed(() =>
  buildCatalogFeeRows({
    catalog: feeCatalog.value,
    selectedCodes: selectedFeeCodes.value,
    rules: preview.value?.feeRules,
    locale: String(locale.value),
    currency,
  }),
)
const stampUnitPrice = computed<number | null>(() => {
  const rule = preview.value?.feeRules?.find((r) => r.code === STAMP_DUTY_CODE)
  const raw = rule?.amount ?? feeCatalog.value.find((f) => f.code === STAMP_DUTY_CODE)?.defaultAmount
  const n = Number(raw)
  return raw != null && raw !== '' && Number.isFinite(n) ? fromMinorUnits(n, currency) : null
})

// ── Stepper ─────────────────────────────────────────────────────────────────
const partiesDone = computed(() =>
  isProspect.value
    ? !!props.prospectId && !!propertyId.value && !!unitId.value
    : partyValid.value && !!propertyId.value && !!unitId.value,
)
const termsDone = computed(
  () => !!form.startDate && !!endDate.value && endDate.value > form.startDate,
)
const steps = computed<StepperStep[]>(() =>
  deriveLeaseSteps({
    mode: props.mode,
    partiesDone: partiesDone.value,
    termsDone: termsDone.value,
    flow: proforma.stepStates.value,
  }).map((s) => ({
    key: s.key,
    state: s.state,
    label: t(
      s.key === 'financials' && !isProspect.value
        ? 'leases.createForm.steps.financialsDirect'
        : `leases.createForm.steps.${s.key}`,
    ),
  })),
)

// ── Rules / watchers ────────────────────────────────────────────────────────
watch([() => form.type, () => form.rent], () => {
  if (form.track === 'legalisation' && !legalizationAllowed.value) form.track = 'enregistrement'
})
watch(
  () => form.depositMonths,
  (months) => {
    if (!custodyDirty.value) {
      form.depositCustody = months > 0 ? agencyCustodyDefault.value : 'no_deposit_required'
    }
  },
)
watch(
  () => form.startDate,
  (start) => {
    // Keep a custom end date after the start when the start moves later.
    if (form.durationChoice === 'custom' && form.customEndDate <= start) {
      form.customEndDate = addMonthsIso(start, 12)
    }
  },
)
watch(
  () => form.durationChoice,
  (choice) => {
    if (choice === 'custom' && !form.customEndDate)
      form.customEndDate = addMonthsIso(form.startDate, 12)
  },
)

function addFee() {
  form.fees.push(newFeeRow(props.mode))
}
function removeFee(index: number) {
  form.fees.splice(index, 1)
}

provideCreateLeaseForm({
  form,
  mode: computed(() => props.mode),
  isProspect,
  currency,
  currencyLabel: currencyLabel.value,
  money,
  formatIso,
  endDate,
  endDateInvalid,
  listingRent,
  rentSeededFromBudget,
  badges,
  feeNeedsApproval,
  catalogRows,
  isOffered: (code: string) => isCodeOffered(code, selectedFeeCodes.value),
  stampUnitPrice,
  graceDefault,
  commissionUnset,
  legalizationAllowed,
  terms,
  onRentInput: () => {
    rentDirty.value = true
  },
  onCommissionEdit,
  onCustodyEdit: () => {
    custodyDirty.value = true
  },
  addFee,
  removeFee,
  withholdingRule,
  withholdingAllowed,
  withholdingRenterId,
})

// ── Submit ──────────────────────────────────────────────────────────────────
const canSubmit = computed(() => {
  if (props.submitting) return false
  if (!propertyId.value || !unitId.value) return false
  if (!form.startDate || !(Number(form.rent) > 0)) return false
  if (!endDate.value || endDate.value <= form.startDate) return false
  if (isProspect.value) return !!props.prospectId
  return partyValid.value
})

// Direct mode: one-shot create.
function submit() {
  if (!canSubmit.value) return
  emit('submit', buildRequest())
}

// Prospect mode: proforma lifecycle actions.
const PANEL_STATUS: Record<string, ProformaStatus> = {
  draft: 'draft',
  issued: 'issued',
  pending: 'pending',
  agreed: 'agreed',
}
const panelStatus = computed<ProformaStatus>(() => PANEL_STATUS[proforma.stage.value] ?? 'draft')
const working = computed(() => proforma.busy.value || props.submitting)
const showJustification = computed(
  () => isProspect.value && proforma.stage.value === 'issued' && approvalNeeded.value,
)
const primaryDisabled = computed(() => {
  if (working.value || proforma.actions.value.primary.disabled) return true
  return proforma.stage.value === 'draft' && !canSubmit.value
})
const secondaryDisabled = computed(() => {
  if (working.value) return true
  return proforma.stage.value === 'draft' && !canSubmit.value
})
const errorMessage = computed(() =>
  proforma.error.value
    ? apiErrorMessage(proforma.error.value, t, 'leases.createForm.proforma.errors.generic')
    : '',
)
const btnSecondary =
  'inline-flex h-10 items-center gap-2 rounded-lg border border-slate-300 bg-white px-4 text-[14px] font-semibold text-slate-800 shadow-sm hover:bg-slate-50 focus:outline-none focus-visible:ring-2 focus-visible:ring-blue-500 disabled:cursor-not-allowed disabled:opacity-50'
const btnPrimary =
  'inline-flex h-10 items-center gap-2 rounded-lg bg-blue-600 px-5 text-[14px] font-semibold text-white shadow-sm hover:bg-blue-700 focus:outline-none focus-visible:ring-2 focus-visible:ring-blue-500 focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50'
const footerText = computed(() =>
  t(`leases.createForm.proforma.footer.${proforma.stage.value}`, { v: proforma.version.value }),
)
const lockBanner = computed<{ tone: 'info' | 'warn' | 'good'; text: string } | null>(() => {
  if (!isProspect.value) return null
  const v = proforma.version.value
  switch (proforma.stage.value) {
    case 'issued':
      return { tone: 'info', text: t('leases.createForm.proforma.lock.issued', { v, n: v + 1 }) }
    case 'pending':
      return { tone: 'warn', text: t('leases.createForm.proforma.lock.pending', { v }) }
    case 'agreed':
      return { tone: 'good', text: t('leases.createForm.proforma.lock.agreed', { v }) }
    default: {
      const returned = proforma.returnedNote.value
      const closed = proforma.closedNote.value
      if (!returned && closed) {
        return {
          tone: 'warn',
          text: t(`leases.createForm.proforma.lock.${closed.status}`, {
            p: closed.version,
            v,
            date: closed.at ? formatIso(closed.at.slice(0, 10)) : '',
          }),
        }
      }
      return returned
        ? {
            tone: 'warn',
            text: t('leases.createForm.proforma.lock.returned', {
              p: returned.version,
              v,
              reason: returned.note,
            }),
          }
        : null
    }
  }
})

function actionLabel(id: FooterActionId): string {
  return t(`leases.createForm.proforma.actions.${id}`, { v: proforma.version.value })
}

function markSaved(fp: string) {
  savedFingerprint.value = fp
}

async function sendProforma() {
  if (!canSubmit.value) return
  const request = buildRequest()
  if (await proforma.saveAndSend(request, dirty.value)) markSaved(JSON.stringify(request))
}
async function saveDraftTerms() {
  if (!canSubmit.value) return
  const request = buildRequest()
  if (await proforma.saveDraft(request)) markSaved(JSON.stringify(request))
}
async function acceptProforma() {
  await proforma.accept()
}
async function reviseProforma() {
  await proforma.revise()
}
function createLeaseFromProforma() {
  emit('submit', proforma.leasePayloadForCreate(buildRequest))
}
async function onExtend(payload: { date: string; reason: string }) {
  await proforma.extend(payload.date, payload.reason)
}

function onPrimaryAction() {
  switch (proforma.actions.value.primary.id) {
    case 'send':
      return void sendProforma()
    case 'accept':
    case 'sendForApproval':
      return void acceptProforma()
    case 'create':
      return createLeaseFromProforma()
    default:
      return
  }
}
function onSecondaryAction() {
  switch (proforma.actions.value.secondary.id) {
    case 'saveDraft':
      return void saveDraftTerms()
    case 'revise':
    case 'withdrawRevise':
      return void reviseProforma()
    default:
      return
  }
}

// A commission override saved on the draft lease is a lease-scope commission rule (not on the lease
// payload): resolve the chain including the lease and apply it only when the winning rule is the lease's.
async function restoreLeaseCommission(leaseId: string) {
  try {
    const rule = await commissionRuleApi.effective({
      leaseId,
      propertyId: propertyId.value || undefined,
      unitId: unitId.value || undefined,
      kind: 'management',
    })
    if (!rule || rule.scope !== 'lease') return
    if (rule.calcType === 'fixed') {
      form.commissionType = 'fixed'
      form.commissionValue = fromMinorUnits(rule.amount?.amount ?? 0, rule.amount?.currency || currency)
    } else {
      form.commissionType = 'percent'
      form.commissionValue = rule.ratePercent ?? 0
    }
  } catch (error) {
    console.error('Failed to restore the lease commission override:', error)
  }
}

// Continue where the agent left off: hydrate the form from the saved draft lease.
async function hydrateFromDraft() {
  const leaseId = proforma.leaseId.value
  if (!leaseId) return
  try {
    const hydrated = draftLeaseToForm(await proformaApi.getDraftLease(leaseId), currency)
    rentDirty.value = true
    custodyDirty.value = true
    commissionDirty.value = true
    if (hydrated.propertyId && hydrated.propertyId !== propertyId.value) {
      propertyId.value = hydrated.propertyId
      await loadUnits(hydrated.propertyId)
    }
    if (hydrated.unitId) unitId.value = hydrated.unitId
    Object.assign(form, hydrated.form)
    await restoreLeaseCommission(leaseId)
    terms.value = {
      ...terms.value,
      ...hydrated.terms,
      pets: { ...terms.value.pets, allowed: hydrated.petsAllowed ?? terms.value.pets.allowed },
      subletting: {
        ...terms.value.subletting,
        allowed: hydrated.subletAllowed ?? terms.value.subletting.allowed,
      },
    }
    onUnitChange()
    await nextTick()
    markSaved(fingerprint.value)
  } catch (error) {
    console.error('Failed to load the saved draft lease:', error)
  }
}

onMounted(async () => {
  const tasks: Promise<unknown>[] = [loadAgencyDefaults()]
  tasks.push(isProspect.value ? loadProspectContext() : loadPropertyOptions())
  await Promise.all(tasks)
  if (isProspect.value && props.prospectId) {
    await proforma.load()
    await hydrateFromDraft()
  }
})
</script>
