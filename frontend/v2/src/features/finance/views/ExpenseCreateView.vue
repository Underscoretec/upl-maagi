<script setup lang="ts">
import { computed, ref } from 'vue'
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
import { toTypedSchema } from '@/lib/zodSchema'
import { ownerKeys } from '@/features/owners/api'
import { createExpense, financeKeys } from '../api'
import ExpenseFormFields from '../components/ExpenseFormFields.vue'
import { createExpenseErrorKey } from '../errors'
import { toCreateExpensePayload } from '../payload'
import { createExpenseSchema, emptyCreateExpense } from '../schemas'

/**
 * Finance → Expenses → New expense: POST /expenses (financial:create).
 * The expense is created as a draft; the page that follows is its own, from
 * where it can be submitted and approved.
 */
const { t } = useI18n()
const { currency: agencyCurrency } = useAgencyCurrency()
const router = useRouter()
const route = useRoute()
const queryClient = useQueryClient()

/** `?owner=` (from an owner's Expenses tab) pre-selects the owner; anything odd is ignored. */
function presetOwner() {
  const value = route.query.owner
  return typeof value === 'string' && /^[A-Za-z0-9_-]+$/.test(value) ? value : ''
}

const { handleSubmit, isSubmitting, meta } = useForm({
  validationSchema: toTypedSchema(createExpenseSchema),
  initialValues: { ...emptyCreateExpense(agencyCurrency.value), owner_id: presetOwner() },
  // Switching the bearer hides fields: keep what was typed in them.
  keepValuesOnUnmount: true,
})

const guard = useLeaveGuard(computed(() => meta.value.dirty && !isSubmitting.value))
const errorKey = ref<string | null>(null)

const onSubmit = handleSubmit(async (values) => {
  errorKey.value = null
  try {
    const payload = toCreateExpensePayload(values)
    const expense = await createExpense(payload)
    guard.release()
    await queryClient.invalidateQueries({ queryKey: financeKeys.all })
    // The owner's Expenses tab and its figures change with a new expense.
    if (payload.bearerId) {
      await queryClient.invalidateQueries({ queryKey: ownerKeys.expenses(payload.bearerId) })
    }
    await router.push(
      payload.bearerId
        ? {
            name: 'agency.owners.expense',
            params: { id: payload.bearerId, expenseId: expense.id },
          }
        : { name: 'agency.expenses' },
    )
  } catch (error) {
    errorKey.value = createExpenseErrorKey(error)
  }
})
</script>

<template>
  <div class="mx-auto grid w-full max-w-3xl gap-5 py-2">
    <header class="grid gap-3">
      <Button
        variant="ghost"
        size="sm"
        class="-ml-2 w-fit text-muted-foreground"
        @click="router.back()"
      >
        <ArrowLeft />
        {{ t('finance.create.back') }}
      </Button>
      <div class="grid gap-1">
        <h1 class="text-2xl font-semibold tracking-tight">{{ t('finance.create.title') }}</h1>
        <p class="text-sm text-muted-foreground">{{ t('finance.create.description') }}</p>
      </div>
    </header>

    <Alert v-if="errorKey" variant="destructive" role="alert" data-testid="expense-form-error">
      <CircleAlert />
      <AlertDescription>{{ t(errorKey) }}</AlertDescription>
    </Alert>

    <form class="grid gap-5" novalidate data-testid="expense-form" @submit="onSubmit">
      <ExpenseFormFields />

      <div class="flex flex-wrap items-center justify-end gap-2">
        <Button variant="outline" type="button" @click="router.back()">
          {{ t('finance.create.cancel') }}
        </Button>
        <Button type="submit" :disabled="isSubmitting" data-testid="expense-form-submit">
          <LoaderCircle v-if="isSubmitting" class="animate-spin" />
          {{ t(isSubmitting ? 'finance.create.submitting' : 'finance.create.submit') }}
        </Button>
      </div>
    </form>

    <ConfirmLeaveDialog :open="guard.open.value" @stay="guard.stay" @leave="guard.leave" />
  </div>
</template>
