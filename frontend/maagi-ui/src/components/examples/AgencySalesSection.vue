<!--
  AgencySalesSection - Example Phase 4 Component with Enhanced i18n

  This component demonstrates the proper use of the useRoleAwareI18n composable
  for Phase 4 Sales section with role-aware translations.
-->
<template>
  <div class="agency-sales-section">
    <!-- Section Header -->
    <header class="section-header">
      <div class="header-content">
        <h2 class="section-title">
          {{ tr('sales.title') }}
        </h2>
        <p class="section-subtitle">
          {{ tr('sales.subtitle') }}
        </p>
      </div>

      <div class="header-actions">
        <button
          v-for="action in quickActions"
          :key="action.id"
          type="button"
          class="action-button"
          :class="action.variant"
          @click="handleQuickAction(action.id)"
        >
          <Icon :name="action.icon" class="action-icon" />
          <span>{{ tr(`sales.actions.${action.id}`) }}</span>
        </button>
      </div>
    </header>

    <!-- Sales Pipeline Overview -->
    <section class="pipeline-overview">
      <div class="overview-header">
        <h3 class="overview-title">
          {{ tr('sales.pipeline.title') }}
        </h3>
        <div class="pipeline-metrics">
          <div
            v-for="metric in pipelineMetrics"
            :key="metric.id"
            class="metric-card"
          >
            <div class="metric-value">{{ metric.value }}</div>
            <div class="metric-label">
              {{ tr(`sales.pipeline.metrics.${metric.id}`) }}
            </div>
            <div class="metric-trend" :class="metric.trendClass">
              {{ metric.trend }}
            </div>
          </div>
        </div>
      </div>

      <!-- Pipeline Stages -->
      <div class="pipeline-stages">
        <div
          v-for="stage in pipelineStages"
          :key="stage.id"
          class="pipeline-stage"
          :class="`stage-${stage.id}`"
        >
          <div class="stage-header">
            <h4 class="stage-title">
              {{ tr(`sales.pipeline.stages.${stage.id}`) }}
            </h4>
            <div class="stage-count">{{ stage.count }}</div>
          </div>

          <div class="stage-deals">
            <div
              v-for="deal in stage.deals.slice(0, 3)"
              :key="deal.id"
              class="deal-item"
              @click="viewDeal(deal.id)"
            >
              <div class="deal-property">{{ deal.property }}</div>
              <div class="deal-value">${{ formatCurrency(deal.value) }}</div>
              <div class="deal-client">{{ deal.client }}</div>
            </div>

            <button
              v-if="stage.deals.length > 3"
              type="button"
              class="view-all-btn"
              @click="viewStageDeals(stage.id)"
            >
              {{ tr('common.viewAll', { count: stage.deals.length }) }}
            </button>
          </div>

          <div class="stage-actions">
            <button
              type="button"
              class="stage-action-btn"
              @click="handleStageAction(stage.id)"
            >
              {{ tr(`sales.pipeline.stageActions.${stage.id}`) }}
            </button>
          </div>
        </div>
      </div>
    </section>

    <!-- Lead Management -->
    <section class="lead-management">
      <div class="leads-header">
        <h3 class="leads-title">
          {{ tr('sales.leads.title') }}
        </h3>

        <div class="leads-filters">
          <select
            v-model="selectedLeadFilter"
            class="filter-select"
            @change="filterLeads"
          >
            <option value="">{{ tr('sales.filters.all') }}</option>
            <option
              v-for="status in leadStatuses"
              :key="status"
              :value="status"
            >
              {{ tr(`sales.leads.status.${status}`) }}
            </option>
          </select>

          <select
            v-model="selectedSourceFilter"
            class="filter-select"
            @change="filterLeads"
          >
            <option value="">{{ tr('common.allSources') }}</option>
            <option
              v-for="source in leadSources"
              :key="source"
              :value="source"
            >
              {{ tr(`sales.leads.sources.${source}`) }}
            </option>
          </select>
        </div>
      </div>

      <!-- Lead Scoring Dashboard -->
      <div class="lead-scoring">
        <div class="scoring-overview">
          <h4 class="scoring-title">
            {{ tr('sales.leads.scoring.title') }}
          </h4>

          <div class="lead-categories">
            <div
              v-for="category in leadCategories"
              :key="category.type"
              class="lead-category"
              :class="`category-${category.type}`"
            >
              <div class="category-count">{{ category.count }}</div>
              <div class="category-label">
                {{ tr(`sales.leads.scoring.${category.type}`) }}
              </div>
            </div>
          </div>
        </div>

        <!-- Recent Leads -->
        <div class="recent-leads">
          <h4 class="recent-title">{{ tr('common.recentLeads') }}</h4>

          <div class="leads-list">
            <div
              v-for="lead in filteredLeads"
              :key="lead.id"
              class="lead-item"
              @click="viewLead(lead.id)"
            >
              <div class="lead-info">
                <div class="lead-name">{{ lead.name }}</div>
                <div class="lead-contact">{{ lead.email }} • {{ lead.phone }}</div>
                <div class="lead-interest">
                  {{ tr(`sales.leads.status.${lead.status}`) }} •
                  {{ tr(`sales.leads.sources.${lead.source}`) }}
                </div>
              </div>

              <div class="lead-meta">
                <div class="lead-score" :class="`score-${lead.scoreLevel}`">
                  {{ lead.score }}%
                </div>
                <div class="lead-priority" :class="`priority-${lead.priority}`">
                  {{ tr(`sales.leads.priority.${lead.priority}`) }}
                </div>
                <div class="lead-date">{{ formatDate(lead.createdAt) }}</div>
              </div>

              <div class="lead-actions">
                <button
                  v-for="actionId in getLeadActions(lead.status)"
                  :key="actionId"
                  type="button"
                  class="lead-action-btn"
                  @click.stop="handleLeadAction(lead.id, actionId)"
                >
                  {{ tr(`sales.leads.actions.${actionId}`) }}
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- Commission Tracking -->
    <section class="commission-tracking">
      <h3 class="commission-title">
        {{ tr('sales.commissions.title') }}
      </h3>

      <div class="commission-overview">
        <div class="commission-stats">
          <div
            v-for="stat in commissionStats"
            :key="stat.type"
            class="commission-stat"
          >
            <div class="stat-value">${{ formatCurrency(stat.value) }}</div>
            <div class="stat-label">
              {{ tr(`sales.commissions.calculations.${stat.type}`) }}
            </div>
            <div class="stat-status" :class="`status-${stat.status}`">
              {{ tr(`sales.commissions.status.${stat.status}`) }}
            </div>
          </div>
        </div>

        <!-- Commission Breakdown -->
        <div class="commission-breakdown">
          <h4 class="breakdown-title">
            {{ tr('sales.commissions.reports.detailed') }}
          </h4>

          <div class="commission-items">
            <div
              v-for="commission in recentCommissions"
              :key="commission.id"
              class="commission-item"
            >
              <div class="commission-property">
                <div class="property-address">{{ commission.property }}</div>
                <div class="commission-type">
                  {{ tr(`sales.commissions.types.${commission.type}`) }}
                </div>
              </div>

              <div class="commission-amounts">
                <div class="gross-amount">
                  {{ tr('sales.commissions.calculations.gross') }}:
                  ${{ formatCurrency(commission.gross) }}
                </div>
                <div class="net-amount">
                  {{ tr('sales.commissions.calculations.net') }}:
                  ${{ formatCurrency(commission.net) }}
                </div>
              </div>

              <div class="commission-status">
                <div class="status-badge" :class="`status-${commission.status}`">
                  {{ tr(`sales.commissions.status.${commission.status}`) }}
                </div>
                <div class="commission-date">
                  {{ formatDate(commission.dateEarned) }}
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- Performance Analytics -->
    <section class="performance-analytics">
      <h3 class="analytics-title">
        {{ tr('sales.performance.title') }}
      </h3>

      <!-- Performance Goals -->
      <div class="performance-goals">
        <div
          v-for="goal in performanceGoals"
          :key="goal.type"
          class="goal-card"
        >
          <div class="goal-header">
            <h4 class="goal-title">
              {{ tr(`sales.performance.goals.${goal.type}`) }}
            </h4>
            <div class="goal-status" :class="`status-${goal.status}`">
              {{ tr(`sales.performance.goals.${goal.status}`) }}
            </div>
          </div>

          <div class="goal-progress">
            <div class="progress-bar">
              <div
                class="progress-fill"
                :class="`progress-${goal.status}`"
                :style="{ width: `${goal.progressPercent}%` }"
              ></div>
            </div>
            <div class="progress-text">
              {{ goal.current }} / {{ goal.target }}
              ({{ goal.progressPercent }}%)
            </div>
          </div>

          <div class="goal-meta">
            <span class="remaining">
              {{ tr('sales.performance.goals.remaining') }}:
              {{ goal.target - goal.current }}
            </span>
          </div>
        </div>
      </div>

      <!-- Performance Metrics -->
      <div class="performance-metrics">
        <div
          v-for="metric in performanceMetrics"
          :key="metric.id"
          class="performance-metric"
        >
          <div class="metric-header">
            <h4 class="metric-name">
              {{ tr(`sales.performance.metrics.${metric.id}`) }}
            </h4>
          </div>

          <div class="metric-value-container">
            <div class="metric-current">{{ metric.current }}</div>
            <div class="metric-comparison" :class="metric.trendClass">
              {{ metric.comparison }}
              <span class="comparison-label">
                {{ tr(`sales.performance.comparisons.${metric.comparisonType}`) }}
              </span>
            </div>
          </div>
        </div>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoleAwareI18n } from '@/composables/useRoleAwareI18n'
import { useUserContext } from '@/composables/useUserContext'
import { useNotificationToast } from '@/composables/useNotificationToast'
import Icon from '@/components/BaseIcon.vue'
import { formatCalendarDate } from '@/utils/date'

// Props
interface AgencySalesSectionProps {
  showPipeline?: boolean
  showLeads?: boolean
  showCommissions?: boolean
  showPerformance?: boolean
  period?: 'weekly' | 'monthly' | 'quarterly'
}

const props = withDefaults(defineProps<AgencySalesSectionProps>(), {
  showPipeline: true,
  showLeads: true,
  showCommissions: true,
  showPerformance: true,
  period: 'monthly'
})

// Emits
interface AgencySalesSectionEmits {
  'deal-selected': [dealId: string]
  'lead-action': [leadId: string, actionId: string]
  'stage-action': [stageId: string]
  'commission-viewed': [commissionId: string]
}

const emit = defineEmits<AgencySalesSectionEmits>()

// Enhanced i18n composable
const { tr, currentContext } = useRoleAwareI18n({
  fallbackToDefault: true,
  enableContextualFallback: true,
  logMissingKeys: import.meta.env.DEV
})

// Other composables
const { userContext } = useUserContext()
const { showToast } = useNotificationToast()

// Reactive state
const selectedLeadFilter = ref('')
const selectedSourceFilter = ref('')

// Quick actions based on role
const quickActions = computed(() => [
  { id: 'create', icon: 'plus', variant: 'primary' },
  { id: 'import', icon: 'upload', variant: 'secondary' },
  { id: 'export', icon: 'download', variant: 'outline' }
])

// Mock data
const pipelineMetrics = ref([
  {
    id: 'totalValue',
    value: '$2.4M',
    trend: '+12%',
    trendClass: 'trend-up'
  },
  {
    id: 'conversionRate',
    value: '18%',
    trend: '+3%',
    trendClass: 'trend-up'
  },
  {
    id: 'averageTimeToClose',
    value: '45 days',
    trend: '-5 days',
    trendClass: 'trend-down'
  }
])

const pipelineStages = ref([
  {
    id: 'inquiry',
    count: 45,
    deals: [
      { id: '1', property: '123 Main St', value: 450000, client: 'John Smith' },
      { id: '2', property: '456 Oak Ave', value: 320000, client: 'Jane Doe' }
    ]
  },
  {
    id: 'qualified',
    count: 28,
    deals: [
      { id: '3', property: '789 Pine Rd', value: 580000, client: 'Bob Wilson' }
    ]
  },
  {
    id: 'offer',
    count: 12,
    deals: [
      { id: '4', property: '321 Elm St', value: 275000, client: 'Alice Brown' }
    ]
  }
])

const leadStatuses = ['new', 'contacted', 'qualified', 'cold', 'converted', 'lost']
const leadSources = ['website', 'referral', 'advertising', 'social', 'walkIn']

const leadCategories = ref([
  { type: 'hot', count: 12 },
  { type: 'warm', count: 28 },
  { type: 'cold', count: 15 }
])

const mockLeads = ref([
  {
    id: '1',
    name: 'Sarah Johnson',
    email: 'sarah@email.com',
    phone: '514-555-0123',
    status: 'qualified',
    source: 'referral',
    score: 85,
    scoreLevel: 'hot',
    priority: 'high',
    createdAt: '2024-01-15'
  },
  {
    id: '2',
    name: 'Mike Chen',
    email: 'mike.chen@email.com',
    phone: '438-555-0456',
    status: 'contacted',
    source: 'website',
    score: 62,
    scoreLevel: 'warm',
    priority: 'medium',
    createdAt: '2024-01-14'
  }
])

const commissionStats = ref([
  {
    type: 'gross',
    value: 45000,
    status: 'calculated'
  },
  {
    type: 'net',
    value: 36000,
    status: 'approved'
  },
  {
    type: 'final',
    value: 32400,
    status: 'paid'
  }
])

const recentCommissions = ref([
  {
    id: '1',
    property: '123 Main Street',
    type: 'listing',
    gross: 15000,
    net: 12000,
    status: 'paid',
    dateEarned: '2024-01-10'
  },
  {
    id: '2',
    property: '456 Oak Avenue',
    type: 'selling',
    gross: 18000,
    net: 14400,
    status: 'approved',
    dateEarned: '2024-01-08'
  }
])

const performanceGoals = ref([
  {
    type: 'volume',
    current: 2400000,
    target: 3000000,
    progressPercent: 80,
    status: 'onTrack'
  },
  {
    type: 'units',
    current: 12,
    target: 18,
    progressPercent: 67,
    status: 'behind'
  },
  {
    type: 'commission',
    current: 75000,
    target: 90000,
    progressPercent: 83,
    status: 'ahead'
  }
])

const performanceMetrics = ref([
  {
    id: 'totalSales',
    current: '$2.4M',
    comparison: '+15%',
    comparisonType: 'previousPeriod',
    trendClass: 'trend-up'
  },
  {
    id: 'averageSalePrice',
    current: '$425K',
    comparison: '+8%',
    comparisonType: 'sameTimeLast Year',
    trendClass: 'trend-up'
  },
  {
    id: 'closingRate',
    current: '18.5%',
    comparison: '-2%',
    comparisonType: 'teamAverage',
    trendClass: 'trend-down'
  }
])

// Computed
const filteredLeads = computed(() => {
  let leads = mockLeads.value

  if (selectedLeadFilter.value) {
    leads = leads.filter(lead => lead.status === selectedLeadFilter.value)
  }

  if (selectedSourceFilter.value) {
    leads = leads.filter(lead => lead.source === selectedSourceFilter.value)
  }

  return leads
})

// Methods
const handleQuickAction = (actionId: string) => {
  console.log(`Quick action: ${actionId}`)
  showToast(
    tr('sales.messages.success.created'),
    'success'
  )
}

const viewDeal = (dealId: string) => {
  emit('deal-selected', dealId)
}

const viewStageDeals = (stageId: string) => {
  console.log(`Viewing all deals for stage: ${stageId}`)
}

const handleStageAction = (stageId: string) => {
  emit('stage-action', stageId)
}

const viewLead = (leadId: string) => {
  console.log(`Viewing lead: ${leadId}`)
}

const handleLeadAction = (leadId: string, actionId: string) => {
  emit('lead-action', leadId, actionId)
}

const filterLeads = () => {
  // Filtering is handled by computed property
  console.log('Filtering leads:', {
    status: selectedLeadFilter.value,
    source: selectedSourceFilter.value
  })
}

const getLeadActions = (status: string): string[] => {
  const actions = {
    new: ['contact', 'qualify'],
    contacted: ['followUp', 'qualify'],
    qualified: ['convert', 'schedule'],
    cold: ['contact', 'archive'],
    converted: ['archive'],
    lost: ['archive']
  }
  return actions[status] || []
}

const formatCurrency = (amount: number): string => {
  return amount.toLocaleString(currentContext.value.locale || 'en-CA')
}

const formatDate = (date: string): string => {
  return formatCalendarDate(date)
}

// Lifecycle
onMounted(() => {
  console.log('AgencySalesSection mounted with context:', currentContext.value)
})
</script>

<style scoped>
.agency-sales-section {
  @apply space-y-8;
}

/* Section Header */
.section-header {
  @apply flex flex-col lg:flex-row lg:items-center lg:justify-between gap-4 mb-8;
}

.section-title {
  @apply text-3xl font-bold text-gray-900 mb-2;
}

.section-subtitle {
  @apply text-gray-600 text-lg;
}

.header-actions {
  @apply flex gap-3;
}

.action-button {
  @apply inline-flex items-center px-4 py-2 rounded-lg font-medium transition-colors;
}

.action-button.primary {
  @apply bg-blue-600 text-white hover:bg-blue-700;
}

.action-button.secondary {
  @apply bg-gray-200 text-gray-700 hover:bg-gray-300;
}

.action-button.outline {
  @apply border border-gray-300 text-gray-700 hover:bg-gray-50;
}

.action-icon {
  @apply w-5 h-5 mr-2;
}

/* Pipeline Overview */
.pipeline-overview {
  @apply bg-white rounded-lg border border-gray-200 p-6;
}

.overview-title {
  @apply text-xl font-semibold text-gray-900 mb-6;
}

.pipeline-metrics {
  @apply grid grid-cols-1 md:grid-cols-3 gap-6 mb-8;
}

.metric-card {
  @apply bg-gray-50 rounded-lg p-4 text-center;
}

.metric-value {
  @apply text-2xl font-bold text-gray-900;
}

.metric-label {
  @apply text-sm text-gray-600 mt-1;
}

.metric-trend {
  @apply text-sm font-medium mt-2;
}

.trend-up {
  @apply text-green-600;
}

.trend-down {
  @apply text-red-600;
}

/* Pipeline Stages */
.pipeline-stages {
  @apply grid grid-cols-1 lg:grid-cols-3 gap-6;
}

.pipeline-stage {
  @apply border border-gray-200 rounded-lg p-4;
}

.stage-header {
  @apply flex items-center justify-between mb-4;
}

.stage-title {
  @apply font-semibold text-gray-900;
}

.stage-count {
  @apply bg-blue-100 text-blue-800 px-2 py-1 rounded-full text-sm font-medium;
}

.stage-deals {
  @apply space-y-3 mb-4;
}

.deal-item {
  @apply p-3 bg-gray-50 rounded-lg cursor-pointer hover:bg-gray-100 transition-colors;
}

.deal-property {
  @apply font-medium text-gray-900 text-sm;
}

.deal-value {
  @apply text-green-600 font-semibold;
}

.deal-client {
  @apply text-gray-600 text-sm;
}

/* Lead Management */
.lead-management {
  @apply bg-white rounded-lg border border-gray-200 p-6;
}

.leads-header {
  @apply flex items-center justify-between mb-6;
}

.leads-title {
  @apply text-xl font-semibold text-gray-900;
}

.leads-filters {
  @apply flex gap-3;
}

.filter-select {
  @apply px-4 py-2 border border-gray-300 rounded-lg bg-white;
}

.lead-scoring {
  @apply grid grid-cols-1 lg:grid-cols-2 gap-6;
}

.lead-categories {
  @apply flex gap-4;
}

.lead-category {
  @apply text-center p-4 rounded-lg;
}

.category-hot {
  @apply bg-red-100 text-red-800;
}

.category-warm {
  @apply bg-yellow-100 text-yellow-800;
}

.category-cold {
  @apply bg-blue-100 text-blue-800;
}

.category-count {
  @apply text-2xl font-bold;
}

/* Lead Items */
.leads-list {
  @apply space-y-4;
}

.lead-item {
  @apply border border-gray-200 rounded-lg p-4 cursor-pointer hover:shadow-md transition-shadow;
  @apply grid grid-cols-1 md:grid-cols-3 gap-4;
}

.lead-info {
  @apply flex-1;
}

.lead-name {
  @apply font-medium text-gray-900;
}

.lead-contact {
  @apply text-sm text-gray-600;
}

.lead-meta {
  @apply text-center;
}

.lead-score {
  @apply inline-block px-3 py-1 rounded-full text-sm font-medium;
}

.score-hot {
  @apply bg-red-100 text-red-800;
}

.score-warm {
  @apply bg-yellow-100 text-yellow-800;
}

.score-cold {
  @apply bg-blue-100 text-blue-800;
}

/* Commission Tracking */
.commission-tracking {
  @apply bg-white rounded-lg border border-gray-200 p-6;
}

.commission-title {
  @apply text-xl font-semibold text-gray-900 mb-6;
}

.commission-stats {
  @apply grid grid-cols-1 md:grid-cols-3 gap-6 mb-6;
}

.commission-stat {
  @apply text-center;
}

.stat-value {
  @apply text-2xl font-bold text-gray-900;
}

.stat-status {
  @apply inline-block px-2 py-1 text-xs rounded-full mt-2;
}

.status-calculated {
  @apply bg-yellow-100 text-yellow-800;
}

.status-approved {
  @apply bg-blue-100 text-blue-800;
}

.status-paid {
  @apply bg-green-100 text-green-800;
}

/* Commission Items */
.commission-items {
  @apply space-y-4;
}

.commission-item {
  @apply border border-gray-200 rounded-lg p-4;
  @apply grid grid-cols-1 md:grid-cols-3 gap-4;
}

/* Performance Analytics */
.performance-analytics {
  @apply bg-white rounded-lg border border-gray-200 p-6;
}

.analytics-title {
  @apply text-xl font-semibold text-gray-900 mb-6;
}

.performance-goals {
  @apply grid grid-cols-1 md:grid-cols-3 gap-6 mb-8;
}

.goal-card {
  @apply border border-gray-200 rounded-lg p-4;
}

.goal-progress {
  @apply mt-4;
}

.progress-bar {
  @apply w-full bg-gray-200 rounded-full h-2;
}

.progress-fill {
  @apply h-2 rounded-full transition-all duration-300;
}

.progress-onTrack {
  @apply bg-blue-500;
}

.progress-ahead {
  @apply bg-green-500;
}

.progress-behind {
  @apply bg-red-500;
}

.performance-metrics {
  @apply grid grid-cols-1 md:grid-cols-3 gap-6;
}

.performance-metric {
  @apply text-center;
}

.metric-current {
  @apply text-2xl font-bold text-gray-900;
}

.metric-comparison {
  @apply text-sm font-medium;
}

/* Responsive */
@media (max-width: 768px) {
  .pipeline-stages {
    @apply grid-cols-1;
  }

  .lead-item {
    @apply grid-cols-1;
  }

  .commission-item {
    @apply grid-cols-1;
  }
}
</style>