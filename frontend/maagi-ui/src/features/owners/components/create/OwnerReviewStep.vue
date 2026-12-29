<template>
  <div class="space-y-6">
    <header>
      <h2 class="text-lg font-semibold text-gray-900">{{ t('owner.create.wizard.review.title') }}</h2>
      <p class="mt-0.5 text-sm text-gray-500">{{ t('owner.create.wizard.review.subtitle') }}</p>
    </header>

    <!-- Owner -->
    <section aria-labelledby="review-owner-heading" data-testid="owner-review-owner">
      <div class="flex items-start justify-between gap-3">
        <div class="flex min-w-0 items-center gap-3">
          <span class="flex h-11 w-11 flex-none items-center justify-center rounded-lg bg-primary-50 text-primary-700" aria-hidden="true">
            <component :is="kind === 'person' ? UserIcon : BuildingOffice2Icon" class="h-6 w-6" />
          </span>
          <div class="min-w-0">
            <p id="review-owner-heading" class="truncate font-semibold text-gray-900" data-testid="owner-review-name">{{ ownerName }}</p>
            <p class="truncate text-xs text-gray-500" data-testid="owner-review-subtitle">{{ subtitle }}</p>
          </div>
        </div>
        <button type="button" class="inline-flex flex-none items-center gap-1 text-sm font-medium text-primary-700 hover:text-primary-800" data-testid="owner-review-edit-owner" @click="emit('edit', 0)">
          <PencilIcon class="h-4 w-4" aria-hidden="true" />
          {{ t('owner.create.wizard.review.edit') }}
        </button>
      </div>
      <dl class="mt-3 divide-y divide-gray-100 text-sm">
        <div v-for="row in ownerRows" :key="row.key" class="grid grid-cols-[9rem_1fr] gap-3 py-2">
          <dt class="text-gray-500">{{ row.label }}</dt>
          <dd class="flex min-w-0 items-start justify-between gap-3">
            <span
              class="min-w-0 whitespace-pre-line break-words font-medium"
              :class="row.pending ? 'text-amber-700' : 'text-gray-900'"
              :data-testid="`owner-review-${row.key}`"
            >{{ row.value }}</span>
            <button
              v-if="row.editStep !== undefined"
              type="button"
              class="inline-flex flex-none items-center gap-1 text-sm font-medium text-primary-700 hover:text-primary-800"
              :data-testid="`owner-review-edit-${row.key}`"
              @click="emit('edit', row.editStep)"
            >
              <PencilIcon class="h-4 w-4" aria-hidden="true" />
              {{ t('owner.create.wizard.review.edit') }}
            </button>
          </dd>
        </div>
      </dl>
      <p v-if="kind === 'estate'" class="mt-3 flex items-start gap-2 rounded-lg border border-amber-200 bg-amber-50 p-3 text-sm text-amber-900" data-testid="owner-review-estate-hold">
        <InformationCircleIcon class="mt-0.5 h-5 w-5 flex-none text-amber-600" aria-hidden="true" />
        {{ t('owner.create.wizard.review.estateHold') }}
      </p>
    </section>

    <!-- Documents & tax -->
    <section class="border-t border-gray-100 pt-5" aria-labelledby="review-docs-heading">
      <div class="flex items-center justify-between gap-3">
        <h3 id="review-docs-heading" class="flex items-center gap-2 text-sm font-semibold text-gray-900">
          <DocumentTextIcon class="h-5 w-5 text-gray-500" aria-hidden="true" />
          {{ t('owner.create.wizard.onboarding.documentsTax') }}
        </h3>
        <button type="button" class="inline-flex items-center gap-1 text-sm font-medium text-primary-700 hover:text-primary-800" data-testid="owner-review-edit-documents" @click="emit('edit', 1)">
          <PencilIcon class="h-4 w-4" aria-hidden="true" />
          {{ t('owner.create.wizard.review.edit') }}
        </button>
      </div>
      <dl class="mt-2 divide-y divide-gray-100 text-sm">
        <div class="grid grid-cols-[12rem_1fr] gap-3 py-2">
          <dt class="text-gray-500">{{ taxLabel }}</dt>
          <dd class="font-medium text-gray-900" data-testid="owner-review-tax-number">
            {{ form.taxId.trim() ? maskTaxNumber(form.taxId) : t('owner.create.wizard.review.pending') }}
          </dd>
        </div>
        <div v-if="form.nationalId.trim()" class="grid grid-cols-[12rem_1fr] gap-3 py-2">
          <dt class="text-gray-500">{{ idLabel(t('owner.nationalId')) }}</dt>
          <dd class="font-medium text-gray-900" data-testid="owner-review-national-id">{{ maskTaxNumber(form.nationalId) }}</dd>
        </div>
        <div v-if="form.passportNumber.trim()" class="grid grid-cols-[12rem_1fr] gap-3 py-2">
          <dt class="text-gray-500">{{ idLabel(t('owner.passportNumber')) }}</dt>
          <dd class="font-medium text-gray-900" data-testid="owner-review-passport">{{ maskTaxNumber(form.passportNumber) }}</dd>
        </div>
      </dl>
    </section>

    <!-- Bank accounts -->
    <section class="border-t border-gray-100 pt-5" aria-labelledby="review-bank-heading" data-testid="owner-review-bank">
      <div class="flex items-center justify-between gap-3">
        <h3 id="review-bank-heading" class="flex items-center gap-2 text-sm font-semibold text-gray-900">
          <BuildingLibraryIcon class="h-5 w-5 text-gray-500" aria-hidden="true" />
          {{ t('owner.create.wizard.review.bankTitle') }}
          <span class="font-normal text-gray-500">({{ t('common.optional') }})</span>
        </h3>
        <button
          type="button"
          class="inline-flex items-center rounded-md border border-primary-300 px-3 py-1.5 text-sm font-medium text-primary-700 hover:bg-primary-50"
          data-testid="add-bank-account-button"
          @click="drawerOpen = true"
        >
          + {{ t('owner.create.banking.addAccount') }}
        </button>
      </div>
      <p v-if="!form.bankAccounts.length" class="mt-2 text-sm text-gray-500">{{ t('owner.create.wizard.review.bankHint') }}</p>
      <ul v-else class="mt-3 divide-y divide-gray-100 rounded-lg border border-gray-200">
        <li
          v-for="(account, index) in form.bankAccounts"
          :key="index"
          class="flex items-center justify-between gap-3 px-3 py-2.5 text-sm"
          :data-testid="`bank-account-card-${index}`"
        >
          <div class="min-w-0">
            <p class="truncate font-medium text-gray-900" :data-testid="`bank-account-summary-${index}`">{{ describePayoutAccount(payoutRowFromDraft(account), t) }}</p>
            <p class="truncate text-xs text-gray-500">{{ account.accountHolderName }}</p>
          </div>
          <button type="button" class="flex-none text-sm text-red-600 hover:text-red-800" :data-testid="`bank-account-remove-${index}`" @click="removeAccount(index)">
            {{ t('owner.create.banking.remove') }}
          </button>
        </li>
      </ul>
    </section>

    <OwnerBankAccountDrawer
      :open="drawerOpen"
      :owner-name="ownerName"
      :owner-kind="kind"
      :has-accounts="form.bankAccounts.length > 0"
      @close="drawerOpen = false"
      @save="addAccount"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, ref, toRef } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  BuildingLibraryIcon,
  BuildingOffice2Icon,
  DocumentTextIcon,
  InformationCircleIcon,
  PencilIcon,
  UserIcon,
} from '@heroicons/vue/24/outline'
import type { PartyCategoryOption } from '@/composables/usePartyCategories'
import { usePostalAddressSchema } from '@/composables/usePostalAddressSchema'
import { usePhoneDefaults } from '@/composables/usePhoneDefaults'
import { useCountries } from '@/composables/useCountries'
import { useTaxNumberField } from '@/composables/useTaxNumberField'
import { formatCalendarDate } from '@/utils/date'
import { countryOfNumber, formatInternational } from '@/utils/phone'
import { useRepresentativeCapacities } from '@/composables/useRepresentativeCapacities'
import OwnerBankAccountDrawer from './OwnerBankAccountDrawer.vue'
import { useOwnerWizardLabels } from '../../composables/useOwnerWizardLabels'
import { describePayoutAccount, payoutRowFromDraft } from '../../utils/payoutAccounts'
import {
  categoryKind,
  maskTaxNumber,
  representativeDisplayName,
  type BankAccountDraft,
  type OwnerWizardForm,
} from '../../utils/ownerWizard'

const form = defineModel<OwnerWizardForm>('form', { required: true })
const props = defineProps<{ ownerName: string; categoryOptions: PartyCategoryOption[] }>()
const emit = defineEmits<{ (e: 'edit', step: number): void }>()

const { t } = useI18n()
const { label: taxLabel } = useTaxNumberField()
const kind = computed(() => categoryKind(form.value.ownerType))
const { categoryLabel, legalFormLabel, kindLabel } = useOwnerWizardLabels(form, toRef(props, 'categoryOptions'))
const drawerOpen = ref(false)

const subtitle = computed(() => [categoryLabel.value, legalFormLabel.value, kindLabel.value].filter(Boolean).join(' · '))

const { formatLines, asks: asksPostal } = usePostalAddressSchema()
const { defaults: phoneDefaults } = usePhoneDefaults()
const { getByIso, displayName } = useCountries()
const { options: capacityOptions } = useRepresentativeCapacities()

/** "🇨🇮 +225 07 12 34 56 78": the flag of the number's country and its international grouping. */
function phoneDisplay(value: string): string {
  if (!value) return ''
  const iso = countryOfNumber(value)
  const flag = iso ? getByIso(iso)?.flag : ''
  return [flag, formatInternational(value)].filter(Boolean).join(' ')
}

/** "Ms Aya Koné · Manager": the representative's name, then the capacity when one is set. */
const representativeValue = computed(() => {
  const name = representativeDisplayName(form.value, t)
  if (!name) return ''
  const capacity = capacityOptions.value.find((o) => o.value === form.value.managerCapacity)?.label
  return [name, kind.value === 'organization' ? capacity : ''].filter(Boolean).join(' · ')
})

/** An identity document of an organisation names its holder: "National ID — Aya Koné". */
function idLabel(doc: string): string {
  const name = representativeDisplayName(form.value, t)
  return kind.value !== 'person' && name ? `${doc} — ${name}` : doc
}

const ownerRows = computed(() => {
  const rows: Array<{ key: string; label: string; value: string; pending?: boolean; editStep?: number }> = []
  const dash = '—'
  if (kind.value !== 'person' && form.value.displayName.trim()) {
    rows.push({ key: 'display-name', label: t('ownerDirectory.displayName.review'), value: form.value.displayName.trim(), editStep: 0 })
  }
  const rep = representativeValue.value
  if (kind.value === 'organization') {
    rows.push({ key: 'representative', label: t('owner.create.wizard.representative.title'), value: rep || dash })
  } else if (kind.value === 'estate') {
    rows.push({ key: 'representative', label: t('owner.create.wizard.estate.representativeName'), value: rep || dash })
  } else if (rep) {
    rows.push({ key: 'designated', label: t('owner.create.wizard.designated.title'), value: rep })
  }
  rows.push({ key: 'email', label: t('owner.create.wizard.review.email'), value: form.value.email.trim() || dash })
  rows.push({ key: 'phone', label: t('owner.create.wizard.review.phone'), value: phoneDisplay(form.value.phone) || dash })
  if (form.value.secondaryPhone) rows.push({ key: 'secondary-phone', label: t('owner.create.secondaryPhone'), value: phoneDisplay(form.value.secondaryPhone) })
  if (asksPostal('owner', kind.value !== 'person')) {
    const address = form.value.postalDeferred ? null : form.value.postalAddress
    const lines = address ? formatLines(address.fields) : []
    if (lines.length) {
      const iso = (address?.fields.country || phoneDefaults.value.country || '').toUpperCase()
      const country = iso ? displayName(getByIso(iso)) : ''
      rows.push({ key: 'postal-address', label: t('country_forms.postal_address.group'), value: [...lines, country].filter((x) => x && x !== '—').join('\n'), editStep: 0 })
    } else {
      rows.push({ key: 'postal-address', label: t('country_forms.postal_address.group'), value: t('country_forms.postal_address.pending'), pending: true, editStep: 0 })
    }
  }
  if (kind.value === 'estate') {
    const deceased = [form.value.deceasedSalutation ? t(`salutation.short.${form.value.deceasedSalutation}`) : '', form.value.deceasedName.trim()]
      .filter((s) => s && !s.startsWith('salutation.'))
      .join(' ')
    if (deceased) rows.push({ key: 'deceased', label: t('owner.create.wizard.estate.deceasedTitle'), value: deceased })
    if (form.value.deathDate) rows.push({ key: 'death-date', label: t('owner.create.wizard.estate.deathDate'), value: formatCalendarDate(form.value.deathDate) })
    if (form.value.heirCount) rows.push({ key: 'heirs', label: t('owner.create.wizard.estate.heirCount'), value: form.value.heirCount })
  }
  return rows
})

function addAccount(account: BankAccountDraft) {
  if (account.isPrimary) form.value.bankAccounts.forEach((a) => (a.isPrimary = false))
  form.value.bankAccounts.push(account)
  drawerOpen.value = false
}

function removeAccount(index: number) {
  const wasPrimary = form.value.bankAccounts[index]?.isPrimary
  form.value.bankAccounts.splice(index, 1)
  if (wasPrimary && form.value.bankAccounts.length) form.value.bankAccounts[0].isPrimary = true
}
</script>
