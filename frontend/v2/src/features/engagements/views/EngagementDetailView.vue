<script setup lang="ts">
import { computed, ref } from 'vue'
import {
  ArrowLeft,
  ArrowUpRight,
  CalendarClock,
  CalendarX2,
  CircleAlert,
  CircleCheck,
  CircleX,
  Lock,
  Pause,
  Pencil,
  Play,
  X,
  type LucideIcon,
} from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { useAgencyCurrency } from '@/features/agency/useAgencyCurrency'

import CopyButton from '@/components/CopyButton.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { Spinner } from '@/components/ui/spinner'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { isApiError } from '@/lib/api'
import { formatDate } from '@/lib/format'
import { engagementKeys, getEngagement } from '../api'
import CloseEngagementDialog from '../components/CloseEngagementDialog.vue'
import EngagementLeasesCard from '../components/EngagementLeasesCard.vue'
import { salutationCode } from '@/features/owners/display'
import PropertyEngagementsCard from '../components/PropertyEngagementsCard.vue'
import ReplaceActiveDialog from '../components/ReplaceActiveDialog.vue'
import { useEngagementActions } from '../composables/useEngagementActions'
import { takeEngagementNotice } from '../created'
import {
  allowedActions,
  commissionSummary,
  engagementLocation,
  engagementReference,
  enumLabel,
  formatMajor,
  isEditable,
  startsLater,
  statusVariant,
  typeVariant,
  type EngagementActionId,
} from '../display'

/**
 * Portfolio → Engagements → one engagement: what was agreed with the owner
 * (service, dates, commission, notes), its property and owner, and what can
 * be done with it: edit (not once closed) and the status changes.
 */
const props = defineProps<{ id: string }>()

const { t, te, locale } = useI18n()
const { currency: agencyCurrency } = useAgencyCurrency()

const {
  data: engagement,
  isPending,
  isError,
  error,
  refetch,
  isFetching,
} = useQuery({
  queryKey: computed(() => engagementKeys.detail(props.id)),
  queryFn: ({ signal }) => getEngagement(props.id, signal),
})

/** 404 for an unknown engagement, 400 for an id that is not one. */
const errorKey = computed(() => {
  if (!isError.value || engagement.value) return null
  const err = error.value
  if (isApiError(err) && (err.status === 404 || err.status === 400)) {
    return 'engagements.errors.codes.ENGAGEMENT_NOT_FOUND'
  }
  if (isApiError(err) && err.status === 403) return 'engagements.errors.forbidden'
  return 'engagements.errors.loadOne'
})
const canRetry = computed(() => errorKey.value === 'engagements.errors.loadOne')

// --- Status changes and confirmations ------------------------------------------

const actions = useEngagementActions()
/** Back from the form ("ENG-0012 was saved"): confirm it once. */
const formNotice = ref(takeEngagementNotice())

const notice = computed(() => {
  const outcome = actions.outcome.value
  if (outcome) return { error: outcome.kind === 'error', text: t(outcome.key, outcome.params) }
  if (formNotice.value) {
    const { action, reference, errorKey: why } = formNotice.value
    const text = t(`engagements.notice.${action}`, { reference })
    return why ? { error: true, text: `${text} ${t(why)}` } : { error: false, text }
  }
  return null
})
function dismissNotice() {
  formNotice.value = null
  actions.outcome.value = null
}

/** The status change being sent, for its button's spinner. */
const running = ref<EngagementActionId | null>(null)
async function run(id: EngagementActionId) {
  if (!engagement.value) return
  running.value = id
  try {
    await actions.start(engagement.value, id)
  } finally {
    running.value = null
  }
}

const ICONS: Record<EngagementActionId, LucideIcon> = {
  activate: Play,
  unschedule: CalendarX2,
  pause: Pause,
  close: CircleX,
}
const statusActions = computed(() => {
  const e = engagement.value
  if (!e) return []
  return allowedActions(e.status).map((id) => {
    const schedules = id === 'activate' && startsLater(e)
    return {
      id,
      icon: schedules ? CalendarClock : ICONS[id],
      label: t(`engagements.actions.${schedules ? 'schedule' : id}`),
    }
  })
})

// --- What it says ------------------------------------------------------------------

const service = computed(() => {
  const type = engagement.value?.engagement_type
  return type === 'sales' || type === 'tax' ? type : 'rental'
})
const commissionType = computed(() => {
  const type = engagement.value?.commission_type
  return type === 'fixed' || type === 'tiered' ? type : 'percent'
})
/** "Mrs" before a person owner's name; nothing for a company or an unknown code. */
const ownerTitle = computed(() => {
  const code = salutationCode(engagement.value?.owner_salutation)
  return code ? t(`owners.salutations.${code}`) : ''
})
const day = (value?: string | null) => (value ? formatDate(value, locale.value) : '')
/** "7.5%" / "7,5 %": a rate as given (not rounded), in the reader's format. */
const percent = (value: number) =>
  new Intl.NumberFormat(locale.value, { style: 'percent', maximumFractionDigits: 2 }).format(
    value / 100,
  )
const money = (value: number) => formatMajor(value, agencyCurrency.value, locale.value)

/** The tiered commission's bands: "Up to 500,000 F CFA · 8%", "Above 500,000 F CFA · 6%". */
const bands = computed(() => {
  const tiers = engagement.value?.commission_tiers ?? []
  return tiers.map((tier, index) => {
    const previous = index > 0 ? tiers[index - 1]?.up_to : null
    const label =
      tier.up_to !== null && index < tiers.length - 1
        ? t('engagements.commission.band.upTo', { limit: money(tier.up_to) })
        : previous !== null && previous !== undefined
          ? t('engagements.commission.band.above', { limit: money(previous) })
          : t('engagements.commission.band.all')
    return { label, rate: percent(tier.rate) }
  })
})
</script>

<template>
  <div class="grid gap-5 py-2">
    <Button variant="ghost" size="sm" class="-ml-2 w-fit text-muted-foreground" as-child>
      <RouterLink :to="{ name: 'agency.engagements' }">
        <ArrowLeft />
        {{ t('agency.nav.pages.engagements') }}
      </RouterLink>
    </Button>

    <Alert v-if="errorKey" variant="destructive" role="alert" data-testid="engagement-load-error">
      <CircleAlert />
      <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
        <span>{{ t(errorKey) }}</span>
        <Button
          v-if="canRetry"
          variant="outline"
          size="sm"
          :disabled="isFetching"
          @click="refetch()"
        >
          {{ t('common.retry') }}
        </Button>
      </AlertDescription>
    </Alert>

    <template v-else-if="isPending">
      <div class="grid gap-2" data-testid="engagement-detail-loading">
        <Skeleton class="h-8 w-64" />
        <Skeleton class="h-4 w-48" />
      </div>
      <div class="grid gap-5 lg:grid-cols-[minmax(0,1fr)_22rem]">
        <div class="grid content-start gap-5">
          <Skeleton v-for="n in 3" :key="n" class="h-40 rounded-xl" />
        </div>
        <Skeleton class="h-64 rounded-xl" />
      </div>
    </template>

    <template v-else-if="engagement">
      <header
        class="flex flex-wrap items-start justify-between gap-4"
        data-testid="engagement-detail-header"
      >
        <div class="grid min-w-0 gap-1">
          <div class="flex flex-wrap items-center gap-2">
            <h1 class="text-2xl font-semibold tracking-tight">
              {{ engagementReference(engagement) }}
            </h1>
            <CopyButton v-if="engagement.reference" :value="engagement.reference" />
            <Badge :variant="typeVariant(engagement.engagement_type)">
              {{ enumLabel(t, te, 'types', engagement.engagement_type) }}
            </Badge>
            <Badge :variant="statusVariant(engagement.status)" data-testid="engagement-status">
              {{ enumLabel(t, te, 'statuses', engagement.status) }}
            </Badge>
          </div>
          <p class="truncate text-sm text-muted-foreground">
            {{ engagement.property_title || t('engagements.table.untitledProperty') }}
            <template v-if="engagementLocation(engagement)">
              · {{ engagementLocation(engagement) }}
            </template>
          </p>
        </div>

        <div class="flex flex-wrap items-center gap-2" data-testid="engagement-detail-actions">
          <Button
            v-for="action in statusActions"
            :key="action.id"
            variant="outline"
            class="rounded-full"
            :class="
              action.id === 'close' &&
              'text-destructive hover:bg-destructive/10 hover:text-destructive'
            "
            :disabled="!!actions.busyId.value"
            :data-testid="`engagement-action-${action.id}`"
            @click="run(action.id)"
          >
            <Spinner v-if="running === action.id && actions.busyId.value" />
            <component :is="action.icon" v-else />
            {{ action.label }}
          </Button>
          <Button v-if="isEditable(engagement)" class="rounded-full" as-child>
            <RouterLink
              :to="{ name: 'agency.engagements.edit', params: { id: engagement.id } }"
              data-testid="edit-engagement"
            >
              <Pencil />
              {{ t('engagements.detail.edit') }}
            </RouterLink>
          </Button>
        </div>
      </header>

      <Alert
        v-if="notice"
        :variant="notice.error ? 'destructive' : 'default'"
        :role="notice.error ? 'alert' : 'status'"
        data-testid="engagement-notice"
      >
        <CircleAlert v-if="notice.error" />
        <CircleCheck v-else class="text-success" />
        <AlertDescription class="flex items-center justify-between gap-3">
          <span>{{ notice.text }}</span>
          <Button
            variant="ghost"
            size="icon-sm"
            :aria-label="t('engagements.notice.dismiss')"
            @click="dismissNotice"
          >
            <X />
          </Button>
        </AlertDescription>
      </Alert>

      <Alert v-if="!isEditable(engagement)" role="status" data-testid="engagement-closed">
        <Lock />
        <AlertDescription>{{ t('engagements.form.closedReadOnly') }}</AlertDescription>
      </Alert>

      <div class="grid items-start gap-5 lg:grid-cols-[minmax(0,1fr)_22rem]">
        <div class="grid min-w-0 gap-5">
          <Card class="py-4 sm:py-6" data-testid="engagement-mandate">
            <CardHeader class="px-4 sm:px-6">
              <CardTitle>
                <h2 class="text-base">{{ t('engagements.detail.sections.mandate') }}</h2>
              </CardTitle>
            </CardHeader>
            <CardContent class="px-4 sm:px-6">
              <dl class="grid gap-x-6 gap-y-4 text-sm sm:grid-cols-3">
                <div class="grid gap-1">
                  <dt class="text-muted-foreground">{{ t('engagements.form.service') }}</dt>
                  <dd class="font-medium">
                    {{ enumLabel(t, te, 'types', engagement.engagement_type) }}
                  </dd>
                </div>
                <div class="grid gap-1">
                  <dt class="text-muted-foreground">{{ t('engagements.form.startDate') }}</dt>
                  <dd class="font-medium tabular-nums" data-testid="engagement-detail-start">
                    {{ day(engagement.start_date) || t('engagements.period.noStart') }}
                  </dd>
                </div>
                <div class="grid gap-1">
                  <dt class="text-muted-foreground">{{ t('engagements.detail.endDate') }}</dt>
                  <dd class="font-medium tabular-nums" data-testid="engagement-detail-end">
                    {{ day(engagement.end_date) || t('engagements.period.openEnded') }}
                  </dd>
                </div>
              </dl>
            </CardContent>
          </Card>

          <Card class="py-4 sm:py-6" data-testid="engagement-commission">
            <CardHeader class="px-4 sm:px-6">
              <CardTitle>
                <h2 class="text-base">{{ t('engagements.form.sections.commission') }}</h2>
              </CardTitle>
            </CardHeader>
            <CardContent class="grid gap-4 px-4 sm:px-6">
              <p class="text-lg font-semibold" data-testid="engagement-commission-summary">
                {{ commissionSummary(engagement, t, locale, agencyCurrency) }}
              </p>
              <dl class="grid gap-x-6 gap-y-4 text-sm sm:grid-cols-2">
                <div class="grid gap-1">
                  <dt class="text-muted-foreground">{{ t('engagements.commission.type') }}</dt>
                  <dd class="font-medium">
                    {{ t(`engagements.commission.types.${service}.${commissionType}`) }}
                  </dd>
                </div>
                <div v-if="commissionType === 'percent'" class="grid gap-1">
                  <dt class="text-muted-foreground">
                    {{ t(`engagements.commission.rateLabel.${service}`) }}
                  </dt>
                  <dd class="font-medium tabular-nums">
                    {{
                      engagement.commission_rate === null ||
                      engagement.commission_rate === undefined
                        ? t('engagements.commission.summary.notSet')
                        : percent(engagement.commission_rate)
                    }}
                  </dd>
                </div>
                <div v-else-if="commissionType === 'fixed'" class="grid gap-1">
                  <dt class="text-muted-foreground">
                    {{ t(`engagements.commission.amountLabel.${service}`) }}
                  </dt>
                  <dd class="font-medium tabular-nums">
                    {{ money(engagement.commission_amount ?? 0) }}
                  </dd>
                </div>
                <div v-else class="grid gap-1">
                  <dt class="text-muted-foreground">{{ t('engagements.commission.mode') }}</dt>
                  <dd class="font-medium">
                    {{
                      t(
                        `engagements.commission.modes.${
                          engagement.commission_tier_mode === 'progressive'
                            ? 'progressive'
                            : 'flat_by_band'
                        }.title`,
                      )
                    }}
                  </dd>
                </div>
              </dl>

              <div
                v-if="commissionType === 'tiered' && bands.length > 0"
                class="overflow-hidden rounded-lg border"
              >
                <Table data-testid="engagement-bands">
                  <TableHeader class="bg-muted/50">
                    <TableRow class="hover:bg-transparent">
                      <TableHead class="pl-4 text-muted-foreground">
                        {{ t(`engagements.commission.upTo.${service}`) }}
                      </TableHead>
                      <TableHead class="pr-4 text-right text-muted-foreground">
                        {{ t('engagements.commission.rate') }}
                      </TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    <TableRow v-for="band in bands" :key="band.label" class="hover:bg-transparent">
                      <TableCell class="pl-4">{{ band.label }}</TableCell>
                      <TableCell class="pr-4 text-right font-medium tabular-nums">
                        {{ band.rate }}
                      </TableCell>
                    </TableRow>
                  </TableBody>
                </Table>
              </div>
            </CardContent>
          </Card>

          <!-- Leases exist only under a rental engagement. -->
          <EngagementLeasesCard
            v-if="engagement.engagement_type === 'rental'"
            :engagement-id="engagement.id"
          />

          <Card class="py-4 sm:py-6" data-testid="engagement-notes-card">
            <CardHeader class="px-4 sm:px-6">
              <CardTitle>
                <h2 class="text-base">{{ t('engagements.form.sections.notes') }}</h2>
              </CardTitle>
            </CardHeader>
            <CardContent class="px-4 sm:px-6">
              <p v-if="engagement.notes?.trim()" class="text-sm whitespace-pre-line">
                {{ engagement.notes }}
              </p>
              <p v-else class="text-sm text-muted-foreground">
                {{ t('engagements.detail.noNotes') }}
              </p>
            </CardContent>
          </Card>
        </div>

        <aside class="grid min-w-0 gap-5">
          <Card class="gap-3 p-4 sm:p-6" data-testid="engagement-property">
            <h2 class="text-base font-medium">{{ t('engagements.detail.sections.property') }}</h2>
            <dl class="grid gap-3 text-sm">
              <div class="grid gap-0.5">
                <dt class="text-muted-foreground">{{ t('engagements.columns.property') }}</dt>
                <dd class="grid justify-items-start gap-0.5">
                  <RouterLink
                    :to="{ name: 'agency.properties.view', params: { id: engagement.property_id } }"
                    class="inline-flex max-w-full items-center gap-1 rounded-sm font-medium hover:underline focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
                    data-testid="engagement-property-link"
                  >
                    <span class="truncate">{{
                      engagement.property_title || t('engagements.table.untitledProperty')
                    }}</span>
                    <ArrowUpRight
                      class="size-3.5 shrink-0 text-muted-foreground"
                      aria-hidden="true"
                    />
                  </RouterLink>
                  <span v-if="engagementLocation(engagement)" class="text-xs text-muted-foreground">
                    {{ engagementLocation(engagement) }}
                  </span>
                </dd>
              </div>
              <div class="grid gap-0.5">
                <dt class="text-muted-foreground">{{ t('engagements.form.owner') }}</dt>
                <dd class="font-medium" data-testid="engagement-owner">
                  {{ ownerTitle ? `${ownerTitle} ` : '' }}{{ engagement.owner_name || '—' }}
                </dd>
              </div>
            </dl>
          </Card>

          <PropertyEngagementsCard
            :property-id="engagement.property_id"
            :current-id="engagement.id"
          />

          <Card class="gap-3 p-4 sm:p-6" data-testid="engagement-record">
            <h2 class="text-base font-medium">{{ t('engagements.detail.sections.record') }}</h2>
            <dl class="grid gap-3 text-sm">
              <div class="flex justify-between gap-3">
                <dt class="text-muted-foreground">{{ t('engagements.detail.created') }}</dt>
                <dd class="tabular-nums">{{ day(engagement.created_at) }}</dd>
              </div>
              <div class="flex justify-between gap-3">
                <dt class="text-muted-foreground">{{ t('engagements.detail.updated') }}</dt>
                <dd class="tabular-nums">{{ day(engagement.updated_at) }}</dd>
              </div>
            </dl>
          </Card>
        </aside>
      </div>

      <CloseEngagementDialog
        :engagement="actions.closing.value"
        :busy="!!actions.busyId.value"
        :error-key="actions.dialogError.value"
        @confirm="actions.confirmClose"
        @cancel="actions.cancelDialogs"
      />
      <ReplaceActiveDialog
        :engagement="actions.replacing.value"
        :busy="!!actions.busyId.value"
        :error-key="actions.dialogError.value"
        @confirm="actions.confirmReplace"
        @cancel="actions.cancelDialogs"
      />
    </template>
  </div>
</template>
