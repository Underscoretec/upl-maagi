<script setup lang="ts">
import { computed } from 'vue'
import { ArrowLeft } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { formatDateTime, formatMoney, formatMonth, formatPercent } from '@/lib/format'
import OwnerAdvanceActions from '../components/OwnerAdvanceActions.vue'
import { useOwnerAccess, useOwnerAdvanceDetail } from '../composables/useOwnerDetails'
import { advanceReason, advanceStatusVariant } from '../display'
import type { AdvanceActionInput, ApiAdvance } from '../types'

/**
 * One advance of an owner (`owners/:id/advances/:advanceId`), opened from the
 * eye button of the Advances tab: GET /owners/{id}/advances/{advanceId}. Read-only
 * details, and the decisions its status allows for users with financial:update.
 */
const props = defineProps<{ id: string; advanceId: string }>()

const { t, te, locale } = useI18n()

const access = useOwnerAccess()
const { query, advance, decide, decideOnce, errorKey, decideErrorKey } = useOwnerAdvanceDetail(
  () => props.id,
  () => props.advanceId,
)

const backTo = computed(() => ({
  name: 'agency.owners.detail',
  params: { id: props.id },
  query: { tab: 'advances' },
}))

const label = (group: string, value: string) =>
  te(`owners.advances.${group}.${value}`) ? t(`owners.advances.${group}.${value}`) : value
const money = (m?: { amount: number; currency: string } | null) =>
  m ? formatMoney({ amount: m.amount, currency: m.currency }, locale.value) : '—'
const when = (value?: string | null) => (value ? formatDateTime(value, locale.value) || '—' : '—')

interface Field {
  id: string
  label: string
  value: string
  wide?: boolean
}
const fields = computed<Field[]>(() => {
  const a: ApiAdvance | null = advance.value
  if (!a) return []
  const page = (key: string) => t(`owners.advances.page.${key}`)
  const rows: (Field | false)[] = [
    !!a.owner_name && { id: 'owner', label: page('owner'), value: a.owner_name },
    { id: 'principal', label: page('principal'), value: money(a.principal_amount) },
    !!a.fee_amount?.amount && { id: 'fee', label: page('fee'), value: money(a.fee_amount) },
    { id: 'outstanding', label: page('outstanding'), value: money(a.outstanding_amount) },
    { id: 'mode', label: page('mode'), value: label('modes', a.recoupment_mode) },
    a.recoupment_mode === 'percentage' &&
      a.recoupment_rate !== undefined && {
        id: 'rate',
        label: page('rate'),
        value: formatPercent(a.recoupment_rate, locale.value),
      },
    !!a.recoupment_fixed && {
      id: 'fixed',
      label: page('fixed'),
      value: money(a.recoupment_fixed),
    },
    { id: 'source', label: page('source'), value: label('sources', a.funding_source) },
    {
      id: 'recoveryStart',
      label: page('recoveryStart'),
      value: a.recovery_start
        ? formatMonth(a.recovery_start, locale.value)
        : t('owners.advances.recovery.nextSettlement'),
    },
    { id: 'reason', label: page('reason'), value: advanceReason(t, a), wide: true },
    !!a.notes && { id: 'notes', label: page('notes'), value: a.notes, wide: true },
    !!a.agreement_note && {
      id: 'agreement',
      label: page('agreement'),
      value: a.agreement_note,
      wide: true,
    },
  ]
  return rows.filter((row): row is Field => row !== false)
})

const history = computed<Field[]>(() => {
  const a = advance.value
  if (!a) return []
  const page = (key: string) => t(`owners.advances.page.${key}`)
  const rows: (Field | false)[] = [
    { id: 'requested', label: page('requested'), value: when(a.requested_at) },
    !!a.approved_at && { id: 'approved', label: page('approvedAt'), value: when(a.approved_at) },
    !!a.disbursed_at && {
      id: 'disbursed',
      label: page('disbursedAt'),
      value: when(a.disbursed_at),
    },
    !!a.fully_recouped_at && {
      id: 'recouped',
      label: page('recoupedAt'),
      value: when(a.fully_recouped_at),
    },
  ]
  return rows.filter((row): row is Field => row !== false)
})

async function onDecide(input: AdvanceActionInput) {
  try {
    await decideOnce(input)
  } catch {
    // Shown under the actions through decideErrorKey.
  }
}
</script>

<template>
  <div
    class="mx-auto grid w-full min-w-0 max-w-screen-2xl grid-cols-1 gap-4 py-2"
    data-testid="owner-advance-page"
  >
    <Button variant="ghost" size="sm" class="-ml-2 w-fit text-muted-foreground" as-child>
      <RouterLink :to="backTo" data-testid="owner-advance-back">
        <ArrowLeft />{{ t('owners.advances.page.back') }}
      </RouterLink>
    </Button>

    <div
      v-if="query.isPending.value && !errorKey"
      class="grid gap-3"
      data-testid="owner-advance-loading"
    >
      <Skeleton class="h-10 w-2/3" />
      <Skeleton class="h-48 rounded-xl" />
    </div>

    <Alert
      v-else-if="errorKey"
      variant="destructive"
      role="alert"
      data-testid="owner-advance-load-error"
    >
      <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
        <span>{{ t(errorKey) }}</span>
        <Button
          v-if="
            query.isError.value &&
            errorKey !== 'owners.details.errors.advance_not_found' &&
            errorKey !== 'owners.details.errors.forbidden'
          "
          variant="outline"
          size="sm"
          @click="query.refetch()"
        >
          {{ t('common.retry') }}
        </Button>
      </AlertDescription>
    </Alert>

    <template v-else-if="advance">
      <header class="flex flex-wrap items-start justify-between gap-3">
        <div class="grid min-w-0 gap-1">
          <h1 class="text-lg font-medium wrap-break-word">{{ t('owners.advances.page.title') }}</h1>
          <p class="text-sm text-muted-foreground">{{ advance.owner_name }}</p>
        </div>
        <div class="flex flex-wrap items-center gap-x-3 gap-y-1">
          <span class="text-xl font-medium tabular-nums" data-testid="owner-advance-amount">
            {{ money(advance.principal_amount) }}
          </span>
          <Badge :variant="advanceStatusVariant(advance.status)" data-testid="owner-advance-status">
            {{ label('statuses', advance.status) }}
          </Badge>
        </div>
      </header>

      <section class="grid gap-3 rounded-xl border bg-background p-4 dark:bg-input/10">
        <h2 class="text-sm font-medium">{{ t('owners.advances.page.details') }}</h2>
        <dl
          class="grid grid-cols-2 gap-3 text-sm lg:grid-cols-4"
          data-testid="owner-advance-fields"
        >
          <div
            v-for="field in fields"
            :key="field.id"
            class="grid min-w-0 gap-1"
            :class="field.wide && 'col-span-2 lg:col-span-4'"
          >
            <dt class="text-xs text-muted-foreground uppercase">{{ field.label }}</dt>
            <dd class="wrap-break-word" :data-testid="`owner-advance-field-${field.id}`">
              {{ field.value }}
            </dd>
          </div>
        </dl>
      </section>

      <section class="grid gap-3 rounded-xl border bg-background p-4 dark:bg-input/10">
        <h2 class="text-sm font-medium">{{ t('owners.advances.page.history') }}</h2>
        <dl class="grid grid-cols-2 gap-3 text-sm lg:grid-cols-4">
          <div v-for="field in history" :key="field.id" class="grid min-w-0 gap-1">
            <dt class="text-xs text-muted-foreground uppercase">{{ field.label }}</dt>
            <dd class="wrap-break-word">{{ field.value }}</dd>
          </div>
        </dl>
      </section>

      <section
        v-if="access.canDecideAdvance.value"
        class="grid gap-3 rounded-xl border bg-background p-4 empty:hidden dark:bg-input/10"
      >
        <OwnerAdvanceActions
          :advance="advance"
          :pending="decide.isPending.value"
          :error-key="decideErrorKey"
          :can-approve="access.canApproveAdvance.value"
          @decide="onDecide"
        />
      </section>
    </template>
  </div>
</template>
