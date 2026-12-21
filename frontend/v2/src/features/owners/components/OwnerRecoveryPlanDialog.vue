<script setup lang="ts">
import { computed, watch } from 'vue'
import { CircleAlert, LoaderCircle, Plus, Trash2 } from '@lucide/vue'
import { useFieldArray, useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'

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
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { formatMoney } from '@/lib/format'
import { toTypedSchema } from '@/lib/zodSchema'
import { toCreateRecoveryPlanPayload } from '../payload'
import { emptyRecoveryPlan, recoveryPlanFormSchema, type RecoveryPlanFormInput } from '../schemas'
import type { CreateRecoveryPlanPayload } from '../types'

/**
 * "Create recovery plan": the instalments in which an owner who owes the agency
 * will pay it back. It validates and builds the payload; the page sends it and
 * closes the dialog on success. The plan then waits for the agency owner to
 * approve it. It cannot be dismissed while the request runs, and the
 * instalments cannot add up to more than the debt (the backend checks too).
 */
const open = defineModel<boolean>('open', { required: true })
const props = defineProps<{
  pending: boolean
  errorKey: string | null
  /** What the owner owes, minor units of `currency`. */
  owed: number
  currency: string
}>()
const emit = defineEmits<{ submit: [payload: CreateRecoveryPlanPayload] }>()

const { t, locale } = useI18n()

const { handleSubmit, resetForm, submitCount, values, setFieldError } =
  useForm<RecoveryPlanFormInput>({
    validationSchema: toTypedSchema(recoveryPlanFormSchema),
    initialValues: emptyRecoveryPlan(),
  })
const { fields, push, remove } = useFieldArray<{ due_on: string; amount: string }>('instalments')

watch(open, (isOpen) => {
  if (isOpen) resetForm({ values: emptyRecoveryPlan() })
})

const digits = computed(() => {
  try {
    return (
      new Intl.NumberFormat('en', { style: 'currency', currency: props.currency }).resolvedOptions()
        .maximumFractionDigits ?? 2
    )
  } catch {
    return 2
  }
})
/** Sum of the instalments typed so far, in minor units (rows that are not amounts count as 0). */
const total = computed(() =>
  (values.instalments ?? []).reduce((sum, row) => {
    const n = Number(String(row?.amount ?? '').replace(',', '.'))
    return sum + (Number.isFinite(n) && n > 0 ? Math.round(n * 10 ** digits.value) : 0)
  }, 0),
)
const overDebt = computed(() => total.value > props.owed)
const fmt = (amount: number) => formatMoney({ amount, currency: props.currency }, locale.value)

const onSubmit = handleSubmit((formValues) => {
  if (props.pending) return
  if (overDebt.value) {
    setFieldError('instalments', 'owners.disbursements.plan.validation.exceedsDebt')
    return
  }
  emit('submit', toCreateRecoveryPlanPayload(formValues, props.currency))
})
const onOpenChange = (value: boolean) => {
  if (!props.pending) open.value = value
}
const live = computed(() => submitCount.value > 0)
</script>

<template>
  <Dialog :open="open" @update:open="onOpenChange">
    <DialogContent class="max-h-[90vh] overflow-y-auto sm:max-w-xl" data-testid="owner-plan-dialog">
      <DialogHeader>
        <DialogTitle>{{ t('owners.disbursements.plan.form.title') }}</DialogTitle>
        <DialogDescription>
          {{ t('owners.disbursements.plan.form.description', { owed: fmt(owed) }) }}
        </DialogDescription>
      </DialogHeader>

      <Alert v-if="errorKey" variant="destructive" role="alert" data-testid="owner-plan-error">
        <CircleAlert />
        <AlertDescription>{{ t(errorKey) }}</AlertDescription>
      </Alert>

      <form id="owner-plan-form" class="grid gap-4" novalidate @submit="onSubmit">
        <FormField
          v-slot="{ componentField }"
          name="agreement_ref"
          :validate-on-model-update="live"
        >
          <FormItem>
            <FormLabel>{{ t('owners.disbursements.plan.form.agreement') }}</FormLabel>
            <FormControl
              ><Input autocomplete="off" maxlength="100" v-bind="componentField"
            /></FormControl>
            <FormMessage />
          </FormItem>
        </FormField>

        <fieldset class="grid gap-2">
          <legend class="mb-1 text-sm font-medium">
            {{ t('owners.disbursements.plan.form.instalments') }}
          </legend>
          <div
            v-for="(field, index) in fields"
            :key="field.key"
            class="grid grid-cols-[1fr_1fr_auto] items-start gap-2"
            data-testid="owner-plan-instalment"
          >
            <FormField
              v-slot="{ componentField }"
              :name="`instalments[${index}].due_on`"
              :validate-on-model-update="live"
            >
              <FormItem>
                <FormLabel class="sr-only">{{
                  t('owners.disbursements.plan.form.dueOn')
                }}</FormLabel>
                <FormControl><Input type="date" v-bind="componentField" /></FormControl>
                <FormMessage />
              </FormItem>
            </FormField>
            <FormField
              v-slot="{ componentField }"
              :name="`instalments[${index}].amount`"
              :validate-on-model-update="live"
            >
              <FormItem>
                <FormLabel class="sr-only">{{
                  t('owners.disbursements.plan.form.amount')
                }}</FormLabel>
                <FormControl
                  ><Input
                    inputmode="decimal"
                    autocomplete="off"
                    :placeholder="t('owners.disbursements.plan.form.amount')"
                    v-bind="componentField"
                /></FormControl>
                <FormMessage />
              </FormItem>
            </FormField>
            <Button
              type="button"
              variant="outline"
              size="icon"
              :disabled="fields.length === 1"
              :aria-label="t('owners.disbursements.plan.form.remove')"
              @click="remove(index)"
            >
              <Trash2 />
            </Button>
          </div>
          <div class="flex flex-wrap items-center justify-between gap-2">
            <Button
              type="button"
              variant="outline"
              size="sm"
              class="rounded-full"
              :disabled="fields.length >= 60"
              data-testid="owner-plan-add"
              @click="push({ due_on: '', amount: '' })"
            >
              <Plus />{{ t('owners.disbursements.plan.form.add') }}
            </Button>
            <p
              class="text-xs"
              :class="overDebt ? 'text-destructive' : 'text-muted-foreground'"
              :role="overDebt ? 'alert' : undefined"
              data-testid="owner-plan-total"
            >
              {{
                t('owners.disbursements.plan.form.total', { total: fmt(total), owed: fmt(owed) })
              }}
            </p>
          </div>
        </fieldset>

        <FormField v-slot="{ componentField }" name="notes">
          <FormItem>
            <FormLabel>{{ t('owners.disbursements.plan.form.notes') }}</FormLabel>
            <FormControl
              ><Textarea rows="2" maxlength="1000" v-bind="componentField"
            /></FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
      </form>

      <DialogFooter>
        <Button variant="outline" shape="pill" :disabled="pending" @click="open = false">
          {{ t('common.cancel') }}
        </Button>
        <Button
          type="submit"
          form="owner-plan-form"
          shape="pill"
          :disabled="pending"
          data-testid="owner-plan-submit"
        >
          <LoaderCircle v-if="pending" class="animate-spin" aria-hidden="true" />
          {{ t('owners.disbursements.plan.form.submit') }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
