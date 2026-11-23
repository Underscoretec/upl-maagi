<!--
  OverviewView — Home > Dashboard (agency-wide command center)

  Layout mirrors the polished dashboard: a left main column (5-tile KPI hero,
  Occupancy + Engagements-by-type, Financial cycle + Leasing pipeline) and a
  right rail (To Watch + Quick Actions), with a full-width Recent activity.

  Data: GET /reporting/agency-overview (KPIs, portfolio, leasing, to_watch,
  financial cycle, recent activity, trends) + GET /reporting/kpi-dashboard for
  the engagement type×status matrix (the stacked bars).

  Realtime: subscribes to the existing per-tenant SSE streams (properties,
  maintenance, financial) and silently refetches on any event; owner/property/
  lease counters also overlay from the useDashboardRealtimeKPIs.v2 WS singleton.
  Connections are intentionally left open on unmount (useSSE self-teardown).
-->
<template>
  <div v-if="isInitialLoading" class="min-h-screen flex items-center justify-center antialiased">
    <div class="text-center">
      <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600 mx-auto"></div>
      <p class="mt-4 text-gray-600">{{ t('home.overview.loading') }}</p>
    </div>
  </div>

  <div v-else class="p-6 space-y-6 antialiased">
    <!-- Header -->
    <div class="flex items-start justify-between flex-wrap gap-3">
      <div>
        <h1 class="text-2xl font-bold tracking-tight text-gray-900">{{ t('home.overview.title') }}</h1>
        <p class="mt-1 text-sm text-gray-500">{{ t('home.overview.subtitle') }}</p>
      </div>
      <div class="flex items-center gap-3">
        <span
          v-if="isLive"
          class="inline-flex items-center gap-1.5 text-xs font-medium text-green-700 bg-green-50 border border-green-200 rounded-full px-2.5 py-1"
        >
          <span class="w-1.5 h-1.5 rounded-full bg-green-500 animate-pulse" aria-hidden="true" />
          {{ t('home.overview.live') }}
        </span>
        <span v-if="overview?.last_updated" class="text-xs text-gray-400">
          {{ t('home.overview.lastUpdated', { time: formattedLastUpdated }) }}
        </span>
        <span class="inline-flex items-center gap-1 text-sm font-medium text-primary-700 bg-primary-50 rounded-full px-3 py-1.5">
          <CalendarIcon class="h-4 w-4" aria-hidden="true" />
          {{ currentMonthLabel }}
        </span>
      </div>
    </div>

    <!-- Error state -->
    <div v-if="error" class="card p-8 text-center">
      <ExclamationTriangleIcon class="h-10 w-10 text-red-400 mx-auto mb-3" aria-hidden="true" />
      <p class="text-sm font-medium text-gray-900">{{ t('home.overview.errorTitle') }}</p>
      <p class="mt-1 text-sm text-gray-500">{{ error }}</p>
      <button type="button" class="btn-outline mt-4" @click="fetchOverview()">
        {{ t('home.overview.errorRetry') }}
      </button>
    </div>

    <template v-else>
      <div class="grid grid-cols-1 xl:grid-cols-12 gap-6">
        <!-- ===================== Left main column ===================== -->
        <div class="xl:col-span-9 space-y-6">
          <!-- KPI hero (5 tiles) -->
          <div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-5 gap-4">
            <router-link
              v-for="tile in kpiTiles"
              :key="tile.id"
              :to="tile.to"
              :data-testid="`kpi-${tile.id}`"
              class="rounded-2xl border border-gray-200 bg-white p-4 hover:border-gray-300 hover:shadow-sm transition"
            >
              <div class="flex items-center gap-2">
                <span class="h-9 w-9 rounded-xl flex items-center justify-center flex-shrink-0" :class="tile.chip">
                  <component :is="tile.icon" class="h-5 w-5" aria-hidden="true" />
                </span>
                <p class="text-sm text-gray-500 leading-tight">{{ tile.label }}</p>
              </div>
              <p class="mt-2 text-2xl font-bold tracking-tight text-gray-900 tabular-nums">{{ tile.value }}</p>
              <p v-if="tile.sub" class="text-xs text-gray-400 tabular-nums">{{ tile.sub }}</p>
              <p v-if="tile.trend" class="mt-1 inline-flex items-center gap-1 text-xs font-medium" :class="tile.trend.up === false ? 'text-red-600' : 'text-green-600'">
                <component :is="tile.trend.up === false ? ArrowDownIcon : ArrowUpIcon" class="h-3 w-3" aria-hidden="true" />
                {{ tile.trend.text }}
              </p>
            </router-link>
          </div>

          <!-- Occupancy · Engagements by type -->
          <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
            <!-- Occupancy -->
            <div class="card" data-testid="portfolio-card">
              <div class="px-6 py-4 border-b border-gray-200 flex items-center justify-between">
                <h3 class="text-lg font-semibold text-gray-900">{{ t('home.overview.portfolio.title') }}</h3>
                <router-link :to="{ name: 'properties-list' }" class="text-xs font-medium text-primary-600 hover:text-primary-700">
                  {{ t('home.overview.viewDetails') }}
                </router-link>
              </div>
              <div class="p-6">
                <OccupancyDonut
                  :total="overview?.portfolio.total ?? 0"
                  :rented="overview?.portfolio.rented ?? 0"
                  :vacant="overview?.portfolio.vacant ?? 0"
                  :maintenance="overview?.portfolio.maintenance ?? 0"
                  :reserved="overview?.portfolio.reserved ?? 0"
                  :center-label="occupancyRateValue"
                />
              </div>
            </div>

            <!-- Engagements by type -->
            <div class="card" data-testid="mandates-card">
              <div class="px-6 py-4 border-b border-gray-200 flex items-center justify-between">
                <h3 class="text-lg font-semibold text-gray-900">{{ t('home.overview.mandates.title') }}</h3>
                <router-link :to="{ name: 'engagements' }" class="text-xs font-medium text-primary-600 hover:text-primary-700">
                  {{ t('home.overview.viewDetails') }}
                </router-link>
              </div>
              <div class="p-6 space-y-4">
                <p v-if="!engagementByType.rows.length" class="text-sm text-gray-500">{{ t('home.overview.mandates.empty') }}</p>
                <template v-else>
                  <div v-for="row in engagementByType.rows" :key="row.type" class="flex items-center gap-3">
                    <span class="w-20 text-sm text-gray-600 truncate flex-shrink-0">{{ row.label }}</span>
                    <div class="flex-1 h-5 rounded-md bg-gray-50">
                      <div class="flex h-full rounded-md overflow-hidden" :style="{ width: `${row.barPct}%` }">
                        <div
                          v-for="seg in row.segments"
                          :key="seg.bucket"
                          class="h-full flex items-center justify-center text-[10px] font-semibold"
                          :class="seg.dark ? 'text-gray-600' : 'text-white'"
                          :style="{ width: `${seg.pct}%`, backgroundColor: seg.color }"
                          :title="`${t(`home.overview.mandates.status.${seg.bucket}`)}: ${seg.value}`"
                        >{{ seg.value >= row.total * 0.15 ? seg.value : '' }}</div>
                      </div>
                    </div>
                    <span class="w-8 text-right text-sm font-semibold text-gray-900 tabular-nums">{{ row.total }}</span>
                  </div>
                  <div class="flex items-center gap-4 pt-1">
                    <span v-for="b in ENGAGEMENT_BUCKETS" :key="b" class="flex items-center gap-1.5 text-xs text-gray-500">
                      <span class="w-2.5 h-2.5 rounded-sm" :style="{ backgroundColor: ENGAGEMENT_LEGEND_COLORS[b] }" aria-hidden="true" />
                      {{ t(`home.overview.mandates.status.${b}`) }}
                    </span>
                  </div>
                </template>
              </div>
            </div>
          </div>

          <!-- Financial cycle · Leasing pipeline -->
          <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
            <!-- Financial cycle (financial:view) -->
            <PermissionGuard requires-permission="financial:view">
              <div class="card h-full" data-testid="financial-cycle-card">
                <div class="px-6 py-4 border-b border-gray-200 flex items-center justify-between">
                  <h3 class="text-lg font-semibold text-gray-900 flex items-center gap-2">
                    <BanknotesIcon class="h-5 w-5 text-gray-400" aria-hidden="true" />
                    {{ t('home.overview.financialCycle.title') }}
                  </h3>
                  <router-link :to="{ name: 'accounts-list' }" class="text-xs font-medium text-primary-600 hover:text-primary-700">
                    {{ t('home.overview.viewDetails') }}
                  </router-link>
                </div>
                <div class="p-6 space-y-4">
                  <div>
                    <div class="flex items-center justify-between text-sm mb-1.5">
                      <span class="text-gray-600">{{ t('home.overview.financialCycle.rentCollectionRate') }}</span>
                      <span class="font-semibold text-gray-900 tabular-nums">{{ rentCollectionRateFormatted }}</span>
                    </div>
                    <div class="h-2 w-full rounded-full bg-gray-100 overflow-hidden">
                      <div class="h-full rounded-full bg-green-500 transition-all" :style="{ width: `${rentCollectionRatePct}%` }"></div>
                    </div>
                  </div>
                  <router-link :to="{ name: 'accounts-list' }" class="flex items-center justify-between text-sm pt-1 -mx-1 px-1 rounded hover:bg-gray-50">
                    <span class="text-gray-600">{{ t('home.overview.financialCycle.overdueAccounts') }}</span>
                    <span class="flex items-center gap-1.5 font-semibold text-amber-600 tabular-nums">
                      {{ overview?.financial_cycle?.overdue_accounts ?? 0 }}
                      <ArrowRightIcon class="h-3.5 w-3.5 text-gray-300" aria-hidden="true" />
                    </span>
                  </router-link>
                  <router-link :to="{ name: 'accounts-list' }" class="flex items-center justify-between text-sm -mx-1 px-1 rounded hover:bg-gray-50">
                    <span class="text-gray-600">{{ t('home.overview.financialCycle.transactionsToReconcile') }}</span>
                    <span class="flex items-center gap-1.5 font-semibold text-gray-900 tabular-nums">
                      {{ overview?.financial_cycle?.transactions_to_reconcile ?? 0 }}
                      <ArrowRightIcon class="h-3.5 w-3.5 text-gray-300" aria-hidden="true" />
                    </span>
                  </router-link>
                </div>
              </div>
            </PermissionGuard>

            <!-- Leasing pipeline -->
            <div class="card h-full" data-testid="leasing-card">
              <div class="px-6 py-4 border-b border-gray-200 flex items-center justify-between">
                <h3 class="text-lg font-semibold text-gray-900 flex items-center gap-2">
                  <UsersIcon class="h-5 w-5 text-gray-400" aria-hidden="true" />
                  {{ t('home.overview.leasing.title') }}
                </h3>
                <router-link :to="{ name: 'prospects' }" class="text-xs font-medium text-primary-600 hover:text-primary-700">
                  {{ t('home.overview.viewDetails') }}
                </router-link>
              </div>
              <div class="p-6 space-y-4">
                <!-- Pipeline strip (chevron funnel) -->
                <div class="flex items-stretch">
                  <component
                    :is="stage.to ? 'router-link' : 'div'"
                    v-for="(stage, i) in leasingPipeline"
                    :key="stage.id"
                    :to="stage.to"
                    class="flex-1 py-2.5 text-center transition"
                    :class="[pipelineTone(i), i > 0 ? '-ml-3' : '', stage.to ? 'hover:brightness-95' : '']"
                    :style="{
                      clipPath: pipelineClip(i, leasingPipeline.length),
                      paddingLeft: i > 0 ? '20px' : '10px',
                      paddingRight: i < leasingPipeline.length - 1 ? '18px' : '10px'
                    }"
                  >
                    <p class="text-base font-bold tabular-nums leading-none">{{ stage.value }}</p>
                    <p class="mt-1 text-[11px] leading-tight">{{ stage.label }}</p>
                  </component>
                </div>
                <router-link :to="{ name: 'leases', query: { preset: 'expiring-soon' } }" class="flex items-center justify-between text-sm pt-1 -mx-1 px-1 rounded hover:bg-gray-50">
                  <span class="flex items-center gap-2 text-gray-600">
                    <DocumentTextIcon class="h-4 w-4 text-gray-400" aria-hidden="true" />
                    {{ t('home.overview.leasing.leasesExpiring60d') }}
                  </span>
                  <span class="flex items-center gap-1.5 font-semibold text-gray-900 tabular-nums">
                    {{ overview?.leasing?.leases_expiring_60d ?? 0 }}
                    <ArrowRightIcon class="h-3.5 w-3.5 text-gray-300" aria-hidden="true" />
                  </span>
                </router-link>
                <div class="flex items-center justify-between text-sm -mx-1 px-1">
                  <span class="flex items-center gap-2 text-gray-600">
                    <CalendarIcon class="h-4 w-4 text-gray-400" aria-hidden="true" />
                    {{ t('home.overview.leasing.plannedMoveIns') }}
                  </span>
                  <span class="font-semibold text-gray-900 tabular-nums">{{ overview?.leasing?.planned_move_ins ?? 0 }}</span>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- ===================== Right rail ===================== -->
        <!-- At xl the rail takes the left column's height (absolute fill), so Quick
             actions ends level with Financial cycle / Leasing. -->
        <div class="xl:col-span-3 xl:relative">
        <div class="flex flex-col gap-6 xl:absolute xl:inset-0">
          <!-- To Watch (alert-styled) -->
          <section class="rounded-2xl border border-red-200 bg-white shadow-sm overflow-hidden" data-testid="to-watch-card" :aria-label="t('home.overview.toWatch.title')">
            <div class="px-5 py-3.5 bg-red-50 border-b border-red-100 flex items-center gap-2">
              <ExclamationTriangleIcon class="h-5 w-5 text-red-500" aria-hidden="true" />
              <h2 class="text-base font-semibold text-red-900">{{ t('home.overview.toWatch.title') }}</h2>
              <span v-if="toWatchItems.length" class="ml-auto inline-flex items-center justify-center min-w-[1.375rem] h-[1.375rem] rounded-full bg-red-500 px-1.5 text-xs font-bold text-white tabular-nums">{{ toWatchItems.length }}</span>
            </div>
            <!-- Always the height of TO_WATCH_MAX rows, so the rail keeps its shape
                 (Quick actions does not stretch) however many alerts there are. -->
            <div class="p-2 min-h-[12.25rem]">
              <p v-if="!toWatchItems.length" class="flex items-center gap-2 text-sm text-gray-500 px-3 py-5">
                <CheckCircleIcon class="h-5 w-5 text-green-500" aria-hidden="true" />
                {{ t('home.overview.toWatch.empty') }}
              </p>
              <router-link
                v-for="item in toWatchItems"
                :key="item.id"
                :to="item.to"
                :data-testid="`to-watch-${item.id}`"
                :title="item.label"
                class="flex items-center gap-2.5 px-2.5 py-1 rounded-lg hover:bg-gray-50 transition-colors"
              >
                <span class="h-7 w-7 rounded-lg flex items-center justify-center flex-shrink-0" :class="toWatchChip(item.tone)">
                  <component :is="item.icon" class="h-4 w-4" aria-hidden="true" />
                </span>
                <span class="text-sm font-bold tabular-nums w-8 text-right flex-shrink-0" :class="toWatchNum(item.tone)">{{ item.value }}</span>
                <span class="flex-1 min-w-0 text-sm text-gray-700 leading-tight line-clamp-2">{{ item.label }}</span>
              </router-link>
            </div>
          </section>

          <!-- Quick actions -->
          <QuickActionsCard :actions="quickActions" compact class="flex-1 min-h-0" />
        </div>
        </div>
      </div>

      <!-- Recent activity (full width) -->
      <div class="card">
        <div class="px-6 py-4 border-b border-gray-200 flex items-center justify-between">
          <h3 class="text-lg font-semibold text-gray-900 flex items-center gap-2">
            <SignalIcon class="h-5 w-5 text-primary-500" aria-hidden="true" />
            {{ t('home.overview.recentActivity.title') }}
          </h3>
        </div>
        <div class="p-6">
          <p v-if="!recentActivity.length" class="text-sm text-gray-500">
            {{ t('home.overview.recentActivity.empty') }}
          </p>
          <!-- Rows are h-14; the list shows five (5 × 3.5rem) and scrolls for the rest. -->
          <ul v-else class="divide-y divide-gray-50 max-h-[17.5rem] overflow-y-auto" data-testid="recent-activity-scroll">
            <li v-for="(item, index) in recentActivity" :key="index" class="flex items-center gap-3 h-14">
              <span class="h-8 w-8 rounded-full flex items-center justify-center flex-shrink-0" :class="activityChip(item.type)">
                <Icon :name="activityIcon(item.type)" class="h-4 w-4" :aria-hidden="true" />
              </span>
              <p class="min-w-0 flex-1 text-sm text-gray-700 truncate">{{ activityText(item) }}</p>
              <span class="whitespace-nowrap text-xs text-gray-400">{{ formatTimestamp(item.at, { locale }) }}</span>
              <span class="w-1.5 h-1.5 rounded-full bg-green-400 flex-shrink-0" aria-hidden="true" />
            </li>
          </ul>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import type { RouteLocationRaw } from 'vue-router'
import { useI18n } from 'vue-i18n'
import {
  CalendarIcon, ExclamationTriangleIcon, CheckCircleIcon, ArrowRightIcon, ArrowUpIcon, ArrowDownIcon,
  UsersIcon, BuildingOffice2Icon, RectangleStackIcon, DocumentTextIcon, ClockIcon,
  BanknotesIcon, SignalIcon, WrenchIcon, CalendarDaysIcon,
  BuildingOfficeIcon, UserPlusIcon
} from '@heroicons/vue/24/outline'
import { reportingApi, type ActivityFeedItem, type AgencyOverviewResponse, type KPIDashboardResponse } from '@/services/reportingApi'
import { useDashboardRealtimeKPIs } from '@/composables/useDashboardRealtimeKPIs.v2'
import { useSSE } from '@/composables/useSSE'
import { useRolePermissions } from '@/composables/useRolePermissions'
import { formatTimestamp, formatMonthYear } from '@/utils/date'
import PermissionGuard from '@/components/adaptive/PermissionGuard.vue'
import OccupancyDonut from '@/features/home/components/OccupancyDonut.vue'
import QuickActionsCard from '@/features/home/components/QuickActionsCard.vue'
import Icon from '@/components/BaseIcon.vue'

const { t, locale } = useI18n()
const { hasPermission } = useRolePermissions()

const canViewFinancial = computed(() => hasPermission('financial', 'view'))

// Realtime KPI wiring — reuses the existing singleton (left connected on unmount).
const {
  isConnected: isRealtimeConnected,
  ownerCount: realtimeOwnerCount,
  propertyCount: realtimePropertyCount,
  renterCount: realtimeRenterCount,
  maintenanceCounts: realtimeMaintenanceCounts,
  monthlyRevenue: realtimeMonthlyRevenue,
  leaseStats: realtimeLeaseStats
} = useDashboardRealtimeKPIs()

const isInitialLoading = ref(true)
const statsLoading = ref(true)
const error = ref<string | null>(null)
const overview = ref<AgencyOverviewResponse | null>(null)
const kpiDashboard = ref<KPIDashboardResponse | null>(null)

const currentMonthLabel = computed(() => formatMonthYear(new Date(), { locale: locale.value }))
const formattedLastUpdated = computed(() =>
  overview.value?.last_updated ? formatTimestamp(overview.value.last_updated, { locale: locale.value }) : ''
)
const recentActivity = computed(() => overview.value?.recent_activity ?? [])

// --- KPI hero (5 tiles) ----------------------------------------------------
const activeOwnersValue = computed(() =>
  isRealtimeConnected.value && realtimeOwnerCount.value > 0 ? realtimeOwnerCount.value : overview.value?.kpis.active_owners ?? 0
)
const managedPropertiesValue = computed(() =>
  isRealtimeConnected.value && realtimePropertyCount.value > 0 ? realtimePropertyCount.value : overview.value?.kpis.managed_properties ?? 0
)
const activeLeasesValue = computed(() =>
  isRealtimeConnected.value && realtimeLeaseStats.value.activeLeases > 0 ? realtimeLeaseStats.value.activeLeases : overview.value?.kpis.active_leases ?? 0
)
const totalUnitsValue = computed(() => overview.value?.portfolio.total ?? 0)
const occupancyRateValue = computed(() => `${(overview.value?.kpis.occupancy_rate ?? 0).toFixed(1)}%`)

interface KpiTrend { text: string; up: boolean | null }
function kpiTrend(metricKey: string, unit: 'count' | 'percent'): KpiTrend | undefined {
  const tr = overview.value?.trends?.metrics?.[metricKey]
  if (!tr) return undefined
  if (tr.direction === 'flat') return { text: `0 ${t('home.overview.trend.thisMonth')}`, up: null }
  const abs = Math.abs(tr.delta)
  const up = tr.direction === 'up'
  const sign = up ? '+' : '-'
  const text = unit === 'percent'
    ? `${sign}${abs.toFixed(1)} ${t('home.overview.trend.pp')}`
    : `${sign}${Math.round(abs)} ${t('home.overview.trend.thisMonth')}`
  return { text, up }
}

const kpiTiles = computed(() => [
  { id: 'active-owners', label: t('home.overview.kpis.activeOwners'), icon: UsersIcon, chip: 'bg-blue-50 text-blue-600', value: activeOwnersValue.value, to: { name: 'owners-list', query: { status: 'active' } } as RouteLocationRaw, trend: kpiTrend('active_owners', 'count') },
  { id: 'managed-properties', label: t('home.overview.kpis.managedProperties'), icon: BuildingOffice2Icon, chip: 'bg-indigo-50 text-indigo-600', value: managedPropertiesValue.value, to: { name: 'properties-list' } as RouteLocationRaw, trend: kpiTrend('managed_properties', 'count') },
  { id: 'units', label: t('home.overview.kpis.units'), icon: RectangleStackIcon, chip: 'bg-emerald-50 text-emerald-600', value: totalUnitsValue.value, to: { name: 'properties-list' } as RouteLocationRaw, trend: kpiTrend('total_units', 'count') },
  { id: 'active-leases', label: t('home.overview.kpis.activeLeases'), icon: DocumentTextIcon, chip: 'bg-violet-50 text-violet-600', value: activeLeasesValue.value, to: { name: 'leases', query: { preset: 'active' } } as RouteLocationRaw, trend: kpiTrend('active_leases', 'count') },
  { id: 'occupancy', label: t('home.overview.kpis.occupancyRate'), icon: ClockIcon, chip: 'bg-purple-50 text-purple-600', value: occupancyRateValue.value, sub: t('home.overview.portfolio.unitsOf', { rented: overview.value?.portfolio.rented ?? 0, total: totalUnitsValue.value }), to: { name: 'properties-list' } as RouteLocationRaw, trend: kpiTrend('occupancy_rate', 'percent') }
])

// --- To Watch --------------------------------------------------------------
type Tone = 'red' | 'amber' | 'blue'
// Mirrors the backend's open-request filter (everything but completed, rejected, cancelled).
const OPEN_MAINTENANCE_STATUSES = 'submitted,reviewing,assessing,approved,assigned,scheduled,in_progress,on_hold,follow_up'
// Important notices only, most pressing first; the card shows at most TO_WATCH_MAX.
const TO_WATCH_MAX = 5
const TO_WATCH_RANK = ['overdue-accounts', 'urgent-maintenance', 'new-maintenance', 'owner-decisions', 'leases-expiring', 'statements']
const toWatchItems = computed(() => {
  const items: { id: string; icon: unknown; label: string; value: number; to: RouteLocationRaw; tone: Tone }[] = []
  const w = overview.value?.to_watch
  const fin = overview.value?.financial_cycle
  const l = overview.value?.leasing
  if (canViewFinancial.value && fin) items.push({ id: 'overdue-accounts', icon: BanknotesIcon, label: t('home.overview.attention.overdueAccounts'), value: fin.overdue_accounts ?? 0, to: { name: 'accounts-list' }, tone: 'red' })
  if (l) items.push({ id: 'leases-expiring', icon: CalendarDaysIcon, label: t('home.overview.toWatch.leasesExpiring60d'), value: l.leases_expiring_60d ?? 0, to: { name: 'leases', query: { preset: 'expiring-soon' } }, tone: 'amber' })
  if (w) items.push({ id: 'urgent-maintenance', icon: WrenchIcon, label: t('home.overview.toWatch.urgentMaintenance'), value: w.urgent_maintenance ?? 0, to: { name: 'agency-maintenance-requests', query: { priority: 'urgent', status: OPEN_MAINTENANCE_STATUSES } }, tone: 'red' })
  if (w) items.push({ id: 'new-maintenance', icon: WrenchIcon, label: t('home.overview.toWatch.newMaintenance'), value: w.new_maintenance ?? 0, to: { name: 'agency-maintenance-requests', query: { status: 'submitted' } }, tone: 'amber' })
  if (w) items.push({ id: 'owner-decisions', icon: UsersIcon, label: t('home.overview.attention.ownerDecisions'), value: w.owner_decisions_pending ?? 0, to: { name: 'owners-list' }, tone: 'amber' })
  if (w) items.push({ id: 'statements', icon: DocumentTextIcon, label: t('home.overview.attention.statementsNotDistributed'), value: w.statements_not_distributed ?? 0, to: { name: 'financial-statements' }, tone: 'amber' })
  return items
    .filter((i) => i.value > 0)
    .sort((a, b) => TO_WATCH_RANK.indexOf(a.id) - TO_WATCH_RANK.indexOf(b.id))
    .slice(0, TO_WATCH_MAX)
})
const toWatchChip = (tone: Tone): string => ({ red: 'bg-red-100 text-red-600', amber: 'bg-amber-100 text-amber-600', blue: 'bg-blue-100 text-blue-600' }[tone])
const toWatchNum = (tone: Tone): string => ({ red: 'text-red-600', amber: 'text-amber-600', blue: 'text-blue-600' }[tone])

// --- Engagements by type (stacked bars, bucketed by status) -----------------
const ENGAGEMENT_BUCKETS = ['active', 'setup', 'closed'] as const
type EngagementBucket = (typeof ENGAGEMENT_BUCKETS)[number]
const STATUS_TO_BUCKET: Record<string, EngagementBucket> = { active: 'active', draft: 'setup', paused: 'setup', closed: 'closed' }
// Each type carries a base colour; status is encoded by shade (active = full,
// in setup = light, closed = gray). The legend explains the shade semantics.
const ENGAGEMENT_TYPE_COLORS: Record<string, { active: string; setup: string }> = {
  rental: { active: '#2563eb', setup: '#93c5fd' },
  tax: { active: '#7c3aed', setup: '#c4b5fd' },
  sales: { active: '#f59e0b', setup: '#fcd34d' },
  management: { active: '#0d9488', setup: '#5eead4' }
}
const ENGAGEMENT_CLOSED_COLOR = '#d1d5db'
const ENGAGEMENT_LEGEND_COLORS: Record<EngagementBucket, string> = { active: '#2563eb', setup: '#93c5fd', closed: '#d1d5db' }

interface EngSeg { bucket: EngagementBucket; value: number; color: string; pct: number; dark: boolean }
interface EngRow { type: string; label: string; total: number; barPct: number; segments: EngSeg[] }
const engagementByType = computed(() => {
  const matrix = kpiDashboard.value?.engagement_stats?.by_type_and_status
  const byType = overview.value?.mandates?.by_type ?? {}
  // Prefer the type×status matrix; fall back to a single "active" segment per type.
  const source: Record<string, Record<string, number>> = matrix && Object.keys(matrix).length
    ? matrix
    : Object.fromEntries(Object.entries(byType).map(([k, v]) => [k, { active: v as number }]))
  const rows: EngRow[] = Object.entries(source)
    .map(([type, statuses]) => {
      const buckets: Record<EngagementBucket, number> = { active: 0, setup: 0, closed: 0 }
      for (const [st, count] of Object.entries(statuses)) buckets[STATUS_TO_BUCKET[st] ?? 'closed'] += count as number
      const total = buckets.active + buckets.setup + buckets.closed
      const base = ENGAGEMENT_TYPE_COLORS[type] ?? { active: '#6b7280', setup: '#d1d5db' }
      const colorFor: Record<EngagementBucket, string> = { active: base.active, setup: base.setup, closed: ENGAGEMENT_CLOSED_COLOR }
      const segments: EngSeg[] = ENGAGEMENT_BUCKETS.filter((b) => buckets[b] > 0).map((b) => ({
        bucket: b, value: buckets[b], color: colorFor[b], pct: total ? (buckets[b] / total) * 100 : 0, dark: b === 'closed'
      }))
      return { type, label: t(`home.overview.mandates.${type}`, type), total, barPct: 0, segments }
    })
    .filter((r) => r.total > 0)
    .sort((a, b) => b.total - a.total)
  const maxTotal = rows.reduce((m, r) => Math.max(m, r.total), 0)
  rows.forEach((r) => { r.barPct = maxTotal ? (r.total / maxTotal) * 100 : 0 })
  return { rows }
})

// --- Leasing pipeline ------------------------------------------------------
const leasingPipeline = computed(() => {
  const l = overview.value?.leasing
  return [
    { id: 'prospects', label: t('home.overview.leasing.prospects'), value: l?.active_prospects ?? 0, to: { name: 'prospects' } as RouteLocationRaw },
    { id: 'viewings', label: t('home.overview.leasing.viewings'), value: l?.viewings_this_week ?? 0, to: undefined },
    { id: 'applications', label: t('home.overview.leasing.applications'), value: l?.applications_under_review ?? 0, to: { name: 'prospects' } as RouteLocationRaw },
    { id: 'move-ins', label: t('home.overview.leasing.moveIns'), value: l?.planned_move_ins ?? 0, to: { name: 'leases', query: { preset: 'active' } } as RouteLocationRaw }
  ]
})
const PIPELINE_TONES = ['bg-blue-100 text-blue-700', 'bg-indigo-100 text-indigo-700', 'bg-violet-100 text-violet-700', 'bg-emerald-100 text-emerald-700']
const pipelineTone = (i: number): string => PIPELINE_TONES[i] ?? PIPELINE_TONES[PIPELINE_TONES.length - 1]
// Chevron/funnel shape: a right-pointing arrow tip, and a matching left notch
// on every segment but the first so they interlock.
const pipelineClip = (i: number, len: number): string => {
  if (len <= 1) return 'none'
  const tip = 'calc(100% - 12px) 0, 100% 50%, calc(100% - 12px) 100%'
  if (i === 0) return `polygon(0 0, ${tip}, 0 100%)`
  if (i === len - 1) return 'polygon(0 0, 100% 0, 100% 100%, 0 100%, 12px 50%)'
  return `polygon(0 0, ${tip}, 0 100%, 12px 50%)`
}

// --- Financial -------------------------------------------------------------
const rentCollectionRatePct = computed(() => {
  const rate = overview.value?.financial_cycle?.rent_collection_rate ?? 0
  return Math.max(0, Math.min(100, rate))
})
const rentCollectionRateFormatted = computed(() => {
  const rate = overview.value?.financial_cycle?.rent_collection_rate
  return rate !== undefined ? `${rate.toFixed(1)}%` : '—'
})

// --- Quick actions ---------------------------------------------------------
const quickActions = computed(() => [
  { id: 'add-property', label: t('home.overview.quickActions.addProperty'), icon: BuildingOfficeIcon, to: { name: 'properties-create' } as RouteLocationRaw },
  { id: 'add-owner', label: t('home.overview.quickActions.addOwner'), icon: UsersIcon, to: { name: 'owners-create' } as RouteLocationRaw },
  { id: 'new-lease', label: t('home.overview.quickActions.newLease'), icon: DocumentTextIcon, to: { name: 'leases-create' } as RouteLocationRaw },
  { id: 'record-payment', label: t('home.overview.quickActions.recordPayment'), icon: BanknotesIcon, to: { name: 'accounts-list' } as RouteLocationRaw },
  { id: 'new-engagement', label: t('home.overview.quickActions.newEngagement'), icon: UserPlusIcon, to: { name: 'engagements-create' } as RouteLocationRaw },
  { id: 'create-work-order', label: t('home.overview.quickActions.createWorkOrder'), icon: WrenchIcon, to: { name: 'agency-maintenance-request-create' } as RouteLocationRaw }
])

// --- Recent activity visuals ----------------------------------------------
// Items with a known code are worded here; the rest keep the backend summary.
const activityText = (item: ActivityFeedItem): string => {
  if (item.code === 'maintenance_request_created') {
    const p = item.params ?? {}
    const params = { ...p, requester: p.requester || t('home.overview.recentActivity.someone') }
    if (p.unit) return t('home.overview.recentActivity.maintenanceRequestCreatedUnit', params)
    if (p.property) return t('home.overview.recentActivity.maintenanceRequestCreatedProperty', params)
    return t('home.overview.recentActivity.maintenanceRequestCreated', params)
  }
  return item.summary
}
const activityIcon = (type: string): string => ({
  lease: 'file-text', move_in: 'home', move_out: 'home', maintenance: 'wrench', property: 'building', payment: 'dollar-sign', owner: 'users'
} as Record<string, string>)[type] || 'clock'
const activityChip = (type: string): string => ({
  payment: 'bg-green-50 text-green-600', maintenance: 'bg-amber-50 text-amber-600', lease: 'bg-blue-50 text-blue-600', owner: 'bg-purple-50 text-purple-600'
} as Record<string, string>)[type] || 'bg-gray-100 text-gray-500'

// --- Data ------------------------------------------------------------------
const fetchOverview = async (opts?: { silent?: boolean }) => {
  if (!opts?.silent) statsLoading.value = true
  error.value = null
  try {
    overview.value = await reportingApi.getAgencyOverview()
  } catch (err) {
    console.error('[OverviewView] Failed to load agency overview:', err)
    if (!overview.value) error.value = err instanceof Error ? err.message : String(err)
  } finally {
    statsLoading.value = false
  }
}
const fetchKpiDashboard = async () => {
  try {
    kpiDashboard.value = await reportingApi.getKPIDashboard()
  } catch (err) {
    console.error('[OverviewView] Failed to load KPI dashboard:', err)
  }
}

let refetchTimer: ReturnType<typeof setTimeout> | null = null
const scheduleRefetch = () => {
  if (refetchTimer) clearTimeout(refetchTimer)
  refetchTimer = setTimeout(() => { fetchOverview({ silent: true }); fetchKpiDashboard() }, 1500)
}

const realtimeSnapshot = computed(() => JSON.stringify([
  realtimeOwnerCount.value, realtimePropertyCount.value, realtimeRenterCount.value,
  realtimeMaintenanceCounts.value, realtimeMonthlyRevenue.value, realtimeLeaseStats.value
]))
const stopRealtimeWatch = watch(realtimeSnapshot, () => { if (isRealtimeConnected.value) scheduleRefetch() })

// SSE — keep the page live on real agency events (existing per-tenant streams).
const { isConnected: sseProperties } = useSSE({ endpoint: 'properties', events: ['property_update'], onEvent: () => scheduleRefetch() })
const { isConnected: sseMaintenance } = useSSE({ endpoint: 'maintenance', events: ['maintenance_update'], onEvent: () => scheduleRefetch() })
const { isConnected: sseFinancial } = useSSE({ endpoint: 'financial', events: ['financial_update'], onEvent: () => scheduleRefetch() })
const isLive = computed(() => sseProperties.value || sseMaintenance.value || sseFinancial.value || isRealtimeConnected.value)

onMounted(async () => {
  await Promise.all([fetchOverview(), fetchKpiDashboard()])
  isInitialLoading.value = false
})
onUnmounted(() => {
  if (refetchTimer) clearTimeout(refetchTimer)
  stopRealtimeWatch()
})
</script>
