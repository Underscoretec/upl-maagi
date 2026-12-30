<script setup lang="ts">
import { computed, ref } from 'vue'
import { CircleAlert } from '@lucide/vue'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'
import { z } from 'zod'

import FormFieldControl from '@/components/FormFieldControl.vue'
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
import { SALUTATIONS } from '@/features/renters/types'
import { phoneError } from '@/lib/phone'
import { toTypedSchema } from '@/lib/zodSchema'
import { createOwnerRepresentative, updateOwnerRepresentative } from '../api'
import { ownerErrorKey } from '../composables/useOwnerDetails'
import { useOwnerCountryLists } from '../create/composables/useOwnerCountryLists'
import type { OwnerRepresentative } from '../types'

/** Add or edit one of the owner's representatives. Mounted only while open. */
const props = defineProps<{
  ownerId: string
  representative: OwnerRepresentative | null
  /** The roles this owner can have (a person has no legal representative). */
  roles: readonly string[]
}>()
const emit = defineEmits<{ close: []; saved: [] }>()

const { t } = useI18n()
const { capacities } = useOwnerCountryLists()
const day = (value?: string | null) => value?.slice(0, 10) ?? ''
const current = props.representative

const schema = z
  .object({
    role: z.string().min(1),
    salutation: z.enum(['', ...SALUTATIONS]),
    capacity: z.string(),
    full_name: z
      .string()
      .trim()
      .min(1, { error: 'owners.representatives.errors.nameRequired' })
      .max(200, { error: 'owners.validation.tooLong' }),
    phone: z
      .string()
      .trim()
      .superRefine((value, ctx) => {
        const problem = value ? phoneError(value) : null
        if (problem) ctx.addIssue({ code: 'custom', message: problem })
      }),
    email: z
      .string()
      .trim()
      .refine((v) => v === '' || isEmail(v), { error: 'owners.validation.emailInvalid' }),
    effective_from: z.string(),
    effective_to: z.string(),
    is_primary: z.boolean(),
  })
  .refine((v) => !v.effective_from || !v.effective_to || v.effective_from <= v.effective_to, {
    path: ['effective_to'],
    error: 'owners.representatives.errors.badRange',
  })

const { handleSubmit, isSubmitting } = useForm({
  validationSchema: toTypedSchema(schema),
  initialValues: {
    role: current?.role ?? props.roles[0] ?? 'contact',
    salutation: (current?.salutation ?? '') as '',
    capacity: current?.capacity ?? '',
    full_name: current?.full_name ?? '',
    phone: current?.phone ?? '',
    email: current?.email ?? '',
    effective_from: day(current?.effective_from),
    effective_to: day(current?.effective_to),
    is_primary: current?.is_primary ?? false,
  },
})

const errorKey = ref<string | null>(null)
const roleOptions = computed(() =>
  props.roles.map((value) => ({ value, label: t(`owners.representatives.roles.${value}`) })),
)
const salutations = computed(() =>
  SALUTATIONS.map((value) => ({ value, label: t(`owners.salutations.${value}`) })),
)

const submit = handleSubmit(async (values) => {
  errorKey.value = null
  // The capacity is only sent when the country has a list of them.
  const { capacity, ...rest } = values
  const body = capacities.value.length ? { ...rest, capacity } : rest
  try {
    if (current) {
      // Empty strings clear what was saved.
      await updateOwnerRepresentative(props.ownerId, current.id, body)
    } else {
      await createOwnerRepresentative(
        props.ownerId,
        Object.fromEntries(Object.entries(body).filter(([, value]) => value !== '')),
      )
    }
    emit('saved')
  } catch (error) {
    errorKey.value = ownerErrorKey(error)
  }
})
const r = (key: string) => t(`owners.representatives.${key}`)
</script>

<template>
  <Dialog :open="true" @update:open="!isSubmitting && emit('close')">
    <DialogContent class="max-h-[90vh] overflow-y-auto sm:max-w-xl" data-testid="representative-dialog">
      <DialogHeader>
        <DialogTitle>{{ r(current ? 'editTitle' : 'add') }}</DialogTitle>
        <DialogDescription>{{ r('subtitle') }}</DialogDescription>
      </DialogHeader>
      <form id="representative-form" class="grid gap-4" novalidate @submit="submit">
        <Alert v-if="errorKey" variant="destructive" role="alert">
          <CircleAlert />
          <AlertDescription>{{ t(errorKey) }}</AlertDescription>
        </Alert>
        <div class="grid gap-4 sm:grid-cols-2">
          <FormFieldControl name="role" required :label="r('form.role')" :options="roleOptions" />
          <FormFieldControl
            v-if="capacities.length"
            name="capacity"
            :label="r('form.capacity')"
            :options="capacities"
          />
          <FormFieldControl
            name="salutation"
            :label="r('form.salutation')"
            :options="salutations"
          />
          <FormFieldControl name="full_name" :label="r('form.fullName')" required class="sm:col-span-2" />
          <FormFieldControl name="phone" type="tel" :label="r('form.phone')" />
          <FormFieldControl name="email" type="email" :label="r('form.email')" />
          <FormFieldControl name="effective_from" type="date" :label="r('form.from')" />
          <FormFieldControl name="effective_to" type="date" :label="r('form.to')" />
        </div>
        <FormField v-slot="{ value, handleChange }" name="is_primary" type="checkbox">
          <FormItem class="flex items-center gap-2">
            <FormControl>
              <Checkbox :model-value="value" data-testid="representative-primary" @update:model-value="handleChange" />
            </FormControl>
            <FormLabel class="font-normal">{{ r('form.primary') }}</FormLabel>
          </FormItem>
        </FormField>
      </form>
      <DialogFooter>
        <Button type="button" variant="outline" @click="emit('close')">{{ t('common.cancel') }}</Button>
        <Button type="submit" form="representative-form" :disabled="isSubmitting" data-testid="representative-save">
          <Spinner v-if="isSubmitting" />
          {{ r('form.save') }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
