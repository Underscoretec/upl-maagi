<script setup lang="ts">
import { computed, type Component } from 'vue'
import { CalendarCheck, CircleDollarSign, Info, RefreshCcw, Wallet } from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Progress } from '@/components/ui/progress'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { Skeleton } from '@/components/ui/skeleton'
import { useToast } from '@/composables/useToast'
import {
  advanceReason,
  advanceRecovery,
  advanceStatusVariant,
  getOwner,
  isAdvancePaidOut,
  OwnerAdvanceActions,
  ownerKeys,
  useOwnerAccess,
  useOwnerAdvanceDetail,
} from '@/features/owners'
import { formatDate, formatDateTime, formatMoney, formatPercent } from '@/lib/format'
import { advanceOwner, recoveredShare } from '../display'
import AdvanceRecoveries from './AdvanceRecoveries.vue'

/**
 * One advance beside the table: read again each time it opens, so the decisions
 * offered match its status now. Mounted only while open.
 */
const props = defineProps<{ ownerId: string; advanceId: string }>()
const emit = defineEmits<{ close: [] }>()

const { t, te, locale } = useI18n()
const toast = useToast()
const access = useOwnerAccess()

const { query, advance, decide, decideOnce, errorKey, decideErrorKey } = useOwnerAdvanceDetail(
  () => props.ownerId,
  () => props.advanceId,
)
/** Only for the code in the title, which the advance does not carry: left out when it cannot be read. */
const owner = useQuery({
  queryKey: computed(() => ownerKeys.detail(props.ownerId)),
  queryFn: ({ signal }) => getOwner(props.ownerId, signal),
  retry: false,
})

const label = (group: string, value: string) =>
  te(`owners.advances.${group}.${value}`) ? t(`owners.advances.${group}.${value}`) : value
const money = (m: { amount: number; currency: string }) =>
  formatMoney({ amount: m.amount, currency: m.currency }, locale.value)
const when = (iso?: string | null) => (iso && formatDateTime(iso, locale.value)) || '—'

const paidOut = computed(() => !!advance.value && isAdvancePaidOut(advance.value.status))
const share = computed(() => (advance.value && paidOut.value ? recoveredShare(advance.value) : 0))
const paidCaption = computed(() => {
  const a = advance.value
  if (!a) return ''
  if (a.disbursed_at) {
    return t('advances.sheet.paidOn', { date: formatDate(a.disbursed_at, locale.value) })
  }
  if (paidOut.value) return ''
  return t(a.status === 'rejected' ? 'advances.sheet.neverPaid' : 'advances.sheet.notPaid')
})
const leftCaption = computed(() => {
  const a = advance.value
  if (!a) return ''
  if (a.outstanding_amount.amount <= 0) return t('advances.sheet.nothingLeft')
  return paidOut.value
    ? t('advances.sheet.recoveredShare', { percent: formatPercent(share.value, locale.value) })
    : ''
})
const mode = computed(() => {
  const a = advance.value
  if (!a) return ''
  const name = label('modes', a.recoupment_mode)
  if (a.recoupment_mode === 'percentage' && a.recoupment_rate) {
    return `${name} (${formatPercent(a.recoupment_rate, locale.value)})`
  }
  return a.recoupment_mode === 'fixed_amount' && a.recoupment_fixed
    ? `${name} (${money(a.recoupment_fixed)})`
    : name
})

interface Term {
  id: string
  icon: Component
  value: string
}
const terms = computed<Term[]>(() => {
  const a = advance.value
  if (!a) return []
  const rows: (Term | false)[] = [
    { id: 'date', icon: CalendarCheck, value: when(a.requested_at) },
    {
      id: 'source',
      icon: CircleDollarSign,
      value: label('sources', a.funding_source || 'agency_funds'),
    },
    { id: 'recovery', icon: RefreshCcw, value: advanceRecovery(t, locale.value, a) },
    { id: 'mode', icon: Info, value: mode.value },
    !!a.fee_amount?.amount && { id: 'fee', icon: CircleDollarSign, value: money(a.fee_amount) },
    !!a.disbursed_at && { id: 'paidOut', icon: Wallet, value: when(a.disbursed_at) },
    !!a.fully_recouped_at && {
      id: 'recoveredOn',
      icon: CalendarCheck,
      value: when(a.fully_recouped_at),
    },
  ]
  return rows.filter((row): row is Term => row !== false)
})
const texts = computed(() => {
  const a = advance.value
  if (!a) return []
  return [
    { id: 'reason', value: advanceReason(t, a) },
    { id: 'agreement', value: a.agreement_note ?? '' },
    { id: 'notes', value: a.notes ?? '' },
  ].filter((row) => row.value.trim())
})

const canRetry = computed(
  () =>
    query.isError.value &&
    errorKey.value !== 'owners.details.errors.advance_not_found' &&
    errorKey.value !== 'owners.details.errors.forbidden',
)

async function onDecide(input: Parameters<typeof decideOnce>[0]) {
  try {
    if (await decideOnce(input)) toast.success(t(`advances.done.${input.action}`))
  } catch {
    // Shown above the buttons through decideErrorKey.
  }
}
/** Not while a decision is on its way: its outcome must be seen. */
function onOpenChange(value: boolean) {
  if (!value && !decide.isPending.value) emit('close')
}
</script>

<template>
  <Sheet :open="true" @update:open="onOpenChange">
    <SheetContent
      class="gap-0 overflow-y-auto data-[side=right]:w-full data-[side=right]:sm:max-w-md"
      data-testid="advance-sheet"
    >
      <SheetHeader class="border-b px-5 py-4">
        <SheetTitle class="pr-8 text-base">{{ t('advances.sheet.title') }}</SheetTitle>
        <SheetDescription class="mt-2 text-xs tracking-wide uppercase">
          {{ t('advances.sheet.kicker') }}
        </SheetDescription>
        <template v-if="advance">
          <p class="text-lg font-medium wrap-break-word" data-testid="advance-sheet-owner">
            {{ advanceOwner(t, advance) }}
            <template v-if="owner.data.value?.owner_code">
              <span class="text-muted-foreground" aria-hidden="true">•</span>
              {{ owner.data.value.owner_code }}
            </template>
          </p>
          <Badge
            class="mt-1"
            :variant="advanceStatusVariant(advance.status)"
            data-testid="advance-sheet-status"
          >
            {{ label('statuses', advance.status) }}
          </Badge>
        </template>
        <template v-else-if="!errorKey">
          <Skeleton class="h-7 w-48" />
          <Skeleton class="mt-1 h-5 w-24 rounded-full" />
        </template>
      </SheetHeader>

      <!-- Keeps some height on a short screen: the whole drawer scrolls then, so the buttons stay in reach. -->
      <div class="min-h-40 flex-1 overflow-y-auto">
        <Alert
          v-if="errorKey"
          variant="destructive"
          role="alert"
          class="m-5 w-auto"
          data-testid="advance-sheet-error"
        >
          <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
            {{ t(errorKey) }}
            <Button v-if="canRetry" variant="outline" size="sm" @click="query.refetch()">
              {{ t('common.retry') }}
            </Button>
          </AlertDescription>
        </Alert>
        <div v-else-if="!advance" class="grid gap-3 p-5" data-testid="advance-sheet-loading">
          <Skeleton class="h-20" />
          <Skeleton class="h-48" />
          <Skeleton class="h-16" />
        </div>

        <template v-else>
          <section class="grid gap-3 border-b px-5 py-4">
            <h3 class="text-xs tracking-wide text-muted-foreground uppercase">
              {{ t('advances.sheet.payments') }}
            </h3>
            <!-- Both boxes share their three rows: a label on two lines keeps the amounts level. -->
            <dl class="grid grid-cols-2 gap-x-3 wrap-anywhere">
              <div
                class="row-span-3 grid grid-rows-subgrid gap-y-0.5 rounded-lg border border-success/30 bg-success/10 p-3"
              >
                <dt class="text-xs text-success uppercase">{{ t('advances.sheet.amount') }}</dt>
                <dd class="font-medium tabular-nums" data-testid="advance-sheet-amount">
                  {{ money(advance.principal_amount) }}
                </dd>
                <dd class="text-xs text-foreground/75" data-testid="advance-sheet-paid">
                  {{ paidCaption }}
                </dd>
              </div>
              <div class="row-span-3 grid grid-rows-subgrid gap-y-0.5 rounded-lg border p-3">
                <dt class="text-xs text-muted-foreground uppercase">
                  {{ t('advances.sheet.outstanding') }}
                </dt>
                <dd class="font-medium tabular-nums" data-testid="advance-sheet-outstanding">
                  {{ money(advance.outstanding_amount) }}
                </dd>
                <dd class="text-xs text-muted-foreground">{{ leftCaption }}</dd>
              </div>
            </dl>
            <Progress :model-value="share" :aria-label="t('advances.sheet.progress')" />

            <div class="rounded-lg border">
              <h3 class="border-b px-3 py-2.5 text-sm font-medium">
                {{ t('advances.sheet.terms') }}
              </h3>
              <dl class="divide-y px-3 text-sm">
                <div v-for="term in terms" :key="term.id" class="flex items-center gap-2.5 py-2.5">
                  <span
                    class="flex size-7 shrink-0 items-center justify-center rounded-md border"
                    aria-hidden="true"
                  >
                    <component :is="term.icon" class="size-3.5" />
                  </span>
                  <dt>{{ t(`advances.sheet.${term.id}`) }}</dt>
                  <dd
                    class="ml-auto min-w-0 text-right wrap-break-word text-muted-foreground"
                    :data-testid="`advance-sheet-term-${term.id}`"
                  >
                    {{ term.value }}
                  </dd>
                </div>
              </dl>
            </div>
          </section>

          <section v-for="text in texts" :key="text.id" class="grid gap-1.5 border-b px-5 py-4">
            <h3 class="text-xs tracking-wide text-muted-foreground uppercase">
              {{ t(`advances.sheet.${text.id}`) }}
            </h3>
            <p class="text-sm wrap-break-word whitespace-pre-line">{{ text.value }}</p>
          </section>

          <section class="grid gap-1.5 px-5 py-4">
            <h3 class="text-xs tracking-wide text-muted-foreground uppercase">
              {{ t('advances.sheet.recoveries') }}
            </h3>
            <AdvanceRecoveries :advance="advance" />
          </section>
        </template>
      </div>

      <SheetFooter v-if="advance" class="gap-3 border-t px-5 py-3">
        <OwnerAdvanceActions
          v-if="access.canDecideAdvance.value"
          :advance="advance"
          :pending="decide.isPending.value"
          :error-key="decideErrorKey"
          :can-approve="access.canApproveAdvance.value"
          @decide="onDecide"
        />
        <Button variant="link" size="sm" class="h-auto w-fit p-0" as-child>
          <RouterLink
            :to="{
              name: 'agency.owners.detail',
              params: { id: ownerId },
              query: { tab: 'advances' },
            }"
          >
            {{ t('advances.sheet.openOwner') }}
          </RouterLink>
        </Button>
      </SheetFooter>
    </SheetContent>
  </Sheet>
</template>
