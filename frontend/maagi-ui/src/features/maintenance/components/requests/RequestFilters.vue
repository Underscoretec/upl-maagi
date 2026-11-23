<template>
  <div class="request-filters bg-white rounded-lg shadow border border-gray-200">
    <!-- Header -->
    <div class="px-4 py-3 border-b border-gray-200 flex items-center justify-between">
      <h3 class="text-sm font-medium text-gray-900">
        {{ $t('maintenance.agency.list.filters.title') }}
      </h3>
      <button
        v-if="hasActiveFilters"
        @click="clearFilters"
        class="text-sm text-gray-500 hover:text-gray-700"
      >
        {{ $t('maintenance.agency.list.filters.clear') }}
      </button>
    </div>

    <!-- Filter Body -->
    <div class="p-4 space-y-4">
      <!-- Search -->
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">
          {{ $t('maintenance.agency.list.filters.search') }}
        </label>
        <div class="relative">
          <MagnifyingGlassIcon class="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-gray-400" />
          <input
            :value="filters.search"
            @input="updateFilter('search', ($event.target as HTMLInputElement).value)"
            type="text"
            :placeholder="$t('maintenance.agency.list.filters.search')"
            class="block w-full pl-9 pr-3 py-2 border border-gray-300 rounded-md shadow-sm focus:ring-blue-500 focus:border-blue-500 sm:text-sm"
          />
        </div>
      </div>

      <!-- Status -->
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">
          {{ $t('maintenance.agency.list.filters.status') }}
        </label>
        <select
          :value="filters.status"
          @change="updateFilter('status', ($event.target as HTMLSelectElement).value)"
          class="block w-full rounded-md border-gray-300 shadow-sm focus:ring-blue-500 focus:border-blue-500 sm:text-sm"
        >
          <option value="">{{ $t('common.all') }}</option>
          <option value="submitted">{{ $t('maintenance.agency.status.submitted') }}</option>
          <option value="acknowledged">{{ $t('maintenance.agency.status.acknowledged') }}</option>
          <option value="assigned">{{ $t('maintenance.agency.status.assigned') }}</option>
          <option value="in_progress">{{ $t('maintenance.agency.status.in_progress') }}</option>
          <option value="waiting_parts">{{ $t('maintenance.agency.status.waiting_parts') }}</option>
          <option value="waiting_approval">{{ $t('maintenance.agency.status.waiting_approval') }}</option>
          <option value="completed">{{ $t('maintenance.agency.status.completed') }}</option>
          <option value="closed">{{ $t('maintenance.agency.status.closed') }}</option>
          <option value="cancelled">{{ $t('maintenance.agency.status.cancelled') }}</option>
        </select>
      </div>

      <!-- Category -->
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">
          {{ $t('maintenance.agency.list.filters.category') }}
        </label>
        <select
          :value="filters.category"
          @change="updateFilter('category', ($event.target as HTMLSelectElement).value)"
          class="block w-full rounded-md border-gray-300 shadow-sm focus:ring-blue-500 focus:border-blue-500 sm:text-sm"
        >
          <option value="">{{ $t('common.all') }}</option>
          <option value="plumbing">{{ $t('maintenance.plumbing') }}</option>
          <option value="electrical">{{ $t('maintenance.electrical') }}</option>
          <option value="hvac">{{ $t('maintenance.hvac') }}</option>
          <option value="appliance">{{ $t('maintenance.appliance') }}</option>
          <option value="carpentry">{{ $t('maintenance.carpentry') }}</option>
          <option value="painting">{{ $t('maintenance.painting') }}</option>
          <option value="cleaning">{{ $t('maintenance.cleaning') }}</option>
          <option value="landscaping">{{ $t('maintenance.landscaping') }}</option>
          <option value="pest">{{ $t('maintenance.pest') }}</option>
          <option value="security">{{ $t('maintenance.security') }}</option>
          <option value="flooring">{{ $t('maintenance.flooring') }}</option>
          <option value="roofing">{{ $t('maintenance.roofing') }}</option>
          <option value="general">{{ $t('maintenance.general') }}</option>
          <option value="other">{{ $t('maintenance.other') }}</option>
        </select>
      </div>

      <!-- Priority -->
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">
          {{ $t('maintenance.agency.list.filters.priority') }}
        </label>
        <select
          :value="filters.priority"
          @change="updateFilter('priority', ($event.target as HTMLSelectElement).value)"
          class="block w-full rounded-md border-gray-300 shadow-sm focus:ring-blue-500 focus:border-blue-500 sm:text-sm"
        >
          <option value="">{{ $t('common.all') }}</option>
          <option value="urgent">{{ $t('maintenance.urgent') }}</option>
          <option value="high">{{ $t('maintenance.high') }}</option>
          <option value="medium">{{ $t('maintenance.medium') }}</option>
          <option value="low">{{ $t('maintenance.low') }}</option>
        </select>
      </div>

      <!-- Date Range -->
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">
          {{ $t('maintenance.agency.list.filters.dateRange') }}
        </label>
        <div class="grid grid-cols-2 gap-2">
          <input
            :value="filters.dateFrom"
            @change="updateFilter('dateFrom', ($event.target as HTMLInputElement).value)"
            type="date"
            class="block w-full rounded-md border-gray-300 shadow-sm focus:ring-blue-500 focus:border-blue-500 sm:text-sm"
          />
          <input
            :value="filters.dateTo"
            @change="updateFilter('dateTo', ($event.target as HTMLInputElement).value)"
            type="date"
            class="block w-full rounded-md border-gray-300 shadow-sm focus:ring-blue-500 focus:border-blue-500 sm:text-sm"
          />
        </div>
      </div>

      <!-- Toggle Filters -->
      <div class="space-y-2">
        <label class="flex items-center">
          <input
            :checked="filters.emergencyOnly"
            @change="updateFilter('emergencyOnly', ($event.target as HTMLInputElement).checked)"
            type="checkbox"
            class="h-4 w-4 text-red-600 focus:ring-red-500 border-gray-300 rounded"
          />
          <span class="ml-2 text-sm text-gray-700 flex items-center">
            <ExclamationTriangleIcon class="h-4 w-4 text-red-500 mr-1" />
            {{ $t('maintenance.agency.list.filters.emergencyOnly') }}
          </span>
        </label>

        <label class="flex items-center">
          <input
            :checked="filters.overdueOnly"
            @change="updateFilter('overdueOnly', ($event.target as HTMLInputElement).checked)"
            type="checkbox"
            class="h-4 w-4 text-orange-600 focus:ring-orange-500 border-gray-300 rounded"
          />
          <span class="ml-2 text-sm text-gray-700 flex items-center">
            <ClockIcon class="h-4 w-4 text-orange-500 mr-1" />
            {{ $t('maintenance.agency.list.filters.overdueOnly') }}
          </span>
        </label>

        <label class="flex items-center">
          <input
            :checked="filters.unassignedOnly"
            @change="updateFilter('unassignedOnly', ($event.target as HTMLInputElement).checked)"
            type="checkbox"
            class="h-4 w-4 text-purple-600 focus:ring-purple-500 border-gray-300 rounded"
          />
          <span class="ml-2 text-sm text-gray-700 flex items-center">
            <UserIcon class="h-4 w-4 text-purple-500 mr-1" />
            {{ $t('maintenance.agency.list.filters.unassignedOnly') }}
          </span>
        </label>
      </div>
    </div>

    <!-- Footer Actions -->
    <div class="px-4 py-3 bg-gray-50 border-t border-gray-200 flex justify-between rounded-b-lg">
      <span class="text-xs text-gray-500">
        {{ activeFilterCount }} {{ $t('common.filtersActive') }}
      </span>
      <button
        @click="$emit('apply')"
        class="px-3 py-1.5 bg-blue-600 text-white text-sm font-medium rounded-md hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
      >
        {{ $t('maintenance.agency.list.filters.apply') }}
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import {
  MagnifyingGlassIcon,
  ExclamationTriangleIcon,
  ClockIcon,
  UserIcon
} from '@heroicons/vue/24/outline'
import type { AgencyMaintenanceFilters } from '../../types/maintenance'

const props = defineProps<{
  filters: AgencyMaintenanceFilters
}>()

const emit = defineEmits<{
  'update:filters': [filters: AgencyMaintenanceFilters]
  'apply': []
  'clear': []
}>()

const hasActiveFilters = computed(() => {
  return !!(
    props.filters.search ||
    props.filters.status ||
    props.filters.category ||
    props.filters.priority ||
    props.filters.dateFrom ||
    props.filters.dateTo ||
    props.filters.emergencyOnly ||
    props.filters.overdueOnly ||
    props.filters.unassignedOnly
  )
})

const activeFilterCount = computed(() => {
  let count = 0
  if (props.filters.search) count++
  if (props.filters.status) count++
  if (props.filters.category) count++
  if (props.filters.priority) count++
  if (props.filters.dateFrom || props.filters.dateTo) count++
  if (props.filters.emergencyOnly) count++
  if (props.filters.overdueOnly) count++
  if (props.filters.unassignedOnly) count++
  return count
})

function updateFilter<K extends keyof AgencyMaintenanceFilters>(
  key: K,
  value: AgencyMaintenanceFilters[K]
) {
  emit('update:filters', {
    ...props.filters,
    [key]: value
  })
}

function clearFilters() {
  emit('update:filters', {
    search: '',
    status: '',
    category: '',
    priority: '',
    dateFrom: '',
    dateTo: '',
    emergencyOnly: false,
    overdueOnly: false,
    unassignedOnly: false,
    propertyId: props.filters.propertyId,
    contractorId: props.filters.contractorId
  })
  emit('clear')
}
</script>
