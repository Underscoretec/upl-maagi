<script setup lang="ts">
import { computed } from 'vue'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'
import { z } from 'zod'

import FormFieldControl from '@/components/FormFieldControl.vue'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Spinner } from '@/components/ui/spinner'
import { SALUTATIONS } from '@/features/renters/types'
import { phoneError } from '@/lib/phone'
import { toTypedSchema } from '@/lib/zodSchema'
import type { AssignContactInput } from '../composables/useOwnerBulk'

/**
 * "Assign contact" for the ticked owners (maagi-ui's OwnerAssignContactDialog):
 * the person becomes each owner's main contact. Mounted only while open.
 */
const props = defineProps<{ count: number; pending: boolean }>()
const emit = defineEmits<{ close: []; submit: [input: AssignContactInput] }>()
const { t } = useI18n()

const schema = z.object({
  salutation: z.enum(['', ...SALUTATIONS]),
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
})
const { handleSubmit } = useForm({
  validationSchema: toTypedSchema(schema),
  initialValues: { salutation: '' as const, full_name: '', phone: '' },
})
const salutations = computed(() =>
  SALUTATIONS.map((value) => ({ value, label: t(`owners.salutations.${value}`) })),
)
const submit = handleSubmit((values) => emit('submit', values))
</script>

<template>
  <Dialog :open="true" @update:open="!props.pending && emit('close')">
    <DialogContent class="sm:max-w-lg" data-testid="assign-contact-dialog">
      <DialogHeader>
        <DialogTitle>{{ t('owners.assignContact.title') }}</DialogTitle>
        <DialogDescription>
          {{ t('owners.assignContact.description', { n: count }, count) }}
        </DialogDescription>
      </DialogHeader>
      <form id="assign-contact-form" class="grid gap-4 sm:grid-cols-[9rem_1fr]" novalidate @submit="submit">
        <FormFieldControl name="salutation" :label="t('owners.wizard.fields.salutation')" :options="salutations" />
        <FormFieldControl name="full_name" :label="t('owners.assignContact.name')" required />
        <FormFieldControl name="phone" type="tel" :label="t('owners.assignContact.phone')" class="sm:col-span-2" />
      </form>
      <DialogFooter>
        <Button type="button" variant="outline" :disabled="pending" @click="emit('close')">
          {{ t('common.cancel') }}
        </Button>
        <Button type="submit" form="assign-contact-form" :disabled="pending" data-testid="assign-contact-save">
          <Spinner v-if="pending" />
          {{ t('owners.assignContact.save') }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
