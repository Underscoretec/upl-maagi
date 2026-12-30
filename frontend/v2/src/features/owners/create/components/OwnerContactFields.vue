<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { Minus, Plus } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import FormFieldControl from '@/components/FormFieldControl.vue'
import FormSection from '@/components/FormSection.vue'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { FormControl, FormField, FormItem, FormLabel } from '@/components/ui/form'
import type { DuplicateMatch } from '../composables/useOwnerDuplicates'
import { useOwnerCountryLists } from '../composables/useOwnerCountryLists'
import { useWizardValues } from '../composables/useWizardValues'
import { ownerKind } from '../wizard'
import OwnerDuplicateNotice from './OwnerDuplicateNotice.vue'

/**
 * How to reach the owner (maagi-ui's OwnerIdentityStep, second half): email,
 * phones, a reminder when another owner already uses them, and the postal
 * address when the agency's country asks owners for one.
 */
withDefaults(
  defineProps<{
    emailMatches?: DuplicateMatch[]
    phoneMatches?: DuplicateMatch[]
    /** Offer "provide the address later" (not when editing, as in maagi-ui). */
    allowLater?: boolean
  }>(),
  { emailMatches: () => [], phoneMatches: () => [], allowLater: true },
)

const { t } = useI18n()
const values = useWizardValues()
const kind = computed(() => ownerKind(values.value.owner_type))
const { addressKinds, asksPostalAddress } = useOwnerCountryLists()

const emailLabel = computed(() =>
  t(
    kind.value === 'organization'
      ? 'owners.wizard.company.email'
      : kind.value === 'estate'
        ? 'owners.wizard.estate.representativeEmail'
        : 'owners.form.fields.email',
  ),
)
const secondOpen = ref(!!values.value.secondary_phone)
watch(
  () => values.value.secondary_phone,
  (v) => v && (secondOpen.value = true),
)
const address = (key: string) => t(`owners.wizard.address.${key}`)
</script>

<template>
  <FormSection :title="t('owners.wizard.contact.title')" :description="t('owners.wizard.contact.subtitle')">
    <div class="grid gap-4 sm:grid-cols-2">
      <div class="grid gap-2 sm:col-span-2">
        <FormFieldControl name="email" type="email" :label="emailLabel" required />
        <OwnerDuplicateNotice kind="email" :matches="emailMatches" />
      </div>
      <div class="grid gap-2">
        <FormFieldControl name="phone" type="tel" :label="t('owners.form.fields.phone')" />
        <OwnerDuplicateNotice kind="phone" :matches="phoneMatches" />
      </div>
      <FormFieldControl
        v-if="secondOpen"
        name="secondary_phone"
        type="tel"
        :label="t('owners.form.fields.secondaryPhone')"
      />
    </div>
    <Button type="button"
      v-if="!secondOpen"
      variant="ghost"
      size="sm"
      class="-ml-2 w-fit"
      data-testid="owner-add-phone"
      @click="secondOpen = true"
    >
      <Plus aria-hidden="true" />
      {{ t('owners.wizard.contact.addPhone') }}
    </Button>
  </FormSection>

  <FormSection
    v-if="asksPostalAddress"
    :title="address('title')"
    :description="address('subtitle')"
    data-testid="owner-postal-address"
  >
    <FormField v-if="allowLater" v-slot="{ value, handleChange }" name="postal_later" type="checkbox">
      <FormItem class="flex items-center gap-2">
        <FormControl>
          <Checkbox
            :model-value="value"
            data-testid="owner-postal-later"
            @update:model-value="handleChange"
          />
        </FormControl>
        <FormLabel class="font-normal">{{ address('later') }}</FormLabel>
      </FormItem>
    </FormField>
    <div v-if="!values.postal_later" class="grid gap-4 sm:grid-cols-2">
      <FormFieldControl
        v-if="addressKinds.length"
        name="address_kind"
        :label="address('kind')"
        :options="addressKinds"
        required
      />
      <FormFieldControl
        name="address_line1"
        :label="address(values.address_kind === 'po_box' ? 'poBox' : 'line1')"
        class="sm:col-span-2"
      />
      <FormFieldControl name="address_line2" :label="address('line2')" class="sm:col-span-2" />
      <FormFieldControl name="address_locality" :label="address('locality')" />
      <FormFieldControl name="address_region" :label="address('region')" />
      <FormFieldControl name="address_postal_code" :label="address('postalCode')" />
    </div>
    <p v-else class="flex items-center gap-2 text-sm text-muted-foreground">
      <Minus class="size-4" aria-hidden="true" />
      {{ address('laterNote') }}
    </p>
  </FormSection>
</template>
