<template>
  <div class="space-y-6">
    <!-- Loading Spinner -->
    <div v-if="isLoading" class="flex items-center justify-center py-12">
      <div class="h-8 w-8 animate-spin rounded-full border-4 border-primary-600 border-t-transparent"></div>
    </div>

    <template v-else>
      <!-- Pricing Section -->
      <div>
        <h3 class="text-lg font-semibold text-gray-900 mb-4">{{ t('properties.financials.title') }}</h3>
        <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
          <div class="bg-gradient-to-br from-blue-50 to-blue-100 rounded-lg p-4 border border-blue-200">
            <dt class="text-sm font-medium text-blue-900 mb-2">
              {{ property.status === 'sold' ? t('properties.detail.purchasePrice') : t('properties.detail.monthlyRent') }}
            </dt>
            <dd class="text-2xl font-bold text-blue-900">
              {{ formatPrice(displayRent, displayCurrency) }}
            </dd>
            <p v-if="totalMonthlyRent > 0" class="text-xs text-blue-700 mt-1">
              {{ t('properties.detail.active') }} {{ t('leases.leases') }}
            </p>
            <p v-else-if="totalMarketRent > 0" class="text-xs text-blue-700 mt-1">
              {{ t('properties.units.marketRent') }}
            </p>
          </div>

          <div class="bg-gray-50 rounded-lg p-4 border border-gray-200">
            <dt class="text-sm font-medium text-gray-600 mb-2">{{ t('properties.detail.securityDeposit') }}</dt>
            <dd class="text-2xl font-bold text-gray-900">
              {{ formatPrice(displayRent * 0.5, displayCurrency) }}
            </dd>
            <p class="text-xs text-gray-500 mt-1">{{ t('properties.detail.estimated') }}</p>
          </div>

          <div class="bg-gray-50 rounded-lg p-4 border border-gray-200">
            <dt class="text-sm font-medium text-gray-600 mb-2">{{ t('properties.basic.currency') }}</dt>
            <dd class="text-2xl font-bold text-gray-900">{{ displayCurrency }}</dd>
          </div>

          <div class="bg-gray-50 rounded-lg p-4 border border-gray-200">
            <dt class="text-sm font-medium text-gray-600 mb-2">{{ t('properties.detail.tabs.units') }}</dt>
            <dd class="text-2xl font-bold text-gray-900">{{ units.length }}</dd>
            <p class="text-xs text-gray-500 mt-1">
              {{ rentedUnitsCount }} {{ t('properties.units.status.rented') }}
            </p>
          </div>
        </div>
      </div>

      <!-- Commission Structure: engagement default (read-only), property override, unit rates -->
      <div class="space-y-4" data-testid="property-commission-section">
        <h3 class="text-lg font-semibold text-gray-900">{{ t('properties.detail.commissionStructure') }}</h3>

        <div class="bg-gray-50 rounded-lg p-4 border border-gray-200" data-testid="property-engagement-commission">
          <dt class="text-sm font-medium text-gray-600 mb-1">{{ t('commissions.property.engagementRate') }}</dt>
          <dd class="text-base text-gray-900">
            <template v-if="rentalEngagement">
              <span v-if="engagementRate !== null" class="font-semibold">{{ engagementRate }}%</span>
              <span v-else class="text-gray-500">{{ t('commissions.property.engagementNoRate') }}</span>
              <router-link
                :to="`/engagements/${rentalEngagement.id}`"
                data-testid="property-engagement-link"
                class="ml-3 text-sm text-primary-600 hover:text-primary-800"
              >
                {{ t('commissions.property.openEngagement') }}
              </router-link>
            </template>
            <span v-else class="text-gray-500">{{ t('commissions.property.noEngagement') }}</span>
          </dd>
          <p class="text-xs text-gray-500 mt-1">{{ t('commissions.property.engagementHint') }}</p>
        </div>

        <CommissionRateCard
          scope="property"
          :scope-id="property.id"
          :chain="{ propertyId: property.id, engagementId: rentalEngagement?.id }"
        />

        <PropertyUnitCommissionRates
          :property-id="property.id"
          :units="units"
          :engagement-id="rentalEngagement?.id"
        />
      </div>

      <!-- Financial Summary Cards -->
      <div>
        <h3 class="text-lg font-semibold text-gray-900 mb-4">{{ t('properties.detail.financialSummary') }}</h3>
        <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
          <div class="bg-green-50 rounded-lg p-4 border border-green-200">
            <div class="flex items-center justify-between mb-2">
              <ArrowTrendingUpIcon class="h-8 w-8 text-green-600" />
              <span class="text-xs font-medium text-green-700 bg-green-100 px-2 py-1 rounded">
                {{ t('common.ytd') }}
              </span>
            </div>
            <p class="text-sm text-green-900 font-medium">{{ t('properties.detail.totalRevenue') }}</p>
            <p class="text-2xl font-bold text-green-900 mt-1">
              {{ formatPrice(totalMonthlyRent, displayCurrency) }}
            </p>
            <p v-if="totalMonthlyRent === 0" class="text-xs text-green-700 mt-2">
              {{ t('properties.detail.placeholderData') }}
            </p>
            <p v-else class="text-xs text-green-700 mt-2">
              {{ activeLeases.length }} {{ t('properties.detail.active') }} {{ t('leases.leases') }}
            </p>
          </div>

          <div class="bg-red-50 rounded-lg p-4 border border-red-200">
            <div class="flex items-center justify-between mb-2">
              <ArrowTrendingDownIcon class="h-8 w-8 text-red-600" />
              <span class="text-xs font-medium text-red-700 bg-red-100 px-2 py-1 rounded">
                {{ t('common.ytd') }}
              </span>
            </div>
            <p class="text-sm text-red-900 font-medium">{{ t('properties.detail.totalExpenses') }}</p>
            <p class="text-2xl font-bold text-red-900 mt-1">{{ formatPrice(0, displayCurrency) }}</p>
            <p class="text-xs text-red-700 mt-2">{{ t('properties.detail.placeholderData') }}</p>
          </div>

          <div class="bg-blue-50 rounded-lg p-4 border border-blue-200">
            <div class="flex items-center justify-between mb-2">
              <CurrencyDollarIcon class="h-8 w-8 text-blue-600" />
              <span class="text-xs font-medium text-blue-700 bg-blue-100 px-2 py-1 rounded">
                {{ t('common.ytd') }}
              </span>
            </div>
            <p class="text-sm text-blue-900 font-medium">{{ t('properties.detail.netIncome') }}</p>
            <p class="text-2xl font-bold text-blue-900 mt-1">{{ formatPrice(0, displayCurrency) }}</p>
            <p class="text-xs text-blue-700 mt-2">{{ t('properties.detail.placeholderData') }}</p>
          </div>

          <div class="bg-purple-50 rounded-lg p-4 border border-purple-200">
            <div class="flex items-center justify-between mb-2">
              <ChartBarIcon class="h-8 w-8 text-purple-600" />
              <span class="text-xs font-medium text-purple-700 bg-purple-100 px-2 py-1 rounded">
                {{ t('common.ytd') }}
              </span>
            </div>
            <p class="text-sm text-purple-900 font-medium">{{ t('properties.detail.roi') }}</p>
            <p class="text-2xl font-bold text-purple-900 mt-1">0%</p>
            <p class="text-xs text-purple-700 mt-2">{{ t('properties.detail.placeholderData') }}</p>
          </div>
        </div>
      </div>

      <!-- Recent Transactions Table (Placeholder) -->
      <div>
        <div class="flex items-center justify-between mb-4">
          <h3 class="text-lg font-semibold text-gray-900">{{ t('properties.detail.recentTransactions') }}</h3>
          <button
            class="text-sm font-medium text-primary-600 hover:text-primary-700 transition-colors"
            @click="viewAllTransactions"
          >
            {{ t('properties.detail.viewAll') }}
          </button>
        </div>

        <div class="bg-white border border-gray-200 rounded-lg overflow-hidden">
          <table class="min-w-full divide-y divide-gray-200">
            <thead class="bg-gray-50">
              <tr>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  {{ t('properties.detail.date') }}
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  {{ t('properties.detail.description') }}
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  {{ t('properties.detail.amount') }}
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  {{ t('properties.detail.status') }}
                </th>
              </tr>
            </thead>
            <tbody class="bg-white divide-y divide-gray-200">
              <!-- Placeholder Empty State -->
              <tr>
                <td colspan="4" class="px-6 py-12 text-center">
                  <BanknotesIcon class="h-12 w-12 text-gray-400 mx-auto mb-3" />
                  <p class="text-gray-500 text-sm">{{ t('properties.detail.noTransactions') }}</p>
                  <p class="text-gray-400 text-xs mt-1">{{ t('properties.detail.transactionsWillAppear') }}</p>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <!-- Financial Notes -->
      <div class="bg-yellow-50 border border-yellow-200 rounded-lg p-4">
        <div class="flex">
          <InformationCircleIcon class="h-5 w-5 text-yellow-600 mr-3 flex-shrink-0 mt-0.5" />
          <div>
            <h4 class="text-sm font-medium text-yellow-900 mb-1">{{ t('properties.detail.financialNote') }}</h4>
            <p class="text-sm text-yellow-800">
              {{ t('properties.detail.financialNoteText') }}
            </p>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  CurrencyDollarIcon,
  ArrowTrendingUpIcon,
  ArrowTrendingDownIcon,
  ChartBarIcon,
  BanknotesIcon,
  InformationCircleIcon
} from '@heroicons/vue/24/outline'
import type { Property, Unit } from '@/types/property'
import type { Lease } from '@/types/lease'
import { getDefaultCurrency } from '@/utils/currency'
import { unitApi } from '@/services/unitApi'
import { leaseApi } from '@/services/leaseApi'
import { engagementApi } from '@/services/engagementApi'
import type { Engagement } from '@/types/engagement'
import CommissionRateCard from '@/features/commissions/components/CommissionRateCard.vue'
import PropertyUnitCommissionRates from '@/features/commissions/components/PropertyUnitCommissionRates.vue'

interface Props {
  property: Property
}

const props = defineProps<Props>()
const { t } = useI18n()

// State
const units = ref<Unit[]>([])
const leases = ref<Lease[]>([])
const isLoading = ref(true)
const engagements = ref<Engagement[]>([])

// The rental engagement drives the property's default commission (active one preferred).
const rentalEngagement = computed(() => {
  const rental = engagements.value.filter((e) => e.engagement_type === 'rental')
  return rental.find((e) => e.status === 'active') ?? rental[0] ?? null
})
const engagementRate = computed(() => {
  const r = rentalEngagement.value?.commission_rate
  return typeof r === 'number' && r > 0 ? r : null
})

// Computed financials
const activeLeases = computed(() =>
  leases.value.filter(l => l.status === 'active')
)

const totalMonthlyRent = computed(() =>
  activeLeases.value.reduce((sum, l) => sum + (l.rentAmount || 0), 0)
)

const totalMarketRent = computed(() =>
  units.value.reduce((sum, u) => sum + (u.marketRent?.amount || u.rentAmount || 0), 0)
)

const displayRent = computed(() => {
  if (totalMonthlyRent.value > 0) return totalMonthlyRent.value
  if (totalMarketRent.value > 0) return totalMarketRent.value
  return props.property.price
})

const displayCurrency = computed(() => {
  if (activeLeases.value.length > 0 && activeLeases.value[0].rentCurrency) {
    return activeLeases.value[0].rentCurrency
  }
  if (units.value.length > 0 && units.value[0].marketRent?.currency) {
    return units.value[0].marketRent.currency
  }
  return props.property.currency || getDefaultCurrency()
})

const rentedUnitsCount = computed(() =>
  units.value.filter(u => u.status === 'rented').length
)

// Methods
function formatPrice(price: number, currency: string): string {
  return new Intl.NumberFormat('en-US', {
    style: 'currency',
    currency: currency || getDefaultCurrency(),
    minimumFractionDigits: 0,
    maximumFractionDigits: 0
  }).format(price)
}

function viewAllTransactions() {
  // TODO: Navigate to transactions page
  console.log('View all transactions')
}

// Data fetching
onMounted(async () => {
  try {
    const [unitResponse, leaseResponse] = await Promise.all([
      unitApi.getUnits(props.property.id),
      leaseApi.getLeases({ propertyId: props.property.id })
    ])
    units.value = unitResponse.units || []
    leases.value = leaseResponse.leases || []
    try {
      engagements.value = (await engagementApi.getByProperty(props.property.id)) ?? []
    } catch {
      engagements.value = []
    }
  } catch (error) {
    console.error('Failed to load financials data:', error)
  } finally {
    isLoading.value = false
  }
})
</script>

<style scoped>
/* Add any custom styles here */
</style>
