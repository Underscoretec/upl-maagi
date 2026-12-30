<script setup lang="ts">
import { computed, watch } from 'vue'
import { LoaderCircle, CircleAlert } from '@lucide/vue'
import { useMutation, useQueryClient } from '@tanstack/vue-query'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import PhoneInput from '@/components/PhoneInput.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select'
import { Textarea } from '@/components/ui/textarea'
import { useToast } from '@/composables/useToast'
import { vendorKeys } from '@/features/vendors/api'
import { toTypedSchema } from '@/lib/zodSchema'
import { categoryLabel } from '../display'
import {
  BUSINESS_TYPES,
  contractorErrorKey,
  contractorKeys,
  contractorSchema,
  contractorValues,
  createContractor,
  SPECIALTIES,
  updateContractor,
  type ContractorValues,
} from '../requests/contractors'
import type { Contractor } from '../requests/types'

/**
 * A contractor's form: registers one (here and inside the assign dialog), or
 * changes `contractor`. `withNotes` adds the notes of the contractors page.
 */
const props = defineProps<{ contractor?: Contractor; withNotes?: boolean }>()
const emit = defineEmits<{
  saved: [id: string]
  cancel: []
  dirty: [value: boolean]
  busy: [value: boolean]
}>()

const { t, te } = useI18n()
const toast = useToast()
const queryClient = useQueryClient()

const form = useForm<ContractorValues>({
  initialValues: contractorValues(props.contractor),
  validationSchema: toTypedSchema(contractorSchema),
})

const mutation = useMutation({
  mutationFn: (values: ContractorValues) =>
    props.contractor ? updateContractor(props.contractor, values) : createContractor(values),
  onSuccess: async (data) => {
    await queryClient.invalidateQueries({ queryKey: contractorKeys.all })
    // Each contractor is also listed as a vendor.
    void queryClient.invalidateQueries({ queryKey: vendorKeys.all })
    toast.success(
      t(
        props.contractor
          ? 'maintenance.contractors.form.updated'
          : 'maintenance.requests.contractor.done',
      ),
    )
    emit('saved', data?.id ?? props.contractor?.id ?? '')
  },
})
watch(
  () => form.meta.value.dirty,
  (value) => emit('dirty', value),
)
watch(mutation.isPending, (value) => emit('busy', value))

/** What the record already holds stays selectable, even if we do not offer it. */
const types = computed(() => [
  ...new Set([...BUSINESS_TYPES, props.contractor?.businessType ?? ''].filter(Boolean)),
])
const specialties = computed(() => [
  ...new Set([...SPECIALTIES, ...(props.contractor?.specialties ?? [])]),
])
const typeLabel = (type: string) =>
  te(`maintenance.requests.contractor.types.${type}`)
    ? t(`maintenance.requests.contractor.types.${type}`)
    : type
const submit = form.handleSubmit((values) => {
  if (!mutation.isPending.value) mutation.mutate(values)
})

const toggle = (list: string[] = [], value: string) =>
  list.includes(value) ? list.filter((item) => item !== value) : [...list, value]
</script>

<template>
  <form class="grid gap-4" novalidate data-testid="contractor-form" @submit="submit">
    <Alert v-if="mutation.error.value" variant="destructive" role="alert">
      <CircleAlert />
      <AlertDescription>{{ t(contractorErrorKey(mutation.error.value)) }}</AlertDescription>
    </Alert>
    <div class="grid items-start gap-4 sm:grid-cols-2">
      <FormField v-slot="{ componentField }" name="company_name">
        <FormItem>
          <FormLabel>{{ t('maintenance.requests.contractor.company') }} *</FormLabel>
          <FormControl>
            <Input v-bind="componentField" maxlength="200" data-testid="contractor-company" />
          </FormControl>
          <FormMessage />
        </FormItem>
      </FormField>
      <FormField v-slot="{ componentField }" name="contact_name">
        <FormItem>
          <FormLabel>{{ t('maintenance.requests.contractor.contact') }} *</FormLabel>
          <FormControl>
            <Input v-bind="componentField" maxlength="200" data-testid="contractor-contact" />
          </FormControl>
          <FormMessage />
        </FormItem>
      </FormField>
      <FormField v-slot="{ value, handleChange }" name="business_type">
        <FormItem>
          <FormLabel>{{ t('maintenance.requests.contractor.businessType') }} *</FormLabel>
          <FormControl>
            <NativeSelect
              class="w-full"
              :model-value="value"
              data-testid="contractor-type"
              @update:model-value="handleChange"
            >
              <NativeSelectOption value="">
                {{ t('maintenance.requests.create.select') }}
              </NativeSelectOption>
              <NativeSelectOption v-for="type in types" :key="type" :value="type">
                {{ typeLabel(type) }}
              </NativeSelectOption>
            </NativeSelect>
          </FormControl>
          <FormMessage />
        </FormItem>
      </FormField>
      <FormField v-slot="{ componentField }" name="email">
        <FormItem>
          <FormLabel>{{ t('maintenance.requests.contractor.email') }} *</FormLabel>
          <FormControl>
            <Input v-bind="componentField" type="email" data-testid="contractor-email" />
          </FormControl>
          <FormMessage />
        </FormItem>
      </FormField>
    </div>
    <FormField v-slot="{ componentField }" name="phone">
      <FormItem>
        <FormLabel>{{ t('maintenance.requests.contractor.phone') }} *</FormLabel>
        <FormControl>
          <PhoneInput v-bind="componentField" />
        </FormControl>
        <FormMessage />
      </FormItem>
    </FormField>
    <FormField v-slot="{ value, handleChange }" name="specialties">
      <FormItem>
        <FormLabel>{{ t('maintenance.requests.contractor.specialties') }} *</FormLabel>
        <div class="flex flex-wrap gap-1.5" role="group">
          <Button
            v-for="specialty in specialties"
            :key="specialty"
            type="button"
            size="sm"
            shape="pill"
            :variant="value?.includes(specialty) ? 'default' : 'outline'"
            :aria-pressed="!!value?.includes(specialty)"
            :data-testid="`specialty-${specialty}`"
            @click="handleChange(toggle(value, specialty))"
          >
            {{ categoryLabel(specialty, t) }}
          </Button>
        </div>
        <FormMessage />
      </FormItem>
    </FormField>
    <FormField v-slot="{ value, handleChange }" name="emergency_available">
      <FormItem class="flex items-center gap-2">
        <FormControl>
          <Checkbox :model-value="value" @update:model-value="handleChange" />
        </FormControl>
        <FormLabel class="font-normal">
          {{ t('maintenance.requests.contractor.emergency') }}
        </FormLabel>
      </FormItem>
    </FormField>
    <FormField v-if="withNotes" v-slot="{ componentField }" name="notes">
      <FormItem>
        <FormLabel>{{ t('maintenance.contractors.form.notes') }}</FormLabel>
        <FormControl>
          <Textarea
            v-bind="componentField"
            rows="3"
            maxlength="1000"
            :placeholder="t('maintenance.contractors.form.notesPlaceholder')"
            data-testid="contractor-notes"
          />
        </FormControl>
        <FormMessage />
      </FormItem>
    </FormField>
    <div class="flex justify-end gap-2">
      <Button
        type="button"
        variant="outline"
        :disabled="mutation.isPending.value"
        @click="emit('cancel')"
      >
        {{ t(withNotes ? 'common.cancel' : 'maintenance.requests.action.back') }}
      </Button>
      <Button
        type="submit"
        :disabled="mutation.isPending.value || (!!contractor && !form.meta.value.dirty)"
        data-testid="contractor-submit"
      >
        <LoaderCircle v-if="mutation.isPending.value" class="animate-spin" aria-hidden="true" />
        {{
          t(
            contractor
              ? 'maintenance.contractors.form.save'
              : 'maintenance.requests.contractor.register',
          )
        }}
      </Button>
    </div>
  </form>
</template>
