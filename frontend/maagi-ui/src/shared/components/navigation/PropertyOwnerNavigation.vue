<template>
  <!-- Simple View (Alternative 2 - Mobile-First) -->
  <div v-if="isSimpleMode" class="space-y-1">
    <!-- Home -->
    <router-link
      :to="{ name: 'owner-portal-home' }"
      class="group flex items-center px-2 py-2 text-sm font-medium rounded-md"
      :class="[currentRouteName === 'owner-portal-home' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900']"
    >
      <HomeIcon class="mr-3 h-5 w-5 flex-shrink-0" />
      {{ $t('owner.navigation.home') }}
    </router-link>

    <!-- Finances -->
    <router-link
      :to="{ name: 'owner-finances' }"
      class="group flex items-center px-2 py-2 text-sm font-medium rounded-md"
      :class="[currentRouteName === 'owner-finances' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900']"
    >
      <CurrencyDollarIcon class="mr-3 h-5 w-5 flex-shrink-0" />
      {{ $t('owner.navigation.finances') }}
    </router-link>

    <!-- My Statements -->
    <router-link
      :to="{ name: 'owner-portal-statements' }"
      class="group flex items-center px-2 py-2 text-sm font-medium rounded-md"
      :class="[currentRouteName === 'owner-portal-statements' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900']"
    >
      <DocumentTextIcon class="mr-3 h-5 w-5 flex-shrink-0" />
      {{ $t('owner.navigation.myStatements') }}
    </router-link>

    <!-- Annual Statement -->
    <router-link
      :to="{ name: 'owner-annual-statement' }"
      class="group flex items-center px-2 py-2 text-sm font-medium rounded-md"
      :class="[currentRouteName === 'owner-annual-statement' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900']"
    >
      <DocumentChartBarIcon class="mr-3 h-5 w-5 flex-shrink-0" />
      {{ $t('owner.navigation.annualStatement') }}
    </router-link>

    <!-- Properties -->
    <router-link
      :to="{ name: 'owner-portal-properties' }"
      class="group flex items-center px-2 py-2 text-sm font-medium rounded-md"
      :class="[currentRouteName === 'owner-portal-properties' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900']"
    >
      <BuildingOfficeIcon class="mr-3 h-5 w-5 flex-shrink-0" />
      {{ $t('owner.navigation.properties') }}
    </router-link>

    <!-- Documents -->
    <router-link
      :to="{ name: 'owner-documents' }"
      class="group flex items-center px-2 py-2 text-sm font-medium rounded-md"
      :class="[currentRouteName === 'owner-documents' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900']"
    >
      <DocumentTextIcon class="mr-3 h-5 w-5 flex-shrink-0" />
      {{ $t('owner.navigation.documents') }}
    </router-link>

    <!-- Messages -->
    <router-link
      :to="{ name: 'owner-messages' }"
      class="group flex items-center px-2 py-2 text-sm font-medium rounded-md"
      :class="[currentRouteName === 'owner-messages' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900']"
    >
      <ChatBubbleLeftRightIcon class="mr-3 h-5 w-5 flex-shrink-0" />
      {{ $t('owner.navigation.messages') }}
    </router-link>

    <!-- Announcements -->
    <router-link
      :to="{ name: 'owner-portal-announcements' }"
      class="group flex items-center px-2 py-2 text-sm font-medium rounded-md"
      :class="[currentRouteName === 'owner-portal-announcements' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900']"
    >
      <MegaphoneIcon class="mr-3 h-5 w-5 flex-shrink-0" />
      {{ $t('owner.navigation.announcements') }}
    </router-link>

    <!-- Maintenance -->
    <router-link
      :to="{ name: 'owner-maintenance' }"
      class="group flex items-center px-2 py-2 text-sm font-medium rounded-md"
      :class="[currentRouteName === 'owner-maintenance' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900']"
    >
      <WrenchScrewdriverIcon class="mr-3 h-5 w-5 flex-shrink-0" />
      {{ $t('owner.navigation.maintenance') }}
    </router-link>

    <!-- Tax Center -->
    <router-link
      v-if="hasTaxEngagement"
      :to="{ name: 'owner-portal-tax-center' }"
      class="group flex items-center px-2 py-2 text-sm font-medium rounded-md relative"
      :class="[currentRouteName === 'owner-portal-tax-center' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900']"
    >
      <BuildingLibraryIcon class="mr-3 h-5 w-5 flex-shrink-0" />
      {{ $t('owner.navigation.taxCenter') }}
      <span
        v-if="taxNoticesCount > 0"
        class="ml-auto inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-red-100 text-red-800"
      >
        {{ taxNoticesCount }}
      </span>
    </router-link>

    <!-- Settings -->
    <router-link
      :to="{ name: 'owner-settings' }"
      class="group flex items-center px-2 py-2 text-sm font-medium rounded-md"
      :class="[currentRouteName === 'owner-settings' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900']"
    >
      <Cog6ToothIcon class="mr-3 h-5 w-5 flex-shrink-0" />
      {{ $t('owner.navigation.settings') }}
    </router-link>
  </div>

  <!-- Advanced View (Alternative 1 - Dashboard-Centric) -->
  <div v-else class="space-y-1">
    <!-- My Overview -->
    <router-link
      :to="{ name: 'owner-portal-home' }"
      class="group flex items-center px-2 py-2 text-sm font-medium rounded-md"
      :class="[currentRouteName === 'owner-portal-home' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900']"
    >
      <HomeIcon class="mr-3 h-5 w-5 flex-shrink-0" />
      {{ $t('owner.navigation.home') }}
    </router-link>

    <!-- My Properties - Expandable Section -->
    <div class="space-y-1">
      <button
        @click="propertiesExpanded = !propertiesExpanded"
        class="group flex items-center w-full px-2 py-2 text-sm font-medium rounded-md text-gray-600 hover:bg-gray-50 hover:text-gray-900"
      >
        <BuildingOfficeIcon class="mr-3 h-5 w-5 flex-shrink-0 text-blue-600" />
        <span class="flex-1 text-left">{{ $t('owner.navigation.properties') }}</span>
        <ChevronRightIcon :class="['h-5 w-5 transition-transform', propertiesExpanded && 'rotate-90']" />
      </button>
      <div v-show="propertiesExpanded" class="ml-6 space-y-1">
        <router-link
          :to="{ name: 'owner-portal-properties' }"
          class="group flex items-center px-2 py-2 text-sm rounded-md"
          :class="[currentRouteName === 'owner-portal-properties' ? 'bg-primary-50 text-primary-900' : 'text-gray-600 hover:bg-gray-50']"
        >
          {{ $t('owner.navigation.propertiesDashboard') }}
        </router-link>
      </div>
    </div>

    <!-- My Finances - Expandable Section -->
    <div class="space-y-1">
      <button
        @click="financesExpanded = !financesExpanded"
        class="group flex items-center w-full px-2 py-2 text-sm font-medium rounded-md text-gray-600 hover:bg-gray-50 hover:text-gray-900"
      >
        <CurrencyDollarIcon class="mr-3 h-5 w-5 flex-shrink-0 text-green-600" />
        <span class="flex-1 text-left">{{ $t('owner.navigation.finances') }}</span>
        <ChevronRightIcon :class="['h-5 w-5 transition-transform', financesExpanded && 'rotate-90']" />
      </button>
      <div v-show="financesExpanded" class="ml-6 space-y-1">
        <router-link
          :to="{ name: 'owner-finances' }"
          class="group flex items-center px-2 py-2 text-sm rounded-md"
          :class="[currentRouteName === 'owner-finances' ? 'bg-primary-50 text-primary-900' : 'text-gray-600 hover:bg-gray-50']"
        >
          {{ $t('owner.navigation.financialSummary') }}
        </router-link>
        <router-link
          :to="{ name: 'owner-portal-payments' }"
          class="group flex items-center px-2 py-2 text-sm rounded-md"
          :class="[currentRouteName === 'owner-portal-payments' ? 'bg-primary-50 text-primary-900' : 'text-gray-600 hover:bg-gray-50']"
        >
          {{ $t('owner.portal.paymentsTitle') }}
        </router-link>
        <router-link
          :to="{ name: 'owner-portal-statements' }"
          class="group flex items-center gap-2 px-2 py-2 text-sm rounded-md"
          :class="[currentRouteName === 'owner-portal-statements' ? 'bg-primary-50 text-primary-900' : 'text-gray-600 hover:bg-gray-50']"
        >
          <DocumentTextIcon class="h-4 w-4 flex-shrink-0" aria-hidden="true" />
          {{ $t('owner.navigation.myStatements') }}
        </router-link>
        <router-link
          :to="{ name: 'owner-annual-statement' }"
          class="group flex items-center gap-2 px-2 py-2 text-sm rounded-md"
          :class="[currentRouteName === 'owner-annual-statement' ? 'bg-primary-50 text-primary-900' : 'text-gray-600 hover:bg-gray-50']"
        >
          <DocumentChartBarIcon class="h-4 w-4 flex-shrink-0" aria-hidden="true" />
          {{ $t('owner.navigation.annualStatement') }}
        </router-link>
      </div>
    </div>

    <!-- Tax Center - Expandable Section -->
    <div v-if="hasTaxEngagement" class="space-y-1">
      <button
        @click="taxExpanded = !taxExpanded"
        class="group flex items-center w-full px-2 py-2 text-sm font-medium rounded-md text-gray-600 hover:bg-gray-50 hover:text-gray-900"
      >
        <BuildingLibraryIcon class="mr-3 h-5 w-5 flex-shrink-0 text-yellow-600" />
        <span class="flex-1 text-left">{{ $t('owner.navigation.taxCenter') }}</span>
        <ChevronRightIcon :class="['h-5 w-5 transition-transform', taxExpanded && 'rotate-90']" />
      </button>
      <div v-show="taxExpanded" class="ml-6 space-y-1">
        <router-link
          :to="{ name: 'owner-portal-tax-center' }"
          class="group flex items-center px-2 py-2 text-sm rounded-md"
          :class="[currentRouteName === 'owner-portal-tax-center' ? 'bg-primary-50 text-primary-900' : 'text-gray-600 hover:bg-gray-50']"
        >
          <span class="flex-1">{{ $t('owner.navigation.taxOverview') }}</span>
          <span
            v-if="taxNoticesCount > 0"
            class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-red-100 text-red-800"
          >
            {{ taxNoticesCount }}
          </span>
        </router-link>
      </div>
    </div>

    <!-- Profile & Settings -->
    <router-link
      :to="{ name: 'owner-settings' }"
      class="group flex items-center px-2 py-2 text-sm font-medium rounded-md"
      :class="[currentRouteName === 'owner-settings' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900']"
    >
      <Cog6ToothIcon class="mr-3 h-5 w-5 flex-shrink-0" />
      {{ $t('owner.navigation.settings') }}
    </router-link>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import {
  HomeIcon,
  BuildingOfficeIcon,
  CurrencyDollarIcon,
  BuildingLibraryIcon,
  DocumentTextIcon,
  DocumentChartBarIcon,
  ChatBubbleLeftRightIcon,
  WrenchScrewdriverIcon,
  Cog6ToothIcon,
  ChevronRightIcon,
  MegaphoneIcon
} from '@heroicons/vue/24/outline'
import { useOwnerViewPreference } from '@/composables/useOwnerViewPreference'

const props = withDefaults(defineProps<{
  hasTaxEngagement?: boolean
  taxNoticesCount?: number
}>(), {
  hasTaxEngagement: false,
  taxNoticesCount: 0
})

const route = useRoute()
const { t } = useI18n()
const { isSimpleMode, initializeViewMode } = useOwnerViewPreference()

const currentRouteName = computed(() => route.name as string)

// Advanced view expansion state
const propertiesExpanded = ref(true)
const financesExpanded = ref(false)
const taxExpanded = ref(false)

// Initialize view preference on mount
onMounted(() => {
  initializeViewMode()
})
</script>