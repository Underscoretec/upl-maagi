<script setup lang="ts">
/**
 * VendorCreatePage — record a new vendor/supplier.
 *
 * Styling convention: raw HTML + design-system tokens, matching
 * ExpenseCreatePage.vue / ExpensesListPage.vue / VendorsListPage.vue.
 *
 * Backend enforces authz on POST /api/v1/vendors; UI does not gate visibility.
 * NOTE: `contractor` is intentionally absent from the VendorKind options —
 * contractors are managed via the maintenance module and `POST /vendors`
 * rejects `vendor_kind: 'contractor'`.
 */
import { ref, computed } from 'vue'
import { useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { Briefcase, Loader2, AlertCircle, ArrowLeft } from 'lucide-vue-next'

import PageHeader from '@/components/ui/PageHeader.vue'
import { vendorApi } from '@/services/vendorApi'
import { useExpensePermissions } from '@/composables/useExpensePermissions'
import { toast } from '@/utils/toast'
import { friendlyApiError } from '@/utils/apiErrors'
import { useApiError } from '@/composables/useApiError'
import type { CreateVendorRequest, VendorKind } from '@/types/vendor'

const router = useRouter()
const { t } = useTranslation()
const { canCreate } = useExpensePermissions()

// ---------- Form state ----------
const form = ref({
  vendor_kind: '' as VendorKind | '',
  display_name: '',
  legal_name: '',
  business_type: '',
  tax_id: '',
  email: '',
  phone: '',
  payment_terms: '',
  currency: 'XOF',
  notes: '',
  // Bank details (optional)
  bank_name: '',
  account_number: '',
  account_holder: '',
  swift_code: '',
  iban: '',
})

const showBankDetails = ref(false)

// ---------- Vendor kinds ----------
// Values MUST match backend `VendorKind` enum
// (see internal/modules/financial/domain/vendor.go).
const vendorKinds: { value: VendorKind; labelKey: string }[] = [
  { value: 'utility', labelKey: 'vendors.kinds.utility' },
  { value: 'insurer', labelKey: 'vendors.kinds.insurer' },
  { value: 'tax_authority', labelKey: 'vendors.kinds.tax_authority' },
  { value: 'software', labelKey: 'vendors.kinds.software' },
  { value: 'professional_services', labelKey: 'vendors.kinds.professional_services' },
  { value: 'landlord', labelKey: 'vendors.kinds.landlord' },
  { value: 'hoa', labelKey: 'vendors.kinds.hoa' },
  { value: 'other', labelKey: 'vendors.kinds.other' },
]

// ---------- Validation ----------
const isSubmitting = ref(false)
const { message: error, capture: captureSubmitError, clear: clearSubmitError } = useApiError()
const errorCode = ref<string | null>(null)

const canSubmitForm = computed(() => {
  return (
    !!form.value.vendor_kind &&
    !!form.value.display_name.trim() &&
    !isSubmitting.value
  )
})

// ---------- Submit ----------
async function handleSubmit() {
  if (!canSubmitForm.value) return
  isSubmitting.value = true
  clearSubmitError()
  errorCode.value = null

  try {
    const hasBankDetails =
      !!form.value.bank_name ||
      !!form.value.account_number ||
      !!form.value.account_holder ||
      !!form.value.swift_code ||
      !!form.value.iban

    const payload: CreateVendorRequest = {
      vendor_kind: form.value.vendor_kind as VendorKind,
      display_name: form.value.display_name.trim(),
      legal_name: form.value.legal_name.trim() || undefined,
      business_type: form.value.business_type.trim() || undefined,
      tax_id: form.value.tax_id.trim() || undefined,
      email: form.value.email.trim() || undefined,
      phone: form.value.phone.trim() || undefined,
      payment_terms: form.value.payment_terms.trim() || undefined,
      currency: form.value.currency || undefined,
      notes: form.value.notes.trim() || undefined,
      bank_details: hasBankDetails
        ? {
            bank_name: form.value.bank_name || undefined,
            account_number: form.value.account_number || undefined,
            account_holder: form.value.account_holder || undefined,
            swift_code: form.value.swift_code || undefined,
            iban: form.value.iban || undefined,
          }
        : undefined,
    }

    const created = await vendorApi.createVendor(payload)
    toast.success({
      key: 'toasts.vendor.created',
      fallback: 'Vendor created successfully',
    })
    router.push({ name: 'vendor-detail', params: { id: created.id } })
  } catch (err: unknown) {
    const anyErr = err as
      | { response?: { data?: { error?: string; code?: string } } }
      | undefined
    errorCode.value = anyErr?.response?.data?.code ?? anyErr?.response?.data?.error ?? null
    captureSubmitError(err)
    toast.error(friendlyApiError(err))
  } finally {
    isSubmitting.value = false
  }
}

function handleCancel() {
  router.push({ name: 'vendors' })
}

// ---------- Token-based classes (mirrors ExpenseCreatePage) ----------
const btnPrimary =
  'inline-flex items-center justify-center gap-2 rounded-lg bg-primary-700 px-4 py-2.5 text-sm font-medium text-white shadow-sm transition hover:bg-primary-700/90 active:scale-95 focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-60'

const btnSecondary =
  'inline-flex items-center justify-center gap-2 rounded-lg border border-input bg-background px-4 py-2.5 text-sm font-medium text-foreground shadow-sm transition hover:bg-muted active:scale-95 focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-60'

const btnGhost =
  'inline-flex items-center gap-2 rounded-md px-2 py-1 text-sm font-medium text-muted-foreground transition hover:bg-muted hover:text-foreground focus:outline-none focus:ring-2 focus:ring-ring'

const inputClass =
  'w-full rounded-md border border-input bg-background px-3 py-2 text-sm text-foreground placeholder:text-muted-foreground focus:outline-none focus:ring-2 focus:ring-ring'

const selectClass =
  'w-full rounded-md border border-input bg-background px-3 py-2 text-sm text-foreground focus:outline-none focus:ring-2 focus:ring-ring'

const textareaClass =
  'w-full min-h-[80px] rounded-md border border-input bg-background px-3 py-2 text-sm text-foreground placeholder:text-muted-foreground focus:outline-none focus:ring-2 focus:ring-ring resize-y'

const labelClass = 'block text-sm font-medium text-foreground'
</script>

<template>
  <div class="max-w-3xl mx-auto space-y-6">
    <!-- Header -->
    <PageHeader
      :title="t('vendors.actions.create', 'Add vendor')"
      :description="t('vendors.createDescription', 'Register a new service provider or supplier.')"
      :breadcrumbs="[
        { label: t('vendors.title', 'Vendors'), path: '/vendors' },
        { label: t('vendors.actions.create', 'Add vendor') },
      ]"
    >
      <template #actions>
        <button type="button" :class="btnSecondary" @click="handleCancel">
          <ArrowLeft class="w-4 h-4" />
          {{ t('common.cancel', 'Cancel') }}
        </button>
      </template>
    </PageHeader>

    <!-- Permission-denied notice -->
    <div
      v-if="!canCreate"
      class="rounded-xl border border-border bg-card p-6 text-center shadow-sm"
    >
      <AlertCircle class="w-8 h-8 text-muted-foreground mx-auto mb-2" />
      <h3 class="text-base font-medium text-foreground">
        {{ t('common.permissionDenied', 'Permission denied') }}
      </h3>
      <p class="mt-1 text-sm text-muted-foreground">
        {{ t('vendors.form.noCreatePermission', 'You do not have permission to create vendors.') }}
      </p>
      <button
        type="button"
        :class="[btnSecondary, 'mt-4']"
        @click="handleCancel"
      >
        {{ t('common.backToList', 'Back to list') }}
      </button>
    </div>

    <!-- Form -->
    <div v-else class="rounded-xl border border-border bg-card shadow-sm">
      <div class="p-6 space-y-6">
        <!-- Heading -->
        <div class="flex items-center gap-3">
          <div class="flex h-10 w-10 items-center justify-center rounded-lg bg-primary-700/10">
            <Briefcase class="w-5 h-5 text-primary-700" />
          </div>
          <div>
            <h2 class="text-lg font-semibold text-foreground">
              {{ t('vendors.form.details', 'Vendor details') }}
            </h2>
            <p class="text-sm text-muted-foreground">
              {{ t('vendors.form.fillInInfo', 'Fill in the vendor information') }}
            </p>
          </div>
        </div>

        <!-- Error banner -->
        <div
          v-if="error"
          class="flex items-start gap-3 rounded-lg border border-destructive/30 bg-destructive/5 p-3 text-sm text-destructive"
        >
          <AlertCircle class="w-4 h-4 shrink-0 mt-0.5" />
          <span>{{ error }}</span>
        </div>

        <form @submit.prevent="handleSubmit" class="space-y-6">
          <!-- ━━━ Section: Identity ━━━ -->
          <fieldset class="space-y-4">
            <legend class="text-sm font-semibold uppercase tracking-wider text-foreground">
              {{ t('vendors.form.identity', 'Identity') }}
            </legend>

            <!-- Vendor kind -->
            <div class="space-y-1.5">
              <label for="vendor_kind" :class="labelClass">
                {{ t('vendors.form.kind', 'Type') }}
                <span class="text-destructive">*</span>
              </label>
              <select
                id="vendor_kind"
                v-model="form.vendor_kind"
                :class="selectClass"
                required
              >
                <option value="" disabled>
                  {{ t('vendors.form.selectKind', 'Select a type...') }}
                </option>
                <option v-for="k in vendorKinds" :key="k.value" :value="k.value">
                  {{ t(k.labelKey, k.value.replace(/_/g, ' ')) }}
                </option>
              </select>
              <p class="text-xs text-muted-foreground">
                {{ t('vendors.form.kindHint', 'Contractors are managed in the maintenance module.') }}
              </p>
            </div>

            <!-- Display name -->
            <div class="space-y-1.5">
              <label for="display_name" :class="labelClass">
                {{ t('vendors.form.displayName', 'Display name') }}
                <span class="text-destructive">*</span>
              </label>
              <input
                id="display_name"
                v-model="form.display_name"
                type="text"
                :class="inputClass"
                :placeholder="t('vendors.form.displayNamePlaceholder', 'e.g. City Water Co.')"
                required
              />
            </div>

            <!-- Legal name -->
            <div class="space-y-1.5">
              <label for="legal_name" :class="labelClass">
                {{ t('vendors.form.legalName', 'Legal name') }}
              </label>
              <input
                id="legal_name"
                v-model="form.legal_name"
                type="text"
                :class="inputClass"
                :placeholder="t('vendors.form.legalNamePlaceholder', 'Full registered business name')"
              />
            </div>

            <!-- Business type + Tax ID (2-col) -->
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <div class="space-y-1.5">
                <label for="business_type" :class="labelClass">
                  {{ t('vendors.form.businessType', 'Business type') }}
                </label>
                <input
                  id="business_type"
                  v-model="form.business_type"
                  type="text"
                  :class="inputClass"
                  :placeholder="t('vendors.form.businessTypePlaceholder', 'e.g. SARL, SAS')"
                />
              </div>
              <div class="space-y-1.5">
                <label for="tax_id" :class="labelClass">
                  {{ t('vendors.form.taxId', 'Tax ID') }}
                </label>
                <input
                  id="tax_id"
                  v-model="form.tax_id"
                  type="text"
                  :class="inputClass"
                  :placeholder="t('vendors.form.taxIdPlaceholder', 'NIF / SIRET / ...')"
                />
              </div>
            </div>
          </fieldset>

          <!-- ━━━ Section: Contact ━━━ -->
          <fieldset class="space-y-4">
            <legend class="text-sm font-semibold uppercase tracking-wider text-foreground">
              {{ t('vendors.form.contact', 'Contact') }}
            </legend>

            <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <div class="space-y-1.5">
                <label for="email" :class="labelClass">
                  {{ t('vendors.form.email', 'Email') }}
                </label>
                <input
                  id="email"
                  v-model="form.email"
                  type="email"
                  :class="inputClass"
                  placeholder="vendor@example.com"
                />
              </div>
              <div class="space-y-1.5">
                <label for="phone" :class="labelClass">
                  {{ t('vendors.form.phone', 'Phone') }}
                </label>
                <input
                  id="phone"
                  v-model="form.phone"
                  type="tel"
                  :class="inputClass"
                  placeholder="+225 01 02 03 04 05"
                />
              </div>
            </div>
          </fieldset>

          <!-- ━━━ Section: Payment ━━━ -->
          <fieldset class="space-y-4">
            <legend class="text-sm font-semibold uppercase tracking-wider text-foreground">
              {{ t('vendors.form.payment', 'Payment') }}
            </legend>

            <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <div class="space-y-1.5">
                <label for="payment_terms" :class="labelClass">
                  {{ t('vendors.form.paymentTerms', 'Payment terms') }}
                </label>
                <input
                  id="payment_terms"
                  v-model="form.payment_terms"
                  type="text"
                  :class="inputClass"
                  :placeholder="t('vendors.form.paymentTermsPlaceholder', 'e.g. Net 30')"
                />
              </div>
              <div class="space-y-1.5">
                <label for="currency" :class="labelClass">
                  {{ t('vendors.form.currency', 'Default currency') }}
                </label>
                <select id="currency" v-model="form.currency" :class="selectClass">
                  <option value="XOF">XOF (FCFA)</option>
                  <option value="XAF">XAF (FCFA)</option>
                  <option value="EUR">EUR</option>
                  <option value="USD">USD</option>
                  <option value="GBP">GBP</option>
                </select>
              </div>
            </div>

            <!-- Bank details toggle -->
            <div>
              <button
                type="button"
                :class="btnGhost"
                @click="showBankDetails = !showBankDetails"
              >
                {{ showBankDetails
                  ? t('vendors.form.hideBankDetails', '− Hide bank details')
                  : t('vendors.form.addBankDetails', '+ Add bank details')
                }}
              </button>
            </div>

            <!-- Bank details (collapsible) -->
            <div v-if="showBankDetails" class="space-y-4 rounded-lg border border-border bg-muted/20 p-4">
              <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
                <div class="space-y-1.5">
                  <label for="bank_name" :class="labelClass">
                    {{ t('vendors.form.bankName', 'Bank name') }}
                  </label>
                  <input
                    id="bank_name"
                    v-model="form.bank_name"
                    type="text"
                    :class="inputClass"
                  />
                </div>
                <div class="space-y-1.5">
                  <label for="account_holder" :class="labelClass">
                    {{ t('vendors.form.accountHolder', 'Account holder') }}
                  </label>
                  <input
                    id="account_holder"
                    v-model="form.account_holder"
                    type="text"
                    :class="inputClass"
                  />
                </div>
                <div class="space-y-1.5">
                  <label for="account_number" :class="labelClass">
                    {{ t('vendors.form.accountNumber', 'Account number') }}
                  </label>
                  <input
                    id="account_number"
                    v-model="form.account_number"
                    type="text"
                    :class="inputClass"
                  />
                </div>
                <div class="space-y-1.5">
                  <label for="swift_code" :class="labelClass">
                    {{ t('vendors.form.swiftCode', 'SWIFT / BIC') }}
                  </label>
                  <input
                    id="swift_code"
                    v-model="form.swift_code"
                    type="text"
                    :class="inputClass"
                  />
                </div>
                <div class="space-y-1.5 sm:col-span-2">
                  <label for="iban" :class="labelClass">
                    {{ t('vendors.form.iban', 'IBAN') }}
                  </label>
                  <input
                    id="iban"
                    v-model="form.iban"
                    type="text"
                    :class="inputClass"
                  />
                </div>
              </div>
            </div>
          </fieldset>

          <!-- ━━━ Section: Notes ━━━ -->
          <fieldset class="space-y-4">
            <legend class="text-sm font-semibold uppercase tracking-wider text-foreground">
              {{ t('vendors.form.additionalInfo', 'Additional information') }}
            </legend>

            <div class="space-y-1.5">
              <label for="notes" :class="labelClass">
                {{ t('vendors.form.notes', 'Notes') }}
              </label>
              <textarea
                id="notes"
                v-model="form.notes"
                :class="textareaClass"
                :placeholder="t('vendors.form.notesPlaceholder', 'Additional information, contracts, ...')"
              />
            </div>
          </fieldset>

          <!-- ━━━ Actions ━━━ -->
          <div class="flex items-center justify-end gap-3 border-t border-border pt-6">
            <button
              type="button"
              :class="btnSecondary"
              :disabled="isSubmitting"
              @click="handleCancel"
            >
              {{ t('common.cancel', 'Cancel') }}
            </button>
            <button type="submit" :class="btnPrimary" :disabled="!canSubmitForm">
              <Loader2 v-if="isSubmitting" class="w-4 h-4 animate-spin" />
              <Briefcase v-else class="w-4 h-4" />
              {{ isSubmitting
                ? t('vendors.form.creating', 'Creating...')
                : t('vendors.form.submit', 'Create vendor')
              }}
            </button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>
