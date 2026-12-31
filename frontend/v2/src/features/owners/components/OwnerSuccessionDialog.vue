<script setup lang="ts">
import { computed, ref } from 'vue'
import { CircleAlert } from '@lucide/vue'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'
import { z } from 'zod'

import FormFieldControl from '@/components/FormFieldControl.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { Spinner } from '@/components/ui/spinner'
import { Textarea } from '@/components/ui/textarea'
import { SALUTATIONS } from '@/features/renters/types'
import { toTypedSchema } from '@/lib/zodSchema'
import { saveOwnerSuccession } from '../api'
import { ownerErrorKey } from '../composables/useOwnerDetails'
import type { OwnerSuccessionCase, SuccessionDetailsPayload } from '../types'

/**
 * The succession's details (maagi-ui's OwnerSuccessionCard form), or "Report a
 * death" for a person: that opens a case and changes nothing else about the
 * owner. Mounted only while open; the parent reloads on `saved`.
 */
const props = defineProps<{
  ownerId: string
  current: OwnerSuccessionCase | null
  /** Report a death: prefilled with the owner's own name and title. */
  report?: { salutation: string; name: string }
}>()
const emit = defineEmits<{ close: []; saved: [] }>()

const { t } = useI18n()
const today = new Date().toISOString().slice(0, 10)
const day = (value?: string | null) => value?.slice(0, 10) ?? ''
const notFuture = (v: string) => !v || v <= today

const schema = z.object({
  salutation: z.enum(['', ...SALUTATIONS]),
  deceased_name: z.string().trim().max(200, { error: 'owners.validation.tooLong' }),
  death_date: z.string().refine(notFuture, { error: 'owners.wizard.errors.deathDateFuture' }),
  reported_on: z.string().refine(notFuture, { error: 'owners.succession.errors.reportedFuture' }),
  heir_count: z
    .string()
    .trim()
    .refine((v) => !v || /^[0-9]{1,3}$/.test(v), { error: 'owners.wizard.errors.heirCount' }),
  notes: z.string().trim().max(2000, { error: 'owners.validation.tooLong' }),
})

const c = props.current
const { handleSubmit, isSubmitting } = useForm({
  validationSchema: toTypedSchema(schema),
  initialValues: {
    salutation: (props.report?.salutation ?? c?.deceased_salutation ?? '') as '',
    deceased_name: props.report?.name ?? c?.deceased_name ?? '',
    death_date: day(c?.death_date),
    reported_on: day(c?.reported_on),
    heir_count: c?.heir_count ? String(c.heir_count) : '',
    notes: c?.notes ?? '',
  },
})
const salutations = computed(() =>
  SALUTATIONS.map((value) => ({ value, label: t(`owners.salutations.${value}`) })),
)
const errorKey = ref<string | null>(null)

/** Only what changed or was given; a value that was saved and is now empty is cleared. */
function body(values: z.output<typeof schema>): SuccessionDetailsPayload {
  const out: SuccessionDetailsPayload = {}
  if (values.salutation || c?.deceased_salutation) out.deceased_salutation = values.salutation
  if (values.deceased_name || c?.deceased_name) out.deceased_name = values.deceased_name
  if (values.death_date || c?.death_date) out.death_date = values.death_date
  if (values.reported_on) out.reported_on = values.reported_on
  const heirs = Number.parseInt(values.heir_count, 10)
  if (Number.isFinite(heirs) && heirs > 0) out.heir_count = heirs
  else if (c?.heir_count) out.heir_count = 0
  if (values.notes || c?.notes) out.notes = values.notes
  return out
}

const submit = handleSubmit(async (values) => {
  errorKey.value = null
  try {
    await saveOwnerSuccession(props.ownerId, body(values))
    emit('saved')
  } catch (error) {
    errorKey.value = ownerErrorKey(error)
  }
})
const s = (key: string) => t(`owners.succession.${key}`)
</script>

<template>
  <Dialog :open="true" @update:open="!isSubmitting && emit('close')">
    <DialogContent class="max-h-[90vh] overflow-y-auto sm:max-w-xl" data-testid="succession-dialog">
      <DialogHeader>
        <DialogTitle>{{ s(report ? 'report.title' : 'form.title') }}</DialogTitle>
        <DialogDescription>{{ s(report ? 'report.explain' : 'subtitle') }}</DialogDescription>
      </DialogHeader>
      <form id="succession-form" class="grid gap-4" novalidate @submit="submit">
        <Alert v-if="errorKey" variant="destructive" role="alert">
          <CircleAlert />
          <AlertDescription>{{ t(errorKey) }}</AlertDescription>
        </Alert>
        <div class="grid gap-4 sm:grid-cols-[8rem_1fr]">
          <FormFieldControl name="salutation" :label="s('form.salutation')" :options="salutations" />
          <FormFieldControl name="deceased_name" :label="s('form.deceasedName')" />
          <FormFieldControl
            name="death_date"
            type="date"
            :max="today"
            :label="s('form.deathDate')"
            class="sm:col-span-2 sm:max-w-xs"
          />
          <template v-if="!report">
            <FormFieldControl
              name="reported_on"
              type="date"
              :max="today"
              :label="s('form.reportedOn')"
              class="sm:col-span-2 sm:max-w-xs"
            />
            <FormFieldControl
              name="heir_count"
              :label="s('form.heirCount')"
              class="sm:col-span-2 sm:max-w-40"
            />
          </template>
        </div>
        <FormField v-slot="{ componentField }" name="notes">
          <FormItem>
            <FormLabel>{{ s('form.notes') }}</FormLabel>
            <FormControl>
              <Textarea v-bind="componentField" rows="2" data-testid="field-notes" />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
      </form>
      <DialogFooter>
        <Button type="button" variant="outline" @click="emit('close')">{{ t('common.cancel') }}</Button>
        <Button type="submit" form="succession-form" :disabled="isSubmitting" data-testid="succession-save">
          <Spinner v-if="isSubmitting" />
          {{ s(report ? 'report.save' : 'form.save') }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
