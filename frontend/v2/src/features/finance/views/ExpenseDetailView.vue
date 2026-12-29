<script setup lang="ts">
import { ArrowLeft, CircleAlert } from '@lucide/vue'
import { computed } from 'vue'
import { useQueryClient } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'

import ConfirmActionDialog from '@/components/ConfirmActionDialog.vue'
import ProgressSteps from '@/components/ProgressSteps.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { useAuthStore } from '@/features/auth/store'
import { expenseStatusVariant } from '@/features/owners/display'
import { financeKeys } from '../api'
import ExpenseActions from '../components/ExpenseActions.vue'
import ExpenseOverview from '../components/ExpenseOverview.vue'
import ExpenseTimeline from '../components/ExpenseTimeline.vue'
import ExpenseReceipts from '../components/ExpenseReceipts.vue'
import { useExpenseDelete } from '../composables/useExpenseDelete'
import { useExpenseDetail } from '../composables/useExpenseDetail'
import { useExpenseFacts } from '../composables/useExpenseFacts'

/**
 * Finance → Expenses → one expense (`finance/expenses/:id`), whoever bears it:
 * its details, history, and what its status allows. The owner's expense page
 * (`owners/:id/expenses/:expenseId`) is this page too, with `ownerId` set.
 */
const props = defineProps<{
  id: string
  /** Show the expense only if this owner bears it, and go back to their tab. */
  ownerId?: string
}>()

const { t } = useI18n()
const auth = useAuthStore()
const router = useRouter()
const queryClient = useQueryClient()

/**
 * Back to the list as it was left (its filters and page are in the URL) when
 * that is where we came from; else (a shared link, a new expense) the plain list.
 */
const list = props.ownerId
  ? { name: 'agency.owners.detail', params: { id: props.ownerId }, query: { tab: 'expenses' } }
  : { name: 'agency.expenses' }
const listPath = router.resolve(list).path
const cameFrom = router.options.history.state.back
// Opened from a vendor's expenses: back to that vendor.
const vendors = `${router.resolve({ name: 'agency.vendors' }).path}/`
const backTo =
  typeof cameFrom === 'string' &&
  (cameFrom.split('?')[0] === listPath || cameFrom.startsWith(vendors))
    ? cameFrom
    : list

const detail = useExpenseDetail(
  () => props.id,
  () => props.ownerId,
)
const { expense, query, loadErrorKey } = detail
const { facts, events, label, money } = useExpenseFacts(expense, () => ({
  ownerId: detail.ownerId.value,
  ownerName: detail.ownerName.value,
  propertyName: detail.propertyName.value,
  lease: detail.lease.value,
  methods: detail.methods.value,
}))

/** The usual path. A rejected or voided expense has left it, and says so instead. */
const PATH = ['draft', 'pending_approval', 'approved', 'paid']
const progress = computed(() => PATH.indexOf(expense.value?.status ?? ''))
const steps = computed(() => PATH.map((id) => ({ id, label: label('statuses', id) })))
const stopped = computed(() => {
  const status = expense.value?.status
  return status === 'rejected' || status === 'voided' || status === 'void' ? status : null
})

const remove = useExpenseDelete({
  onAllDeleted: () => {
    // Not asked again: it is gone.
    queryClient.removeQueries({ queryKey: financeKeys.expense(props.id), exact: true })
    void router.replace(backTo)
  },
})
</script>

<template>
  <div
    class="@container mx-auto grid w-full min-w-0 max-w-screen-2xl grid-cols-1 gap-3 py-2"
    data-testid="expense-page"
  >
    <header class="flex items-start gap-3">
      <Button variant="outline" size="icon-sm" class="mt-0.5 shrink-0 rounded-full" as-child>
        <RouterLink :to="backTo" :aria-label="t('finance.detail.back')" data-testid="expense-back">
          <ArrowLeft />
        </RouterLink>
      </Button>
      <div v-if="expense" class="grid min-w-0 gap-1">
        <div class="flex flex-wrap items-center gap-x-3 gap-y-1">
          <h1 class="text-xl font-semibold tracking-tight wrap-anywhere">
            {{ expense.description }}
          </h1>
          <Badge :variant="expenseStatusVariant(expense.status)" data-testid="expense-status">
            {{ label('statuses', expense.status) }}
          </Badge>
        </div>
        <p class="text-table text-muted-foreground">
          {{ label('categories', expense.category) }} ·
          {{ label('bearers', expense.bearer_type) }}
        </p>
      </div>
      <h1 v-else class="text-xl font-semibold tracking-tight">{{ t('finance.detail.title') }}</h1>
    </header>

    <Alert v-if="loadErrorKey" variant="destructive" role="alert" data-testid="expense-load-error">
      <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
        {{ t(loadErrorKey) }}
        <Button v-if="detail.canRetry.value" variant="outline" size="sm" @click="query.refetch()">
          {{ t('common.retry') }}
        </Button>
      </AlertDescription>
    </Alert>

    <div
      v-else-if="!expense"
      class="grid gap-4 @3xl:grid-cols-[minmax(0,1fr)_17rem]"
      role="status"
      :aria-label="t('finance.detail.loading')"
      data-testid="expense-loading"
    >
      <Skeleton class="h-64 rounded-xl" />
      <Skeleton class="h-48 rounded-xl" />
    </div>

    <template v-else>
      <Alert
        v-if="stopped"
        :variant="stopped === 'rejected' ? 'destructive' : 'default'"
        data-testid="expense-stopped"
      >
        <CircleAlert />
        <AlertDescription class="wrap-anywhere">
          {{ t(`finance.detail.stopped.${stopped === 'rejected' ? 'rejected' : 'voided'}`) }}
          <span v-if="expense.rejection_note" class="font-medium">
            {{ expense.rejection_note }}
          </span>
        </AlertDescription>
      </Alert>
      <div v-else-if="progress >= 0" class="rounded-xl border bg-card p-3">
        <ProgressSteps :label="t('finance.detail.progress')" :current="progress" :steps="steps" />
      </div>

      <div class="grid items-start gap-3 @3xl:grid-cols-[minmax(0,1fr)_17rem]">
        <div class="grid min-w-0 gap-3">
          <ExpenseOverview :title="t('finance.detail.details')" :facts="facts" />
          <ExpenseReceipts
            :expense-id="expense.id"
            :file-ids="expense.receipts ?? []"
            :editable="
              expense.status === 'draft' &&
              (auth.can('financial:update') || auth.can('financial:create'))
            "
          />
        </div>

        <!-- First on a phone: the amount and what can be done with it. -->
        <aside class="order-first grid min-w-0 gap-3 @3xl:sticky @3xl:top-4 @3xl:order-none">
          <section class="grid gap-3 rounded-xl border bg-card p-3">
            <div class="grid gap-1 rounded-lg bg-primary/5 p-3">
              <span class="text-xs text-muted-foreground uppercase">
                {{ t('finance.detail.fields.total') }}
              </span>
              <span
                class="text-xl font-semibold wrap-anywhere tabular-nums"
                data-testid="expense-total"
              >
                {{ money(expense.total_amount) }}
              </span>
            </div>
            <dl v-if="expense.tax_amount" class="grid gap-2 text-table">
              <div class="flex justify-between gap-3">
                <dt class="text-muted-foreground">{{ t('finance.detail.fields.amount') }}</dt>
                <dd class="font-medium tabular-nums">{{ money(expense.amount) }}</dd>
              </div>
              <div class="flex justify-between gap-3">
                <dt class="text-muted-foreground">{{ t('finance.detail.fields.tax') }}</dt>
                <dd class="font-medium tabular-nums">{{ money(expense.tax_amount) }}</dd>
              </div>
            </dl>
            <ExpenseActions
              :expense="expense"
              :can-update="auth.can('financial:update')"
              :can-delete="auth.can('financial:delete')"
              :pending="detail.pending.value"
              :error-key="detail.actionErrorKey.value"
              @change="detail.run"
              @reset="detail.reset"
              @delete="remove.ask([expense])"
            />
          </section>
          <ExpenseTimeline :title="t('finance.detail.history')" :events="events" />
        </aside>
      </div>
    </template>

    <ConfirmActionDialog
      :open="remove.targets.value.length > 0"
      :title="t('finance.list.delete.title', 1)"
      :description="
        t('finance.list.delete.description', { name: remove.targets.value[0]?.description ?? '' })
      "
      :confirm-label="t('finance.list.delete.confirm')"
      :pending="remove.pending.value"
      destructive
      @cancel="remove.cancel"
      @confirm="remove.confirm"
    >
      <Alert v-if="remove.errorKey.value" variant="destructive" role="alert">
        <AlertDescription>{{ t(remove.errorKey.value) }}</AlertDescription>
      </Alert>
    </ConfirmActionDialog>
  </div>
</template>
