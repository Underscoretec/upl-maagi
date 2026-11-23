<script setup lang="ts">
/**
 * ExpenseDetailPage — view a single expense with status timeline and actions.
 *
 * Styling convention: raw HTML + design-system tokens
 * (see ExpensesListPage / ExpenseCreatePage / SystemOverviewPage).
 * We intentionally avoid shadcn wrappers (<Button>, <Card>, <Label>) and reka-ui
 * primitives to stay consistent with the rest of the expenses module.
 */
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import {
  Loader2,
  AlertCircle,
  Send,
  CheckCircle2,
  XCircle,
  DollarSign,
  Ban,
  Trash2,
  Paperclip,
  Calendar,
  Pencil,
} from 'lucide-vue-next'

import PageHeader from '@/components/ui/PageHeader.vue'
import { Badge } from '@/components/ui/badge'
import ExpenseTimeline from '@/components/expenses/ExpenseTimeline.vue'
import PromptDialog from '@/components/ui/PromptDialog.vue'
import ConfirmationDialog from '@/components/ui/ConfirmationDialog.vue'
import FilePreview from '@/components/ui/FilePreview.vue'

import { useExpensesStore } from '@/stores/expensesStore'
import { useExpensePermissions } from '@/composables/useExpensePermissions'
import { formatMoney } from '@/utils/currency'
import { toast } from '@/utils/toast'
import { friendlyApiError } from '@/utils/apiErrors'
import { listOwnerAccounts } from '@/services/accountApi'
import { ownerApi } from '@/services/ownerApi'
import { renterApi } from '@/services/renterApi'
import type { ExpenseStatus } from '@/types/expense'

const route = useRoute()
const router = useRouter()
const { t } = useTranslation()
const store = useExpensesStore()

const expenseId = computed(() => route.params.id as string)
const expense = computed(() => store.currentExpense)

const { canApprove, canReject, canMarkPaid, canVoid, canSubmit, canDelete } =
  useExpensePermissions(expense)

// ---------- Lifecycle ----------
onMounted(() => {
  store.fetchOne(expenseId.value).catch(() => {})
})

// Bearer (owner / renter) display name. Backend only returns `bearer_id`
// (UUID) — fetch the human-readable name on demand so the detail card can
// show "Owner · Jane Doe" instead of just "Owner".
const bearerName = ref<string | null>(null)
const isLoadingBearerName = ref(false)
watch(
  () => [expense.value?.bearer_type, expense.value?.bearer_id] as const,
  async ([type, id]) => {
    bearerName.value = null
    if (!type || !id) return
    if (type !== 'owner' && type !== 'renter') return
    isLoadingBearerName.value = true
    try {
      if (type === 'owner') {
        const owner = await ownerApi.getOwnerById(id)
        const full = [owner.first_name, owner.last_name].filter(Boolean).join(' ').trim()
        bearerName.value = full || owner.company_name || owner.email || null
      } else {
        const renter = await renterApi.getRenterById(id)
        const full = [renter.first_name, renter.last_name].filter(Boolean).join(' ').trim()
        bearerName.value = full || renter.email || null
      }
    } catch {
      // Non-fatal — fall back to just the bearer-type label.
      bearerName.value = null
    } finally {
      isLoadingBearerName.value = false
    }
  },
  { immediate: true },
)

// ---------- Helpers ----------
function statusVariant(
  status: ExpenseStatus,
): 'default' | 'secondary' | 'destructive' | 'outline' {
  switch (status) {
    case 'approved':
    case 'paid':
      return 'default'
    case 'pending_approval':
      return 'secondary'
    case 'rejected':
    case 'voided':
      return 'destructive'
    default:
      return 'outline'
  }
}

function statusLabel(s: string): string {
  return t(`expenses.statuses.${s}`, s.replace(/_/g, ' '))
}

function categoryLabel(cat: string): string {
  return t(`expenses.categories.${cat}`, cat.replace(/_/g, ' '))
}

function bearerLabel(type: string): string {
  return t(`expenses.bearerTypes.${type}`, type)
}

// ---------- Actions ----------
const isActing = ref(false)
const rejectDialogOpen = ref(false)
const voidDialogOpen = ref(false)
const deleteDialogOpen = ref(false)

async function handleSubmit() {
  if (!expense.value) return
  isActing.value = true
  try {
    await store.submit(expense.value.id)
    toast.success({ key: 'toasts.expense.submitted', fallback: 'Expense submitted for approval' })
  } catch (err) {
    toast.error(friendlyApiError(err))
  } finally {
    isActing.value = false
  }
}

// Surface a friendly "missing owner account" prompt instead of letting the
// user hit a 500 from the backend's accrual posting (`OwnerAccount not
// found: …`). Owner-bearer expenses post to a per-owner financial ledger
// that has to exist before the first posting; this pre-flight catches
// that case and gives the user a one-click way to open the account.
const missingOwnerAccountDialogOpen = ref(false)

async function ownerHasFinancialAccount(ownerId: string): Promise<boolean> {
  // The "list-and-filter" approach is fine in practice — agencies tend to
  // have well under page_size=200 owner accounts. If we ever outgrow that,
  // swap to a dedicated /accounts/owners/by-owner/:id endpoint.
  try {
    const res = await listOwnerAccounts({ page: 1, page_size: 200 })
    return (res.accounts || []).some((a) => a.owner_id === ownerId)
  } catch {
    // Fail open: if we can't tell, let the approve attempt go through and
    // the backend's error path will still reach the user via toast.
    return true
  }
}

async function handleApprove() {
  if (!expense.value) return

  // Pre-flight only for owner-bearer expenses. Agency / passthrough don't
  // require an owner account; renter-bearer is a separate ledger flow.
  if (
    expense.value.bearer_type === 'owner' &&
    expense.value.bearer_id
  ) {
    isActing.value = true
    try {
      const has = await ownerHasFinancialAccount(expense.value.bearer_id)
      if (!has) {
        missingOwnerAccountDialogOpen.value = true
        return
      }
    } finally {
      isActing.value = false
    }
  }

  isActing.value = true
  try {
    await store.approve(expense.value.id)
    toast.success({ key: 'toasts.expense.approved', fallback: 'Expense approved' })
  } catch (err) {
    toast.error(friendlyApiError(err))
  } finally {
    isActing.value = false
  }
}

function goOpenOwnerAccount() {
  // Land on /accounts with the owner tab pre-selected so the "Open owner
  // account" CTA is one click away.
  missingOwnerAccountDialogOpen.value = false
  router.push({ name: 'accounts', query: { tab: 'owner' } })
}

function handleReject() {
  rejectDialogOpen.value = true
}
async function confirmReject(reason: string) {
  if (!expense.value) return
  rejectDialogOpen.value = false
  isActing.value = true
  try {
    await store.reject(expense.value.id, reason)
    toast.success({ key: 'toasts.expense.rejected', fallback: 'Expense rejected' })
  } catch (err) {
    toast.error(friendlyApiError(err))
  } finally {
    isActing.value = false
  }
}

async function handleMarkPaid() {
  if (!expense.value) return
  isActing.value = true
  try {
    await store.markPaid(expense.value.id, new Date().toISOString())
    toast.success({ key: 'toasts.expense.paid', fallback: 'Expense marked as paid' })
  } catch (err) {
    toast.error(friendlyApiError(err))
  } finally {
    isActing.value = false
  }
}

function handleVoid() {
  voidDialogOpen.value = true
}
async function confirmVoid(reason: string) {
  if (!expense.value) return
  voidDialogOpen.value = false
  isActing.value = true
  try {
    await store.voidExpense(expense.value.id, reason)
    toast.success({ key: 'toasts.expense.voided', fallback: 'Expense voided' })
  } catch (err) {
    toast.error(friendlyApiError(err))
  } finally {
    isActing.value = false
  }
}

function handleDelete() {
  deleteDialogOpen.value = true
}
async function confirmDelete() {
  if (!expense.value) return
  deleteDialogOpen.value = false
  isActing.value = true
  try {
    await store.remove(expense.value.id)
    toast.success({ key: 'toasts.expense.deleted', fallback: 'Expense deleted' })
    router.push({ name: 'expenses' })
  } catch (err) {
    toast.error(friendlyApiError(err))
  } finally {
    isActing.value = false
  }
}

// ---------- Token-based button classes (mirrors ExpensesListPage / ExpenseCreatePage) ----------
const btnPrimary =
  'inline-flex items-center justify-center gap-2 rounded-lg bg-primary-700 px-4 py-2 text-sm font-medium text-white shadow-sm transition hover:bg-primary-700/90 active:scale-95 focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-60'

const btnSecondary =
  'inline-flex items-center justify-center gap-2 rounded-lg border border-input bg-background px-4 py-2 text-sm font-medium text-foreground shadow-sm transition hover:bg-muted active:scale-95 focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-60'

const btnDestructive =
  'inline-flex items-center justify-center gap-2 rounded-lg bg-destructive px-4 py-2 text-sm font-medium text-destructive-foreground shadow-sm transition hover:bg-destructive/90 active:scale-95 focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-60'

// Filled green button for positive terminal actions (Mark paid). Matches
// the `success` Badge variant we use elsewhere for "Approved" / "Paid".
const btnSuccess =
  'inline-flex items-center justify-center gap-2 rounded-lg bg-emerald-600 px-4 py-2 text-sm font-medium text-white shadow-sm transition hover:bg-emerald-600/90 active:scale-95 focus:outline-none focus:ring-2 focus:ring-emerald-500 focus:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-60'

const btnGhost =
  'inline-flex items-center gap-2 rounded-md px-3 py-2 text-sm font-medium text-muted-foreground transition hover:bg-muted hover:text-foreground focus:outline-none focus:ring-2 focus:ring-ring disabled:cursor-not-allowed disabled:opacity-60'

const btnGhostDestructive =
  'inline-flex items-center gap-2 rounded-md px-3 py-2 text-sm font-medium text-destructive transition hover:bg-destructive/10 focus:outline-none focus:ring-2 focus:ring-ring disabled:cursor-not-allowed disabled:opacity-60'

const btnLink =
  'inline-flex items-center text-sm font-medium text-primary-700 underline-offset-4 transition hover:underline focus:outline-none focus:ring-2 focus:ring-ring rounded-sm'

const fieldLabel = 'block text-xs font-medium text-muted-foreground'
</script>

<template>
  <div class="max-w-5xl mx-auto space-y-6">
    <!-- Loading -->
    <div v-if="store.isLoading" class="flex items-center justify-center py-16">
      <Loader2 class="w-8 h-8 animate-spin text-primary-700" />
    </div>

    <!-- Error -->
    <div
      v-else-if="store.error"
      class="rounded-xl border border-border bg-card p-6 shadow-sm"
    >
      <div class="flex items-center gap-3 text-destructive">
        <AlertCircle class="w-5 h-5 shrink-0" />
        <p>{{ store.error }}</p>
      </div>
      <button
        type="button"
        :class="[btnSecondary, 'mt-4']"
        @click="router.push({ name: 'expenses' })"
      >
        {{ t('common.backToList', 'Back to list') }}
      </button>
    </div>

    <!-- Expense detail -->
    <template v-else-if="expense">
      <!-- Header -->
      <PageHeader
        :title="expense.description || t('expenses.untitled', 'Untitled expense')"
        :breadcrumbs="[
          { label: t('expenses.title', 'Expenses'), path: '/expenses' },
          { label: expense.description || expense.id.slice(0, 8) },
        ]"
      >
        <template #actions>
          <div class="flex flex-wrap items-center gap-2">
            <button
              v-if="canSubmit"
              type="button"
              :class="btnSecondary"
              :disabled="isActing"
              @click="handleSubmit"
            >
              <Send class="w-4 h-4" />
              {{ t('expenses.actions.submit', 'Submit') }}
            </button>
            <!--
              Edit is gated to draft expenses since the backend update
              service rejects writes on any other status. Reuses the create
              page in edit mode.
            -->
            <button
              v-if="expense?.status === 'draft'"
              type="button"
              :class="btnSecondary"
              :disabled="isActing"
              @click="router.push({ name: 'expense-edit', params: { id: expenseId } })"
            >
              <Pencil class="w-4 h-4" />
              {{ t('expenses.actions.edit', 'Edit') }}
            </button>
            <button
              v-if="canApprove"
              type="button"
              :class="btnPrimary"
              :disabled="isActing"
              @click="handleApprove"
            >
              <CheckCircle2 class="w-4 h-4" />
              {{ t('expenses.actions.approve', 'Approve') }}
            </button>
            <button
              v-if="canReject"
              type="button"
              :class="btnDestructive"
              :disabled="isActing"
              @click="handleReject"
            >
              <XCircle class="w-4 h-4" />
              {{ t('expenses.actions.reject', 'Reject') }}
            </button>
            <!--
              Mark paid is a positive terminal action — uses the success
              token (green filled) so it reads as a strong CTA matching
              its weight. Void is destructive and irreversible — uses the
              filled destructive style instead of the ghost variant which
              made it look like a soft link.
            -->
            <button
              v-if="canMarkPaid"
              type="button"
              :class="btnSuccess"
              :disabled="isActing"
              @click="handleMarkPaid"
            >
              <DollarSign class="w-4 h-4" />
              {{ t('expenses.actions.markPaid', 'Mark paid') }}
            </button>
            <button
              v-if="canVoid"
              type="button"
              :class="btnDestructive"
              :disabled="isActing"
              @click="handleVoid"
            >
              <Ban class="w-4 h-4" />
              {{ t('expenses.actions.void', 'Void') }}
            </button>
            <button
              v-if="canDelete"
              type="button"
              :class="btnGhostDestructive"
              :disabled="isActing"
              @click="handleDelete"
            >
              <Trash2 class="w-4 h-4" />
              {{ t('common.delete', 'Delete') }}
            </button>
          </div>
        </template>
      </PageHeader>

      <!-- Content -->
      <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
        <!-- Main details -->
        <div class="lg:col-span-2 rounded-xl border border-border bg-card p-6 shadow-sm space-y-5">
          <div class="flex items-center justify-between">
            <h2 class="text-lg font-semibold text-foreground">
              {{ t('expenses.detail.info', 'Expense information') }}
            </h2>
            <Badge :variant="statusVariant(expense.status)">
              {{ statusLabel(expense.status) }}
            </Badge>
          </div>

          <div class="grid grid-cols-2 gap-4 text-sm">
            <div>
              <span :class="fieldLabel">{{ t('expenses.table.category', 'Category') }}</span>
              <p class="mt-0.5 font-medium text-foreground">{{ categoryLabel(expense.category) }}</p>
            </div>
            <div>
              <span :class="fieldLabel">{{ t('expenses.table.bearer', 'Bearer') }}</span>
              <p class="mt-0.5 font-medium text-foreground">
                {{ bearerLabel(expense.bearer_type) }}
                <template v-if="bearerName">
                  <span class="text-muted-foreground"> · </span>
                  <span>{{ bearerName }}</span>
                </template>
                <span v-else-if="isLoadingBearerName" class="text-muted-foreground">· …</span>
              </p>
            </div>
            <div>
              <span :class="fieldLabel">{{ t('expenses.table.amount', 'Amount') }}</span>
              <p class="mt-0.5 text-lg font-medium text-foreground">{{ formatMoney(expense.amount) }}</p>
            </div>
            <div>
              <span :class="fieldLabel">{{ t('expenses.table.date', 'Date') }}</span>
              <p class="mt-0.5 font-medium text-foreground">
                {{ expense.incurred_date ? new Date(expense.incurred_date).toLocaleDateString('fr-FR') : '—' }}
              </p>
            </div>
          </div>

          <!-- Description -->
          <div v-if="expense.description">
            <span :class="fieldLabel">{{ t('expenses.table.description', 'Description') }}</span>
            <p class="mt-1 text-sm text-foreground">{{ expense.description }}</p>
          </div>

          <!-- Rejection reason -->
          <div v-if="expense.rejection_note" class="border-l-4 border-destructive pl-3 py-2">
            <span class="block text-xs font-medium text-destructive">
              {{ t('expenses.detail.rejectionReason', 'Rejection reason') }}
            </span>
            <p class="mt-0.5 text-sm text-foreground">{{ expense.rejection_note }}</p>
          </div>

          <!-- Void reason (stored in metadata if present) -->
          <div v-if="expense.metadata?.void_reason" class="border-l-4 border-destructive pl-3 py-2">
            <span class="block text-xs font-medium text-destructive">
              {{ t('expenses.detail.voidReason', 'Void reason') }}
            </span>
            <p class="mt-0.5 text-sm text-foreground">{{ expense.metadata.void_reason }}</p>
          </div>
        </div>

        <!-- Sidebar -->
        <div class="space-y-4">
          <!-- Vendor card -->
          <div
            v-if="expense.vendor_id || expense.vendor_name"
            class="rounded-xl border border-border bg-card p-4 shadow-sm space-y-2"
          >
            <h3 class="text-sm font-semibold text-foreground">
              {{ t('expenses.detail.vendor', 'Vendor') }}
            </h3>
            <p class="text-sm text-foreground">{{ expense.vendor_name || '—' }}</p>
            <button
              v-if="expense.vendor_id"
              type="button"
              :class="btnLink"
              @click="router.push({ name: 'vendor-detail', params: { id: expense.vendor_id } })"
            >
              {{ t('expenses.detail.viewVendor', 'View vendor profile') }}
            </button>
          </div>

          <!-- Receipts -->
          <div class="rounded-xl border border-border bg-card p-4 shadow-sm space-y-2">
            <h3 class="flex items-center gap-2 text-sm font-semibold text-foreground">
              <Paperclip class="w-4 h-4" />
              {{ t('expenses.detail.receipts', 'Receipts') }}
            </h3>
            <ul v-if="expense.receipts && expense.receipts.length > 0" class="space-y-2">
              <li v-for="rid in expense.receipts" :key="rid">
                <FilePreview :file-id="rid" size="sm" />
              </li>
            </ul>
            <p v-else class="text-sm text-muted-foreground">
              {{ t('expenses.detail.noReceipts', 'No receipts attached') }}
            </p>
          </div>

          <!-- Lifecycle timeline -->
          <div class="rounded-xl border border-border bg-card p-4 shadow-sm space-y-3">
            <h3 class="flex items-center gap-2 text-sm font-semibold text-foreground">
              <Calendar class="w-4 h-4" />
              {{ t('expenses.detail.timeline', 'Timeline') }}
            </h3>
            <ExpenseTimeline :expense="expense" />
          </div>
        </div>
      </div>
    </template>

    <!-- Reject prompt -->
    <PromptDialog
      v-model:is-open="rejectDialogOpen"
      :title="t('expenses.prompts.rejectTitle', 'Reject expense')"
      :message="t('expenses.prompts.rejectMessage', 'Tell the submitter why this expense cannot be approved. The note is shown on the expense timeline.')"
      :placeholder="t('expenses.prompts.rejectPlaceholder', 'E.g. Receipt is not attached or amount does not match.')"
      :confirm-text="t('expenses.actions.reject', 'Reject')"
      :min-length="5"
      :is-loading="isActing"
      type="danger"
      @confirm="confirmReject"
    />

    <!-- Void prompt -->
    <PromptDialog
      v-model:is-open="voidDialogOpen"
      :title="t('expenses.prompts.voidTitle', 'Void expense')"
      :message="t('expenses.prompts.voidMessage', 'Voiding reverses the posted ledger entries. This cannot be undone without a ledger adjustment.')"
      :placeholder="t('expenses.prompts.voidPlaceholder', 'E.g. Duplicate charge — the original was already posted.')"
      :confirm-text="t('expenses.actions.void', 'Void')"
      :min-length="5"
      :is-loading="isActing"
      type="warning"
      @confirm="confirmVoid"
    />

    <!-- Delete confirm -->
    <ConfirmationDialog
      :is-open="deleteDialogOpen"
      :title="t('expenses.prompts.deleteTitle', 'Delete this draft?')"
      :message="t('expenses.prompts.deleteMessage', 'Only draft expenses can be deleted. This action cannot be undone.')"
      type="danger"
      :confirm-text="t('common.delete', 'Delete')"
      :is-loading="isActing"
      @update:is-open="(v) => (deleteDialogOpen = v)"
      @confirm="confirmDelete"
      @cancel="deleteDialogOpen = false"
    />

    <!--
      Pre-flight guard: owner-bearer expenses can't post until the owner
      has a financial account. Instead of letting the user hit a 500 from
      the backend, surface a clean prompt with a one-click jump to the
      Open Owner Account flow.
    -->
    <ConfirmationDialog
      :is-open="missingOwnerAccountDialogOpen"
      :title="t('expenses.approveBlocked.title', 'Owner has no financial account')"
      :message="t('expenses.approveBlocked.message', 'This expense bears against an owner who has no financial account yet. Open one first, then come back to approve.')"
      type="warning"
      :confirm-text="t('expenses.approveBlocked.openAccountCta', 'Open owner account')"
      :cancel-text="t('common.cancel', 'Cancel')"
      @update:is-open="(v) => (missingOwnerAccountDialogOpen = v)"
      @confirm="goOpenOwnerAccount"
      @cancel="missingOwnerAccountDialogOpen = false"
    />
  </div>
</template>
