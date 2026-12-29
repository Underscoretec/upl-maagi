<template>
  <aside class="space-y-4" :aria-label="panelTitle" data-testid="owner-preview-panel">
    <!-- Step 1, a person: the owner preview -->
    <div v-if="mode === 'preview'" class="rounded-xl border border-gray-200 bg-white p-5 shadow-sm">
      <h2 class="text-base font-semibold text-gray-900">{{ t('owner.create.wizard.preview.title') }}</h2>
      <p class="mt-0.5 text-sm text-gray-500">{{ t('owner.create.wizard.preview.subtitle') }}</p>
      <div class="mt-4 flex items-center gap-3">
        <span
          class="flex h-12 w-12 flex-none items-center justify-center rounded-full bg-primary-50 text-base font-semibold text-primary-700"
          aria-hidden="true"
          data-testid="owner-preview-avatar"
        >
          {{ initials }}
        </span>
        <div class="min-w-0">
          <p class="truncate font-semibold text-gray-900" data-testid="owner-preview-name">{{ ownerName || t('owner.create.wizard.preview.unnamed') }}</p>
          <p class="truncate text-sm text-gray-500">{{ categoryLabel }}</p>
        </div>
      </div>
      <dl class="mt-4 space-y-2 text-sm text-gray-700">
        <div v-if="form.email" class="flex items-center gap-2">
          <EnvelopeIcon class="h-4 w-4 flex-none text-gray-400" aria-hidden="true" />
          <dd class="truncate" data-testid="owner-preview-email">{{ form.email }}</dd>
        </div>
        <div v-if="form.phone" class="flex items-center gap-2">
          <PhoneIcon class="h-4 w-4 flex-none text-gray-400" aria-hidden="true" />
          <dd class="truncate" data-testid="owner-preview-phone">{{ form.phone }}</dd>
        </div>
        <div v-if="postalLine" class="flex items-center gap-2">
          <MapPinIcon class="h-4 w-4 flex-none text-gray-400" aria-hidden="true" />
          <dd class="truncate" data-testid="owner-preview-postal-address">{{ postalLine }}</dd>
        </div>
      </dl>
    </div>

    <!-- Step 1, an organisation or estate: how documents name the owner -->
    <div v-else-if="mode === 'document'" class="rounded-xl border border-gray-200 bg-white p-5 shadow-sm">
      <h2 class="text-base font-semibold text-gray-900">{{ t('owner.create.wizard.preview.documentTitle') }}</h2>
      <p class="mt-0.5 text-sm text-gray-500">{{ t('owner.create.wizard.preview.documentSubtitle') }}</p>
      <div class="mt-5 flex flex-col items-center text-center">
        <span class="flex h-16 w-16 items-center justify-center rounded-xl bg-primary-50 text-primary-700" aria-hidden="true">
          <component :is="kind === 'estate' ? RectangleStackIcon : BuildingOffice2Icon" class="h-9 w-9" />
        </span>
        <p class="mt-4 text-base font-semibold text-gray-900" data-testid="owner-document-preview">
          {{ documentName || t('owner.create.wizard.preview.unnamed') }}
        </p>
      </div>
      <div v-if="kindAsked" class="mt-5 border-t border-gray-100 pt-4" data-testid="owner-kind-guidance">
        <p class="text-sm font-semibold text-gray-900">{{ kindHeading }}</p>
        <p class="mt-1 text-xs text-gray-500">{{ t('owner.create.wizard.preview.kindGuidance') }}</p>
      </div>
    </div>

    <!-- Step 2: owner summary -->
    <div v-else class="rounded-xl border border-gray-200 bg-white p-5 shadow-sm">
      <h2 class="text-base font-semibold text-gray-900">{{ t('owner.create.wizard.preview.summaryTitle') }}</h2>
      <div class="mt-4 flex items-center gap-3">
        <span class="flex h-11 w-11 flex-none items-center justify-center rounded-lg bg-primary-50 text-primary-700" aria-hidden="true">
          <component :is="kind === 'person' ? UserIcon : BuildingOffice2Icon" class="h-6 w-6" />
        </span>
        <div class="min-w-0">
          <p class="truncate font-semibold text-gray-900" data-testid="owner-summary-name">{{ ownerName || t('owner.create.wizard.preview.unnamed') }}</p>
          <p class="truncate text-xs text-gray-500">{{ summarySubtitle }}</p>
        </div>
      </div>
      <p v-if="postalLine" class="mt-3 flex items-center gap-2 text-sm text-gray-700" data-testid="owner-summary-postal-address">
        <MapPinIcon class="h-4 w-4 flex-none text-gray-400" aria-hidden="true" />
        <span class="truncate">{{ postalLine }}</span>
      </p>
      <dl v-if="kind !== 'person' && representative" class="mt-4 flex justify-between gap-3 text-sm">
        <dt class="text-gray-500">{{ representativeLabel }}</dt>
        <dd class="truncate text-right font-medium text-gray-900" data-testid="owner-summary-representative">{{ representative }}</dd>
      </dl>
    </div>

    <!-- Onboarding checklist (step 1, a person) -->
    <div v-if="mode === 'preview'" class="rounded-xl border border-gray-200 bg-white p-5 shadow-sm" data-testid="owner-onboarding-checklist">
      <h2 class="text-base font-semibold text-gray-900">{{ t('owner.create.wizard.onboarding.title') }}</h2>
      <p class="mt-0.5 text-sm text-gray-500">{{ t('owner.create.wizard.onboarding.subtitle') }}</p>
      <ul class="mt-3 divide-y divide-gray-100 rounded-lg border border-gray-100 text-sm">
        <li v-for="item in checklist" :key="item.key" class="flex items-center justify-between gap-2 px-3 py-2.5">
          <span class="flex items-center gap-2 text-gray-800">
            <component :is="item.icon" class="h-4 w-4 text-gray-400" aria-hidden="true" />
            {{ item.label }}
          </span>
          <span class="rounded-full px-2 py-0.5 text-xs font-medium" :class="item.badge" :data-testid="`owner-onboarding-${item.key}`">
            {{ item.status }}
          </span>
        </li>
      </ul>
    </div>

    <!-- Step 1: what the envelope will read -->
    <div v-if="mode !== 'summary' && asksPostalAddress" class="rounded-xl border border-gray-200 bg-white p-5 shadow-sm" data-testid="owner-mailing-label-card">
      <h2 class="flex items-center gap-2 text-base font-semibold text-gray-900">
        <EnvelopeIcon class="h-5 w-5 text-primary-600" aria-hidden="true" />
        {{ t('country_forms.postal_address.mailing_label') }}
      </h2>
      <div class="mt-3">
        <PostalMailingLabel
          v-if="mailingLines.length"
          :addressee="mailingAddressee"
          :lines="mailingLines"
          :country="form.postalAddress?.fields.country"
        />
        <p v-else class="text-sm text-gray-500" data-testid="owner-mailing-label-empty">
          {{ form.postalDeferred ? t('country_forms.postal_address.pending') : t('country_forms.postal_address.mailing_label_empty') }}
        </p>
      </div>
    </div>

    <!-- Step 2: documents can follow -->
    <div v-if="mode === 'summary'" class="rounded-xl border border-primary-100 bg-primary-50 p-4 text-sm" data-testid="owner-missing-documents">
      <p class="flex items-center gap-2 font-semibold text-primary-900">
        <InformationCircleIcon class="h-5 w-5 text-primary-600" aria-hidden="true" />
        {{ t('owner.create.wizard.tax.missingTitle') }}
      </p>
      <p class="mt-1 text-primary-800">{{ t('owner.create.wizard.tax.missingBody') }}</p>
    </div>
  </aside>
</template>

<script setup lang="ts">
import { computed, toRef } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  BanknotesIcon,
  BuildingOffice2Icon,
  ComputerDesktopIcon,
  DocumentTextIcon,
  EnvelopeIcon,
  InformationCircleIcon,
  MapPinIcon,
  PhoneIcon,
  RectangleStackIcon,
  UserIcon,
} from '@heroicons/vue/24/outline'
import type { PartyCategoryOption } from '@/composables/usePartyCategories'
import { usePostalAddressSchema } from '@/composables/usePostalAddressSchema'
import PostalMailingLabel from '@/shared/components/PostalMailingLabel.vue'
import { useOwnerWizardLabels } from '../../composables/useOwnerWizardLabels'
import {
  categoryKind,
  documentOwnerName,
  initialsOf,
  ownerDisplayName,
  representativeDisplayName,
  type OwnerWizardForm,
} from '../../utils/ownerWizard'

const props = defineProps<{
  form: OwnerWizardForm
  /** 0 = owner details, 1 = documents & tax. */
  step: number
  categoryOptions: PartyCategoryOption[]
}>()

const { t } = useI18n()
const formRef = toRef(props, 'form')
const optionsRef = toRef(props, 'categoryOptions')
const { categoryLabel, legalFormLabel, kindAsked, kindLabel } = useOwnerWizardLabels(formRef, optionsRef)

const kind = computed(() => categoryKind(props.form.ownerType))
const { formatLines, asks: asksPostal } = usePostalAddressSchema()
const asksPostalAddress = computed(() => asksPostal('owner', kind.value !== 'person'))
const mailingLines = computed(() => (props.form.postalAddress && !props.form.postalDeferred ? formatLines(props.form.postalAddress.fields) : []))
const postalLine = computed(() => mailingLines.value.join(', '))
const mailingAddressee = computed(() => ownerName.value || t('owner.create.wizard.preview.unnamed'))
const mode = computed<'preview' | 'document' | 'summary'>(() =>
  props.step >= 1 ? 'summary' : kind.value === 'person' ? 'preview' : 'document',
)
const panelTitle = computed(() =>
  mode.value === 'preview'
    ? t('owner.create.wizard.preview.title')
    : mode.value === 'document'
      ? t('owner.create.wizard.preview.documentTitle')
      : t('owner.create.wizard.preview.summaryTitle'),
)

const ownerName = computed(() => ownerDisplayName(props.form, t))
const documentName = computed(() => documentOwnerName(props.form, t))
const initials = computed(() => initialsOf(ownerName.value))
const representative = computed(() => representativeDisplayName(props.form, t))
const representativeLabel = computed(() =>
  kind.value === 'estate' ? t('owner.create.wizard.estate.representativeName') : t('owner.create.wizard.representative.title'),
)
const kindHeading = computed(() =>
  t('legal_form.subcategory_label', { form: legalFormLabel.value || props.form.legalForm.toUpperCase() }),
)
const summarySubtitle = computed(() =>
  [categoryLabel.value, legalFormLabel.value, kindLabel.value].filter(Boolean).join(' · '),
)

const checklist = computed(() => {
  const pending = 'bg-amber-100 text-amber-800'
  const neutral = 'bg-gray-100 text-gray-600'
  return [
    {
      key: 'documents',
      icon: DocumentTextIcon,
      label: t('owner.create.wizard.onboarding.documentsTax'),
      status: props.form.taxId.trim() ? t('owner.create.wizard.status.complete') : t('owner.create.wizard.status.pending'),
      badge: props.form.taxId.trim() ? 'bg-green-100 text-green-800' : pending,
    },
    {
      key: 'bank',
      icon: BanknotesIcon,
      label: t('owner.create.wizard.onboarding.bankAccount'),
      status: props.form.bankAccounts.length ? t('owner.create.wizard.status.added') : t('owner.create.wizard.status.optional'),
      badge: props.form.bankAccounts.length ? 'bg-green-100 text-green-800' : neutral,
    },
    {
      key: 'portal',
      icon: ComputerDesktopIcon,
      label: t('owner.create.wizard.onboarding.portal'),
      status: props.form.sendInvitation ? t('owner.create.wizard.status.on') : t('owner.create.wizard.status.off'),
      badge: neutral,
    },
  ]
})
</script>
