<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

import FormSection from '@/components/FormSection.vue'
import { optionLabel, type UiOption } from '../countryForms'
import { renterEnumLabel } from '../display'
import { EMPLOYMENT_TYPES, ID_TYPES, RELATIONSHIPS, SALUTATIONS } from '../types'
import RenterAddressFields from './RenterAddressFields.vue'
import RenterFormField from './RenterFormField.vue'

const props = defineProps<{
  individual: boolean
  currency: string
  categories: string[]
  legalForms: UiOption[]
  savedLegalForm?: string
  asksAddress: boolean
  country: string
  /** The saved ID number, masked. */
  maskedNumber?: string
  /** A saved relationship that is not one of the usual choices. */
  savedRelationship?: string
}>()

const { t, te, locale } = useI18n()
const categoryOptions = computed(() =>
  props.categories.map((value) => ({ value, label: renterEnumLabel(t, te, 'types', value) })),
)
const legalFormOptions = computed(() => {
  const listed = props.legalForms.map((option) => ({
    value: option.value,
    label: optionLabel(option.value, locale.value, option),
  }))
  const saved = props.savedLegalForm
  return !saved || listed.some((o) => o.value === saved)
    ? listed
    : [...listed, { value: saved, label: optionLabel(saved, locale.value) }]
})
const today = new Date().toISOString().slice(0, 10)

const options = (values: readonly string[], group: 'idTypes' | 'employmentTypes') =>
  values.map((value) => ({ value, label: renterEnumLabel(t, te, group, value) }))
const salutations = computed(() =>
  SALUTATIONS.map((value) => ({ value, label: t(`renters.salutations.${value}`) })),
)
const relationships = computed(() => {
  const usual = RELATIONSHIPS.map((value) => ({
    value: value as string,
    label: t(`renters.relationships.${value}`),
  }))
  const saved = props.savedRelationship
  return !saved || usual.some((o) => o.value === saved)
    ? usual
    : [...usual, { value: saved, label: saved }]
})
const field = (name: string) => t(`renters.detail.fields.${name}`)
</script>

<template>
  <FormSection :title="t(individual ? 'renters.edit.person' : 'renters.edit.organisation')">
    <div class="grid gap-4 sm:grid-cols-2">
      <RenterFormField
        name="renter_type"
        required
        disabled
        :description="t('renters.edit.categoryLocked')"
        :label="t('renters.edit.category')"
        :options="categoryOptions"
        class="sm:col-span-2"
      />
      <template v-if="individual">
        <RenterFormField
          name="salutation"
          :label="t('renters.edit.title_')"
          :options="salutations"
        />
        <RenterFormField name="first_name" :label="t('renters.edit.firstName')" />
        <RenterFormField name="last_name" :label="t('renters.edit.lastName')" />
        <RenterFormField
          name="date_of_birth"
          type="date"
          :max="today"
          :label="field('dateOfBirth')"
        />
      </template>
      <template v-else>
        <RenterFormField name="company_name" :label="t('renters.edit.companyName')" />
        <RenterFormField name="registration_number" :label="field('registrationNumber')" />
        <RenterFormField
          name="salutation"
          :label="t('renters.edit.title_')"
          :options="salutations"
        />
        <RenterFormField name="contact_person_name" :label="field('contactPerson')" />
        <RenterFormField
          v-if="legalFormOptions.length"
          name="legal_form"
          :label="field('legalForm')"
          :options="legalFormOptions"
        />
        <RenterFormField name="tax_number" :label="field('taxNumber')" />
      </template>
    </div>
  </FormSection>

  <FormSection :title="t('renters.detail.sections.contact')">
    <div class="grid gap-4 sm:grid-cols-2">
      <RenterFormField name="email" type="email" :label="field('email')" class="sm:col-span-2" />
      <RenterFormField name="phone" type="tel" :label="field('phone')" />
      <RenterFormField name="secondary_phone" type="tel" :label="field('secondaryPhone')" />
    </div>
  </FormSection>

  <FormSection v-if="asksAddress" :title="t('renters.edit.address')">
    <RenterAddressFields :country="country" />
  </FormSection>

  <template v-if="individual">
    <FormSection :title="t('renters.detail.sections.identity')">
      <div class="grid gap-4 sm:grid-cols-2">
        <RenterFormField
          name="id_type"
          :label="field('idType')"
          :options="options(ID_TYPES, 'idTypes')"
        />
        <RenterFormField name="id_number" :label="field('idNumber')" :placeholder="maskedNumber" />
      </div>
      <p class="text-xs text-muted-foreground">{{ t('renters.edit.idNumberHint') }}</p>
    </FormSection>

    <FormSection :title="t('renters.detail.sections.employment')">
      <div class="grid gap-4 sm:grid-cols-2">
        <RenterFormField name="employer_name" :label="field('employer')" />
        <RenterFormField name="job_title" :label="field('jobTitle')" />
        <RenterFormField
          name="employment_type"
          :label="field('employmentType')"
          :options="options(EMPLOYMENT_TYPES, 'employmentTypes')"
        />
        <RenterFormField name="start_date" type="date" :max="today" :label="field('startDate')" />
        <RenterFormField name="monthly_income" :label="t('renters.edit.income', { currency })" />
      </div>
    </FormSection>
  </template>

  <FormSection :title="t('renters.detail.sections.emergency')">
    <div class="grid gap-4 sm:grid-cols-2">
      <RenterFormField name="emergency_name" :label="field('name')" />
      <RenterFormField name="emergency_phone" type="tel" :label="field('phone')" />
      <RenterFormField
        name="emergency_relationship"
        :label="field('relationship')"
        :options="relationships"
      />
    </div>
  </FormSection>
</template>
