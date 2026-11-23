<template>
  <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
    <!-- Total Properties -->
    <div class="card p-6">
      <div class="flex items-center">
        <div class="flex-shrink-0">
          <BuildingOffice2Icon class="h-8 w-8 text-blue-600" />
        </div>
        <div class="ml-4 flex-1">
          <dt class="text-sm font-medium text-gray-500">
            {{ $t('owner.propertyStats.totalProperties') }}
          </dt>
          <dd class="text-2xl font-semibold text-gray-900">
            {{ totalProperties }}
          </dd>
        </div>
      </div>
    </div>

    <!-- Active Properties -->
    <div class="card p-6">
      <div class="flex items-center">
        <div class="flex-shrink-0">
          <CheckCircleIcon class="h-8 w-8 text-green-600" />
        </div>
        <div class="ml-4 flex-1">
          <dt class="text-sm font-medium text-gray-500">
            {{ $t('owner.propertyStats.activeProperties') }}
          </dt>
          <dd class="text-2xl font-semibold text-gray-900">
            {{ activeProperties }}
          </dd>
        </div>
      </div>
    </div>

    <!-- Occupied Properties -->
    <div class="card p-6">
      <div class="flex items-center">
        <div class="flex-shrink-0">
          <HomeIcon class="h-8 w-8 text-purple-600" />
        </div>
        <div class="ml-4 flex-1">
          <dt class="text-sm font-medium text-gray-500">
            {{ $t('owner.propertyStats.occupiedProperties') }}
          </dt>
          <dd class="text-2xl font-semibold text-gray-900">
            {{ occupiedProperties }}
          </dd>
        </div>
      </div>
    </div>

    <!-- Total Value -->
    <div class="card p-6">
      <div class="flex items-center">
        <div class="flex-shrink-0">
          <BanknotesIcon class="h-8 w-8 text-amber-600" />
        </div>
        <div class="ml-4 flex-1">
          <dt class="text-sm font-medium text-gray-500">
            {{ $t('owner.propertyStats.totalValue') }}
          </dt>
          <dd class="text-2xl font-semibold text-gray-900">
            {{ formatCurrency(totalValue) }}
          </dd>
        </div>
      </div>
    </div>

    <!-- Monthly Revenue -->
    <div class="card p-6">
      <div class="flex items-center">
        <div class="flex-shrink-0">
          <CurrencyDollarIcon class="h-8 w-8 text-emerald-600" />
        </div>
        <div class="ml-4 flex-1">
          <dt class="text-sm font-medium text-gray-500">
            {{ $t('owner.propertyStats.monthlyRevenue') }}
          </dt>
          <dd class="text-2xl font-semibold text-gray-900">
            {{ formatCurrency(monthlyRevenue) }}
          </dd>
        </div>
      </div>
    </div>

    <!-- Occupancy Rate -->
    <div class="card p-6">
      <div class="flex items-center">
        <div class="flex-shrink-0">
          <ChartBarIcon class="h-8 w-8 text-indigo-600" />
        </div>
        <div class="ml-4 flex-1">
          <dt class="text-sm font-medium text-gray-500">
            {{ $t('owner.propertyStats.occupancyRate') }}
          </dt>
          <dd class="text-2xl font-semibold text-gray-900">
            {{ occupancyRate }}%
          </dd>
        </div>
      </div>
    </div>

    <!-- For Sale -->
    <div class="card p-6">
      <div class="flex items-center">
        <div class="flex-shrink-0">
          <TagIcon class="h-8 w-8 text-orange-600" />
        </div>
        <div class="ml-4 flex-1">
          <dt class="text-sm font-medium text-gray-500">
            {{ $t('owner.propertyStats.forSale') }}
          </dt>
          <dd class="text-2xl font-semibold text-gray-900">
            {{ forSaleCount }}
          </dd>
        </div>
      </div>
    </div>

    <!-- For Rent -->
    <div class="card p-6">
      <div class="flex items-center">
        <div class="flex-shrink-0">
          <KeyIcon class="h-8 w-8 text-cyan-600" />
        </div>
        <div class="ml-4 flex-1">
          <dt class="text-sm font-medium text-gray-500">
            {{ $t('owner.propertyStats.forRent') }}
          </dt>
          <dd class="text-2xl font-semibold text-gray-900">
            {{ forRentCount }}
          </dd>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { getDefaultCurrency } from '@/utils/currency'
import {
  BuildingOffice2Icon,
  CheckCircleIcon,
  HomeIcon,
  BanknotesIcon,
  CurrencyDollarIcon,
  ChartBarIcon,
  TagIcon,
  KeyIcon
} from '@heroicons/vue/24/outline'

// Stats from backend API
interface OwnerStats {
  total_properties: number
  active_properties: number
  occupied_properties: number
  total_units: number
  rented_units: number
  available_units: number
  occupancy_rate: number
  for_sale_count: number
  for_rent_count: number
  total_value: number
  monthly_revenue: number
  currency: string
}

interface Props {
  stats?: OwnerStats | null
}

const props = defineProps<Props>()

// Use stats from backend API (computed by the server with proper unit data)
const totalProperties = computed(() => props.stats?.total_properties ?? 0)
const activeProperties = computed(() => props.stats?.active_properties ?? 0)
const occupiedProperties = computed(() => props.stats?.occupied_properties ?? 0)
const totalValue = computed(() => props.stats?.total_value ?? 0)
const monthlyRevenue = computed(() => props.stats?.monthly_revenue ?? 0)
const occupancyRate = computed(() => Math.round(props.stats?.occupancy_rate ?? 0))
const forSaleCount = computed(() => props.stats?.for_sale_count ?? 0)
const forRentCount = computed(() => props.stats?.for_rent_count ?? 0)

// Format currency using tenant default
function formatCurrency(amount: number): string {
  return new Intl.NumberFormat('fr-FR', {
    style: 'currency',
    currency: getDefaultCurrency(),
    minimumFractionDigits: 0,
    maximumFractionDigits: 0
  }).format(amount)
}
</script>
