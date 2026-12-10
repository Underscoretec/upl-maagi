<template>
  <div class="space-y-6">
    <!-- Commission: current terms and history -->
    <section class="bg-white rounded-lg border p-5" aria-labelledby="eng-detail-commission" data-testid="section-commission">
      <h2 id="eng-detail-commission" class="text-lg font-semibold text-gray-900 mb-3">{{ t('engagements.detail.commissionTitle') }}</h2>
      <p class="text-sm text-gray-500">{{ t('engagements.detail.currentTerms') }}</p>
      <p class="text-base font-medium text-gray-900" data-testid="current-terms">{{ commissionSummary(engagement) }}</p>

      <h3 class="mt-5 text-sm font-semibold text-gray-700">{{ t('engagements.detail.historyTitle') }}</h3>
      <p v-if="history.length === 0" class="mt-1 text-sm text-gray-500">{{ t('engagements.detail.noHistory') }}</p>
      <ul v-else class="mt-2 divide-y divide-gray-100 rounded-lg border border-gray-200" data-testid="commission-history">
        <li v-for="v in history" :key="v.id" class="flex flex-wrap items-center justify-between gap-2 px-3 py-2 text-sm">
          <span class="text-gray-900" data-testid="history-terms">{{ ruleSummary(v) }}</span>
          <span class="flex items-center gap-2 text-gray-600">
            <span data-testid="history-period">{{ rulePeriod(v) }}</span>
            <span v-if="isRuleInEffect(v)" class="rounded-full bg-green-100 px-2 py-0.5 text-xs font-medium text-green-800">{{ t('engagements.detail.currentBadge') }}</span>
          </span>
        </li>
      </ul>
    </section>

    <!-- Rental: leases under this mandate -->
    <section
      v-if="engagement.engagement_type === 'rental'"
      class="bg-white rounded-lg border p-5"
      aria-labelledby="eng-detail-leases"
      data-testid="section-leases"
    >
      <h2 id="eng-detail-leases" class="text-lg font-semibold text-gray-900 mb-3">{{ t('engagements.detail.leasesTitle') }}</h2>
      <p v-if="leases.length === 0" class="text-sm text-gray-500">{{ t('engagements.detail.noLeases') }}</p>
      <template v-else>
        <dl class="grid grid-cols-1 sm:grid-cols-3 gap-4">
          <div>
            <dt class="text-xs text-gray-500">{{ t('engagements.detail.leasesTitle') }}</dt>
            <dd class="text-lg font-semibold text-gray-900" data-testid="lease-count">{{ t('engagements.detail.leasesCount', { count: leases.length }, leases.length) }}</dd>
          </div>
          <div>
            <dt class="text-xs text-gray-500">{{ t('engagements.detail.totalRent') }}</dt>
            <dd class="text-lg font-semibold text-gray-900" data-testid="lease-total">{{ money(estimate.totalRent) }}</dd>
          </div>
          <div>
            <dt class="text-xs text-gray-500">{{ t('engagements.detail.estimate') }}</dt>
            <dd v-if="estimate.count > 0 && estimate.counted === 0" class="text-sm font-medium text-gray-600" data-testid="lease-estimate">{{ t('engagements.detail.estimateAllOwnRate') }}</dd>
            <dd v-else class="text-lg font-semibold text-primary-700" data-testid="lease-estimate">{{ money(estimate.monthlyCommission) }}</dd>
          </div>
        </dl>
        <p v-if="overrideCount > 0" class="mt-3 rounded bg-amber-50 border border-amber-200 px-3 py-2 text-sm text-amber-900" data-testid="lease-overrides">
          {{ t('engagements.detail.ownRateNote', { count: overrideCount }, overrideCount) }}
        </p>
        <ul class="mt-3 divide-y divide-gray-100 text-sm">
          <li v-for="l in leases" :key="l.id" class="flex items-center justify-between gap-3 py-1.5">
            <router-link
              :to="{ name: 'leases-detail', params: { id: l.id } }"
              class="text-primary-700 hover:underline truncate"
              :aria-label="t('engagements.detail.openLease', { name: l.label })"
            >{{ l.label }}</router-link>
            <span class="text-gray-600 whitespace-nowrap">{{ money(l.rent) }}</span>
          </li>
        </ul>
      </template>
    </section>

    <!-- Tax: yearly fee -->
    <section
      v-if="engagement.engagement_type === 'tax'"
      class="bg-white rounded-lg border p-5"
      aria-labelledby="eng-detail-fee"
      data-testid="section-yearly-fee"
    >
      <h2 id="eng-detail-fee" class="text-lg font-semibold text-gray-900 mb-3">{{ t('engagements.detail.yearlyFeeTitle') }}</h2>
      <template v-if="engagement.commission_type === 'fixed'">
        <p class="text-lg font-semibold text-gray-900" data-testid="yearly-fee-amount">
          {{ t('engagements.detail.yearlyFeeFor', { amount: money(fee.amount), year }) }}
        </p>
        <p class="mt-1 text-sm text-gray-600" data-testid="yearly-fee-detail">
          <template v-if="fee.days === 0">{{ t('engagements.detail.yearlyFeeNone') }}</template>
          <template v-else-if="fee.days === fee.daysInYear">{{ t('engagements.detail.yearlyFeeFull') }}</template>
          <template v-else>
            {{ t('engagements.detail.yearlyFeeProrated', { days: fee.days, daysInYear: fee.daysInYear, from: day(fee.from), to: day(fee.to) }) }}
          </template>
        </p>
        <p v-if="fee.days > 0" class="mt-1 text-sm text-gray-600" data-testid="yearly-fee-charged">
          {{ t('engagements.detail.chargedOn', { date: day(fee.chargedOn) }) }}
        </p>
      </template>
      <template v-else>
        <p class="text-sm text-gray-700" data-testid="tax-percent-note">{{ t('engagements.detail.taxPercentNote') }}</p>
        <router-link
          v-if="engagement.status !== 'closed'"
          :to="{ name: 'engagements-edit', params: { id: engagement.id } }"
          class="mt-2 inline-block text-sm font-medium text-primary-600 hover:text-primary-700"
        >{{ t('engagements.detail.editCommission') }}</router-link>
      </template>
    </section>

    <!-- Other mandates on this property -->
    <section class="bg-white rounded-lg border p-5" aria-labelledby="eng-detail-others" data-testid="section-others">
      <h2 id="eng-detail-others" class="text-lg font-semibold text-gray-900 mb-3">{{ t('engagements.detail.otherTitle') }}</h2>
      <p v-if="others.length === 0" class="text-sm text-gray-500">{{ t('engagements.detail.noOthers') }}</p>
      <ul v-else class="divide-y divide-gray-100">
        <li v-for="o in others" :key="o.id" class="py-2" :data-testid="`other-${o.id}`">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <router-link :to="{ name: 'engagements-detail', params: { id: o.id } }" class="inline-flex items-center gap-2 hover:underline">
              <EngagementTypeBadge :type="o.engagement_type" />
              <span class="font-mono text-sm text-gray-700">{{ o.reference }}</span>
            </router-link>
            <span class="flex items-center gap-3 text-sm text-gray-600">
              <span>{{ period(o) }}</span>
              <EngagementStatusBadge :status="o.status" />
            </span>
          </div>
          <p v-if="handoverLine(o)" class="mt-1 text-xs text-blue-800" data-testid="handover-line">{{ handoverLine(o) }}</p>
        </li>
      </ul>
    </section>

    <p class="text-xs text-gray-400" data-testid="footnote">
      {{ t('engagements.detail.footnote', { created: day(engagement.created_at), updated: day(engagement.updated_at) }) }}
    </p>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import EngagementStatusBadge from './EngagementStatusBadge.vue'
import EngagementTypeBadge from './EngagementTypeBadge.vue'
import { useEngagement } from '../composables/useEngagement'
import { formatMoney } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import { isRuleInEffect, sortRulesNewestFirst } from '@/features/commissions/commissionDisplay'
import {
  computeYearlyFee,
  dayBefore,
  estimateLeases,
  summarizeCommission,
  termsFromRule,
  toDay
} from '../engagementCommission'
import type { CommissionRule } from '@/services/commissionRuleApi'
import type { Engagement } from '@/types/engagement'

export interface DetailLease {
  id: string
  label: string
  rent: number
}

const props = withDefaults(
  defineProps<{
    engagement: Engagement
    /** Every engagement of the property (the current one is skipped). */
    siblings?: Engagement[]
    /** Number of current leases with their own commission rate (from the by-property endpoint). */
    leaseOverrides?: number
    /** Commission versions of this engagement. */
    rules?: CommissionRule[]
    leases?: DetailLease[]
    /** Ids of leases known to have their own rate (excluded from the estimate). */
    ownRateLeaseIds?: string[]
    /** YYYY-MM-DD, injectable for tests. */
    today: string
  }>(),
  { siblings: () => [], leaseOverrides: 0, rules: () => [], leases: () => [], ownRateLeaseIds: () => [] }
)

const { t } = useI18n()
const { commissionSummary } = useEngagement()

const money = (n: number) => formatMoney(n)
const day = (v?: string | null) => formatCalendarDate(v, { format: { year: 'numeric', month: 'short', day: 'numeric' } })

const history = computed(() => sortRulesNewestFirst(props.rules.filter(r => r.kind === 'management')))

function ruleSummary(rule: CommissionRule): string {
  return summarizeCommission(
    { engagement_type: props.engagement.engagement_type, ...termsFromRule(rule) },
    t,
    amount => money(amount)
  )
}

function rulePeriod(rule: CommissionRule): string {
  return t('engagements.detail.historyPeriod', {
    from: rule.effectiveFrom ? day(rule.effectiveFrom) : t('engagements.detail.sinceStart'),
    to: rule.effectiveTo ? day(rule.effectiveTo) : t('engagements.detail.untilNow')
  })
}

// Rental
const ownSet = computed(() => new Set(props.ownRateLeaseIds))
const estimate = computed(() => estimateLeases(props.engagement, props.leases, ownSet.value))
const overrideCount = computed(() => Math.max(props.leaseOverrides, ownSet.value.size))

// Tax
const year = computed(() => props.today.slice(0, 4))
const fee = computed(() =>
  computeYearlyFee({
    amount: props.engagement.commission_amount ?? 0,
    startDate: props.engagement.start_date,
    endDate: props.engagement.end_date,
    today: props.today
  })
)

// Other mandates
const others = computed(() => props.siblings.filter(s => s.id !== props.engagement.id))

function period(e: Engagement): string {
  const start = e.start_date ? day(e.start_date) : t('engagements.noStartDate')
  return `${start} – ${e.end_date ? day(e.end_date) : t('engagements.openEnded')}`
}

/** For a scheduled mandate: when it starts and which active mandate it replaces. */
function handoverLine(o: Engagement): string {
  if (o.status !== 'scheduled' || !o.start_date) return ''
  const replaced = props.siblings.find(
    s => s.id !== o.id && s.engagement_type === o.engagement_type && s.status === 'active'
  )
  if (!replaced) return t('engagements.detail.startsOn', { date: day(o.start_date) })
  return t('engagements.detail.handoverLine', {
    startDate: day(o.start_date),
    reference: replaced.reference || t('engagements.handover.currentEngagement'),
    endDate: day(dayBefore(toDay(o.start_date)))
  })
}
</script>
