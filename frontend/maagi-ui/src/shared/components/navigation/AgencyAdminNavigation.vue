<!--
  AgencyAdminNavigation Component - Phase 4 Implementation

  Comprehensive agency navigation with Phase 4 sections:
  - Property Owners management (enhanced)
  - Properties management (enhanced)
  - Renter Lifecycle Management (NEW)
  - Sales Pipeline Management (NEW)
  - Operations Management (NEW)
-->
<template>
  <div class="space-y-1">
    <!-- Dashboard -->
    <router-link
      :to="{ name: 'dashboard' }"
      class="group flex items-center px-2 py-2 text-sm font-medium rounded-md"
      :class="$route.name === 'dashboard' ? activeClasses : inactiveClasses"
    >
      <Icon name="home" :class="iconClasses" />
      {{ $t('navigation.dashboard.AGENCY_DASHBOARD') }}
    </router-link>

    <!-- Property Owners - PRIORITY KPI -->
    <div class="space-y-1">
      <h3 class="px-2 py-1 text-xs font-semibold text-gray-500 uppercase tracking-wider">
        {{ $t('navigation.sections.clientManagement') }}
      </h3>

      <router-link
        :to="{ name: 'owners-list' }"
        class="group flex items-center px-2 py-2 text-sm font-medium rounded-md"
        :class="$route.name?.startsWith('owners') ? activeClasses : inactiveClasses"
      >
        <Icon name="users" :class="iconClasses" />
        {{ $t('navigation.propertyOwners') }}
        <span class="ml-auto inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-blue-100 text-blue-800">
          {{ $t('navigation.badges.enhanced') }}
        </span>
      </router-link>
    </div>

    <!-- Properties -->
    <div class="space-y-1">
      <h3 class="px-2 py-1 text-xs font-semibold text-gray-500 uppercase tracking-wider">
        {{ $t('navigation.sections.propertyManagement') }}
      </h3>

      <router-link
        :to="{ name: 'properties-list' }"
        class="group flex items-center px-2 py-2 text-sm font-medium rounded-md"
        :class="$route.name?.startsWith('properties') ? activeClasses : inactiveClasses"
      >
        <Icon name="building" :class="iconClasses" />
        {{ $t('navigation.properties.AGENCY_DASHBOARD') }}
        <span class="ml-auto inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-blue-100 text-blue-800">
          {{ $t('navigation.badges.enhanced') }}
        </span>
      </router-link>
    </div>

    <!-- Phase 4: Renter Lifecycle Management (NEW) -->
    <div class="space-y-1">
      <h3 class="px-2 py-1 text-xs font-semibold text-gray-500 uppercase tracking-wider">
        {{ $t('dashboard.smartDashboard.sections.renters.title') }}
        <span class="ml-1 inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-green-100 text-green-800">
          {{ $t('navigation.badges.new') }}
        </span>
      </h3>

      <!-- Applicant Screening -->
      <router-link
        :to="{ name: 'renter-screening' }"
        class="group flex items-center px-2 py-2 text-sm font-medium rounded-md"
        :class="$route.name === 'renter-screening' ? activeClasses : inactiveClasses"
      >
        <Icon name="user-check" :class="iconClasses" />
        {{ $t('dashboard.smartDashboard.sections.renters.applicantScreening') }}
      </router-link>

      <!-- Renter Onboarding -->
      <router-link
        :to="{ name: 'renter-onboarding' }"
        class="group flex items-center px-2 py-2 text-sm font-medium rounded-md"
        :class="$route.name === 'renter-onboarding' ? activeClasses : inactiveClasses"
      >
        <Icon name="user-plus" :class="iconClasses" />
        {{ $t('dashboard.smartDashboard.sections.renters.renterOnboarding') }}
      </router-link>

      <!-- Active Renters -->
      <router-link
        :to="{ name: 'active-renters' }"
        class="group flex items-center px-2 py-2 text-sm font-medium rounded-md"
        :class="$route.name === 'active-renters' ? activeClasses : inactiveClasses"
      >
        <Icon name="users" :class="iconClasses" />
        {{ $t('dashboard.smartDashboard.sections.renters.activeRenters') }}
      </router-link>

      <!-- Offboarding -->
      <router-link
        :to="{ name: 'renter-offboarding' }"
        class="group flex items-center px-2 py-2 text-sm font-medium rounded-md"
        :class="$route.name === 'renter-offboarding' ? activeClasses : inactiveClasses"
      >
        <Icon name="user-minus" :class="iconClasses" />
        {{ $t('dashboard.smartDashboard.sections.renters.offboarding') }}
      </router-link>
    </div>

    <!-- Phase 4: Sales Management (NEW) -->
    <div class="space-y-1">
      <h3 class="px-2 py-1 text-xs font-semibold text-gray-500 uppercase tracking-wider">
        {{ $t('dashboard.smartDashboard.sections.sales.title') }}
        <span class="ml-1 inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-green-100 text-green-800">
          {{ $t('navigation.badges.new') }}
        </span>
      </h3>

    </div>

    <!-- Phase 4: Operations Management (NEW) -->
    <div class="space-y-1">
      <h3 class="px-2 py-1 text-xs font-semibold text-gray-500 uppercase tracking-wider">
        {{ $t('dashboard.smartDashboard.sections.operations.title') }}
        <span class="ml-1 inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-green-100 text-green-800">
          {{ $t('navigation.badges.new') }}
        </span>
      </h3>

      <!-- Staff Management -->
      <router-link
        :to="{ name: 'staff-management' }"
        class="group flex items-center px-2 py-2 text-sm font-medium rounded-md"
        :class="$route.name === 'staff-management' ? activeClasses : inactiveClasses"
      >
        <Icon name="users" :class="iconClasses" />
        {{ $t('dashboard.smartDashboard.sections.operations.staffManagement') }}
      </router-link>

      <!-- Performance Analytics -->
      <router-link
        :to="{ name: 'performance-analytics' }"
        class="group flex items-center px-2 py-2 text-sm font-medium rounded-md"
        :class="$route.name === 'performance-analytics' ? activeClasses : inactiveClasses"
      >
        <Icon name="bar-chart" :class="iconClasses" />
        {{ $t('dashboard.smartDashboard.sections.operations.performanceAnalytics') }}
      </router-link>
    </div>

    <!-- Maintenance Management -->
    <div class="space-y-1">
      <h3 class="px-2 py-1 text-xs font-semibold text-gray-500 uppercase tracking-wider">
        {{ $t('maintenance.agency.dashboard.title') }}
      </h3>

      <!-- Maintenance Dashboard -->
      <router-link
        :to="{ name: 'agency-maintenance-dashboard' }"
        class="group flex items-center px-2 py-2 text-sm font-medium rounded-md"
        :class="$route.name === 'agency-maintenance-dashboard' ? activeClasses : inactiveClasses"
      >
        <Icon name="clipboard-list" :class="iconClasses" />
        {{ $t('navigation.dashboard.AGENCY_DASHBOARD') }}
      </router-link>

      <!-- Maintenance Requests -->
      <router-link
        :to="{ name: 'agency-maintenance-requests' }"
        class="group flex items-center px-2 py-2 text-sm font-medium rounded-md"
        :class="$route.name?.startsWith('agency-maintenance-request') ? activeClasses : inactiveClasses"
      >
        <Icon name="wrench" :class="iconClasses" />
        {{ $t('maintenance.agency.list.title') }}
      </router-link>
    </div>

    <!-- Communication Center -->
    <div class="space-y-1">
      <h3 class="px-2 py-1 text-xs font-semibold text-gray-500 uppercase tracking-wider">
        {{ $t('navigation.communication.AGENCY_DASHBOARD') }}
        <span class="ml-1 inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-green-100 text-green-800">
          {{ $t('navigation.badges.new') }}
        </span>
      </h3>

      <!-- Communication Center -->
      <router-link
        :to="{ name: 'communication-center' }"
        class="group flex items-center px-2 py-2 text-sm font-medium rounded-md"
        :class="$route.name === 'communication-center' ? activeClasses : inactiveClasses"
      >
        <Icon name="chat" :class="iconClasses" />
        {{ $t('communication.title') }}
      </router-link>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/Icon.vue'

// Props for backward compatibility
const props = defineProps<{
  selectedOwner?: any
}>()

// Emits for backward compatibility
const emit = defineEmits<{
  ownerSelected: [owner: any]
}>()

// Composables
const route = useRoute()
const { t } = useI18n()

// Navigation styling
const activeClasses = computed(() =>
  'bg-primary-100 border-primary-500 text-primary-700 border-r-2'
)

const inactiveClasses = computed(() =>
  'border-transparent text-gray-600 hover:bg-gray-50 hover:text-gray-900'
)

const iconClasses = computed(() =>
  'mr-3 h-5 w-5 flex-shrink-0'
)
</script>

<style scoped>
/* Enhanced navigation styles */
.space-y-1 > * + * {
  margin-top: 0.25rem;
}

/* Section headers */
h3 {
  @apply border-t border-gray-200 pt-3 mt-3;
}

h3:first-child {
  @apply border-t-0 pt-0 mt-0;
}

/* Navigation links */
.group {
  @apply transition-colors duration-150 ease-in-out;
}

/* Badge positioning */
.ml-auto {
  margin-left: auto;
}
</style>