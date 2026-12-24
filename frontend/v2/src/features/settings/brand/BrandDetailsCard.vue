<script setup lang="ts">
import { useI18n } from 'vue-i18n'

import FormSection from '@/components/FormSection.vue'
import PhoneInput from '@/components/PhoneInput.vue'
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { TEXT_LIMITS } from './schema'

/** The company as it signs its documents. Fields of the surrounding form. */
defineProps<{ validateLive: boolean }>()

const { t } = useI18n()

const FIELDS = [
  { name: 'company_name', autocomplete: 'organization', wide: false },
  { name: 'company_tagline', autocomplete: 'off', wide: false },
  { name: 'company_email', type: 'email', autocomplete: 'email', wide: false },
  { name: 'company_phone', phone: true, autocomplete: 'tel', wide: false },
  { name: 'company_website', type: 'url', autocomplete: 'url', wide: false, example: true },
  { name: 'tax_id', autocomplete: 'off', wide: false },
  { name: 'company_address', multiline: true, autocomplete: 'street-address', wide: true },
] as const
</script>

<template>
  <FormSection
    :title="t('settings.brand.details.title')"
    :description="t('settings.brand.details.description')"
  >
    <div class="grid gap-4 sm:grid-cols-2">
      <FormField
        v-for="field in FIELDS"
        :key="field.name"
        v-slot="{ componentField }"
        :name="field.name"
        :validate-on-model-update="validateLive"
      >
        <FormItem class="content-start" :class="field.wide && 'sm:col-span-2'">
          <FormLabel>{{ t(`settings.brand.fields.${field.name}`) }}</FormLabel>
          <FormControl>
            <PhoneInput v-if="'phone' in field" v-bind="componentField" />
            <Textarea
              v-else-if="'multiline' in field"
              v-bind="componentField"
              rows="3"
              :maxlength="TEXT_LIMITS[field.name]"
              :autocomplete="field.autocomplete"
              :data-testid="`brand-${field.name}`"
            />
            <Input
              v-else
              v-bind="componentField"
              :type="'type' in field ? field.type : 'text'"
              :maxlength="TEXT_LIMITS[field.name]"
              :autocomplete="field.autocomplete"
              :spellcheck="'type' in field ? false : undefined"
              :placeholder="'example' in field ? 'https://www.example.com' : undefined"
              :data-testid="`brand-${field.name}`"
            />
          </FormControl>
          <FormMessage />
        </FormItem>
      </FormField>
    </div>
  </FormSection>
</template>
