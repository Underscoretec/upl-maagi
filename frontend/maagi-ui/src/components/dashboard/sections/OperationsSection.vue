<template>
  <SmartRoleWrapper
    component="section"
    :adaptive-classes="true"
    :adaptive-props="true"
    performance-mode="optimized"
    :requires-ui-profiles="['AGENCY_DASHBOARD']"
  >
    <SmartSection
      variant="panel"
      size="xl"
      :loading="isLoading"
      :error="error"
      :performance-metrics="performanceMetrics"
      @retry="handleRetry"
    >
      <template #header>
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-3">
            <div class="p-2 bg-indigo-100 rounded-lg">
              <ChartBarIcon class="h-6 w-6 text-indigo-600" />
            </div>
            <div>
              <h2 class="text-xl font-semibold text-gray-900">
                {{ t('operations.title') }}
              </h2>
              <p class="text-sm text-gray-500">
                {{ t('operations.subtitle') }}
              </p>
            </div>
          </div>

          <div class="flex items-center space-x-3">
            <!-- Operations Stats -->
            <div class="hidden md:flex space-x-4 mr-4">
              <div class="text-center">
                <div class="text-lg font-semibold text-blue-600">{{ operationsStats.activeStaff }}</div>
                <div class="text-xs text-gray-500">{{ t('operations.stats.activeStaff') }}</div>
              </div>
              <div class="text-center">
                <div class="text-lg font-semibold text-green-600">{{ operationsStats.monthlyRevenue }}</div>
                <div class="text-xs text-gray-500">{{ t('operations.stats.monthlyRevenue') }}</div>
              </div>
              <div class="text-center">
                <div class="text-lg font-semibold text-purple-600">{{ operationsStats.efficiency }}%</div>
                <div class="text-xs text-gray-500">{{ t('operations.stats.efficiency') }}</div>
              </div>
              <div class="text-center">
                <div class="text-lg font-semibold text-orange-600">{{ operationsStats.pendingTasks }}</div>
                <div class="text-xs text-gray-500">{{ t('operations.stats.pendingTasks') }}</div>
              </div>
            </div>

            <!-- Action Buttons -->
            <button
              @click="showStaffModal = true"
              class="btn btn-primary flex items-center space-x-2"
            >
              <PlusIcon class="h-4 w-4" />
              <span>{{ t('operations.actions.addStaff') }}</span>
            </button>

            <button
              @click="toggleViewMode"
              class="btn btn-outline flex items-center space-x-2"
            >
              <component :is="viewMode === 'dashboard' ? ListBulletIcon : ChartBarIcon" class="h-4 w-4" />
              <span>{{ t('operations.actions.toggleView') }}</span>
            </button>
          </div>
        </div>
      </template>

      <!-- Operations Navigation Tabs -->
      <div class="mb-6 border-b border-gray-200">
        <nav class="-mb-px flex space-x-8">
          <button
            v-for="section in operationsSections"
            :key="section.id"
            @click="activeSection = section.id"
            :class="[
              'py-2 px-1 border-b-2 font-medium text-sm',
              activeSection === section.id
                ? 'border-indigo-500 text-indigo-600'
                : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300'
            ]"
          >
            <div class="flex items-center space-x-2">
              <component :is="section.icon" class="h-5 w-5" />
              <span>{{ t(section.labelKey) }}</span>
              <SmartBadge
                v-if="section.count > 0"
                :count="section.count"
                :variant="section.badgeVariant"
                size="sm"
              />
            </div>
          </button>
        </nav>
      </div>

      <!-- Dashboard View -->
      <div v-if="viewMode === 'dashboard'">
        <!-- Staff Management Section -->
        <div v-if="activeSection === 'staff'" class="space-y-6">
          <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
            <StaffCard
              v-for="staff in staffMembers"
              :key="staff.id"
              :staff="staff"
              @click="selectStaff(staff)"
              @action="handleStaffAction"
            />
          </div>

          <!-- Staff Performance Summary -->
          <div class="bg-white rounded-lg border border-gray-200 p-6">
            <h3 class="text-lg font-semibold text-gray-900 mb-4">
              {{ t('operations.staff.performanceSummary') }}
            </h3>
            <div class="grid grid-cols-2 md:grid-cols-4 gap-4">
              <div class="text-center">
                <div class="text-2xl font-bold text-blue-600">{{ staffStats.totalRevenue }}</div>
                <div class="text-sm text-gray-500">{{ t('operations.staff.totalRevenue') }}</div>
              </div>
              <div class="text-center">
                <div class="text-2xl font-bold text-green-600">{{ staffStats.avgPerformance }}%</div>
                <div class="text-sm text-gray-500">{{ t('operations.staff.avgPerformance') }}</div>
              </div>
              <div class="text-center">
                <div class="text-2xl font-bold text-purple-600">{{ staffStats.activeDeals }}</div>
                <div class="text-sm text-gray-500">{{ t('operations.staff.activeDeals') }}</div>
              </div>
              <div class="text-center">
                <div class="text-2xl font-bold text-orange-600">{{ staffStats.commissionsDue }}</div>
                <div class="text-sm text-gray-500">{{ t('operations.staff.commissionsDue') }}</div>
              </div>
            </div>
          </div>
        </div>

        <!-- Performance Analytics Section -->
        <div v-else-if="activeSection === 'analytics'" class="space-y-6">
          <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
            <!-- Performance Chart -->
            <div class="bg-white rounded-lg border border-gray-200 p-6">
              <h3 class="text-lg font-semibold text-gray-900 mb-4">
                {{ t('operations.analytics.performanceTrend') }}
              </h3>
              <div class="h-64 flex items-center justify-center bg-gray-50 rounded-lg">
                <div class="text-center">
                  <ChartBarIcon class="h-12 w-12 text-gray-400 mx-auto mb-2" />
                  <p class="text-gray-500">{{ t('operations.analytics.chartPlaceholder') }}</p>
                </div>
              </div>
            </div>

            <!-- KPI Overview -->
            <div class="bg-white rounded-lg border border-gray-200 p-6">
              <h3 class="text-lg font-semibold text-gray-900 mb-4">
                {{ t('operations.analytics.kpiOverview') }}
              </h3>
              <div class="space-y-4">
                <div
                  v-for="kpi in performanceKPIs"
                  :key="kpi.id"
                  class="flex items-center justify-between p-3 bg-gray-50 rounded-lg"
                >
                  <div>
                    <div class="font-medium text-gray-900">{{ t(kpi.labelKey) }}</div>
                    <div class="text-sm text-gray-500">{{ t(kpi.descriptionKey) }}</div>
                  </div>
                  <div class="text-right">
                    <div class="text-lg font-semibold" :class="getKPIColor(kpi.trend)">
                      {{ kpi.value }}{{ kpi.unit }}
                    </div>
                    <div class="flex items-center text-xs" :class="getKPIColor(kpi.trend)">
                      <component :is="getTrendIcon(kpi.trend)" class="h-3 w-3 mr-1" />
                      {{ kpi.change }}%
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- Monthly Goals -->
          <div class="bg-white rounded-lg border border-gray-200 p-6">
            <h3 class="text-lg font-semibold text-gray-900 mb-4">
              {{ t('operations.analytics.monthlyGoals') }}
            </h3>
            <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
              <div
                v-for="goal in monthlyGoals"
                :key="goal.id"
                class="text-center"
              >
                <div class="mb-2">
                  <div class="text-sm text-gray-500">{{ t(goal.labelKey) }}</div>
                  <div class="text-lg font-semibold text-gray-900">
                    {{ goal.current }} / {{ goal.target }}
                  </div>
                </div>
                <div class="w-full bg-gray-200 rounded-full h-2">
                  <div
                    class="h-2 rounded-full transition-all duration-300"
                    :class="getGoalProgressColor(goal.progress)"
                    :style="{ width: `${goal.progress}%` }"
                  />
                </div>
                <div class="text-xs text-gray-500 mt-1">{{ goal.progress }}% {{ t('operations.complete') }}</div>
              </div>
            </div>
          </div>
        </div>

        <!-- Commission Management Section -->
        <div v-else-if="activeSection === 'commissions'" class="space-y-6">
          <div class="bg-white rounded-lg border border-gray-200">
            <div class="p-6 border-b border-gray-200">
              <div class="flex items-center justify-between">
                <h3 class="text-lg font-semibold text-gray-900">
                  {{ t('operations.commissions.title') }}
                </h3>
                <button class="btn btn-primary">
                  {{ t('operations.commissions.processAll') }}
                </button>
              </div>
            </div>
            <div class="overflow-x-auto">
              <table class="min-w-full divide-y divide-gray-200">
                <thead class="bg-gray-50">
                  <tr>
                    <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                      {{ t('operations.commissions.agent') }}
                    </th>
                    <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                      {{ t('operations.commissions.transaction') }}
                    </th>
                    <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                      {{ t('operations.commissions.amount') }}
                    </th>
                    <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                      {{ t('operations.commissions.status') }}
                    </th>
                    <th class="px-6 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                      {{ t('operations.commissions.actions') }}
                    </th>
                  </tr>
                </thead>
                <tbody class="bg-white divide-y divide-gray-200">
                  <tr
                    v-for="commission in commissions"
                    :key="commission.id"
                    class="hover:bg-gray-50"
                  >
                    <td class="px-6 py-4 whitespace-nowrap">
                      <div class="flex items-center">
                        <div class="h-8 w-8 rounded-full bg-indigo-500 flex items-center justify-center">
                          <span class="text-white text-sm font-medium">
                            {{ commission.agent.name.charAt(0) }}
                          </span>
                        </div>
                        <div class="ml-3">
                          <div class="text-sm font-medium text-gray-900">{{ commission.agent.name }}</div>
                          <div class="text-sm text-gray-500">{{ commission.agent.role }}</div>
                        </div>
                      </div>
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
                      {{ commission.transaction.property }}
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap text-sm font-medium text-gray-900">
                      {{ formatCurrency(commission.amount) }}
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap">
                      <CommissionStatusBadge :status="commission.status" />
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium">
                      <button
                        v-if="commission.status === 'pending'"
                        @click="approveCommission(commission.id)"
                        class="text-green-600 hover:text-green-900"
                      >
                        {{ t('operations.commissions.approve') }}
                      </button>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        </div>

        <!-- Reporting Section -->
        <div v-else-if="activeSection === 'reporting'" class="space-y-6">
          <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
            <!-- Quick Reports -->
            <div class="bg-white rounded-lg border border-gray-200 p-6">
              <h3 class="text-lg font-semibold text-gray-900 mb-4">
                {{ t('operations.reporting.quickReports') }}
              </h3>
              <div class="grid grid-cols-2 gap-4">
                <button
                  v-for="report in quickReports"
                  :key="report.id"
                  @click="generateReport(report.id)"
                  class="p-4 border border-gray-200 rounded-lg hover:border-indigo-300 hover:bg-indigo-50 transition-colors"
                >
                  <component :is="report.icon" class="h-8 w-8 text-indigo-600 mx-auto mb-2" />
                  <div class="text-sm font-medium text-gray-900">{{ t(report.labelKey) }}</div>
                </button>
              </div>
            </div>

            <!-- Custom Report Builder -->
            <div class="bg-white rounded-lg border border-gray-200 p-6">
              <h3 class="text-lg font-semibold text-gray-900 mb-4">
                {{ t('operations.reporting.customReports') }}
              </h3>
              <div class="space-y-4">
                <div>
                  <label class="block text-sm font-medium text-gray-700 mb-2">
                    {{ t('operations.reporting.reportType') }}
                  </label>
                  <select class="w-full border border-gray-300 rounded-lg p-2">
                    <option value="sales">{{ t('operations.reporting.salesReport') }}</option>
                    <option value="commission">{{ t('operations.reporting.commissionReport') }}</option>
                    <option value="performance">{{ t('operations.reporting.performanceReport') }}</option>
                  </select>
                </div>
                <div>
                  <label class="block text-sm font-medium text-gray-700 mb-2">
                    {{ t('operations.reporting.dateRange') }}
                  </label>
                  <div class="grid grid-cols-2 gap-2">
                    <input type="date" class="border border-gray-300 rounded-lg p-2">
                    <input type="date" class="border border-gray-300 rounded-lg p-2">
                  </div>
                </div>
                <button class="w-full btn btn-primary">
                  {{ t('operations.reporting.generateReport') }}
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- List View -->
      <div v-else class="space-y-4">
        <div
          v-for="item in currentSectionItems"
          :key="item.id"
          class="bg-white border border-gray-200 rounded-lg p-6 hover:shadow-md transition-shadow"
        >
          <!-- List view content based on active section -->
          <div class="flex items-center justify-between">
            <div class="flex-1">
              <h4 class="text-lg font-medium text-gray-900">{{ item.title }}</h4>
              <p class="text-sm text-gray-500 mt-1">{{ item.description }}</p>
            </div>
            <div class="text-right">
              <div class="text-lg font-semibold text-gray-900">{{ item.value }}</div>
              <div class="text-sm text-gray-500">{{ item.metric }}</div>
            </div>
          </div>
        </div>
      </div>

      <!-- Empty State -->
      <div v-if="!isLoading && currentSectionItems.length === 0" class="text-center py-12">
        <component :is="getEmptyStateIcon(activeSection)" class="mx-auto h-12 w-12 text-gray-400 mb-4" />
        <h3 class="text-lg font-medium text-gray-900 mb-2">
          {{ t(`operations.emptyState.${activeSection}.title`) }}
        </h3>
        <p class="text-gray-500 mb-4">
          {{ t(`operations.emptyState.${activeSection}.description`) }}
        </p>
      </div>

      <!-- Performance Footer -->
      <template #footer>
        <div class="flex justify-between items-center text-xs text-gray-500">
          <div>
            {{ t('operations.lastUpdated') }}: {{ lastUpdated }}
          </div>
          <div v-if="performanceMetrics?.renderTime">
            {{ t('common.renderTime') }}: {{ performanceMetrics.renderTime }}ms
          </div>
        </div>
      </template>
    </SmartSection>

    <!-- Modals -->
    <StaffModal
      v-if="showStaffModal"
      :staff="selectedStaff"
      @close="showStaffModal = false"
      @saved="handleStaffSaved"
    />

    <StaffDetailsModal
      v-if="selectedStaff && showStaffDetails"
      :staff="selectedStaff"
      @close="showStaffDetails = false"
      @updated="handleStaffUpdated"
    />
  </SmartRoleWrapper>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { useRoleAwareI18n } from '@/composables/useRoleAwareI18n'
import { getDefaultCurrency } from '@/utils/currency'
import { operationsService } from '@/services/operationsService'
import type { Staff, Commission, PerformanceKPI } from '@/types/operations'

// Icons
import {
  ChartBarIcon,
  PlusIcon,
  ListBulletIcon,
  UserGroupIcon,
  DocumentChartBarIcon,
  CurrencyDollarIcon,
  ClipboardDocumentListIcon,
  ArrowUpIcon,
  ArrowDownIcon,
  MinusIcon,
  DocumentTextIcon,
  CalendarIcon,
  ChartPieIcon
} from '@heroicons/vue/24/outline'

// Components
import SmartRoleWrapper from '../SmartRoleWrapper.vue'
import SmartSection from '../SmartSection.vue'
import SmartBadge from '../SmartBadge.vue'
import StaffCard from './components/StaffCard.vue'
import CommissionStatusBadge from './components/CommissionStatusBadge.vue'
import StaffModal from './modals/StaffModal.vue'
import StaffDetailsModal from './modals/StaffDetailsModal.vue'

// Composables
const { t } = useRoleAwareI18n()

// State
const isLoading = ref(false)
const error = ref<string | null>(null)
const viewMode = ref<'dashboard' | 'list'>('dashboard')
const activeSection = ref('staff')
const showStaffModal = ref(false)
const showStaffDetails = ref(false)
const selectedStaff = ref<Staff | null>(null)

// Data
const staffMembers = ref<Staff[]>([])
const commissions = ref<Commission[]>([])

// Performance tracking
const performanceMetrics = ref({
  renderTime: 0,
  apiTime: 0,
  cacheHits: 0
})

// Operations sections configuration
const operationsSections = ref([
  {
    id: 'staff',
    labelKey: 'operations.sections.staff',
    icon: UserGroupIcon,
    badgeVariant: 'info',
    count: 0
  },
  {
    id: 'analytics',
    labelKey: 'operations.sections.analytics',
    icon: ChartBarIcon,
    badgeVariant: 'success',
    count: 0
  },
  {
    id: 'commissions',
    labelKey: 'operations.sections.commissions',
    icon: CurrencyDollarIcon,
    badgeVariant: 'warning',
    count: 0
  },
  {
    id: 'reporting',
    labelKey: 'operations.sections.reporting',
    icon: DocumentChartBarIcon,
    badgeVariant: 'neutral',
    count: 0
  }
])

// Performance KPIs
const performanceKPIs = ref([
  {
    id: 'conversion_rate',
    labelKey: 'operations.kpis.conversionRate',
    descriptionKey: 'operations.kpis.conversionRateDesc',
    value: 24.5,
    unit: '%',
    change: 5.2,
    trend: 'up'
  },
  {
    id: 'avg_deal_size',
    labelKey: 'operations.kpis.avgDealSize',
    descriptionKey: 'operations.kpis.avgDealSizeDesc',
    value: 2.8,
    unit: 'M',
    change: -1.3,
    trend: 'down'
  },
  {
    id: 'time_to_close',
    labelKey: 'operations.kpis.timeToClose',
    descriptionKey: 'operations.kpis.timeToCloseDesc',
    value: 42,
    unit: 'd',
    change: -8.1,
    trend: 'up'
  }
])

// Monthly goals
const monthlyGoals = ref([
  {
    id: 'sales_target',
    labelKey: 'operations.goals.salesTarget',
    current: 18,
    target: 25,
    progress: 72
  },
  {
    id: 'revenue_target',
    labelKey: 'operations.goals.revenueTarget',
    current: 45,
    target: 60,
    progress: 75
  },
  {
    id: 'client_satisfaction',
    labelKey: 'operations.goals.clientSatisfaction',
    current: 4.2,
    target: 4.5,
    progress: 93
  }
])

// Quick reports
const quickReports = ref([
  { id: 'sales', labelKey: 'operations.reports.salesSummary', icon: ChartBarIcon },
  { id: 'commission', labelKey: 'operations.reports.commissionSummary', icon: CurrencyDollarIcon },
  { id: 'performance', labelKey: 'operations.reports.performanceReport', icon: DocumentChartBarIcon },
  { id: 'monthly', labelKey: 'operations.reports.monthlyReport', icon: CalendarIcon }
])

// Computed properties
const operationsStats = computed(() => ({
  activeStaff: staffMembers.value.filter(s => s.status === 'active').length,
  monthlyRevenue: '45M',
  efficiency: 94,
  pendingTasks: commissions.value.filter(c => c.status === 'pending').length
}))

const staffStats = computed(() => ({
  totalRevenue: '2.4M',
  avgPerformance: 87,
  activeDeals: staffMembers.value.reduce((sum, s) => sum + s.activeDeals, 0),
  commissionsDue: '125K'
}))

const currentSectionItems = computed(() => {
  switch (activeSection.value) {
    case 'staff':
      return staffMembers.value.map(staff => ({
        id: staff.id,
        title: staff.name,
        description: staff.role,
        value: staff.performance + '%',
        metric: t('operations.performance')
      }))
    case 'commissions':
      return commissions.value.map(commission => ({
        id: commission.id,
        title: commission.agent.name,
        description: commission.transaction.property,
        value: formatCurrency(commission.amount),
        metric: t('operations.commission')
      }))
    default:
      return []
  }
})

const lastUpdated = computed(() => {
  return new Date().toLocaleString('fr-FR')
})

// Methods
const loadOperationsData = async () => {
  const startTime = performance.now()
  isLoading.value = true
  error.value = null

  try {
    const [staffResponse, commissionsResponse] = await Promise.all([
      operationsService.getStaff(),
      operationsService.getCommissions()
    ])

    staffMembers.value = staffResponse.staff
    commissions.value = commissionsResponse.commissions

    performanceMetrics.value.apiTime = performance.now() - startTime
  } catch (err) {
    error.value = t('operations.errors.loadFailed')
    console.error('Failed to load operations data:', err)
  } finally {
    isLoading.value = false
    performanceMetrics.value.renderTime = performance.now() - startTime
  }
}

const toggleViewMode = () => {
  viewMode.value = viewMode.value === 'dashboard' ? 'list' : 'dashboard'
}

const selectStaff = (staff: Staff) => {
  selectedStaff.value = staff
  showStaffDetails.value = true
}

const handleStaffAction = (action: any) => {
  console.log('Staff action:', action)
  // Implementation for staff actions
}

const handleStaffSaved = (staff: Staff) => {
  if (selectedStaff.value?.id === staff.id) {
    // Update existing staff
    const index = staffMembers.value.findIndex(s => s.id === staff.id)
    if (index !== -1) {
      staffMembers.value[index] = staff
    }
  } else {
    // Add new staff
    staffMembers.value.unshift(staff)
  }
  showStaffModal.value = false
  selectedStaff.value = null
}

const handleStaffUpdated = (staff: Staff) => {
  const index = staffMembers.value.findIndex(s => s.id === staff.id)
  if (index !== -1) {
    staffMembers.value[index] = staff
  }
}

const approveCommission = async (commissionId: string) => {
  try {
    await operationsService.approveCommission(commissionId)
    const commission = commissions.value.find(c => c.id === commissionId)
    if (commission) {
      commission.status = 'approved'
    }
  } catch (err) {
    console.error('Failed to approve commission:', err)
  }
}

const generateReport = async (reportType: string) => {
  try {
    const report = await operationsService.generateReport(reportType)
    // Handle report generation
    console.log('Generated report:', report)
  } catch (err) {
    console.error('Failed to generate report:', err)
  }
}

const handleRetry = () => {
  loadOperationsData()
}

// Utility functions
const formatCurrency = (amount: number): string => {
  return new Intl.NumberFormat('fr-FR', {
    style: 'currency',
    currency: getDefaultCurrency(),
    minimumFractionDigits: 0,
    maximumFractionDigits: 0
  }).format(amount)
}

const getKPIColor = (trend: string): string => {
  switch (trend) {
    case 'up': return 'text-green-600'
    case 'down': return 'text-red-600'
    default: return 'text-gray-600'
  }
}

const getTrendIcon = (trend: string) => {
  switch (trend) {
    case 'up': return ArrowUpIcon
    case 'down': return ArrowDownIcon
    default: return MinusIcon
  }
}

const getGoalProgressColor = (progress: number): string => {
  if (progress >= 90) return 'bg-green-500'
  if (progress >= 70) return 'bg-yellow-500'
  return 'bg-red-500'
}

const getEmptyStateIcon = (section: string) => {
  const icons = {
    staff: UserGroupIcon,
    analytics: ChartBarIcon,
    commissions: CurrencyDollarIcon,
    reporting: DocumentChartBarIcon
  }
  return icons[section] || ClipboardDocumentListIcon
}

// Lifecycle
onMounted(() => {
  loadOperationsData()
})
</script>

<style scoped>
.btn {
  @apply px-4 py-2 rounded-lg font-medium transition-colors focus:outline-none focus:ring-2 focus:ring-offset-2;
}

.btn-primary {
  @apply bg-indigo-600 text-white hover:bg-indigo-700 focus:ring-indigo-500;
}

.btn-outline {
  @apply border border-gray-300 text-gray-700 bg-white hover:bg-gray-50 focus:ring-indigo-500;
}
</style>