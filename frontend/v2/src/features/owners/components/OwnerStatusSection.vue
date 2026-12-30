<script setup lang="ts">
import { useI18n } from 'vue-i18n'

import FormSection from '@/components/FormSection.vue'
import {
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Label } from '@/components/ui/label'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import { useWizardValues } from '../create/composables/useWizardValues'

/** The owner's status on the edit page: active or inactive (pending is set by the backend). */
const { t } = useI18n()
const values = useWizardValues()
const EDITABLE_STATUSES = ['active', 'inactive'] as const
</script>

<template>
  <FormSection :title="t('owners.form.sections.status')">
    <FormField v-slot="{ componentField }" name="status">
      <FormItem>
        <FormLabel class="sr-only">{{ t('owners.form.fields.status') }}</FormLabel>
        <FormControl>
          <RadioGroup
            v-bind="componentField"
            class="grid gap-2 sm:grid-cols-2"
            data-testid="owner-status"
          >
            <Label
              v-for="status in EDITABLE_STATUSES"
              :key="status"
              class="flex cursor-pointer items-center gap-3 rounded-lg border p-3 font-normal transition-colors hover:bg-muted/50 has-data-checked:border-primary has-data-checked:bg-primary/5"
            >
              <RadioGroupItem :value="status" :data-testid="`owner-status-${status}`" />
              <span class="font-medium">{{ t(`owners.statuses.${status}`) }}</span>
            </Label>
          </RadioGroup>
        </FormControl>
        <FormDescription>
          {{ t(values.status === 'pending' ? 'owners.form.hints.pending' : 'owners.form.hints.status') }}
        </FormDescription>
        <FormMessage />
      </FormItem>
    </FormField>
  </FormSection>
</template>
