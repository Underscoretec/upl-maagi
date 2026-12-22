<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { CircleAlert } from '@lucide/vue'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import DatePicker from '@/components/DatePicker.vue'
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
import {
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Spinner } from '@/components/ui/spinner'
import { Textarea } from '@/components/ui/textarea'
import { addDays } from '@/features/leases/create/schema'
import { toTypedSchema } from '@/lib/zodSchema'
import { prospectErrorKey } from '../api'
import { proformaStepSchema, type ProformaStep, type ProformaStepValues } from '../schema'

/**
 * One step of the proforma: accept (with a justification when the terms need
 * approval), extend, revise, withdraw, approve or reject (with a note), or
 * create the lease once agreed. `run` performs it; the dialog shows failures.
 */
const props = defineProps<{
  step: ProformaStep
  justificationRequired?: boolean
  validUntil?: string | null
  run: (values: ProformaStepValues) => Promise<unknown>
}>()
const open = defineModel<boolean>('open', { required: true })

const { t } = useI18n()
const errorKey = ref<string | null>(null)

const { handleSubmit, isSubmitting, resetForm } = useForm({
  validationSchema: computed(() =>
    toTypedSchema(
      proformaStepSchema(props.step, {
        justificationRequired: !!props.justificationRequired,
        validUntil: props.validUntil,
      }),
    ),
  ),
  initialValues: { text: '', valid_until: '' },
})

watch(open, (isOpen) => {
  if (isOpen) {
    errorKey.value = null
    resetForm({ values: { text: '', valid_until: '' } })
  }
})

/** Which text the step asks for, if any. */
const textField = computed(() => {
  if (props.step === 'accept') return props.justificationRequired ? 'justification' : null
  if (props.step === 'extend') return 'reason'
  if (props.step === 'approve' || props.step === 'reject') return 'note'
  return null
})
const textRequired = computed(
  () => props.step === 'reject' || (props.step === 'accept' && !!props.justificationRequired),
)
const minDate = computed(() =>
  props.validUntil ? addDays(props.validUntil.slice(0, 10), 1) : undefined,
)
const destructive = computed(() => props.step === 'withdraw' || props.step === 'reject')
const titleKey = computed(() =>
  props.step === 'accept' && props.justificationRequired
    ? 'prospects.proforma.steps.acceptApproval'
    : `prospects.proforma.steps.${props.step}`,
)

const submit = handleSubmit(async (values) => {
  errorKey.value = null
  try {
    await props.run(values)
    open.value = false
  } catch (error) {
    errorKey.value = prospectErrorKey(error)
  }
})

function onOpenChange(value: boolean) {
  if (!isSubmitting.value) open.value = value
}
</script>

<template>
  <Dialog :open="open" @update:open="onOpenChange">
    <DialogContent class="sm:max-w-lg" data-testid="proforma-step-dialog">
      <DialogHeader>
        <DialogTitle>{{ t(`${titleKey}.title`) }}</DialogTitle>
        <DialogDescription>{{ t(`${titleKey}.description`) }}</DialogDescription>
      </DialogHeader>

      <Alert v-if="errorKey" variant="destructive" role="alert">
        <CircleAlert />
        <AlertDescription>{{ t(errorKey) }}</AlertDescription>
      </Alert>

      <form id="proforma-step-form" class="grid gap-4" novalidate @submit="submit">
        <FormField v-if="step === 'extend'" v-slot="{ componentField }" name="valid_until">
          <FormItem>
            <FormLabel>
              {{ t('prospects.proforma.fields.validUntil') }}<span class="text-destructive">*</span>
            </FormLabel>
            <FormControl>
              <DatePicker
                :min="minDate"
                data-testid="proforma-valid-until"
                v-bind="componentField"
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField v-if="textField" v-slot="{ componentField }" name="text">
          <FormItem>
            <FormLabel>
              {{ t(`prospects.proforma.fields.${textField}`)
              }}<span v-if="textRequired" class="text-destructive">*</span>
            </FormLabel>
            <FormControl>
              <Textarea rows="3" data-testid="proforma-step-text" v-bind="componentField" />
            </FormControl>
            <FormDescription v-if="textField === 'justification'">
              {{ t('prospects.proforma.fields.justificationHint') }}
            </FormDescription>
            <FormMessage />
          </FormItem>
        </FormField>
      </form>

      <DialogFooter>
        <Button variant="outline" :disabled="isSubmitting" @click="onOpenChange(false)">
          {{ t('common.cancel') }}
        </Button>
        <Button
          type="submit"
          form="proforma-step-form"
          :variant="destructive ? 'destructive' : 'default'"
          :disabled="isSubmitting"
          data-testid="proforma-step-confirm"
        >
          <Spinner v-if="isSubmitting" />
          {{ t(`${titleKey}.confirm`) }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
