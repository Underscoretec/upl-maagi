<script setup lang="ts">
import { computed, nextTick, ref } from 'vue'
import { ArrowLeft, CircleAlert, Mail } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { useAgencyCurrency } from '@/features/agency/useAgencyCurrency'
import { useRouter } from 'vue-router'

import ConfirmActionDialog from '@/components/ConfirmActionDialog.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { useAuthStore } from '@/features/auth/store'
import { isApiError } from '@/lib/api'
import OwnerBankAccounts from '../components/OwnerBankAccounts.vue'
import OwnerPayoutSheet from '../components/OwnerPayoutSheet.vue'
import OwnerPlanActionDialog from '../components/OwnerPlanActionDialog.vue'
import { useRecoveryPlanAction } from '../composables/useOwnerPayout'
import OwnerDeleteDialog from '../components/OwnerDeleteDialog.vue'
import OwnerAdvanceDialog from '../components/OwnerAdvanceDialog.vue'
import OwnerAdvancesPanel from '../components/OwnerAdvancesPanel.vue'
import OwnerDisbursementsPanel from '../components/OwnerDisbursementsPanel.vue'
import OwnerExpenseDialog from '../components/OwnerExpenseDialog.vue'
import OwnerStatementsPanel from '../components/OwnerStatementsPanel.vue'
import OwnerRecoveryPlanDialog from '../components/OwnerRecoveryPlanDialog.vue'
import OwnerExpensesPanel from '../components/OwnerExpensesPanel.vue'
import OwnerDetailActions from '../components/OwnerDetailActions.vue'
import OwnerDocumentDialog from '../components/OwnerDocumentDialog.vue'
import OwnerIdentityCard from '../components/OwnerIdentityCard.vue'
import OwnerPortalAccessCard from '../components/OwnerPortalAccessCard.vue'
import OwnerPropertiesPanel from '../components/OwnerPropertiesPanel.vue'
import OwnerRepresentativesCard from '../components/OwnerRepresentativesCard.vue'
import OwnerSuccessionCard from '../components/OwnerSuccessionCard.vue'
import OwnerSummaryCard from '../components/OwnerSummaryCard.vue'
import OwnerValidationCard from '../components/OwnerValidationCard.vue'
import {
  OWNER_DETAIL_TABS,
  ownerErrorKey,
  useOwnerDetails,
  type OwnerDetailTab,
} from '../composables/useOwnerDetails'
import type {
  ApiExpense,
  ApiRecoveryPlan,
  CreateOwnerExpensePayload,
  OwnerAction,
  RecoveryPlanAction,
} from '../types'
import { useToast } from '@/composables/useToast'

/**
 * Portfolio → Owners → one owner (`owners/:id`). The view only wires the data
 * (useOwnerDetails) to the cards; each card shows its own loading, empty and
 * error state. What the API cannot do yet is shown disabled (ComingSoonButton).
 */
const props = defineProps<{ id: string }>()

const { t } = useI18n()
const { currency: agencyCurrency } = useAgencyCurrency()
const router = useRouter()
const auth = useAuthStore()

const page = useOwnerDetails(() => props.id)
const {
  owner,
  access,
  actions,
  bankAccounts,
  documents,
  properties,
  expenses,
  advances,
  disbursements,
  statements,
} = page

/** The one confirmation / failure line under the header. */
const feedback = ref<string | null>(null)

const showDelete = ref(false)
const showReject = ref(false)
const showDocument = ref(false)
const showExpense = ref(false)
const showAdvance = ref(false)
const showPlan = ref(false)
/** The draft being edited; null when the dialog records a new expense. */
const editedExpense = ref<ApiExpense | null>(null)
const deletedExpense = ref<ApiExpense | null>(null)

const busyAction = computed<OwnerAction | null>(() =>
  actions.action.isPending.value ? (actions.action.variables.value ?? null) : null,
)
/** Failures of invite / identity actions, shown under the header. */
const actionErrors = computed(() =>
  [actions.inviteErrorKey.value, actions.actionErrorKey.value].filter(
    (key): key is string => key !== null,
  ),
)
const mailto = computed(() =>
  owner.value?.email ? `mailto:${encodeURIComponent(owner.value.email)}` : null,
)
const detailError = computed(() =>
  page.errorKind.value ? `owners.details.errors.${page.errorKind.value}` : null,
)

const TAB_STATUS: Record<OwnerDetailTab, boolean> = {
  overview: true,
  properties: true,
  expenses: true,
  'bank-accounts': true,
  disbursements: true,
  advances: true,
  statements: true,
}

async function run(task: () => Promise<unknown>, doneKey: string) {
  feedback.value = null
  try {
    await task()
    feedback.value = doneKey
  } catch {
    // The failure is in the mutation's error key, shown under the header.
  }
}

const invite = () => run(() => actions.invite.mutateAsync(), 'owners.detail.done.invited')
const approveIdentity = () =>
  run(() => actions.action.mutateAsync('verify_identity'), 'owners.detail.done.identityVerified')
async function rejectIdentity() {
  await run(
    () => actions.action.mutateAsync('reject_identity'),
    'owners.detail.done.identityRejected',
  )
  showReject.value = false
}

/* One payout (side panel) and the recovery plan decisions ------------ */
const openedPayout = ref<string | null>(null)
const planAction = useRecoveryPlanAction(() => props.id)
const decidedPlan = ref<{ plan: ApiRecoveryPlan; action: RecoveryPlanAction } | null>(null)
function askPlanAction(plan: ApiRecoveryPlan, action: RecoveryPlanAction) {
  planAction.mutation.reset()
  decidedPlan.value = { plan, action }
}
async function decidePlan(reason: string) {
  const decided = decidedPlan.value
  if (!decided) return
  try {
    await planAction.mutation.mutateAsync({
      planId: decided.plan.id,
      action: decided.action,
      reason,
    })
    decidedPlan.value = null
    feedback.value = `owners.disbursements.plan.decided.${decided.action}`
  } catch {
    // Shown in the dialog.
  }
}

/** A bank account was added, changed, verified or deleted. */
function bankDone(key: string) {
  feedback.value = key
}

function openPlan() {
  disbursements.proposePlan.reset()
  showPlan.value = true
}

async function proposePlan(payload: Parameters<typeof disbursements.proposePlan.mutateAsync>[0]) {
  try {
    await disbursements.proposePlan.mutateAsync(payload)
    showPlan.value = false
    feedback.value = 'owners.disbursements.plan.done'
  } catch {
    // Shown in the dialog through proposeErrorKey.
  }
}

function openAdvance() {
  advances.record.reset()
  showAdvance.value = true
}

async function recordAdvance(payload: Parameters<typeof advances.record.mutateAsync>[0]) {
  try {
    await advances.record.mutateAsync(payload)
    showAdvance.value = false
    feedback.value = 'owners.advances.done'
  } catch {
    // Shown in the dialog through recordErrorKey.
  }
}

function editExpense(expense: ApiExpense) {
  expenses.record.reset()
  expenses.edit.reset()
  editedExpense.value = expense
  showExpense.value = true
}

/** Save: only what changed is sent; nothing changed means nothing to send. */
async function saveExpense(form: CreateOwnerExpensePayload) {
  const current = editedExpense.value
  if (!current) return
  const payload: Parameters<typeof expenses.edit.mutateAsync>[0]['payload'] = {}
  if (form.description !== current.description) payload.description = form.description
  if ((form.reference ?? '') !== (current.reference ?? '')) payload.reference = form.reference ?? ''
  if (form.amount !== current.amount.amount_major || form.currency !== current.amount.currency) {
    payload.amount = form.amount
    payload.currency = form.currency
  }
  if (Object.keys(payload).length === 0) {
    showExpense.value = false
    return
  }
  try {
    await expenses.edit.mutateAsync({ expenseId: current.id, payload })
    showExpense.value = false
    feedback.value = 'owners.expenses.saved'
  } catch {
    // Shown in the dialog through editErrorKey.
  }
}

function askDeleteExpense(expense: ApiExpense) {
  expenses.remove.reset()
  deletedExpense.value = expense
}

async function deleteExpense() {
  const current = deletedExpense.value
  if (!current) return
  try {
    await expenses.remove.mutateAsync(current.id)
  } catch (error) {
    // Already gone (deleted elsewhere): the goal is reached. Anything else stays in the dialog.
    if (ownerErrorKey(error, 'expense') !== 'owners.details.errors.expense_not_found') return
  }
  deletedExpense.value = null
  feedback.value = 'owners.expenses.deleted'
}

async function addDocument(input: Parameters<typeof documents.upload.mutateAsync>[0]) {
  try {
    await documents.upload.mutateAsync(input)
    showDocument.value = false
    feedback.value = 'owners.detail.done.documentAdded'
  } catch {
    // Shown in the dialog through uploadErrorKey.
  }
}

async function remove(reason: string) {
  try {
    await actions.remove.mutateAsync(reason)
  } catch (error) {
    // Already gone (deleted elsewhere): the goal is reached, leave the page.
    if (!(isApiError(error) && ownerErrorKey(error) === 'owners.details.errors.not_found')) return
  }
  showDelete.value = false
  await router.replace({ name: 'agency.owners' })
}

/** Switches tab, and keeps the active one in view when the bar scrolls (narrow screens). */
function selectTab(tab: OwnerDetailTab) {
  page.setTab(tab)
  void nextTick(() => {
    document
      .querySelector('[data-testid^="owner-tab-"][data-state="active"]')
      ?.scrollIntoView?.({ inline: 'center', block: 'nearest', behavior: 'smooth' })
  })
}

useToast().follow(
  feedback,
  (key) => ({ message: t(key), testId: 'owner-feedback' }),
  () => (feedback.value = null),
)
</script>

<template>
  <div
    class="mx-auto grid w-full min-w-0 max-w-screen-2xl grid-cols-1 gap-4 py-2"
    data-testid="owner-detail"
  >
    <Button variant="ghost" size="sm" class="-ml-2 w-fit text-muted-foreground" as-child>
      <RouterLink :to="{ name: 'agency.owners' }"
        ><ArrowLeft />{{ t('agency.nav.pages.owners') }}</RouterLink
      >
    </Button>

    <!-- The owner could not be shown: a missing or forbidden one is not worth retrying. -->
    <Alert v-if="detailError" variant="destructive" role="alert" data-testid="owner-load-error">
      <CircleAlert />
      <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
        <span>{{ t(detailError) }}</span>
        <Button
          v-if="page.canRetry.value"
          variant="outline"
          size="sm"
          :disabled="page.query.isFetching.value"
          @click="page.query.refetch()"
        >
          {{ t('common.retry') }}
        </Button>
      </AlertDescription>
    </Alert>

    <div
      v-else-if="page.query.isPending.value"
      class="grid gap-4"
      data-testid="owner-detail-loading"
    >
      <Skeleton class="h-9 w-full rounded-full" />
      <div class="grid gap-4 lg:grid-cols-[minmax(0,1.4fr)_minmax(0,1fr)]">
        <div class="grid gap-4"><Skeleton v-for="n in 3" :key="n" class="h-40 rounded-xl" /></div>
        <div class="grid gap-4"><Skeleton v-for="n in 2" :key="n" class="h-40 rounded-xl" /></div>
      </div>
    </div>

    <template v-else-if="owner">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <Tabs
          class="max-w-full min-w-0 max-sm:w-full"
          :model-value="page.tab.value"
          @update:model-value="(v) => selectTab(v as OwnerDetailTab)"
        >
          <TabsList variant="pill">
            <TabsTrigger
              v-for="tab in OWNER_DETAIL_TABS"
              :key="tab"
              :value="tab"
              :data-testid="`owner-tab-${tab}`"
            >
              {{ t(`owners.detail.tabs.${tab}`) }}
            </TabsTrigger>
          </TabsList>
        </Tabs>
        <OwnerDetailActions
          :owner-id="owner.id"
          :can-edit="access.canEdit.value"
          :can-delete="access.canDelete.value"
          :busy="actions.isBusy.value"
          @delete="showDelete = true"
        />
      </div>

      <Alert v-for="key in actionErrors" :key="key" variant="destructive" role="alert">
        <CircleAlert />
        <AlertDescription>{{ t(key) }}</AlertDescription>
      </Alert>

      <Transition name="tab-fade" mode="out-in">
        <div
          v-if="page.tab.value === 'overview'"
          class="grid grid-cols-1 items-start gap-4 lg:grid-cols-[minmax(0,1.4fr)_minmax(0,1fr)]"
        >
          <div class="grid min-w-0 gap-4">
            <OwnerSummaryCard :owner="owner" tagged>
              <template #actions>
                <Button v-if="mailto" variant="outline-primary" size="sm" shape="pill" as-child>
                  <a :href="mailto"><Mail aria-hidden="true" />{{ t('owners.detail.email') }}</a>
                </Button>
              </template>
            </OwnerSummaryCard>
            <OwnerSuccessionCard
              :owner="owner"
              :can-edit="access.canEdit.value"
              :can-approve="access.canApprove.value"
            />
            <OwnerRepresentativesCard
              :owner="owner"
              :can-edit="access.canEdit.value"
              :can-approve="access.canApprove.value"
            />
            <OwnerBankAccounts
              :owner-id="id"
              :bank="bankAccounts"
              :access="access"
              @done="bankDone"
            />
          </div>
          <div class="grid min-w-0 gap-4">
            <OwnerValidationCard />
            <OwnerIdentityCard
              :documents="documents.list.data.value?.items ?? []"
              :loading="documents.list.isPending.value"
              :error-key="documents.listErrorKey.value"
              :identity-status="owner.id_verification_status"
              :can-upload="access.canEdit.value"
              :can-approve="access.canApprove.value"
              :busy="actions.isBusy.value"
              :busy-action="busyAction"
              @add="showDocument = true"
              @approve="approveIdentity"
              @reject="showReject = true"
              @retry="documents.list.refetch()"
            />
            <OwnerPortalAccessCard
              :invitation-status="owner.invitation_status"
              :has-linked-user="owner.has_linked_user"
              :identity-status="owner.id_verification_status"
              :can-invite="access.canEdit.value"
              :pending="actions.invite.isPending.value"
              @invite="invite"
            />
          </div>
        </div>

        <OwnerPropertiesPanel
          v-else-if="page.tab.value === 'properties'"
          :stats="properties.stats.data.value"
          :stats-error-key="properties.statsErrorKey.value"
          :page="properties.list.data.value"
          :loading="properties.list.isPending.value"
          :error-key="properties.listErrorKey.value"
          :filters="properties.filters.value"
          :has-filters="properties.hasFilters.value"
          :owner-name="page.displayName.value"
          :can-create="auth.can('properties:create')"
          @update:page="properties.setPage"
          @update:filter="properties.setFilter"
          @retry="properties.list.refetch()"
        />

        <p
          v-else-if="page.tab.value === 'expenses' && !access.canViewExpenses.value"
          class="rounded-xl border p-6 text-center text-sm text-muted-foreground"
          data-testid="owner-expenses-forbidden"
        >
          {{ t('owners.expenses.noAccess') }}
        </p>

        <OwnerExpensesPanel
          v-else-if="page.tab.value === 'expenses'"
          :figures="expenses.figures.data.value"
          :figures-error-key="expenses.figuresErrorKey.value"
          :page="expenses.list.data.value"
          :loading="expenses.list.isPending.value"
          :error-key="expenses.listErrorKey.value"
          :filters="expenses.filters.value"
          :has-filters="expenses.hasFilters.value"
          :can-record="access.canRecordExpense.value"
          :owner-id="id"
          :can-edit="access.canUpdateExpense.value"
          :can-delete="access.canDeleteExpense.value"
          @update:page="expenses.setPage"
          @update:filter="expenses.setFilter"
          @edit="editExpense"
          @remove="askDeleteExpense"
          @retry="expenses.list.refetch()"
        />

        <p
          v-else-if="page.tab.value === 'statements' && !access.canViewStatements.value"
          class="rounded-xl border p-6 text-center text-sm text-muted-foreground"
          data-testid="owner-statements-forbidden"
        >
          {{ t('owners.statements.noAccess') }}
        </p>

        <OwnerStatementsPanel
          v-else-if="page.tab.value === 'statements'"
          :page="statements.list.data.value"
          :loading="statements.list.isPending.value"
          :error-key="statements.listErrorKey.value"
          @update:page="statements.setPage"
          @retry="statements.list.refetch()"
        />

        <p
          v-else-if="page.tab.value === 'disbursements' && !access.canViewDisbursements.value"
          class="rounded-xl border p-6 text-center text-sm text-muted-foreground"
          data-testid="owner-disbursements-forbidden"
        >
          {{ t('owners.disbursements.noAccess') }}
        </p>

        <OwnerDisbursementsPanel
          v-else-if="page.tab.value === 'disbursements'"
          :funds="disbursements.funds.data.value?.summary"
          :funds-error-key="disbursements.fundsErrorKey.value"
          :funds-no-account="disbursements.fundsNoAccount.value"
          :paid="disbursements.cleared.data.value?.paid_out"
          :paid-count="disbursements.paidCount.data.value?.total"
          :exposure="disbursements.exposure.data.value"
          :page="disbursements.list.data.value"
          :loading="disbursements.list.isPending.value"
          :error-key="disbursements.listErrorKey.value"
          :plans="disbursements.plans.data.value"
          :plans-error-key="disbursements.plansErrorKey.value"
          :can-prepare="access.canPrepareDisbursement.value"
          :owed="disbursements.owed.value"
          :has-open-plan="disbursements.hasOpenPlan.value"
          :can-approve-plan="access.canApprovePlan.value"
          :can-cancel-plan="access.canCancelPlan.value"
          @update:page="disbursements.setPage"
          @plan="openPlan"
          @open="openedPayout = $event"
          @plan-action="askPlanAction"
          @retry="disbursements.list.refetch()"
        />

        <p
          v-else-if="page.tab.value === 'advances' && !access.canViewAdvances.value"
          class="rounded-xl border p-6 text-center text-sm text-muted-foreground"
          data-testid="owner-advances-forbidden"
        >
          {{ t('owners.advances.noAccess') }}
        </p>

        <OwnerAdvancesPanel
          v-else-if="page.tab.value === 'advances'"
          :owner-id="id"
          :page="advances.list.data.value"
          :loading="advances.list.isPending.value"
          :error-key="advances.listErrorKey.value"
          :filters="advances.filters.value"
          :has-filters="advances.hasFilters.value"
          :can-record="access.canRecordAdvance.value"
          @update:page="advances.setPage"
          @update:filter="advances.setFilter"
          @record="openAdvance"
          @retry="advances.list.refetch()"
        />

        <OwnerBankAccounts
          v-else-if="page.tab.value === 'bank-accounts'"
          :owner-id="id"
          :bank="bankAccounts"
          :access="access"
          @done="bankDone"
        />

        <p
          v-else-if="!TAB_STATUS[page.tab.value]"
          class="rounded-xl border border-dashed p-10 text-center text-sm text-muted-foreground"
          data-testid="owner-tab-soon"
        >
          {{ t('common.comingSoon') }}
        </p>
      </Transition>
    </template>

    <OwnerDeleteDialog
      :open="showDelete"
      :name="page.displayName.value"
      :pending="actions.remove.isPending.value"
      :error-key="actions.removeErrorKey.value"
      @confirm="remove"
      @cancel="showDelete = false"
    />
    <ConfirmActionDialog
      :open="showReject"
      :title="t('owners.detail.rejectIdentity.title')"
      :description="t('owners.detail.rejectIdentity.description', { name: page.displayName.value })"
      :confirm-label="t('owners.detail.reject')"
      destructive
      :pending="actions.action.isPending.value"
      @confirm="rejectIdentity"
      @cancel="showReject = false"
    />
    <OwnerRecoveryPlanDialog
      v-model:open="showPlan"
      :pending="disbursements.proposePlan.isPending.value"
      :error-key="disbursements.proposeErrorKey.value"
      :owed="disbursements.owed.value"
      :currency="disbursements.funds.data.value?.summary.currency ?? agencyCurrency"
      @submit="proposePlan"
    />
    <OwnerAdvanceDialog
      v-model:open="showAdvance"
      :pending="advances.record.isPending.value"
      :error-key="advances.recordErrorKey.value"
      @submit="recordAdvance"
    />
    <OwnerExpenseDialog
      v-model:open="showExpense"
      :expense="editedExpense"
      :pending="expenses.record.isPending.value || expenses.edit.isPending.value"
      :error-key="editedExpense ? expenses.editErrorKey.value : expenses.recordErrorKey.value"
      @submit="saveExpense"
    />
    <ConfirmActionDialog
      :open="deletedExpense !== null"
      :title="t('owners.expenses.deleteDialog.title')"
      :description="
        t('owners.expenses.deleteDialog.description', { name: deletedExpense?.description ?? '' })
      "
      :confirm-label="t('owners.expenses.deleteDialog.confirm')"
      destructive
      :pending="expenses.remove.isPending.value"
      @confirm="deleteExpense"
      @cancel="deletedExpense = null"
    >
      <Alert
        v-if="expenses.removeErrorKey.value"
        variant="destructive"
        role="alert"
        data-testid="owner-expense-delete-error"
      >
        <CircleAlert />
        <AlertDescription>{{ t(expenses.removeErrorKey.value) }}</AlertDescription>
      </Alert>
    </ConfirmActionDialog>
    <OwnerPayoutSheet
      v-model:disbursement-id="openedPayout"
      :owner-id="id"
      :can-update="access.canUpdateDisbursement.value"
      @done="feedback = $event"
    />
    <OwnerPlanActionDialog
      :action="decidedPlan?.action ?? null"
      :running="decidedPlan?.plan.status === 'approved'"
      :pending="planAction.mutation.isPending.value"
      :error-key="planAction.errorKey.value"
      @submit="decidePlan"
      @cancel="decidedPlan = null"
    />
    <OwnerDocumentDialog
      v-model:open="showDocument"
      :pending="documents.upload.isPending.value"
      :error-key="documents.uploadErrorKey.value"
      @submit="addDocument"
    />
  </div>
</template>
