<template>
  <div class="flex min-h-0 flex-1 flex-col border-r border-gray-200 bg-white">
    <!-- Logo -->
    <div class="flex flex-1 flex-col overflow-y-auto pt-5 pb-4">
      <div class="flex flex-shrink-0 items-center px-4">
        <span class="text-xl font-bold text-red-600">MAAGI - UPDATED</span>
      </div>

      <!-- Navigation -->
      <nav class="mt-8 flex-1 space-y-1 bg-white px-2">
        <!-- Dashboard -->
        <router-link
          :to="{ name: 'dashboard' }"
          class="group flex items-center px-2 py-2 text-sm font-medium rounded-md"
          :class="$route.name === 'dashboard' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900'"
        >
          <HomeIcon class="mr-3 h-5 w-5 flex-shrink-0" />
          Dashboard
        </router-link>

        <!-- Property Owners - PRIORITY SECTION -->
        <div class="space-y-1">
          <div class="text-xs font-semibold text-primary-600 uppercase tracking-wider px-2 py-1 bg-primary-50 rounded">
            Property Owners
          </div>
          
          <router-link
            :to="{ name: 'owners-list' }"
            class="group flex items-center px-2 py-2 text-sm font-medium rounded-md ml-2"
            :class="$route.name?.toString().startsWith('owners') ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900'"
          >
            <UsersIcon class="mr-3 h-4 w-4 flex-shrink-0" />
            View All Owners
          </router-link>
          
          <router-link
            :to="{ name: 'owners-create' }"
            class="group flex items-center px-2 py-2 text-sm font-medium rounded-md ml-2"
            :class="$route.name === 'owners-create' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900'"
          >
            <PlusIcon class="mr-3 h-4 w-4 flex-shrink-0" />
            Add Owner
          </router-link>
        </div>

        <!-- TEST SECTION -->
        <div class="space-y-1">
          <div class="text-xs font-semibold text-red-500 uppercase tracking-wider px-2 py-1">
            TEST - PROPERTY TAX
          </div>
          <div class="text-sm text-red-600 px-2">
            If you see this, the section renders
          </div>
        </div>

        <!-- Property Tax -->
        <div class="space-y-1">
          <div class="text-xs font-semibold text-gray-400 uppercase tracking-wider px-2 py-1">
            Property Tax
          </div>
          
          <router-link
            :to="{ name: 'property-tax-dashboard' }"
            class="group flex items-center px-2 py-2 text-sm font-medium rounded-md ml-2"
            :class="$route.name === 'property-tax-dashboard' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900'"
          >
            <DocumentTextIcon class="mr-3 h-4 w-4 flex-shrink-0" />
            Dashboard
          </router-link>
          
          <router-link
            :to="{ name: 'property-tax-notices' }"
            class="group flex items-center px-2 py-2 text-sm font-medium rounded-md ml-2"
            :class="$route.name?.toString().startsWith('property-tax-notices') ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900'"
          >
            <DocumentIcon class="mr-3 h-4 w-4 flex-shrink-0" />
            Tax Notices
          </router-link>
          
          <router-link
            :to="{ name: 'property-tax-payments' }"
            class="group flex items-center px-2 py-2 text-sm font-medium rounded-md ml-2"
            :class="$route.name === 'property-tax-payments' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900'"
          >
            <CurrencyDollarIcon class="mr-3 h-4 w-4 flex-shrink-0" />
            Payments
          </router-link>
          
          <router-link
            :to="{ name: 'property-tax-legal-proceedings' }"
            class="group flex items-center px-2 py-2 text-sm font-medium rounded-md ml-2"
            :class="$route.name === 'property-tax-legal-proceedings' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900'"
          >
            <ScaleIcon class="mr-3 h-4 w-4 flex-shrink-0" />
            Legal Proceedings
          </router-link>
          
          <router-link
            :to="{ name: 'property-tax-reports' }"
            class="group flex items-center px-2 py-2 text-sm font-medium rounded-md ml-2"
            :class="$route.name === 'property-tax-reports' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900'"
          >
            <DocumentChartBarIcon class="mr-3 h-4 w-4 flex-shrink-0" />
            Reports
          </router-link>
        </div>

        <!-- Financial Management (Phase 1) -->
        <div class="space-y-1">
          <div class="text-xs font-semibold text-green-600 uppercase tracking-wider px-2 py-1 bg-green-50 rounded">
            Financial Management
          </div>
          
          <router-link
            :to="{ name: 'financial-dashboard' }"
            class="group flex items-center px-2 py-2 text-sm font-medium rounded-md ml-2"
            :class="$route.name === 'financial-dashboard' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900'"
          >
            <ChartBarIcon class="mr-3 h-4 w-4 flex-shrink-0" />
            Dashboard
          </router-link>
          
          <router-link
            :to="{ name: 'owner-payments' }"
            class="group flex items-center px-2 py-2 text-sm font-medium rounded-md ml-2"
            :class="$route.name === 'owner-payments' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900'"
          >
            <CurrencyDollarIcon class="mr-3 h-4 w-4 flex-shrink-0" />
            Owner Payments
          </router-link>
          
          <router-link
            :to="{ name: 'financial-statements' }"
            class="group flex items-center px-2 py-2 text-sm font-medium rounded-md ml-2"
            :class="$route.name === 'financial-statements' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900'"
          >
            <DocumentTextIcon class="mr-3 h-4 w-4 flex-shrink-0" />
            Statements
          </router-link>
          
          <router-link
            :to="{ name: 'commission-calculator' }"
            class="group flex items-center px-2 py-2 text-sm font-medium rounded-md ml-2"
            :class="$route.name === 'commission-calculator' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900'"
          >
            <CalculatorIcon class="mr-3 h-4 w-4 flex-shrink-0" />
            Commissions
          </router-link>
          
          <router-link
            :to="{ name: 'transfer-orders' }"
            class="group flex items-center px-2 py-2 text-sm font-medium rounded-md ml-2"
            :class="$route.name === 'transfer-orders' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900'"
          >
            <BanknotesIcon class="mr-3 h-4 w-4 flex-shrink-0" />
            Transfer Orders
          </router-link>
        </div>

        <!-- Customer Experience (Phase 2) -->
        <div class="space-y-1">
          <div class="text-xs font-semibold text-blue-600 uppercase tracking-wider px-2 py-1 bg-blue-50 rounded">
            Customer Experience
          </div>
          
          <router-link
            :to="{ name: 'tenant-onboarding' }"
            class="group flex items-center px-2 py-2 text-sm font-medium rounded-md ml-2"
            :class="$route.name === 'tenant-onboarding' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900'"
          >
            <UserPlusIcon class="mr-3 h-4 w-4 flex-shrink-0" />
            Tenant Onboarding
          </router-link>
          
          <router-link
            :to="{ name: 'communication-center' }"
            class="group flex items-center px-2 py-2 text-sm font-medium rounded-md ml-2"
            :class="$route.name === 'communication-center' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900'"
          >
            <ChatBubbleLeftIcon class="mr-3 h-4 w-4 flex-shrink-0" />
            Messages
          </router-link>
          
          <router-link
            :to="{ name: 'notification-center' }"
            class="group flex items-center px-2 py-2 text-sm font-medium rounded-md ml-2"
            :class="$route.name === 'notification-center' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900'"
          >
            <BellIcon class="mr-3 h-4 w-4 flex-shrink-0" />
            Notifications
          </router-link>
        </div>

        <!-- Properties -->
        <div class="space-y-1">
          <div class="text-xs font-semibold text-gray-400 uppercase tracking-wider px-2 py-1">
            Properties
          </div>
          
          <router-link
            :to="{ name: 'properties-list' }"
            class="group flex items-center px-2 py-2 text-sm font-medium rounded-md ml-2"
            :class="$route.name === 'properties-list' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900'"
          >
            <ListBulletIcon class="mr-3 h-4 w-4 flex-shrink-0" />
            View All
          </router-link>
          
          <router-link
            :to="{ name: 'properties-create' }"
            class="group flex items-center px-2 py-2 text-sm font-medium rounded-md ml-2"
            :class="$route.name === 'properties-create' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900'"
          >
            <PlusIcon class="mr-3 h-4 w-4 flex-shrink-0" />
            Add Property
          </router-link>
          
          <router-link
            :to="{ name: 'properties-search' }"
            class="group flex items-center px-2 py-2 text-sm font-medium rounded-md ml-2"
            :class="$route.name === 'properties-search' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900'"
          >
            <MagnifyingGlassIcon class="mr-3 h-4 w-4 flex-shrink-0" />
            Search Properties
          </router-link>
        </div>

        <!-- User Management (if has permission) -->
        <div v-if="canAccessUsers" class="space-y-1">
          <div class="text-xs font-semibold text-gray-400 uppercase tracking-wider px-2 py-1">
            User Management
          </div>
          
          <router-link
            :to="{ name: 'users-list' }"
            class="group flex items-center px-2 py-2 text-sm font-medium rounded-md ml-2"
            :class="$route.name === 'users-list' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900'"
          >
            <UsersIcon class="mr-3 h-5 w-5 flex-shrink-0" />
            Users
          </router-link>
        </div>

        <!-- Roles (if has permission) -->
        <div v-if="true" class="space-y-1"> 
          <router-link
            :to="{ name: 'roles-list' }"
            class="group flex items-center px-2 py-2 text-sm font-medium rounded-md"
            :class="$route.name?.toString().startsWith('roles') ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900'"
          >
            <ShieldCheckIcon class="mr-3 h-5 w-5 flex-shrink-0" />
            Roles
          </router-link>
        </div>

        <!-- Reports -->
        <router-link
          :to="{ name: 'reports' }"
          class="group flex items-center px-2 py-2 text-sm font-medium rounded-md"
          :class="$route.name === 'reports' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900'"
        >
          <ChartBarIcon class="mr-3 h-5 w-5 flex-shrink-0" />
          Reports
        </router-link>

        <!-- Security Dashboard (if has permission) -->
        <div v-if="canAccessSecurity" class="space-y-1">
          <router-link
            :to="{ name: 'security-dashboard' }"
            class="group flex items-center px-2 py-2 text-sm font-medium rounded-md"
            :class="$route.name === 'security-dashboard' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900'"
          >
            <ShieldExclamationIcon class="mr-3 h-5 w-5 flex-shrink-0" />
            Security
          </router-link>
        </div>

        <!-- Tenant Management (if has permission) -->
        <div v-if="canAccessTenants" class="space-y-1">
          <router-link
            :to="{ name: 'tenants-list' }"
            class="group flex items-center px-2 py-2 text-sm font-medium rounded-md"
            :class="$route.name?.toString().startsWith('tenant') ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900'"
          >
            <BuildingOfficeIcon class="mr-3 h-5 w-5 flex-shrink-0" />
            Tenant Management
          </router-link>
        </div>

        <!-- Settings -->
        <router-link
          :to="{ name: 'settings' }"
          class="group flex items-center px-2 py-2 text-sm font-medium rounded-md"
          :class="$route.name === 'settings' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900'"
        >
          <Cog6ToothIcon class="mr-3 h-5 w-5 flex-shrink-0" />
          Settings
        </router-link>
      </nav>
    </div>

    <!-- User info at bottom -->
    <div class="flex flex-shrink-0 border-t border-gray-200 p-4">
      <div class="flex items-center">
        <div>
          <div class="inline-block h-9 w-9 rounded-full bg-primary-600 text-white flex items-center justify-center">
            {{ userInitials }}
          </div>
        </div>
        <div class="ml-3">
          <p class="text-sm font-medium text-gray-700">{{ userFullName }}</p>
          <button
            @click="handleLogout"
            class="text-xs font-medium text-gray-500 hover:text-gray-700"
          >
            Sign out
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  HomeIcon,
  UsersIcon,
  ChartBarIcon,
  Cog6ToothIcon,
  ListBulletIcon,
  PlusIcon,
  MagnifyingGlassIcon,
  ShieldCheckIcon,
  DocumentTextIcon,
  DocumentIcon,
  CurrencyDollarIcon,
  ScaleIcon,
  DocumentChartBarIcon,
  ShieldExclamationIcon,
  BuildingOfficeIcon,
  CalculatorIcon,
  BanknotesIcon,
  UserPlusIcon,
  ChatBubbleLeftIcon,
  BellIcon
} from '@heroicons/vue/24/outline'
import { useAuthStore } from '@/stores/auth'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()

const userFullName = computed(() => {
  if (authStore.user) {
    return `${authStore.user.firstName} ${authStore.user.lastName}`
  }
  return 'User'
})

const userInitials = computed(() => {
  if (authStore.user) {
    return `${authStore.user.firstName[0]}${authStore.user.lastName[0]}`.toUpperCase()
  }
  return 'U'
})

const canAccessUsers = computed(() => 
  authStore.hasPermission && authStore.hasPermission('users', 'read')
)

const canAccessRoles = computed(() => {
  console.log('Debug canAccessRoles:', {
    hasPermissionFunction: !!authStore.hasPermission,
    user: authStore.user,
    permissions: authStore.user?.permissions,
    rolePermission: authStore.hasPermission && authStore.hasPermission('roles', 'read')
  })
  return authStore.hasPermission && authStore.hasPermission('roles', 'read')
})

const canAccessSecurity = computed(() => 
  authStore.hasPermission && authStore.hasPermission('security', 'read')
)

const canAccessTenants = computed(() => 
  authStore.hasPermission && authStore.hasPermission('tenants', 'read')
)

async function handleLogout() {
  await authStore.logout()
  router.push({ name: 'login' })
}
</script>