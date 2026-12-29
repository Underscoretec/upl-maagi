<template>
  <div class="owner-wizard min-h-screen bg-gray-50">
    <div class="mx-auto w-full max-w-[1400px] px-4 pb-8 pt-6 sm:px-6">
      <!-- Header -->
      <div class="mb-5 flex items-center gap-3">
        <router-link :to="{ name: 'owners-detail', params: { id: ownerId } }" class="text-gray-400 hover:text-gray-600" :aria-label="t('owner.backToList')">
          <ArrowLeftIcon class="h-6 w-6" />
        </router-link>
        <div class="min-w-0">
          <h1 class="truncate text-2xl font-bold text-gray-900">{{ t('owner.edit') }}</h1>
          <p class="text-sm text-gray-500">{{ t('owner.editSubtitle') }}</p>
        </div>
      </div>

      <div v-if="loading" class="flex items-center justify-center py-12" role="status">
        <div class="h-12 w-12 animate-spin rounded-full border-b-2 border-primary-600" />
      </div>

      <div v-else-if="loadFailed" class="card p-6 text-center" data-testid="owner-edit-load-failed">
        <ExclamationTriangleIcon class="mx-auto h-12 w-12 text-red-400" />
        <h3 class="mt-4 text-lg font-medium text-gray-900">{{ t('owner.editPage.loadFailed') }}</h3>
        <button type="button" class="btn-primary mt-6" @click="loadOwner">{{ t('common.retry') }}</button>
      </div>

      <div v-else-if="!originalOwner" class="card p-6 text-center">
        <UserIcon class="mx-auto h-12 w-12 text-gray-400" />
        <h3 class="mt-4 text-lg font-medium text-gray-900">{{ t('owner.notFound') }}</h3>
        <p class="mt-2 text-gray-500">{{ t('owner.notFoundMessage') }}</p>
        <router-link :to="{ name: 'owners-list' }" class="btn-primary mt-6 inline-flex">{{ t('owner.backToList') }}</router-link>
      </div>

      <form v-else novalidate data-testid="owner-edit-form" @submit.prevent="handleSubmit">
        <div class="grid grid-cols-1 items-start gap-6 lg:grid-cols-[minmax(0,7fr)_minmax(0,3fr)]">
          <div class="space-y-6">
            <!-- Type, details, contact, postal address, representative, succession (the wizard's first step) -->
            <div class="rounded-xl border border-gray-200 bg-white p-5 shadow-sm sm:p-7" data-testid="owner-edit-details">
              <OwnerIdentityStep
                v-model:form="form"
                :errors="errors"
                :category-options="categoryOptions"
                :email-matches="[]"
                :phone-matches="[]"
                :allow-deferral="false"
                @change-type="changeType"
                @phone-validity="(field, valid) => (phoneValid[field] = valid)"
              />

              <p v-if="legacyAddressShown" class="mt-4 flex items-start gap-2 rounded-lg border border-amber-200 bg-amber-50 p-3 text-sm text-amber-900" data-testid="owner-edit-legacy-address-note">
                <InformationCircleIcon class="mt-0.5 h-5 w-5 flex-none text-amber-600" aria-hidden="true" />
                {{ t('owner.editPage.legacyAddress') }}
              </p>

              <!-- A person's further details -->
              <section v-if="kind === 'person'" class="mt-8" aria-labelledby="person-extra-heading" data-testid="owner-edit-person-extra">
                <h2 id="person-extra-heading" class="text-base font-semibold text-gray-900">{{ t('owner.editPage.personalExtra') }}</h2>
                <div class="mt-3 grid grid-cols-1 gap-4 sm:grid-cols-2">
                  <div>
                    <label for="profession" class="label">{{ t('owner.profession') }}</label>
                    <input id="profession" v-model="form.profession" type="text" class="input" data-testid="profession-input" />
                  </div>
                  <div>
                    <label for="nationality" class="label">{{ t('owner.nationality') }}</label>
                    <input id="nationality" v-model="form.nationality" type="text" class="input" data-testid="nationality-input" />
                  </div>
                  <div>
                    <label for="dateOfBirth" class="label">{{ t('owner.dateOfBirth') }}</label>
                    <input id="dateOfBirth" v-model="form.dateOfBirth" type="date" class="input" data-testid="date-of-birth-input" />
                  </div>
                  <div>
                    <label for="placeOfBirth" class="label">{{ t('owner.placeOfBirth') }}</label>
                    <input id="placeOfBirth" v-model="form.placeOfBirth" type="text" class="input" data-testid="place-of-birth-input" />
                  </div>
                </div>
              </section>
            </div>

            <!-- Identity documents and the tax profile (the wizard's second step) -->
            <div class="rounded-xl border border-gray-200 bg-white p-5 shadow-sm sm:p-7" data-testid="owner-edit-documents">
              <OwnerTaxStep
                v-model:form="form"
                v-model:remove-tax="removeTaxNumber"
                :owner-name="ownerName"
                :representative-name="representativeName"
                :category-label="categoryLabel"
                :current="current"
              />
            </div>

            <!-- Payout accounts: masked rows, the drawer, and the edit, history and delete actions -->
            <div class="rounded-xl border border-gray-200 bg-white p-5 shadow-sm sm:p-7" data-testid="owner-edit-payout">
              <OwnerBankAccounts :owner-id="ownerId" :owner-name="ownerName" :owner-kind="kind" />
            </div>

            <!-- Status and settings -->
            <div class="rounded-xl border border-gray-200 bg-white p-5 shadow-sm sm:p-7" data-testid="owner-edit-settings">
              <h2 class="text-base font-semibold text-gray-900">{{ t('owner.editPage.settingsTitle') }}</h2>
              <div class="mt-4 grid grid-cols-1 gap-4 sm:grid-cols-2">
                <div>
                  <label for="status" class="label">{{ t('owner.status.title') }} *</label>
                  <select id="status" v-model="form.status" class="input" data-testid="status-select">
                    <option value="active">{{ t('owner.status.active') }}</option>
                    <option value="inactive">{{ t('owner.status.inactive') }}</option>
                    <option value="pending">{{ t('owner.status.pending') }}</option>
                  </select>
                </div>
                <div>
                  <label for="verificationStatus" class="label">{{ t('owner.verificationStatus.title') }}</label>
                  <select id="verificationStatus" v-model="form.verificationStatus" class="input" data-testid="verification-status-select">
                    <option value="">{{ t('common.select') }}</option>
                    <option value="pending">{{ t('owner.verificationStatus.pending') }}</option>
                    <option value="verified">{{ t('owner.verificationStatus.verified') }}</option>
                    <option value="rejected">{{ t('owner.verificationStatus.rejected') }}</option>
                  </select>
                </div>
                <div>
                  <label for="taxManagementPreference" class="label">{{ t('owner.taxManagementPreference.title') }}</label>
                  <select id="taxManagementPreference" v-model="form.taxManagementPreference" class="input" data-testid="tax-management-preference-select">
                    <option value="">{{ t('common.select') }}</option>
                    <option v-for="v in TAX_MANAGEMENT_VALUES" :key="v" :value="v">{{ t(`owner.taxManagementPreference.${v}`) }}</option>
                  </select>
                </div>
                <div>
                  <label for="defaultCommissionType" class="label">{{ t('owner.defaultCommissionType') }}</label>
                  <select id="defaultCommissionType" v-model="form.defaultCommissionType" class="input" data-testid="commission-type-select">
                    <option value="">{{ t('common.select') }}</option>
                    <option v-for="v in COMMISSION_TYPE_VALUES" :key="v" :value="v">{{ t(`owner.commissionType.${v}`) }}</option>
                  </select>
                </div>
                <div v-if="form.defaultCommissionType && form.defaultCommissionType !== 'tiered'">
                  <label for="defaultCommissionValue" class="label">
                    {{ t('owner.defaultCommissionValue') }}
                    <span v-if="form.defaultCommissionType === 'percentage'">(%)</span>
                  </label>
                  <input
                    id="defaultCommissionValue"
                    v-model.number="form.defaultCommissionValue"
                    type="number"
                    :step="form.defaultCommissionType === 'percentage' ? '0.01' : '1'"
                    min="0"
                    :max="form.defaultCommissionType === 'percentage' ? 100 : undefined"
                    class="input"
                    data-testid="commission-value-input"
                  />
                </div>
              </div>
            </div>
          </div>

          <!-- The document preview and the mailing label follow what is typed -->
          <div class="hidden lg:sticky lg:top-6 lg:block" data-testid="owner-edit-preview">
            <OwnerPreviewPanel :form="form" :step="0" :category-options="categoryOptions" />
          </div>
        </div>

        <!-- Sticky footer -->
        <div class="sticky bottom-0 z-20 -mx-4 mt-6 border-t border-gray-200 bg-white/95 px-4 py-3 backdrop-blur sm:-mx-6 sm:px-6" data-testid="owner-edit-footer">
          <div class="mx-auto flex max-w-[1400px] items-center justify-between gap-3">
            <router-link :to="{ name: 'owners-detail', params: { id: ownerId } }" class="btn-outline" data-testid="cancel-button">
              {{ t('common.cancel') }}
            </router-link>
            <button type="submit" class="btn-primary" :disabled="isSubmitting" data-testid="save-button">
              {{ isSubmitting ? t('owner.updating') : t('common.save') }}
            </button>
          </div>
        </div>
      </form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, reactive, ref, toRef } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ArrowLeftIcon, ExclamationTriangleIcon, InformationCircleIcon, UserIcon } from '@heroicons/vue/24/outline'
import { usePartyCategories } from '@/composables/usePartyCategories'
import { usePostalAddressSchema } from '@/composables/usePostalAddressSchema'
import { usePhoneDefaults } from '@/composables/usePhoneDefaults'
import { usePropertyTaxAccount } from '@/composables/usePropertyTaxAccount'
import { useRepresentativeCapacities } from '@/composables/useRepresentativeCapacities'
import { normalizeTaxNumber, useTaxNumberField } from '@/composables/useTaxNumberField'
import { useToast } from '@/composables/useToast'
import { ownerRepresentativesApi } from '@/services/ownerRepresentativesApi'
import { ownerSuccessionApi } from '@/services/ownerSuccessionApi'
import { ownerService } from '@/services/ownerService'
import { useOwnerStore, type Owner } from '@/stores/owner'
import { apiErrorMessage } from '@/utils/apiErrorMessage'
import OwnerIdentityStep from '../components/create/OwnerIdentityStep.vue'
import OwnerTaxStep from '../components/create/OwnerTaxStep.vue'
import OwnerPreviewPanel from '../components/create/OwnerPreviewPanel.vue'
import OwnerBankAccounts from '../components/OwnerBankAccounts.vue'
import { useOwnerCategoryChange } from '../composables/useOwnerCategoryChange'
import { useOwnerWizardLabels } from '../composables/useOwnerWizardLabels'
import {
  COMMISSION_TYPE_VALUES,
  TAX_MANAGEMENT_VALUES,
  buildOwnerUpdate,
  ownerToEditForm,
  type OwnerEditContext,
  type OwnerEditForm,
} from '../utils/ownerEdit'
import {
  buildSuccessionBody,
  categoryKind,
  createEmptyForm,
  ownerDisplayName,
  representativeDisplayName,
} from '../utils/ownerWizard'

const route = useRoute()
const router = useRouter()
const { t } = useI18n()
const toast = useToast()
const ownerStore = useOwnerStore()
const taxNumberField = useTaxNumberField()
const { getAccountsByOwner } = usePropertyTaxAccount()
const { available: capacityAvailable } = useRepresentativeCapacities()
const { asks: asksPostal, format: formatPostal, ready: postalReady, parseStreet } = usePostalAddressSchema()
const { defaults: phoneDefaults, ready: phoneDefaultsReady } = usePhoneDefaults()

const ownerId = computed(() => route.params.id as string)
const originalOwner = ref<Owner | null>(null)
const loading = ref(true)
const loadFailed = ref(false)
const isSubmitting = ref(false)
const errors = ref<Record<string, string>>({})
const phoneValid = reactive({ phone: true, secondaryPhone: true })

const form = reactive<OwnerEditForm>({
  ...createEmptyForm(),
  status: 'active',
  verificationStatus: '',
  taxManagementPreference: '',
  defaultCommissionType: '',
  defaultCommissionValue: null,
  profession: '',
  nationality: '',
  dateOfBirth: '',
  placeOfBirth: '',
})

const { options: categoryOptions } = usePartyCategories('owner', toRef(form, 'ownerType'))
const { categoryLabel } = useOwnerWizardLabels(toRef(() => form), categoryOptions)
const { changeType } = useOwnerCategoryChange(form, () => {
  errors.value = {}
})
const kind = computed(() => categoryKind(form.ownerType))
const ownerName = computed(() => ownerDisplayName(form, t))
const representativeName = computed(() => representativeDisplayName(form, t))

// What lives outside the owner record.
const originalCapacity = ref('')
const originalSubcategory = ref('')
const currentTaxLast4 = ref('')
const removeTaxNumber = ref(false)
const initialSuccession = ref('')
const legacyAddressShown = ref(false)
const current = computed(() => ({
  taxLast4: currentTaxLast4.value,
  nationalId: originalOwner.value?.nationalId || '',
  passportNumber: originalOwner.value?.passportNumber || '',
}))
const asksPostalAddress = computed(() => asksPostal('owner', kind.value !== 'person'))

function editContext(): OwnerEditContext {
  return {
    capacity: originalCapacity.value,
    taxpayerSubcategory: originalSubcategory.value,
    agencyCountry: (phoneDefaults.value.country ?? '').toUpperCase(),
    formatLine: formatPostal,
    parseStreet,
  }
}

async function loadTaxProfile() {
  try {
    const res = await getAccountsByOwner(ownerId.value)
    const accounts = res.accounts || []
    currentTaxLast4.value = accounts.find((a) => a.account_number_last4)?.account_number_last4 || ''
    // The kind of the legal form (e.g. of SCI) is the tax profile's subcategory.
    originalSubcategory.value = (accounts.find((a) => a.taxpayer_subcategory) as { taxpayer_subcategory?: string } | undefined)?.taxpayer_subcategory || ''
  } catch {
    currentTaxLast4.value = ''
  }
}

// The capacity is the legal representative's, kept with the representatives rather than on the owner.
async function loadCapacity(owner: Owner) {
  if (categoryKind(owner.ownerType) !== 'organization') return
  try {
    const reps = (await ownerRepresentativesApi.list(owner.id)) ?? []
    const rep = reps.find((r) => r.role === 'legal_representative' && r.is_primary) ?? reps.find((r) => r.role === 'legal_representative')
    originalCapacity.value = rep?.capacity ?? ''
  } catch {
    // Without the representatives the capacity stays unchanged on save.
  }
}

async function loadSuccession(owner: Owner) {
  if (categoryKind(owner.ownerType) !== 'estate') return
  try {
    const c = (await ownerSuccessionApi.get(owner.id)).case
    if (!c) return
    form.deceasedSalutation = c.deceased_salutation ?? ''
    form.deceasedName = c.deceased_name ?? ''
    form.deathDate = (c.death_date ?? '').slice(0, 10)
    form.heirCount = c.heir_count ? String(c.heir_count) : ''
  } catch {
    // The deceased stays as saved when it cannot be read.
  }
  initialSuccession.value = JSON.stringify(buildSuccessionBody(form))
}

async function loadOwner() {
  loading.value = true
  loadFailed.value = false
  try {
    const owner = await ownerStore.getOwnerById(ownerId.value)
    originalOwner.value = owner
    if (owner) {
      await Promise.all([loadCapacity(owner), loadTaxProfile(), phoneDefaultsReady, postalReady])
      Object.assign(form, ownerToEditForm(owner, editContext()))
      legacyAddressShown.value = !owner.postalAddress && !!form.postalAddress
      await loadSuccession(owner)
    }
  } catch {
    loadFailed.value = true
  } finally {
    loading.value = false
  }
}

function validate(): boolean {
  const found: Record<string, string> = {}
  if (kind.value === 'person') {
    if (!form.firstName.trim()) found.firstName = t('owner.create.errors.firstNameRequired')
    if (!form.lastName.trim()) found.lastName = t('owner.create.errors.lastNameRequired')
  } else {
    if (!form.companyName.trim()) {
      found.companyName = t(kind.value === 'estate' ? 'owner.create.wizard.errors.estateLabelRequired' : 'owner.create.wizard.errors.registeredNameRequired')
    }
    if (!form.managerName.trim()) found.managerName = t('owner.create.wizard.errors.representativeRequired')
  }
  if (!form.email.trim()) found.email = t('owner.create.errors.emailRequired')
  else if (!/\S+@\S+\.\S+/.test(form.email)) found.email = t('owner.create.errors.emailInvalid')
  if (!phoneValid.phone || !phoneValid.secondaryPhone) found.phone = t('owner.create.wizard.errors.phoneInvalid')
  if (!taxNumberField.isValid(form.taxId)) found.taxId = t('errors.api.invalid_tax_number')
  errors.value = found
  return Object.keys(found).length === 0
}

async function handleSubmit() {
  if (!originalOwner.value) return
  if (!validate()) {
    await nextTick()
    document.querySelector<HTMLElement>('[aria-invalid="true"], .input-error')?.focus()
    return
  }
  isSubmitting.value = true
  try {
    const update = buildOwnerUpdate({
      form,
      original: originalOwner.value,
      ctx: editContext(),
      capacityAvailable: capacityAvailable.value,
      asksPostalAddress: asksPostalAddress.value,
      formatPostal,
      removeTaxNumber: removeTaxNumber.value,
      taxNumber: normalizeTaxNumber(form.taxId),
      originalSubcategory: originalSubcategory.value,
    })
    const saved = await ownerStore.updateOwner(ownerId.value, update)
    if (!saved) {
      toast.error(t('owner.editPage.saveFailed'))
      return
    }
    // The estate's deceased are kept with its succession case.
    if (kind.value === 'estate') {
      const body = buildSuccessionBody(form)
      if (body && JSON.stringify(body) !== initialSuccession.value) {
        try {
          await ownerService.saveSuccession(ownerId.value, body)
        } catch {
          toast.warning(t('owner.create.wizard.errors.successionFailed'))
        }
      }
    }
    toast.success(t('owner.editPage.saved'))
    router.push({ name: 'owners-detail', params: { id: ownerId.value } })
  } catch (err) {
    toast.error(apiErrorMessage(err, t, 'owner.editPage.saveFailed'))
  } finally {
    isSubmitting.value = false
  }
}

onMounted(loadOwner)
</script>

<style>
/* Controls of the owner pages: 44px high, with a visible chevron on selects (as in the creation wizard). */
.owner-wizard .input {
  min-height: 2.75rem;
}
.owner-wizard .phone-input__box {
  min-height: 2.75rem;
}
.owner-wizard select.input {
  background-image: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 20 20' fill='%236b7280'%3E%3Cpath fill-rule='evenodd' d='M5.23 7.21a.75.75 0 011.06.02L10 11.17l3.71-3.94a.75.75 0 111.08 1.04l-4.25 4.5a.75.75 0 01-1.08 0l-4.25-4.5a.75.75 0 01.02-1.06z' clip-rule='evenodd'/%3E%3C/svg%3E");
  background-repeat: no-repeat;
  background-position: right 0.75rem center;
  background-size: 1.1rem;
  padding-right: 2.25rem;
}
.owner-wizard .btn-primary,
.owner-wizard .btn-outline {
  min-height: 2.5rem;
}
</style>
