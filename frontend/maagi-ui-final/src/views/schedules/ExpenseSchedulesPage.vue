<script setup lang="ts">
/**
 * ExpenseSchedulesPage — list of recurring expense templates with inline
 * pause / resume / cancel / run-now actions.
 *
 * Scheduler context: the backend cron generates new expenses on
 * `next_generation_date`. "Run now" forces a generation sweep across all
 * eligible schedules (useful for testing or catch-up). Pausing stops
 * future generations without touching past ones; resuming picks up the
 * cadence again.
 *
 * Styling follows the expense module convention — raw HTML + tokens.
 */
import { ref, computed, onMounted, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import {
  Plus,
  Loader2,
  AlertCircle,
  Pause,
  Play,
  Ban,
  Zap,
  RotateCw,
  Repeat,
} from 'lucide-vue-next'

import PageHeader from '@/components/ui/PageHeader.vue'
import { Badge } from '@/components/ui/badge'
import PromptDialog from '@/components/ui/PromptDialog.vue'

import { expenseScheduleApi } from '@/services/expenseScheduleApi'
import { formatMoney } from '@/utils/currency'
import { formatDateTime } from '@/utils/formatDateTime'
import { toast } from '@/utils/toast'
import { friendlyApiError } from '@/utils/apiErrors'
import { useApiError } from '@/composables/useApiError'
import type {
  ExpenseSchedule,
  RecurringExpenseScheduleStatus,
  RecurringFrequency,
} from '@/types/expenseSchedule'

const router = useRouter()
const { t } = useTranslation()

const loading = ref(false)
const { message: error, capture: captureListError, clear: clearListError } = useApiError()
const items = ref<ExpenseSchedule[]>([])
const actionLoading = ref<string | null>(null)

const statusFilter = ref<string>('')
const frequencyFilter = ref<string>('')

const statuses: RecurringExpenseScheduleStatus[] = [
  'active',
  'paused',
  'completed',
  'cancelled',
]
const frequencies: RecurringFrequency[] = [
  'weekly',
  'biweekly',
  'monthly',
  'quarterly',
  'semiannual',
  'annually',
]

async function fetchList() {
  loading.value = true
  clearListError()
  try {
    const res = await expenseScheduleApi.list({
      status: (statusFilter.value as RecurringExpenseScheduleStatus) || undefined,
      frequency: (frequencyFilter.value as RecurringFrequency) || undefined,
    })
    items.value = res.items
  } catch (err) {
    captureListError(err)
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  fetchList().catch(() => {})
})

watch([statusFilter, frequencyFilter], fetchList)

// Dialog state for pause / cancel
const pauseTarget = ref<ExpenseSchedule | null>(null)
const cancelTarget = ref<ExpenseSchedule | null>(null)

function onPause(s: ExpenseSchedule) {
  pauseTarget.value = s
}
async function confirmPause(reason: string) {
  const s = pauseTarget.value
  if (!s) return
  pauseTarget.value = null
  actionLoading.value = `pause-${s.id}`
  try {
    const updated = await expenseScheduleApi.pause(s.id, { reason })
    items.value = items.value.map((i) => (i.id === s.id ? updated : i))
    toast.success(t('toasts.schedule.paused', 'Schedule paused'))
  } catch (err) {
    toast.error(friendlyApiError(err))
  } finally {
    actionLoading.value = null
  }
}

async function onResume(s: ExpenseSchedule) {
  actionLoading.value = `resume-${s.id}`
  try {
    const updated = await expenseScheduleApi.resume(s.id)
    items.value = items.value.map((i) => (i.id === s.id ? updated : i))
    toast.success(t('toasts.schedule.resumed', 'Schedule resumed'))
  } catch (err) {
    toast.error(friendlyApiError(err))
  } finally {
    actionLoading.value = null
  }
}

function onCancel(s: ExpenseSchedule) {
  cancelTarget.value = s
}
async function confirmCancel(reason: string) {
  const s = cancelTarget.value
  if (!s) return
  cancelTarget.value = null
  actionLoading.value = `cancel-${s.id}`
  try {
    const updated = await expenseScheduleApi.cancel(s.id, { reason })
    items.value = items.value.map((i) => (i.id === s.id ? updated : i))
    toast.success(t('toasts.schedule.cancelled', 'Schedule cancelled'))
  } catch (err) {
    toast.error(friendlyApiError(err))
  } finally {
    actionLoading.value = null
  }
}

async function onRunNowGlobal() {
  actionLoading.value = 'run-now'
  try {
    const res = await expenseScheduleApi.runNow()
    toast.success(
      t(
        'toasts.schedule.runNow',
        'Generated {{count}} expense(s) from due schedules',
        { count: res.generated ?? 0 },
      ),
    )
    await fetchList()
  } catch (err) {
    toast.error(friendlyApiError(err))
  } finally {
    actionLoading.value = null
  }
}

// ---------- Presentation helpers ----------
function statusVariant(
  s: RecurringExpenseScheduleStatus,
): 'default' | 'secondary' | 'destructive' | 'outline' {
  switch (s) {
    case 'active':
      return 'default'
    case 'paused':
      return 'secondary'
    case 'cancelled':
      return 'destructive'
    case 'completed':
      return 'outline'
    default:
      return 'secondary'
  }
}
function frequencyLabel(f: RecurringFrequency): string {
  return t(`schedules.frequency.${f}`, f)
}
function formatNext(iso: string | null | undefined): string {
  if (!iso) return '—'
  const { date } = formatDateTime(iso)
  return date
}

const btnPrimary =
  'inline-flex items-center gap-2 rounded-lg bg-primary-700 px-4 py-2 text-sm font-medium text-white shadow-sm transition hover:bg-primary-700/90 focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-60'
const btnSecondary =
  'inline-flex items-center gap-1.5 rounded-md border border-input bg-background px-2.5 py-1 text-xs font-medium text-foreground transition hover:bg-muted focus:outline-none focus:ring-2 focus:ring-ring disabled:cursor-not-allowed disabled:opacity-60'
const btnDanger =
  'inline-flex items-center gap-1.5 rounded-md border border-destructive/30 bg-destructive/5 px-2.5 py-1 text-xs font-medium text-destructive transition hover:bg-destructive/10 focus:outline-none focus:ring-2 focus:ring-destructive disabled:cursor-not-allowed disabled:opacity-60'
</script>

<template>
  <div class="space-y-6 p-6">
    <PageHeader
      :title="t('schedules.title', 'Recurring expense schedules')"
      :subtitle="
        t(
          'schedules.subtitle',
          'CRON-driven templates that auto-generate expenses on a cadence. Pause, resume, or run them on demand.',
        )
      "
      :breadcrumbs="[
        { label: t('common.home', 'Home'), path: '/' },
        { label: t('schedules.title', 'Recurring schedules'), path: '/expense-schedules' },
      ]"
    >
      <template #actions>
        <button
          type="button"
          :class="btnSecondary + ' px-3 py-2 text-sm'"
          :disabled="actionLoading === 'run-now'"
          @click="onRunNowGlobal"
        >
          <Loader2 v-if="actionLoading === 'run-now'" class="h-4 w-4 animate-spin" />
          <Zap v-else class="h-4 w-4" />
          {{ t('schedules.actions.runNow', 'Run now') }}
        </button>
        <button
          type="button"
          :class="btnPrimary"
          @click="router.push({ name: 'expense-schedule-create' })"
        >
          <Plus class="h-4 w-4" />
          {{ t('schedules.newSchedule', 'New schedule') }}
        </button>
      </template>
    </PageHeader>

    <!-- Filters -->
    <section class="flex flex-wrap items-end gap-3 rounded-lg border border-border bg-card p-4">
      <div class="flex-1 min-w-[180px]">
        <label class="mb-1 block text-xs font-medium text-muted-foreground">
          {{ t('schedules.filters.status', 'Status') }}
        </label>
        <select
          v-model="statusFilter"
          class="w-full rounded-md border border-input bg-background px-3 py-2 text-sm text-foreground focus:border-primary-700 focus:outline-none focus:ring-2 focus:ring-ring"
        >
          <option value="">{{ t('common.all', 'All') }}</option>
          <option v-for="s in statuses" :key="s" :value="s">
            {{ t(`schedules.status.${s}`, s) }}
          </option>
        </select>
      </div>

      <div class="flex-1 min-w-[180px]">
        <label class="mb-1 block text-xs font-medium text-muted-foreground">
          {{ t('schedules.filters.frequency', 'Frequency') }}
        </label>
        <select
          v-model="frequencyFilter"
          class="w-full rounded-md border border-input bg-background px-3 py-2 text-sm text-foreground focus:border-primary-700 focus:outline-none focus:ring-2 focus:ring-ring"
        >
          <option value="">{{ t('common.all', 'All') }}</option>
          <option v-for="f in frequencies" :key="f" :value="f">
            {{ frequencyLabel(f) }}
          </option>
        </select>
      </div>
    </section>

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

    <div
      v-else-if="items.length === 0"
      class="flex flex-col items-center justify-center gap-3 rounded-lg border border-dashed border-border bg-card py-16 text-center"
    >
      <Repeat class="h-10 w-10 text-muted-foreground" />
      <p class="text-sm font-medium text-foreground">
        {{ t('schedules.empty.title', 'No recurring schedules') }}
      </p>
      <p class="max-w-sm text-xs text-muted-foreground">
        {{
          t(
            'schedules.empty.subtitle',
            'Create a schedule to auto-generate expenses (rent, utilities, taxes, subscriptions) on a recurring cadence.',
          )
        }}
      </p>
    </div>

    <div v-else class="overflow-hidden rounded-lg border border-border bg-card">
      <table class="w-full text-sm">
        <thead class="border-b border-border bg-muted/40 text-xs font-medium uppercase tracking-wide text-muted-foreground">
          <tr>
            <th class="px-4 py-3 text-left">
              {{ t('schedules.table.name', 'Name') }}
            </th>
            <th class="px-4 py-3 text-left">
              {{ t('schedules.table.frequency', 'Frequency') }}
            </th>
            <th class="px-4 py-3 text-right">
              {{ t('schedules.table.amount', 'Amount') }}
            </th>
            <th class="px-4 py-3 text-left">
              {{ t('schedules.table.next', 'Next run') }}
            </th>
            <th class="px-4 py-3 text-left">
              {{ t('schedules.table.generated', 'Generated') }}
            </th>
            <th class="px-4 py-3 text-left">
              {{ t('schedules.table.status', 'Status') }}
            </th>
            <th class="px-4 py-3 text-right">
              {{ t('schedules.table.actions', 'Actions') }}
            </th>
          </tr>
        </thead>
        <tbody class="divide-y divide-border">
          <tr v-for="s in items" :key="s.id" class="transition hover:bg-muted/40">
            <td class="px-4 py-3">
              <div class="font-medium text-foreground">{{ s.name }}</div>
              <div class="max-w-md truncate text-xs text-muted-foreground">
                {{ s.description }}
              </div>
            </td>
            <td class="px-4 py-3 text-muted-foreground">
              {{ frequencyLabel(s.frequency) }}
            </td>
            <td class="px-4 py-3 text-right font-medium tabular-nums text-foreground">
              {{ formatMoney(s.amount) }}
            </td>
            <td class="px-4 py-3 text-xs text-muted-foreground tabular-nums">
              {{ formatNext(s.next_generation_date) }}
            </td>
            <td class="px-4 py-3 text-xs text-muted-foreground tabular-nums">
              {{ s.generated_count }}
            </td>
            <td class="px-4 py-3">
              <Badge :variant="statusVariant(s.status)">
                {{ t(`schedules.status.${s.status}`, s.status) }}
              </Badge>
              <p
                v-if="s.status === 'paused' && s.paused_reason"
                class="mt-0.5 max-w-[180px] truncate text-[10px] italic text-muted-foreground"
                :title="s.paused_reason"
              >
                {{ s.paused_reason }}
              </p>
            </td>
            <td class="px-4 py-3">
              <div class="flex items-center justify-end gap-1.5">
                <button
                  v-if="s.status === 'active'"
                  type="button"
                  :class="btnSecondary"
                  :disabled="actionLoading !== null"
                  @click="onPause(s)"
                >
                  <Loader2 v-if="actionLoading === `pause-${s.id}`" class="h-3 w-3 animate-spin" />
                  <Pause v-else class="h-3 w-3" />
                  {{ t('schedules.actions.pause', 'Pause') }}
                </button>
                <button
                  v-if="s.status === 'paused'"
                  type="button"
                  :class="btnSecondary"
                  :disabled="actionLoading !== null"
                  @click="onResume(s)"
                >
                  <Loader2 v-if="actionLoading === `resume-${s.id}`" class="h-3 w-3 animate-spin" />
                  <Play v-else class="h-3 w-3" />
                  {{ t('schedules.actions.resume', 'Resume') }}
                </button>
                <button
                  v-if="s.status === 'active' || s.status === 'paused'"
                  type="button"
                  :class="btnDanger"
                  :disabled="actionLoading !== null"
                  @click="onCancel(s)"
                >
                  <Loader2 v-if="actionLoading === `cancel-${s.id}`" class="h-3 w-3 animate-spin" />
                  <Ban v-else class="h-3 w-3" />
                  {{ t('schedules.actions.cancel', 'Cancel') }}
                </button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Pause prompt -->
    <PromptDialog
      :is-open="pauseTarget !== null"
      :title="t('schedules.prompts.pauseTitle', 'Pause this schedule?')"
      :message="t('schedules.prompts.pauseMessage', 'No new expenses will be generated while paused. Record a reason so the next reviewer understands the context.')"
      :placeholder="t('schedules.prompts.pausePlaceholder', 'E.g. Vendor renegotiation in progress.')"
      :confirm-text="t('schedules.actions.pause', 'Pause')"
      :min-length="3"
      type="warning"
      :is-loading="actionLoading?.startsWith('pause-') ?? false"
      @update:is-open="(v) => !v && (pauseTarget = null)"
      @confirm="confirmPause"
      @cancel="pauseTarget = null"
    />

    <!-- Cancel prompt -->
    <PromptDialog
      :is-open="cancelTarget !== null"
      :title="t('schedules.prompts.cancelTitle', 'Cancel this schedule?')"
      :message="t('schedules.prompts.cancelMessage', 'Cancelling is permanent — the schedule cannot be resumed afterwards. Record why so the audit trail is clear.')"
      :placeholder="t('schedules.prompts.cancelPlaceholder', 'E.g. Vendor contract ended, no longer relevant.')"
      :confirm-text="t('schedules.actions.cancel', 'Cancel schedule')"
      :min-length="3"
      type="danger"
      :is-loading="actionLoading?.startsWith('cancel-') ?? false"
      @update:is-open="(v) => !v && (cancelTarget = null)"
      @confirm="confirmCancel"
      @cancel="cancelTarget = null"
    />
  </div>
</template>
