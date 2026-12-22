<script setup lang="ts">
import { computed, watch } from 'vue'
import { CircleAlert, LoaderCircle } from '@lucide/vue'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import { useAgencyCurrency } from '@/features/agency/useAgencyCurrency'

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
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Textarea } from '@/components/ui/textarea'
import { toTypedSchema } from '@/lib/zodSchema'
import { toCreateExpensePayload } from '../payload'
import { emptyExpense, expenseFormSchema, type ExpenseFormInput } from '../schemas'
import { EXPENSE_CATEGORIES, type ApiExpense, type CreateOwnerExpensePayload } from '../types'

/**
 * "Record expense" on this owner's account. It validates and builds the
 * payload; the page sends it (so the same mutation state drives the error and
 * the busy button) and closes the dialog on success. It cannot be dismissed
 * while the request runs.
 */
const open = defineModel<boolean>('open', { required: true })
const props = defineProps<{
  pending: boolean
  errorKey: string | null
  /** Set to edit this (draft) expense; the category and the date are then read-only. */
  expense?: ApiExpense | null
}>()
const emit = defineEmits<{ submit: [payload: CreateOwnerExpensePayload] }>()

const { t } = useI18n()
const { currency: agencyCurrency } = useAgencyCurrency()

const editing = computed(() => !!props.expense)

/** The form's values: empty, or this expense's own (amount in major units). */
function initial(): ExpenseFormInput {
  const e = props.expense
  if (!e) return emptyExpense(agencyCurrency.value)
  return {
    category: e.category as ExpenseFormInput['category'],
    description: e.description,
    amount: String(e.amount.amount_major),
    currency: e.amount.currency,
    incurred_date: e.incurred_date.slice(0, 10),
    reference: e.reference ?? '',
  }
}

const { handleSubmit, resetForm, submitCount } = useForm({
  validationSchema: toTypedSchema(expenseFormSchema),
  initialValues: initial(),
  keepValuesOnUnmount: true,
})

// A fresh form each time it opens (the expense's own values when editing).
watch(open, (isOpen) => {
  if (isOpen) resetForm({ values: initial() })
})

const onSubmit = handleSubmit((values) => {
  if (!props.pending) emit('submit', toCreateExpensePayload(values))
})
const onOpenChange = (value: boolean) => {
  if (!props.pending) open.value = value
}
</script>

<template>
  <Dialog :open="open" @update:open="onOpenChange">
    <DialogContent class="sm:max-w-lg" data-testid="owner-expense-dialog">
      <DialogHeader>
        <DialogTitle>{{
          editing ? t('owners.expenses.form.editTitle') : t('owners.expenses.form.title')
        }}</DialogTitle>
        <DialogDescription>{{
          editing
            ? t('owners.expenses.form.editDescription')
            : t('owners.expenses.form.description')
        }}</DialogDescription>
      </DialogHeader>

      <Alert v-if="errorKey" variant="destructive" role="alert">
        <CircleAlert />
        <AlertDescription>{{ t(errorKey) }}</AlertDescription>
      </Alert>

      <form
        id="owner-expense-form"
        class="grid items-start gap-4 sm:grid-cols-2"
        novalidate
        @submit="onSubmit"
      >
        <FormField v-slot="{ componentField }" name="category">
          <FormItem class="sm:col-span-2">
            <FormLabel>{{ t('owners.expenses.form.category') }}</FormLabel>
            <Select v-bind="componentField" :disabled="editing">
              <FormControl>
                <SelectTrigger class="w-full"><SelectValue /></SelectTrigger>
              </FormControl>
              <SelectContent>
                <SelectItem v-for="c in EXPENSE_CATEGORIES" :key="c" :value="c">
                  {{ t(`owners.expenses.categories.${c}`) }}
                </SelectItem>
              </SelectContent>
            </Select>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField
          v-slot="{ componentField }"
          name="description"
          :validate-on-model-update="submitCount > 0"
        >
          <FormItem class="sm:col-span-2">
            <FormLabel
              >{{ t('owners.expenses.form.descriptionField')
              }}<span class="text-destructive">*</span></FormLabel
            >
            <FormControl
              ><Textarea rows="3" maxlength="2000" aria-required="true" v-bind="componentField"
            /></FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField
          v-slot="{ componentField }"
          name="amount"
          :validate-on-model-update="submitCount > 0"
        >
          <FormItem>
            <FormLabel
              >{{ t('owners.expenses.form.amount')
              }}<span class="text-destructive">*</span></FormLabel
            >
            <FormControl
              ><Input
                inputmode="decimal"
                autocomplete="off"
                aria-required="true"
                v-bind="componentField"
            /></FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField
          v-slot="{ componentField }"
          name="currency"
          :validate-on-model-update="submitCount > 0"
        >
          <FormItem>
            <FormLabel>{{ t('owners.expenses.form.currency') }}</FormLabel>
            <FormControl
              ><Input autocomplete="off" maxlength="3" v-bind="componentField"
            /></FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField
          v-slot="{ componentField }"
          name="incurred_date"
          :validate-on-model-update="submitCount > 0"
        >
          <FormItem>
            <FormLabel>{{ t('owners.expenses.form.date') }}</FormLabel>
            <FormControl
              ><Input type="date" :disabled="editing" v-bind="componentField"
            /></FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField
          v-slot="{ componentField }"
          name="reference"
          :validate-on-model-update="submitCount > 0"
        >
          <FormItem>
            <FormLabel>{{ t('owners.expenses.form.reference') }}</FormLabel>
            <FormControl
              ><Input autocomplete="off" maxlength="100" v-bind="componentField"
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
          form="owner-expense-form"
          shape="pill"
          :disabled="pending"
          data-testid="owner-expense-submit"
        >
          <LoaderCircle v-if="pending" class="animate-spin" aria-hidden="true" />
          {{ editing ? t('owners.expenses.form.save') : t('owners.expenses.form.submit') }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
