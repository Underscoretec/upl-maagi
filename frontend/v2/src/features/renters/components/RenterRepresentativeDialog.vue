<script setup lang="ts">
import { computed, ref } from 'vue'
import { CircleAlert } from '@lucide/vue'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'
import { z } from 'zod'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { FormControl, FormField, FormItem, FormLabel } from '@/components/ui/form'
import { Spinner } from '@/components/ui/spinner'
import { isEmail } from '@/features/auth/schemas'
import { phoneError } from '@/lib/phone'
import { toTypedSchema } from '@/lib/zodSchema'
import { renterErrorKey } from '../errors'
import {
  createRepresentative,
  REPRESENTATIVE_ROLES,
  updateRepresentative,
  type ApiRepresentative,
} from '../representatives'
import { SALUTATIONS } from '../types'
import RenterFormField from './RenterFormField.vue'

/** Add or edit one representative. Mounted only while open. */
const props = defineProps<{
  renterId: string
  representative: ApiRepresentative | null
  defaultRole: string
}>()
const emit = defineEmits<{ close: []; saved: [] }>()

const { t } = useI18n()
const day = (value?: string | null) => value?.slice(0, 10) ?? ''
const current = props.representative

const schema = z
  .object({
    role: z.string().min(1),
    salutation: z.string(),
    full_name: z
      .string()
      .trim()
      .min(1, { error: 'renters.validation.required' })
      .max(200, { error: 'renters.validation.tooLong' }),
    phone: z
      .string()
      .trim()
      .superRefine((value, ctx) => {
        const problem = value && phoneError(value)
        if (problem) ctx.addIssue({ code: 'custom', message: problem })
      }),
    email: z
      .string()
      .trim()
      .refine((v) => v === '' || isEmail(v), { error: 'renters.validation.email' }),
    effective_from: z.string(),
    effective_to: z.string(),
    is_primary: z.boolean(),
  })
  .refine((v) => !v.effective_from || !v.effective_to || v.effective_from <= v.effective_to, {
    path: ['effective_to'],
    error: 'renters.representatives.badRange',
  })

const { handleSubmit, isSubmitting } = useForm({
  validationSchema: toTypedSchema(schema),
  initialValues: {
    role: current?.role ?? props.defaultRole,
    salutation: current?.salutation ?? '',
    full_name: current?.full_name ?? '',
    phone: current?.phone ?? '',
    email: current?.email ?? '',
    effective_from: day(current?.effective_from),
    effective_to: day(current?.effective_to),
    is_primary: current?.is_primary ?? false,
  },
})

const errorKey = ref<string | null>(null)
const roles = computed(() =>
  REPRESENTATIVE_ROLES.map((value) => ({
    value,
    label: t(`renters.representatives.roles.${value}`),
  })),
)
const salutations = computed(() =>
  SALUTATIONS.map((value) => ({ value, label: t(`renters.salutations.${value}`) })),
)

const submit = handleSubmit(async (values) => {
  errorKey.value = null
  try {
    if (current) {
      // Empty strings clear what was saved.
      await updateRepresentative(props.renterId, current.id, values)
    } else {
      await createRepresentative(
        props.renterId,
        Object.fromEntries(
          Object.entries(values).filter(([, value]) => value !== ''),
        ) as typeof values,
      )
    }
    emit('saved')
  } catch (error) {
    errorKey.value = renterErrorKey(error)
  }
})
</script>

<template>
  <Dialog :open="true" @update:open="!isSubmitting && emit('close')">
    <DialogContent class="max-h-[90vh] overflow-y-auto sm:max-w-xl">
      <DialogHeader>
        <DialogTitle>
          {{ t(current ? 'renters.representatives.edit' : 'renters.representatives.add') }}
        </DialogTitle>
        <DialogDescription>{{ t('renters.representatives.subtitle') }}</DialogDescription>
      </DialogHeader>
      <form class="grid gap-4" novalidate data-testid="representative-form" @submit="submit">
        <Alert v-if="errorKey" variant="destructive" role="alert">
          <CircleAlert />
          <AlertDescription>{{ t(errorKey) }}</AlertDescription>
        </Alert>
        <div class="grid gap-4 sm:grid-cols-2">
          <RenterFormField
            name="role"
            required
            :label="t('renters.representatives.role')"
            :options="roles"
          />
          <RenterFormField
            name="salutation"
            :label="t('renters.edit.title_')"
            :options="salutations"
          />
          <RenterFormField
            name="full_name"
            :label="t('renters.representatives.fullName')"
            class="sm:col-span-2"
          />
          <RenterFormField name="phone" type="tel" :label="t('renters.detail.fields.phone')" />
          <RenterFormField name="email" type="email" :label="t('renters.detail.fields.email')" />
          <RenterFormField
            name="effective_from"
            type="date"
            :label="t('renters.representatives.from')"
          />
          <RenterFormField
            name="effective_to"
            type="date"
            :label="t('renters.representatives.to')"
          />
        </div>
        <FormField v-slot="{ value, handleChange }" name="is_primary">
          <FormItem class="flex items-center gap-2">
            <FormControl>
              <Checkbox :model-value="value" @update:model-value="handleChange" />
            </FormControl>
            <FormLabel>{{ t('renters.representatives.primaryForRole') }}</FormLabel>
          </FormItem>
        </FormField>
        <DialogFooter>
          <Button type="button" variant="outline" shape="pill" @click="emit('close')">
            {{ t('common.cancel') }}
          </Button>
          <Button type="submit" shape="pill" :disabled="isSubmitting">
            <Spinner v-if="isSubmitting" />{{ t('renters.representatives.save') }}
          </Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
</template>
