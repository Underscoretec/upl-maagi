<script setup lang="ts">
/**
 * LedgerAdjustmentDetailPage — single adjustment with the full approval chain.
 *
 * Actions gate on **workflow status only**. The four-eyes rule is enforced by
 * the backend: `second-approve` rejects the same user that did the first
 * `approve`. The UI disables the "Second approve" button when the current
 * user is already the first approver, with an explanatory tooltip.
 *
 * Supporting documents: we use the generic /files upload endpoint to ingest a
 * file, then call POST /ledger-adjustments/:id/documents with the returned
 * file_id. The adjustment cannot be submitted until at least one document is
 * attached and a counterparty is set.
 */
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import {
  Loader2,
  AlertCircle,
  ArrowLeft,
  Send,
  CheckCircle2,
  XCircle,
  FileCheck,
  RotateCcw,
  Paperclip,
  ShieldCheck,
} from 'lucide-vue-next'

import PageHeader from '@/components/ui/PageHeader.vue'
import { Badge } from '@/components/ui/badge'
import PromptDialog from '@/components/ui/PromptDialog.vue'
import ConfirmationDialog from '@/components/ui/ConfirmationDialog.vue'
import FilePreview from '@/components/ui/FilePreview.vue'

import { ledgerAdjustmentApi } from '@/services/ledgerAdjustmentApi'
import { ocrApi } from '@/services/ocrApi'
import { useAuthStore } from '@/stores/auth'
import { formatMoney } from '@/utils/currency'
import { formatDateTime } from '@/utils/formatDateTime'
import { toast } from '@/utils/toast'
import { friendlyApiError } from '@/utils/apiErrors'
import { useApiError } from '@/composables/useApiError'
import type {
  LedgerAdjustment,
  AdjustmentStatus,
} from '@/types/ledgerAdjustment'

const route = useRoute()
const router = useRouter()
const { t } = useTranslation()
const authStore = useAuthStore()

const adj = ref<LedgerAdjustment | null>(null)
const loading = ref(false)
const actionLoading = ref<string | null>(null) // which action is busy
const { message: error, capture: captureFetchError, clear: clearFetchError } = useApiError()

const fileInput = ref<HTMLInputElement | null>(null)
const uploading = ref(false)

// Dialog state
const rejectDialogOpen = ref(false)
const reverseDialogOpen = ref(false)

const adjustmentId = computed(() => route.params.id as string)
const currentUserId = computed(() => authStore.user?.id)

// ---------- Gates (workflow-only; backend enforces authz) ----------
const canSubmit = computed(
  () =>
    adj.value?.status === 'draft' &&
    !!adj.value?.counterparty_account_id &&
    (adj.value?.supporting_doc_count ?? 0) > 0,
)
const canApprove = computed(() => adj.value?.status === 'pending_approval')
const canSecondApprove = computed(
  () =>
    adj.value?.status === 'approved' &&
    !!adj.value?.approved_by &&
    adj.value.approved_by !== currentUserId.value &&
    !adj.value.second_approver_id,
)
const isFirstApprover = computed(
  () =>
    adj.value?.status === 'approved' &&
    adj.value?.approved_by === currentUserId.value,
)
const canReject = computed(() => adj.value?.status === 'pending_approval')
const canPost = computed(
  () =>
    adj.value?.status === 'approved' &&
    !!adj.value?.second_approver_id, // requires second approval first
)
const canReverse = computed(() => adj.value?.status === 'posted')

// ---------- Lifecycle ----------
onMounted(async () => {
  await load()
})

async function load() {
  loading.value = true
  clearFetchError()
  try {
    adj.value = await ledgerAdjustmentApi.getOne(adjustmentId.value)
  } catch (err) {
    captureFetchError(err)
  } finally {
    loading.value = false
  }
}

async function run(action: string, fn: () => Promise<LedgerAdjustment>, successKey: string, successFallback: string) {
  actionLoading.value = action
  try {
    adj.value = await fn()
    toast.success(t(successKey, successFallback))
  } catch (err) {
    toast.error(friendlyApiError(err))
  } finally {
    actionLoading.value = null
  }
}

function onSubmitAdj() {
  if (!adj.value) return
  run('submit', () => ledgerAdjustmentApi.submit(adj.value!.id), 'toasts.ledgerAdjustment.submitted', 'Submitted for approval')
}
function onApprove() {
  if (!adj.value) return
  run('approve', () => ledgerAdjustmentApi.approve(adj.value!.id), 'toasts.ledgerAdjustment.approved', 'First approval recorded')
}
function onSecondApprove() {
  if (!adj.value) return
  run('second-approve', () => ledgerAdjustmentApi.secondApprove(adj.value!.id), 'toasts.ledgerAdjustment.secondApproved', 'Second approval recorded')
}
function onReject() {
  rejectDialogOpen.value = true
}
function confirmReject(reason: string) {
  if (!adj.value) return
  rejectDialogOpen.value = false
  run(
    'reject',
    () => ledgerAdjustmentApi.reject(adj.value!.id, { reason }),
    'toasts.ledgerAdjustment.rejected',
    'Adjustment rejected',
  )
}
function onPost() {
  if (!adj.value) return
  run('post', () => ledgerAdjustmentApi.post(adj.value!.id), 'toasts.ledgerAdjustment.posted', 'Posted to the ledger')
}
function onReverse() {
  reverseDialogOpen.value = true
}
function confirmReverse() {
  if (!adj.value) return
  reverseDialogOpen.value = false
  run(
    'reverse',
    () => ledgerAdjustmentApi.reverse(adj.value!.id),
    'toasts.ledgerAdjustment.reversed',
    'Adjustment reversed',
  )
}

// ---------- Supporting documents ----------
function pickFile() {
  fileInput.value?.click()
}
async function handleFileSelected(e: Event) {
  if (!adj.value) return
  const target = e.target as HTMLInputElement
  const file = target.files?.[0]
  if (!file) return
  uploading.value = true
  try {
    const fileId = await ocrApi.uploadFile(file, {
      category: 'ledger_adjustment',
      entityType: 'ledger_adjustment',
      entityId: adj.value.id,
    })
    adj.value = await ledgerAdjustmentApi.attachDocument(adj.value.id, { file_id: fileId })
    toast.success(t('toasts.ledgerAdjustment.docAttached', 'Supporting document attached'))
  } catch (err) {
    toast.error(friendlyApiError(err))
  } finally {
    uploading.value = false
    if (target) target.value = ''
  }
}

// ---------- Presentation helpers ----------
function statusVariant(
  s: AdjustmentStatus,
): 'default' | 'secondary' | 'destructive' | 'outline' {
  switch (s) {
    case 'posted':
      return 'default'
    case 'approved':
      return 'secondary'
    case 'rejected':
      return 'destructive'
    case 'reversed':
      return 'outline'
    default:
      return 'secondary'
  }
}
function formatWhen(iso: string | null | undefined): string {
  if (!iso) return '—'
  const { date, time } = formatDateTime(iso)
  return `${date} · ${time}`
}

const btnPrimary =
  'inline-flex items-center justify-center gap-2 rounded-lg bg-primary-700 px-3 py-1.5 text-sm font-medium text-white shadow-sm transition hover:bg-primary-700/90 focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-60'
const btnSecondary =
  'inline-flex items-center justify-center gap-2 rounded-lg border border-input bg-background px-3 py-1.5 text-sm font-medium text-foreground shadow-sm transition hover:bg-muted focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-60'
const btnDestructive =
  'inline-flex items-center justify-center gap-2 rounded-lg bg-destructive px-3 py-1.5 text-sm font-medium text-white shadow-sm transition hover:bg-destructive/90 focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-60'
const btnGhost =
  'inline-flex items-center gap-1.5 rounded-md px-3 py-2 text-sm font-medium text-muted-foreground transition hover:bg-muted hover:text-foreground focus:outline-none focus:ring-2 focus:ring-ring'
</script>

<template>
  <div class="space-y-6 p-6">
    <PageHeader
      :title="t('ledgerAdjustments.detail.title', 'Ledger adjustment')"
      :subtitle="adj?.description ?? ''"
      :breadcrumbs="[
        {
          label: t('ledgerAdjustments.title', 'Ledger adjustments'),
          path: '/ledger-adjustments',
        },
        { label: adj?.id.slice(0, 8) ?? '…', path: `/ledger-adjustments/${adjustmentId}` },
      ]"
    >
      <template #actions>
        <button
          type="button"
          :class="btnGhost"
          @click="router.push({ name: 'ledger-adjustments' })"
        >
          <ArrowLeft class="h-4 w-4" />
          {{ t('common.backToList', 'Back to list') }}
        </button>
      </template>
    </PageHeader>

    <!-- Loading / error -->
    <div
      v-if="loading"
      class="flex items-center justify-center rounded-lg border border-border bg-card py-12 text-sm text-muted-foreground"
    >
      <Loader2 class="mr-2 h-4 w-4 animate-spin" />
      {{ t('common.loading', 'Loading...') }}
    </div>
    <div
      v-else-if="error"
      class="flex items-start gap-2 rounded-lg border border-destructive/30 bg-destructive/5 p-4 text-sm text-destructive"
    >
      <AlertCircle class="mt-0.5 h-4 w-4 shrink-0" />
      <span>{{ error }}</span>
    </div>

    <template v-else-if="adj">
      <!-- Status & actions -->
      <section class="rounded-lg border border-border bg-card p-5">
        <div class="flex flex-wrap items-start justify-between gap-4">
          <div class="space-y-1">
            <div class="flex items-center gap-3">
              <Badge :variant="statusVariant(adj.status)">
                {{ t(`ledgerAdjustments.status.${adj.status}`, adj.status) }}
              </Badge>
              <span class="text-xs text-muted-foreground">
                ID {{ adj.id.slice(0, 8) }}… · {{ t(`ledgerAdjustments.entryTypes.${adj.entry_type}`, adj.entry_type) }}
              </span>
            </div>
            <div class="text-2xl font-semibold tabular-nums text-foreground">
              {{ formatMoney(adj.amount) }}
            </div>
            <div class="text-xs text-muted-foreground">
              {{ t(`ledgerAdjustments.reasons.${adj.reason}`, adj.reason.replace(/_/g, ' ')) }}
            </div>
          </div>

          <div class="flex flex-wrap items-center gap-2">
            <button
              v-if="canSubmit"
              type="button"
              :class="btnPrimary"
              :disabled="actionLoading !== null"
              @click="onSubmitAdj"
            >
              <Loader2 v-if="actionLoading === 'submit'" class="h-4 w-4 animate-spin" />
              <Send v-else class="h-4 w-4" />
              {{ t('ledgerAdjustments.actions.submit', 'Submit for approval') }}
            </button>

            <button
              v-if="canApprove"
              type="button"
              :class="btnPrimary"
              :disabled="actionLoading !== null"
              @click="onApprove"
            >
              <Loader2 v-if="actionLoading === 'approve'" class="h-4 w-4 animate-spin" />
              <CheckCircle2 v-else class="h-4 w-4" />
              {{ t('ledgerAdjustments.actions.approve', 'Approve') }}
            </button>

            <button
              v-if="canSecondApprove"
              type="button"
              :class="btnPrimary"
              :disabled="actionLoading !== null"
              @click="onSecondApprove"
            >
              <Loader2 v-if="actionLoading === 'second-approve'" class="h-4 w-4 animate-spin" />
              <ShieldCheck v-else class="h-4 w-4" />
              {{ t('ledgerAdjustments.actions.secondApprove', 'Second approve') }}
            </button>

            <button
              v-else-if="isFirstApprover"
              type="button"
              :class="btnSecondary"
              disabled
              :title="
                t(
                  'ledgerAdjustments.actions.secondApproveBlockedTitle',
                  'You already gave the first approval — a different user must do the second approval.',
                )
              "
            >
              <ShieldCheck class="h-4 w-4" />
              {{ t('ledgerAdjustments.actions.secondApproveBlocked', 'Second approve (needs different user)') }}
            </button>

            <button
              v-if="canReject"
              type="button"
              :class="btnDestructive"
              :disabled="actionLoading !== null"
              @click="onReject"
            >
              <Loader2 v-if="actionLoading === 'reject'" class="h-4 w-4 animate-spin" />
              <XCircle v-else class="h-4 w-4" />
              {{ t('ledgerAdjustments.actions.reject', 'Reject') }}
            </button>

            <button
              v-if="canPost"
              type="button"
              :class="btnPrimary"
              :disabled="actionLoading !== null"
              @click="onPost"
            >
              <Loader2 v-if="actionLoading === 'post'" class="h-4 w-4 animate-spin" />
              <FileCheck v-else class="h-4 w-4" />
              {{ t('ledgerAdjustments.actions.post', 'Post to ledger') }}
            </button>

            <button
              v-if="canReverse"
              type="button"
              :class="btnSecondary"
              :disabled="actionLoading !== null"
              @click="onReverse"
            >
              <Loader2 v-if="actionLoading === 'reverse'" class="h-4 w-4 animate-spin" />
              <RotateCcw v-else class="h-4 w-4" />
              {{ t('ledgerAdjustments.actions.reverse', 'Reverse') }}
            </button>
          </div>
        </div>
      </section>

      <!-- Details grid -->
      <section class="grid gap-4 md:grid-cols-2">
        <div class="rounded-lg border border-border bg-card p-5 space-y-3">
          <h3 class="text-sm font-semibold text-foreground">
            {{ t('ledgerAdjustments.detail.accounts', 'Accounts') }}
          </h3>
          <dl class="space-y-2 text-sm">
            <div class="flex items-center justify-between gap-3">
              <dt class="text-muted-foreground">
                {{ t('ledgerAdjustments.fields.target', 'Target') }}
              </dt>
              <dd class="text-right font-medium text-foreground">
                <span class="rounded-md bg-muted px-1.5 py-0.5 text-xs">
                  {{ t(`ledgerAdjustments.accountTypes.${adj.target_account_type}`, adj.target_account_type) }}
                </span>
                <code class="ml-2 text-xs">{{ adj.target_account_id.slice(0, 8) }}…</code>
              </dd>
            </div>
            <div class="flex items-center justify-between gap-3">
              <dt class="text-muted-foreground">
                {{ t('ledgerAdjustments.fields.counterparty', 'Counterparty') }}
              </dt>
              <dd class="text-right font-medium text-foreground">
                <template v-if="adj.counterparty_account_id && adj.counterparty_account_type">
                  <span class="rounded-md bg-muted px-1.5 py-0.5 text-xs">
                    {{ t(`ledgerAdjustments.accountTypes.${adj.counterparty_account_type}`, adj.counterparty_account_type) }}
                  </span>
                  <code class="ml-2 text-xs">{{ adj.counterparty_account_id.slice(0, 8) }}…</code>
                </template>
                <span v-else class="text-xs italic text-muted-foreground">
                  {{ t('ledgerAdjustments.detail.noCounterparty', 'not set — required before submission') }}
                </span>
              </dd>
            </div>
            <div v-if="adj.referenced_entry_id" class="flex items-center justify-between gap-3">
              <dt class="text-muted-foreground">
                {{ t('ledgerAdjustments.fields.referencedEntry', 'Corrects') }}
              </dt>
              <dd class="text-right">
                <code class="text-xs">{{ adj.referenced_entry_id.slice(0, 8) }}…</code>
              </dd>
            </div>
          </dl>
        </div>

        <div class="rounded-lg border border-border bg-card p-5 space-y-3">
          <h3 class="text-sm font-semibold text-foreground">
            {{ t('ledgerAdjustments.detail.approvals', 'Approval chain') }}
          </h3>
          <ol class="relative space-y-3 border-l border-border pl-5">
            <li class="relative">
              <span class="absolute -left-[1.4rem] top-0 flex h-5 w-5 items-center justify-center rounded-full bg-muted text-muted-foreground ring-2 ring-card">
                <span class="text-[10px] font-bold">1</span>
              </span>
              <p class="text-sm font-medium text-foreground">
                {{ t('ledgerAdjustments.detail.created', 'Draft created') }}
              </p>
              <p class="text-xs text-muted-foreground">{{ formatWhen(adj.created_at) }}</p>
            </li>
            <li v-if="adj.status !== 'draft'" class="relative">
              <span class="absolute -left-[1.4rem] top-0 flex h-5 w-5 items-center justify-center rounded-full bg-amber-500/15 text-amber-700 ring-2 ring-card">
                <Send class="h-3 w-3" />
              </span>
              <p class="text-sm font-medium text-foreground">
                {{ t('ledgerAdjustments.detail.submitted', 'Submitted for approval') }}
              </p>
              <p class="text-xs text-muted-foreground">{{ formatWhen(adj.updated_at) }}</p>
            </li>
            <li v-if="adj.approved_at" class="relative">
              <span class="absolute -left-[1.4rem] top-0 flex h-5 w-5 items-center justify-center rounded-full bg-emerald-500/15 text-emerald-700 ring-2 ring-card">
                <CheckCircle2 class="h-3 w-3" />
              </span>
              <p class="text-sm font-medium text-foreground">
                {{ t('ledgerAdjustments.detail.firstApproval', 'First approval') }}
              </p>
              <p class="text-xs text-muted-foreground">{{ formatWhen(adj.approved_at) }}</p>
            </li>
            <li v-if="adj.second_approved_at" class="relative">
              <span class="absolute -left-[1.4rem] top-0 flex h-5 w-5 items-center justify-center rounded-full bg-emerald-500/15 text-emerald-700 ring-2 ring-card">
                <ShieldCheck class="h-3 w-3" />
              </span>
              <p class="text-sm font-medium text-foreground">
                {{ t('ledgerAdjustments.detail.secondApproval', 'Second approval (four-eyes)') }}
              </p>
              <p class="text-xs text-muted-foreground">{{ formatWhen(adj.second_approved_at) }}</p>
            </li>
            <li v-if="adj.rejected_at" class="relative">
              <span class="absolute -left-[1.4rem] top-0 flex h-5 w-5 items-center justify-center rounded-full bg-destructive/15 text-destructive ring-2 ring-card">
                <XCircle class="h-3 w-3" />
              </span>
              <p class="text-sm font-medium text-foreground">
                {{ t('ledgerAdjustments.detail.rejected', 'Rejected') }}
              </p>
              <p class="text-xs text-muted-foreground">{{ formatWhen(adj.rejected_at) }}</p>
              <p v-if="adj.rejection_reason" class="mt-0.5 text-xs italic text-muted-foreground">
                {{ adj.rejection_reason }}
              </p>
            </li>
            <li v-if="adj.posted_at" class="relative">
              <span class="absolute -left-[1.4rem] top-0 flex h-5 w-5 items-center justify-center rounded-full bg-primary-700/15 text-primary-700 ring-2 ring-card">
                <FileCheck class="h-3 w-3" />
              </span>
              <p class="text-sm font-medium text-foreground">
                {{ t('ledgerAdjustments.detail.posted', 'Posted to ledger') }}
              </p>
              <p class="text-xs text-muted-foreground">{{ formatWhen(adj.posted_at) }}</p>
            </li>
            <li v-if="adj.reversed_at" class="relative">
              <span class="absolute -left-[1.4rem] top-0 flex h-5 w-5 items-center justify-center rounded-full bg-muted text-muted-foreground ring-2 ring-card">
                <RotateCcw class="h-3 w-3" />
              </span>
              <p class="text-sm font-medium text-foreground">
                {{ t('ledgerAdjustments.detail.reversed', 'Reversed') }}
              </p>
              <p class="text-xs text-muted-foreground">{{ formatWhen(adj.reversed_at) }}</p>
            </li>
          </ol>
        </div>
      </section>

      <!-- Supporting documents -->
      <section class="rounded-lg border border-border bg-card p-5 space-y-3">
        <div class="flex items-center justify-between">
          <h3 class="text-sm font-semibold text-foreground">
            {{ t('ledgerAdjustments.detail.supportingDocs', 'Supporting documents') }}
            <span class="ml-1 text-xs font-normal text-muted-foreground">
              ({{ adj.supporting_doc_count }})
            </span>
          </h3>
          <button
            v-if="adj.status === 'draft'"
            type="button"
            :class="btnSecondary"
            :disabled="uploading"
            @click="pickFile"
          >
            <Loader2 v-if="uploading" class="h-4 w-4 animate-spin" />
            <Paperclip v-else class="h-4 w-4" />
            {{ t('ledgerAdjustments.actions.attachDoc', 'Attach document') }}
          </button>
          <input
            ref="fileInput"
            type="file"
            class="sr-only"
            accept="application/pdf,image/*"
            @change="handleFileSelected"
          />
        </div>
        <p v-if="adj.supporting_doc_count === 0" class="text-xs italic text-muted-foreground">
          {{
            t(
              'ledgerAdjustments.detail.noDocs',
              'No documents yet. At least one supporting document is required before the adjustment can be submitted.',
            )
          }}
        </p>
        <ul v-else class="space-y-2">
          <li v-for="id in adj.supporting_document_ids" :key="id">
            <FilePreview :file-id="id" size="sm" />
          </li>
        </ul>
      </section>
    </template>

    <!-- Reject: prompt with reason (min 10 chars per backend) -->
    <PromptDialog
      v-model:is-open="rejectDialogOpen"
      :title="t('ledgerAdjustments.prompts.rejectTitle', 'Reject adjustment')"
      :message="t('ledgerAdjustments.prompts.rejectMessage', 'Explain why this adjustment is being rejected. The reason is visible on the approval history.')"
      :placeholder="t('ledgerAdjustments.prompts.rejectPlaceholder', 'E.g. Amount does not match the settlement agreement on file.')"
      :confirm-text="t('ledgerAdjustments.actions.reject', 'Reject')"
      :min-length="10"
      :is-loading="actionLoading === 'reject'"
      type="danger"
      @confirm="confirmReject"
    />

    <!-- Reverse: confirm (destructive/warning) -->
    <ConfirmationDialog
      :is-open="reverseDialogOpen"
      :title="t('ledgerAdjustments.prompts.reverseTitle', 'Reverse this adjustment?')"
      :message="t('ledgerAdjustments.prompts.reverseConfirm', 'A mirror entry will be posted for full audit. The original remains visible. This cannot be undone.')"
      type="warning"
      :confirm-text="t('ledgerAdjustments.actions.reverse', 'Reverse')"
      :is-loading="actionLoading === 'reverse'"
      @update:is-open="(v) => (reverseDialogOpen = v)"
      @confirm="confirmReverse"
      @cancel="reverseDialogOpen = false"
    />
  </div>
</template>
