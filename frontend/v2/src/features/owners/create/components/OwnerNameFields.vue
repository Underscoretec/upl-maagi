<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { Minus, Plus, WandSparkles } from '@lucide/vue'
import { useSetFieldValue } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import FormFieldControl from '@/components/FormFieldControl.vue'
import FormSection from '@/components/FormSection.vue'
import { Button } from '@/components/ui/button'
import { SALUTATIONS } from '@/features/renters/types'
import { useOwnerCountryLists } from '../composables/useOwnerCountryLists'
import { useWizardValues } from '../composables/useWizardValues'
import { ownerKind } from '../wizard'

/**
 * Who the owner is (maagi-ui's OwnerIdentityStep, first half), by kind:
 * a person and an optional designated contact; an organisation, its legal
 * form and legal representative; an estate, its representative and the
 * deceased (which can be completed later from the owner's page).
 */
const { t } = useI18n()
const values = useWizardValues()
const setCompanyName = useSetFieldValue<string>('company_name')
const kind = computed(() => ownerKind(values.value.owner_type))
const { legalForms, capacities } = useOwnerCountryLists()

const salutations = computed(() =>
  SALUTATIONS.map((value) => ({ value, label: t(`owners.salutations.${value}`) })),
)
const today = new Date().toISOString().slice(0, 10)

/** A person's designated contact starts folded unless one is already typed. */
const contactOpen = ref(!!values.value.manager_name)
watch(
  () => values.value.owner_type,
  () => (contactOpen.value = !!values.value.manager_name),
)

function fillEstateLabel() {
  const name = values.value.deceased_name?.trim()
  if (name) setCompanyName(t('owners.wizard.estate.labelTemplate', { name }))
}
const w = (key: string) => t(`owners.wizard.${key}`)
</script>

<template>
  <!-- A person -->
  <FormSection v-if="kind === 'person'" :title="w('person.title')" :description="w('person.subtitle')">
    <div class="grid gap-4 sm:grid-cols-[10rem_1fr_1fr]">
      <FormFieldControl name="salutation" :label="w('fields.salutation')" :options="salutations" />
      <FormFieldControl name="first_name" :label="t('owners.form.fields.firstName')" required />
      <FormFieldControl name="last_name" :label="t('owners.form.fields.lastName')" required />
    </div>
    <div class="grid gap-3">
      <Button type="button"
        variant="ghost"
        size="sm"
        class="-ml-2 w-fit"
        :aria-expanded="contactOpen"
        data-testid="owner-designated-toggle"
        @click="contactOpen = !contactOpen"
      >
        <component :is="contactOpen ? Minus : Plus" aria-hidden="true" />
        {{ w('designated.title') }}
      </Button>
      <div v-if="contactOpen" class="grid gap-4 sm:grid-cols-[10rem_1fr]">
        <FormFieldControl
          name="manager_salutation"
          :label="w('fields.salutation')"
          :options="salutations"
        />
        <FormFieldControl
          name="manager_name"
          :label="w('designated.name')"
          :description="w('designated.hint')"
        />
      </div>
    </div>
  </FormSection>

  <!-- An organisation -->
  <template v-else-if="kind === 'organization'">
    <FormSection :title="w('company.title')" :description="w('company.subtitle')">
      <div class="grid gap-4 sm:grid-cols-2">
        <FormFieldControl
          name="company_name"
          :label="t(`owners.form.entityName.${values.owner_type}`)"
          required
          class="sm:col-span-2"
        />
        <FormFieldControl
          name="display_name"
          :label="w('company.displayName')"
          :description="w('company.displayNameHint')"
        />
        <FormFieldControl
          v-if="legalForms.length"
          name="legal_form"
          :label="w('company.legalForm')"
          :options="legalForms"
        />
      </div>
    </FormSection>
    <FormSection :title="w('representative.title')" :description="w('representative.subtitle')">
      <div class="grid gap-4 sm:grid-cols-[10rem_1fr]">
        <FormFieldControl
          name="manager_salutation"
          :label="w('fields.salutation')"
          :options="salutations"
        />
        <FormFieldControl name="manager_name" :label="w('representative.name')" required />
        <FormFieldControl
          v-if="capacities.length"
          name="manager_capacity"
          :label="w('representative.capacity')"
          :options="capacities"
          class="sm:col-span-2 sm:max-w-sm"
        />
      </div>
    </FormSection>
  </template>

  <!-- An estate -->
  <template v-else>
    <FormSection :title="w('estate.title')" :description="w('estate.subtitle')">
      <div class="grid gap-2">
        <FormFieldControl
          name="company_name"
          :label="w('estate.label')"
          :placeholder="w('estate.labelPlaceholder')"
          required
        />
        <Button type="button"
          v-if="values.deceased_name?.trim()"
          variant="ghost"
          size="sm"
          class="-ml-2 w-fit"
          data-testid="owner-estate-fill"
          @click="fillEstateLabel"
        >
          <WandSparkles aria-hidden="true" />
          {{ w('estate.fillFromDeceased') }}
        </Button>
      </div>
      <div class="grid gap-4 sm:grid-cols-[10rem_1fr]">
        <FormFieldControl
          name="manager_salutation"
          :label="w('fields.salutation')"
          :options="salutations"
        />
        <FormFieldControl
          name="manager_name"
          :label="w('estate.representative')"
          :description="w('estate.representativeHint')"
          required
        />
      </div>
    </FormSection>
    <FormSection :title="w('estate.deceasedTitle')" :description="w('estate.deceasedSubtitle')">
      <div class="grid gap-4 sm:grid-cols-[10rem_1fr]">
        <FormFieldControl
          name="deceased_salutation"
          :label="w('fields.salutation')"
          :options="salutations"
        />
        <FormFieldControl name="deceased_name" :label="w('estate.deceasedName')" />
        <FormFieldControl
          name="death_date"
          type="date"
          :max="today"
          :label="w('estate.deathDate')"
          class="sm:col-start-2 sm:max-w-xs"
        />
        <FormFieldControl
          name="heir_count"
          :label="w('estate.heirCount')"
          class="sm:col-start-2 sm:max-w-40"
        />
      </div>
    </FormSection>
  </template>
</template>
