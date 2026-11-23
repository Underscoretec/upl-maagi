<template>
  <!-- Feature Flag: Use unified role system when stable -->
  <div v-if="!useUnifiedRoles" class="legacy-renter-dashboard p-6">
    <!-- Legacy Dashboard - Original TenantDashboardView content -->
    <div class="mb-8">
      <h1 class="text-2xl font-bold text-gray-900">{{ $t('navigation.myHomeDashboard') }}</h1>
      <p class="mt-1 text-sm text-gray-500">
        {{ $t('dashboard.tenantWelcome', { name: userFullName }) }}
      </p>
    </div>

    <!-- Quick Action Cards - Priority Actions -->
    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6 mb-8">
      <!-- Pay Rent - Most Important -->
      <router-link
        :to="{ name: 'pay-rent' }"
        class="card p-6 hover:shadow-lg transition-shadow duration-200 border-2 border-green-200 hover:border-green-300"
      >
        <div class="flex items-center">
          <div class="flex-shrink-0">
            <CurrencyDollarIcon class="h-10 w-10 text-green-600" />
          </div>
          <div class="ml-4">
            <p class="text-lg font-semibold text-gray-900">{{ $t('navigation.payRent') }}</p>
            <p class="text-sm text-gray-500">Due: March 1st</p>
            <p class="text-lg font-bold text-green-600">$1,200</p>
          </div>
        </div>
      </router-link>

      <!-- Submit Maintenance -->
      <router-link
        :to="{ name: 'submit-maintenance' }"
        class="card p-6 hover:shadow-lg transition-shadow duration-200"
      >
        <div class="flex items-center">
          <div class="flex-shrink-0">
            <WrenchScrewdriverIcon class="h-10 w-10 text-blue-600" />
          </div>
          <div class="ml-4">
            <p class="text-lg font-semibold text-gray-900">{{ $t('navigation.submitMaintenanceRequest') }}</p>
            <p class="text-sm text-gray-500">Report issues</p>
          </div>
        </div>
      </router-link>

      <!-- Contact Manager -->
      <router-link
        :to="{ name: 'contact-manager' }"
        class="card p-6 hover:shadow-lg transition-shadow duration-200"
      >
        <div class="flex items-center">
          <div class="flex-shrink-0">
            <ChatBubbleLeftIcon class="h-10 w-10 text-purple-600" />
          </div>
          <div class="ml-4">
            <p class="text-lg font-semibold text-gray-900">{{ $t('navigation.contactPropertyManager') }}</p>
            <p class="text-sm text-gray-500">Get help</p>
          </div>
        </div>
      </router-link>
    </div>

    <!-- Status Cards -->
    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
      <!-- Rent Status -->
      <div class="card p-6">
        <div class="flex items-center">
          <div class="flex-shrink-0">
            <CheckCircleIcon class="h-8 w-8 text-green-600" />
          </div>
          <div class="ml-4">
            <p class="text-sm font-medium text-gray-500 truncate">Rent Status</p>
            <p class="text-lg font-semibold text-green-600">Current</p>
          </div>
        </div>
      </div>

      <!-- Lease Expiry -->
      <div class="card p-6">
        <div class="flex items-center">
          <div class="flex-shrink-0">
            <CalendarIcon class="h-8 w-8 text-blue-600" />
          </div>
          <div class="ml-4">
            <p class="text-sm font-medium text-gray-500 truncate">Lease Expires</p>
            <p class="text-lg font-semibold text-gray-900">Dec 2025</p>
          </div>
        </div>
      </div>

      <!-- Active Maintenance -->
      <div class="card p-6">
        <div class="flex items-center">
          <div class="flex-shrink-0">
            <WrenchScrewdriverIcon class="h-8 w-8 text-orange-600" />
          </div>
          <div class="ml-4">
            <p class="text-sm font-medium text-gray-500 truncate">Maintenance</p>
            <p class="text-lg font-semibold text-gray-900">{{ maintenanceCount }}</p>
            <p class="text-xs text-gray-400">Active requests</p>
          </div>
        </div>
      </div>

      <!-- Unread Messages -->
      <div class="card p-6">
        <div class="flex items-center">
          <div class="flex-shrink-0">
            <BellIcon class="h-8 w-8 text-red-600" />
          </div>
          <div class="ml-4">
            <p class="text-sm font-medium text-gray-500 truncate">Notifications</p>
            <p class="text-lg font-semibold text-gray-900">{{ notificationCount }}</p>
            <p class="text-xs text-gray-400">Unread</p>
          </div>
        </div>
      </div>
    </div>

    <!-- Main Content Grid -->
    <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
      <!-- Recent Activity & Updates -->
      <div class="card">
        <div class="px-6 py-4 border-b border-gray-200">
          <h3 class="text-lg font-medium text-gray-900">Recent Updates</h3>
        </div>
        <div class="p-6">
          <div class="flow-root">
            <ul class="-mb-8">
              <li v-for="(item, index) in recentActivity" :key="index">
                <div class="relative pb-8" :class="{ 'pb-0': index === recentActivity.length - 1 }">
                  <span
                    v-if="index !== recentActivity.length - 1"
                    class="absolute top-4 left-4 -ml-px h-full w-0.5 bg-gray-200"
                    aria-hidden="true"
                  />
                  <div class="relative flex space-x-3">
                    <div>
                      <span class="h-8 w-8 rounded-full flex items-center justify-center ring-8 ring-white"
                            :class="item.iconBg">
                        <component :is="item.icon" class="h-5 w-5 text-white" aria-hidden="true" />
                      </span>
                    </div>
                    <div class="flex min-w-0 flex-1 justify-between space-x-4 pt-1.5">
                      <div>
                        <p class="text-sm text-gray-500">{{ item.text }}</p>
                      </div>
                      <div class="whitespace-nowrap text-right text-sm text-gray-500">
                        {{ item.time }}
                      </div>
                    </div>
                  </div>
                </div>
              </li>
            </ul>
          </div>
        </div>
      </div>

      <!-- Property Information -->
      <div class="card">
        <div class="px-6 py-4 border-b border-gray-200">
          <h3 class="text-lg font-medium text-gray-900">My Rental Property</h3>
        </div>
        <div class="p-6">
          <div class="space-y-4">
            <!-- Property Address -->
            <div class="flex items-start space-x-3">
              <BuildingOfficeIcon class="h-5 w-5 text-gray-400 mt-1" />
              <div>
                <p class="text-sm font-medium text-gray-900">Property Address</p>
                <p class="text-sm text-gray-500">123 Oak Street, Apartment 4B</p>
                <p class="text-sm text-gray-500">Dakar, Senegal</p>
              </div>
            </div>

            <!-- Emergency Contact -->
            <div class="flex items-start space-x-3">
              <PhoneIcon class="h-5 w-5 text-gray-400 mt-1" />
              <div>
                <p class="text-sm font-medium text-gray-900">Emergency Contact</p>
                <p class="text-sm text-gray-500">Property Manager: +221 77 123 4567</p>
                <p class="text-sm text-gray-500">Maintenance: +221 77 123 4568</p>
              </div>
            </div>

            <!-- Lease Details -->
            <div class="flex items-start space-x-3">
              <DocumentTextIcon class="h-5 w-5 text-gray-400 mt-1" />
              <div>
                <p class="text-sm font-medium text-gray-900">Lease Information</p>
                <p class="text-sm text-gray-500">Monthly Rent: 750,000 CFA ($1,200)</p>
                <p class="text-sm text-gray-500">Lease Term: Jan 2024 - Dec 2025</p>
              </div>
            </div>

            <!-- Quick Actions -->
            <div class="pt-4 space-y-2">
              <router-link
                :to="{ name: 'lease-information' }"
                class="block w-full btn-outline text-center text-sm"
              >
                View Lease Details
              </router-link>
              <router-link
                :to="{ name: 'property-handbook' }"
                class="block w-full btn-outline text-center text-sm"
              >
                Property Handbook
              </router-link>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Additional Actions -->
    <div class="mt-8 grid grid-cols-1 md:grid-cols-3 gap-4">
      <router-link
        :to="{ name: 'payment-history' }"
        class="flex items-center p-4 bg-white rounded-lg shadow hover:shadow-md transition-shadow"
      >
        <ClipboardDocumentListIcon class="h-6 w-6 text-gray-400 mr-3" />
        <div>
          <p class="text-sm font-medium text-gray-900">Payment History</p>
          <p class="text-xs text-gray-500">View past payments</p>
        </div>
      </router-link>

      <router-link
        :to="{ name: 'uploaded-documents' }"
        class="flex items-center p-4 bg-white rounded-lg shadow hover:shadow-md transition-shadow"
      >
        <FolderIcon class="h-6 w-6 text-gray-400 mr-3" />
        <div>
          <p class="text-sm font-medium text-gray-900">My Documents</p>
          <p class="text-xs text-gray-500">Access important files</p>
        </div>
      </router-link>

      <router-link
        :to="{ name: 'tenant-profile' }"
        class="flex items-center p-4 bg-white rounded-lg shadow hover:shadow-md transition-shadow"
      >
        <UserIcon class="h-6 w-6 text-gray-400 mr-3" />
        <div>
          <p class="text-sm font-medium text-gray-900">My Profile</p>
          <p class="text-xs text-gray-500">Update personal info</p>
        </div>
      </router-link>
    </div>
  </div>

  <!-- Unified Role System - When TypeScript issues are resolved -->
  <SmartRoleWrapper v-else>
    <template #fallback>
      <!-- Fallback content while role system loads -->
      <div class="animate-pulse">
        <div class="h-8 bg-gray-200 rounded w-1/4 mb-4"></div>
        <div class="grid grid-cols-1 md:grid-cols-3 gap-6 mb-8">
          <div class="h-24 bg-gray-200 rounded"></div>
          <div class="h-24 bg-gray-200 rounded"></div>
          <div class="h-24 bg-gray-200 rounded"></div>
        </div>
      </div>
    </template>

    <template #default="{ userContext, actions }">
      <!-- Enhanced Renter Dashboard with Unified Role System -->
      <div class="unified-renter-dashboard p-6">
        <div class="mb-8">
          <h1 class="text-2xl font-bold text-gray-900">
            {{ tr('navigation.myHomeDashboard', { uiProfile: optimizedRole.currentProfile.value }) }}
          </h1>
          <p class="mt-1 text-sm text-gray-500">
            {{ tr('dashboard.renterWelcome', { 
              name: userContext.userFullName,
              uiProfile: optimizedRole.currentProfile.value 
            }) }}
          </p>
        </div>

        <!-- Role-Aware Quick Actions -->
        <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6 mb-8">
          <component 
            v-for="action in actions" 
            :key="action.id"
            :is="action.component || 'router-link'"
            :to="action.route"
            @click="action.handler"
            class="card p-6 hover:shadow-lg transition-shadow duration-200"
            :class="action.priority === 'high' ? 'border-2 border-green-200 hover:border-green-300' : ''"
          >
            <div class="flex items-center">
              <div class="flex-shrink-0">
                <component :is="action.icon" class="h-10 w-10" :class="action.iconColor" />
              </div>
              <div class="ml-4">
                <p class="text-lg font-semibold text-gray-900">{{ action.label }}</p>
                <p class="text-sm text-gray-500">{{ action.description }}</p>
                <p v-if="action.amount" class="text-lg font-bold text-green-600">{{ action.amount }}</p>
              </div>
            </div>
          </component>
        </div>

        <!-- Adaptive Content based on Role Context -->
        <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
          <!-- Dynamic content will be rendered based on user role and preferences -->
          <div class="card">
            <div class="px-6 py-4 border-b border-gray-200">
              <h3 class="text-lg font-medium text-gray-900">
                {{ tr('dashboard.recentUpdates', { uiProfile: optimizedRole.currentProfile.value }) }}
              </h3>
            </div>
            <div class="p-6">
              <!-- Role-aware content will be populated here -->
              <p class="text-gray-500">{{ tr('dashboard.loadingContent') }}</p>
            </div>
          </div>

          <div class="card">
            <div class="px-6 py-4 border-b border-gray-200">
              <h3 class="text-lg font-medium text-gray-900">
                {{ tr('dashboard.myRentalProperty', { uiProfile: optimizedRole.currentProfile.value }) }}
              </h3>
            </div>
            <div class="p-6">
              <!-- Property information will be populated here -->
              <p class="text-gray-500">{{ tr('dashboard.loadingProperty') }}</p>
            </div>
          </div>
        </div>
      </div>
    </template>
  </SmartRoleWrapper>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  CurrencyDollarIcon,
  WrenchScrewdriverIcon,
  ChatBubbleLeftIcon,
  CheckCircleIcon,
  CalendarIcon,
  BellIcon,
  BuildingOfficeIcon,
  PhoneIcon,
  DocumentTextIcon,
  ClipboardDocumentListIcon,
  FolderIcon,
  UserIcon,
  ExclamationTriangleIcon,
  InformationCircleIcon
} from '@heroicons/vue/24/outline'
import { useAuthStore } from '@/stores/auth'
import SmartRoleWrapper from '@/components/adaptive/SmartRoleWrapper.vue'
import { useUserContext } from '@/composables/useUserContext'
import { useRoleAwareI18n } from '@/composables/useRoleAwareI18n'
import { useOptimizedRoleSystem } from '@/composables/useOptimizedRoleSystem'
import { UIProfile } from '@/types/roles'

const { t } = useI18n()
const authStore = useAuthStore()
const userContext = useUserContext()
const { tr } = useRoleAwareI18n()
const optimizedRole = useOptimizedRoleSystem({ debugMode: false })

const userFullName = computed(() => authStore.userFullName)

// Feature flag for unified role system - temporary fallback during TypeScript migration
const useUnifiedRoles = computed(() => {
  // Disable unified roles temporarily due to TypeScript compatibility issues
  // Will be enabled once useUserContext composable issues are resolved
  const ENABLE_UNIFIED_ROLES = false // Feature flag
  
  // Additional safety checks could be added here
  const hasValidUserContext = userContext && typeof userContext === 'object'
  const hasOptimizedRoleSystem = optimizedRole && optimizedRole.currentProfile
  
  return ENABLE_UNIFIED_ROLES && hasValidUserContext && hasOptimizedRoleSystem
})

// Renter-specific quick actions for SmartRoleWrapper
const renterQuickActions = computed(() => [
  {
    id: 'pay-rent',
    labelKey: 'navigation.payRent',
    icon: CurrencyDollarIcon,
    permission: 'payments:create',
    uiProfiles: [UIProfile.RENTER_PORTAL],
    handler: () => {
      // Navigation will be handled by router-link in template
      console.log('Pay Rent action triggered')
    }
  },
  {
    id: 'maintenance-request',
    labelKey: 'navigation.submitMaintenanceRequest', 
    icon: WrenchScrewdriverIcon,
    permission: 'maintenance:create',
    uiProfiles: [UIProfile.RENTER_PORTAL],
    handler: () => {
      console.log('Maintenance Request action triggered')
    }
  },
  {
    id: 'contact-manager',
    labelKey: 'navigation.contactPropertyManager',
    icon: ChatBubbleLeftIcon,
    permission: 'communication:create',
    uiProfiles: [UIProfile.RENTER_PORTAL], 
    handler: () => {
      console.log('Contact Manager action triggered')
    }
  }
])

// Mock data - would come from API in real app
const notificationCount = ref(3)
const maintenanceCount = ref(1)

const recentActivity = [
  {
    icon: CheckCircleIcon,
    iconBg: 'bg-green-500',
    text: 'Rent payment processed for February',
    time: '2 days ago'
  },
  {
    icon: ExclamationTriangleIcon,
    iconBg: 'bg-orange-500', 
    text: 'Maintenance request update: Kitchen faucet repair scheduled for tomorrow',
    time: '1 day ago'
  },
  {
    icon: InformationCircleIcon,
    iconBg: 'bg-blue-500',
    text: 'Monthly property newsletter available',
    time: '3 days ago'
  }
]
</script>