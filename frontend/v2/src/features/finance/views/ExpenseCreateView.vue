<script setup lang="ts">
import { computed, ref, shallowRef, useTemplateRef } from 'vue'
import { ArrowLeft, CircleAlert, LoaderCircle } from '@lucide/vue'
import { useQueryClient } from '@tanstack/vue-query'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import { useAgencyCurrency } from '@/features/agency/useAgencyCurrency'
import { useRoute, useRouter } from 'vue-router'

import ConfirmLeaveDialog from '@/components/ConfirmLeaveDialog.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { useLeaveGuard } from '@/composables/useLeaveGuard'
import { useToast } from '@/composables/useToast'
import { toTypedSchema } from '@/lib/zodSchema'
import { ownerKeys } from '@/features/owners/api'
import { createExpense, financeKeys } from '../api'
import ExpenseFormFields from '../components/ExpenseFormFields.vue'
import ExpenseStepper from '../components/ExpenseStepper.vue'
import ExpenseSummaryAside from '../components/ExpenseSummaryAside.vue'
import { provideExpenseNames } from '../composables/useExpenseNames'
import { EXPENSE_STEPS, stepOfField, useExpenseWizard } from '../composables/useExpenseWizard'
import { createExpenseErrorKey } from '../errors'
import { toCreateExpensePayload } from '../payload'
import { uploadReceipt } from '../receipts'
import { createExpenseSchema, emptyCreateExpense } from '../schemas'

/**
 * Finance → Expenses → New expense: POST /expenses (financial:create).
 * In four steps, the last one a review. The expense is created as a draft; the
 * page that follows is its own, from where it can be submitted and approved.
 */
const { t } = useI18n()
const { currency: agencyCurrency } = useAgencyCurrency()
const router = useRouter()
const route = useRoute()
const queryClient = useQueryClient()
const toast = useToast()
/** Picked on the last step, uploaded once the expense exists. */
const receipts = shallowRef<File[]>([])

/** `?owner=` (from an owner's Expenses tab) pre-selects the owner; anything odd is ignored. */
function presetOwner() {
  const value = route.query.owner
  return typeof value === 'string' && /^[A-Za-z0-9_-]+$/.test(value) ? value : ''
}

const form = useForm({
  validationSchema: toTypedSchema(createExpenseSchema),
  initialValues: { ...emptyCreateExpense(agencyCurrency.value), owner_id: presetOwner() },
  // Switching the bearer hides fields: keep what was typed in them.
  keepValuesOnUnmount: true,
})
const { handleSubmit, isSubmitting, meta } = form

// The names behind chosen ids, shared by the fields and the summary.
provideExpenseNames()
const panel = useTemplateRef<HTMLElement>('panel')
const wizard = useExpenseWizard(form, panel)
const { step, reached, last } = wizard

const guard = useLeaveGuard(
  computed(() => (meta.value.dirty || receipts.value.length > 0) && !isSubmitting.value),
)
const errorKey = ref<string | null>(null)

const create = handleSubmit(
  async (values) => {
    errorKey.value = null
    try {
      const payload = toCreateExpensePayload(values)
      const expense = await createExpense(payload)
      guard.release()
      // The expense exists from here: a receipt that fails is added from its page.
      let notAttached = 0
      for (const file of receipts.value) {
        await uploadReceipt(expense.id, file).catch(() => notAttached++)
      }
      if (notAttached) toast.error(t('finance.receipts.notAttached', notAttached))
      await queryClient.invalidateQueries({ queryKey: financeKeys.all })
      // The owner's Expenses tab and its figures change with a new expense.
      if (payload.bearerId) {
        await queryClient.invalidateQueries({ queryKey: ownerKeys.expenses(payload.bearerId) })
      }
      // Started from an owner's tab: stay with that owner. Else the expense's own page.
      const fromOwnerTab =
        !notAttached && payload.bearerType === 'owner' && payload.bearerId === presetOwner()
      await router.push(
        fromOwnerTab
          ? {
              name: 'agency.owners.expense',
              params: { id: payload.bearerId!, expenseId: expense.id },
            }
          : { name: 'agency.expenses.view', params: { id: expense.id } },
      )
    } catch (error) {
      errorKey.value = createExpenseErrorKey(error)
    }
  },
  // Show the earliest step that has something to fix.
  ({ errors }) => {
    const steps = Object.keys(errors).map(stepOfField)
    if (steps.length) void wizard.show(Math.min(...steps))
  },
)

/** Enter and the main button move on; only the review step records. */
function onSubmit() {
  if (step.value < last) void wizard.goTo(step.value + 1)
  else if (!isSubmitting.value) void create()
}
</script>

<template>
  <div
    class="@container mx-auto grid w-full max-w-screen-2xl min-w-0 gap-4 py-2 **:data-[slot=form-label]:text-table"
  >
    <header class="flex items-start gap-3">
      <Button
        variant="outline"
        size="icon-sm"
        class="mt-0.5 shrink-0 rounded-full"
        :aria-label="t('finance.create.back')"
        data-testid="expense-form-leave"
        @click="router.back()"
      >
        <ArrowLeft />
      </Button>
      <div class="grid min-w-0 gap-1">
        <h1 class="text-xl font-semibold tracking-tight">{{ t('finance.create.title') }}</h1>
        <p class="text-table text-muted-foreground">{{ t('finance.create.description') }}</p>
      </div>
    </header>

    <Alert v-if="errorKey" variant="destructive" role="alert" data-testid="expense-form-error">
      <CircleAlert />
      <AlertDescription>{{ t(errorKey) }}</AlertDescription>
    </Alert>

    <!-- Wide screens: the steps, the form, and what has been entered so far. -->
    <div
      class="grid items-start gap-5 @3xl:grid-cols-[11rem_minmax(0,1fr)] @5xl:grid-cols-[12rem_minmax(0,1fr)_16rem]"
    >
      <ExpenseStepper
        :current="step"
        :reached="reached"
        class="@3xl:sticky @3xl:top-4 @3xl:rounded-xl @3xl:border @3xl:bg-card @3xl:p-3"
        @go="wizard.goTo"
      />

      <form
        class="overflow-clip rounded-xl border bg-card shadow-xs"
        novalidate
        data-testid="expense-form"
        @submit.prevent="onSubmit"
      >
        <div
          ref="panel"
          tabindex="-1"
          class="@container grid scroll-mt-4 gap-4 p-3 outline-none sm:p-5"
          :aria-labelledby="'expense-step-title'"
          role="group"
        >
          <header class="grid gap-1">
            <h2 id="expense-step-title" class="text-base font-semibold tracking-tight">
              {{ t(`finance.create.stepTitles.${EXPENSE_STEPS[step]}`) }}
            </h2>
            <p class="text-table text-muted-foreground">
              {{ t(`finance.create.stepHints.${EXPENSE_STEPS[step]}`) }}
            </p>
          </header>
          <ExpenseFormFields v-model:receipts="receipts" :step="step" @edit="wizard.goTo" />
        </div>

        <div
          class="sticky bottom-0 z-10 flex flex-wrap items-center justify-end gap-2 border-t bg-card px-3 py-3 sm:px-5"
        >
          <Button
            v-if="step > 0"
            variant="outline"
            shape="pill"
            type="button"
            class="mr-auto"
            :disabled="isSubmitting"
            data-testid="expense-form-back"
            @click="wizard.goTo(step - 1)"
          >
            <ArrowLeft />{{ t('finance.create.previous') }}
          </Button>
          <Button variant="ghost" shape="pill" type="button" @click="router.back()">
            {{ t('finance.create.cancel') }}
          </Button>
          <!-- The second click of a double click must not land on the next step's button. -->
          <Button
            type="submit"
            shape="pill"
            class="px-6"
            :disabled="isSubmitting"
            :data-testid="step < last ? 'expense-form-next' : 'expense-form-submit'"
            @click="$event.detail > 1 && $event.preventDefault()"
          >
            <LoaderCircle v-if="isSubmitting" class="animate-spin" aria-hidden="true" />
            {{
              t(
                step < last
                  ? 'finance.create.next'
                  : isSubmitting
                    ? 'finance.create.submitting'
                    : 'finance.create.submit',
              )
            }}
          </Button>
        </div>
      </form>

      <ExpenseSummaryAside :reached="reached" class="hidden @5xl:sticky @5xl:top-4 @5xl:grid" />
    </div>

    <ConfirmLeaveDialog :open="guard.open.value" @stay="guard.stay" @leave="guard.leave" />
  </div>
</template>
