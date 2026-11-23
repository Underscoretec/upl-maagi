<template>
  <div class="flex min-h-0 flex-1 flex-col border-r border-gray-200 bg-white">
    <!-- Logo -->
    <div class="flex flex-1 flex-col overflow-y-auto pt-5 pb-4">
      <div class="flex flex-shrink-0 items-center px-4">
        <span class="text-xl font-bold text-primary-600">MAAGI</span>
      </div>

      <!-- Navigation -->
      <nav class="mt-8 flex-1 space-y-1 bg-white px-2">
        <!-- Dashboard -->
        <router-link
          :to="{ name: 'dashboard' }"
          class="group flex items-center px-2 py-2 text-sm font-medium rounded-md"
          :class="[currentRouteName === 'dashboard' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900']"
        >
          <HomeIcon class="mr-3 h-5 w-5 flex-shrink-0" />
          {{ $t('navigation.dashboard') }}
        </router-link>

        <!-- Property Owners - PRIORITY SECTION (Admin/Manager only) -->
        <div v-if="canManageOwners" class="space-y-1">
          <div class="text-xs font-semibold text-primary-600 uppercase tracking-wider px-2 py-1 bg-primary-50 rounded">
            {{ $t('navigation.propertyOwnersSection') }}
          </div>
          
          <router-link
            :to="{ name: 'owners-list' }"
            class="group flex items-center px-2 py-2 text-sm font-medium rounded-md ml-2"
            :class="[currentRouteName === 'owners-list' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900']"
          >
            <UsersIcon class="mr-3 h-4 w-4 flex-shrink-0" />
            {{ $t('navigation.viewAllOwners') }}
          </router-link>
          
          <router-link
            :to="{ name: 'owners-create' }"
            class="group flex items-center px-2 py-2 text-sm font-medium rounded-md ml-2"
            :class="[currentRouteName === 'owners-create' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900']"
          >
            <PlusIcon class="mr-3 h-4 w-4 flex-shrink-0" />
            {{ $t('navigation.addOwner') }}
          </router-link>
        </div>

        <!-- Financial Management (Phase 1) -->
        <div v-if="canAccessFinancials" class="space-y-1">
          <div class="text-xs font-semibold text-green-600 uppercase tracking-wider px-2 py-1 bg-green-50 rounded">
            {{ $t('navigation.financialManagement') }}
          </div>
          
          <router-link
            :to="{ name: 'financial-dashboard' }"
            class="group flex items-center px-2 py-2 text-sm font-medium rounded-md ml-2"
            :class="[currentRouteName === 'financial-dashboard' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900']"
          >
            <ChartBarIcon class="mr-3 h-4 w-4 flex-shrink-0" />
            {{ $t('navigation.dashboard') }}
          </router-link>
          
          <router-link
            v-if="canManagePayments"
            :to="{ name: 'owner-payments' }"
            class="group flex items-center px-2 py-2 text-sm font-medium rounded-md ml-2"
            :class="[currentRouteName === 'owner-payments' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900']"
          >
            <CurrencyDollarIcon class="mr-3 h-4 w-4 flex-shrink-0" />
            {{ $t('navigation.ownerPayments') }}
          </router-link>
          
          <router-link
            :to="{ name: 'financial-statements' }"
            class="group flex items-center px-2 py-2 text-sm font-medium rounded-md ml-2"
            :class="[currentRouteName === 'financial-statements' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900']"
          >
            <DocumentTextIcon class="mr-3 h-4 w-4 flex-shrink-0" />
            {{ isPropertyOwner ? $t('navigation.myStatements') : $t('navigation.statements') }}
          </router-link>
          
          <router-link
            v-if="canManageCommissions"
            :to="{ name: 'commission-calculator' }"
            class="group flex items-center px-2 py-2 text-sm font-medium rounded-md ml-2"
            :class="[currentRouteName === 'commission-calculator' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900']"
          >
            <CalculatorIcon class="mr-3 h-4 w-4 flex-shrink-0" />
            {{ $t('navigation.commissions') }}
          </router-link>
          
          <router-link
            v-if="canManageTransfers"
            :to="{ name: 'transfer-orders' }"
            class="group flex items-center px-2 py-2 text-sm font-medium rounded-md ml-2"
            :class="[currentRouteName === 'transfer-orders' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900']"
          >
            <BanknotesIcon class="mr-3 h-4 w-4 flex-shrink-0" />
            {{ $t('navigation.transferOrders') }}
          </router-link>
        </div>

        <!-- Customer Experience (Phase 2) - Admin/Manager only -->
        <div v-if="canManageCustomerExperience" class="space-y-1">
          <div class="text-xs font-semibold text-blue-600 uppercase tracking-wider px-2 py-1 bg-blue-50 rounded">
            {{ $t('navigation.customerExperience') }}
          </div>
          
          <router-link
            :to="{ name: 'tenant-onboarding' }"
            class="group flex items-center px-2 py-2 text-sm font-medium rounded-md ml-2"
            :class="[currentRouteName === 'tenant-onboarding' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900']"
          >
            <UserPlusIcon class="mr-3 h-4 w-4 flex-shrink-0" />
            {{ $t('navigation.tenantOnboarding') }}
          </router-link>
          
          <router-link
            :to="{ name: 'communication-center' }"
            class="group flex items-center px-2 py-2 text-sm font-medium rounded-md ml-2"
            :class="[currentRouteName === 'communication-center' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900']"
          >
            <ChatBubbleLeftIcon class="mr-3 h-4 w-4 flex-shrink-0" />
            {{ $t('navigation.messages') }}
          </router-link>
          
          <router-link
            :to="{ name: 'notification-center' }"
            class="group flex items-center px-2 py-2 text-sm font-medium rounded-md ml-2"
            :class="[currentRouteName === 'notification-center' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900']"
          >
            <BellIcon class="mr-3 h-4 w-4 flex-shrink-0" />
            {{ $t('navigation.notifications') }}
          </router-link>
        </div>

        <!-- Properties Section -->
        <div class="space-y-1">
          <div class="text-xs font-semibold text-gray-400 uppercase tracking-wider px-2 py-1">
            {{ isPropertyOwner ? $t('navigation.myProperties') : $t('navigation.properties') }}
          </div>
          
          <router-link
            :to="{ name: 'properties-list' }"
            class="group flex items-center px-2 py-2 text-sm font-medium rounded-md ml-2"
            :class="[currentRouteName === 'properties-list' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900']"
          >
            <ListBulletIcon class="mr-3 h-4 w-4 flex-shrink-0" />
            {{ isPropertyOwner ? $t('navigation.myProperties') : $t('navigation.viewAll') }}
          </router-link>
          
          <router-link
            v-if="canManageProperties"
            :to="{ name: 'properties-create' }"
            class="group flex items-center px-2 py-2 text-sm font-medium rounded-md ml-2"
            :class="[currentRouteName === 'properties-create' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900']"
          >
            <PlusIcon class="mr-3 h-4 w-4 flex-shrink-0" />
            {{ $t('navigation.addProperty') }}
          </router-link>
          
          <router-link
            :to="{ name: 'properties-search' }"
            class="group flex items-center px-2 py-2 text-sm font-medium rounded-md ml-2"
            :class="[currentRouteName === 'properties-search' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900']"
          >
            <MagnifyingGlassIcon class="mr-3 h-4 w-4 flex-shrink-0" />
            {{ isPropertyOwner ? $t('navigation.searchMyProperties') : $t('navigation.searchProperties') }}
          </router-link>
        </div>

        <!-- Property Tax Section -->
        <div v-if="canAccessPropertyTax" class="space-y-1">
          <div class="text-xs font-semibold text-gray-400 uppercase tracking-wider px-2 py-1">
            {{ isPropertyOwner ? $t('navigation.myPropertyTax') : $t('propertyTax.title') }}
          </div>
          
          <router-link
            :to="{ name: 'property-tax-dashboard' }"
            class="group flex items-center px-2 py-2 text-sm font-medium rounded-md ml-2"
            :class="[currentRouteName === 'property-tax-dashboard' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900']"
          >
            <DocumentTextIcon class="mr-3 h-4 w-4 flex-shrink-0" />
            {{ $t('navigation.dashboard') }}
          </router-link>

          <router-link
            :to="{ name: 'property-tax-declarations' }"
            class="group flex items-center px-2 py-2 text-sm font-medium rounded-md ml-2"
            :class="[currentRouteName === 'property-tax-declarations' || currentRouteName === 'property-tax-declaration-detail' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900']"
          >
            <ListBulletIcon class="mr-3 h-4 w-4 flex-shrink-0" />
            {{ $t('navigation.taxRecords') }}
          </router-link>

          <router-link
            :to="{ name: 'property-tax-notices' }"
            class="group flex items-center px-2 py-2 text-sm font-medium rounded-md ml-2"
            :class="[currentRouteName?.toString().startsWith('property-tax-notices') ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900']"
          >
            <DocumentIcon class="mr-3 h-4 w-4 flex-shrink-0" />
            {{ isPropertyOwner ? $t('navigation.myTaxNotices') : $t('navigation.taxNotices') }}
          </router-link>
          
          <router-link
            :to="{ name: 'property-tax-payments' }"
            class="group flex items-center px-2 py-2 text-sm font-medium rounded-md ml-2"
            :class="[currentRouteName === 'property-tax-payments' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900']"
          >
            <CurrencyDollarIcon class="mr-3 h-4 w-4 flex-shrink-0" />
            {{ isPropertyOwner ? $t('navigation.myTaxPayments') : $t('navigation.payments') }}
          </router-link>

          <router-link
            :to="{ name: 'property-tax-accounts' }"
            class="group flex items-center px-2 py-2 text-sm font-medium rounded-md ml-2"
            :class="[currentRouteName === 'property-tax-accounts' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900']"
          >
            <IdentificationIcon class="mr-3 h-4 w-4 flex-shrink-0" />
            {{ $t('navigation.taxAccounts') }}
          </router-link>

          <router-link
            v-if="canAccessLegalProceedings"
            :to="{ name: 'property-tax-legal-proceedings' }"
            class="group flex items-center px-2 py-2 text-sm font-medium rounded-md ml-2"
            :class="[currentRouteName === 'property-tax-legal-proceedings' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900']"
          >
            <ScaleIcon class="mr-3 h-4 w-4 flex-shrink-0" />
            {{ $t('navigation.legalProceedings') }}
          </router-link>
          
          <router-link
            :to="{ name: 'property-tax-reports' }"
            class="group flex items-center px-2 py-2 text-sm font-medium rounded-md ml-2"
            :class="[currentRouteName === 'property-tax-reports' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900']"
          >
            <DocumentChartBarIcon class="mr-3 h-4 w-4 flex-shrink-0" />
            {{ isPropertyOwner ? $t('navigation.myTaxReports') : $t('navigation.reports') }}
          </router-link>
        </div>

        <!-- User Management Section -->
        <div v-if="canAccessUsers || canAccessRoles" class="space-y-1">
          <div class="text-xs font-semibold text-gray-400 uppercase tracking-wider px-2 py-1">
            {{ $t('navigation.userManagementSection') }}
          </div>
          
          <router-link
            v-if="canAccessUsers"
            :to="{ name: 'users-list' }"
            class="group flex items-center px-2 py-2 text-sm font-medium rounded-md ml-2"
            :class="[currentRouteName === 'users-list' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900']"
          >
            <UsersIcon class="mr-3 h-4 w-4 flex-shrink-0" />
            {{ $t('navigation.users') }}
          </router-link>
          
          <router-link
            v-if="canAccessRoles"
            :to="{ name: 'roles-list' }"
            class="group flex items-center px-2 py-2 text-sm font-medium rounded-md ml-2"
            :class="[currentRouteName === 'roles-list' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900']"
          >
            <ShieldCheckIcon class="mr-3 h-4 w-4 flex-shrink-0" />
            {{ $t('navigation.roles') }}
          </router-link>
        </div>

        <!-- Security & Tenant Management (Admin only) -->
        <div v-if="canAccessSecurity || canAccessTenants" class="space-y-1">
          <div class="text-xs font-semibold text-gray-400 uppercase tracking-wider px-2 py-1">
            {{ $t('navigation.administrationSection') }}
          </div>
          
          <router-link
            v-if="canAccessSecurity"
            :to="{ name: 'security-dashboard' }"
            class="group flex items-center px-2 py-2 text-sm font-medium rounded-md ml-2"
            :class="[currentRouteName === 'security-dashboard' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900']"
          >
            <ShieldCheckIcon class="mr-3 h-4 w-4 flex-shrink-0" />
            {{ $t('navigation.security') }}
          </router-link>
          
          <router-link
            v-if="canAccessTenants"
            :to="{ name: 'tenants-list' }"
            class="group flex items-center px-2 py-2 text-sm font-medium rounded-md ml-2"
            :class="[currentRouteName === 'tenants-list' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900']"
          >
            <BuildingOfficeIcon class="mr-3 h-4 w-4 flex-shrink-0" />
            {{ $t('navigation.tenants') }}
          </router-link>
        </div>

        <!-- Reports -->
        <router-link
          :to="{ name: 'reports' }"
          class="group flex items-center px-2 py-2 text-sm font-medium rounded-md"
          :class="[currentRouteName === 'reports' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900']"
        >
          <ChartBarIcon class="mr-3 h-5 w-5 flex-shrink-0" />
          {{ $t('navigation.reports') }}
        </router-link>

        <!-- Settings -->
        <router-link
          :to="{ name: 'settings' }"
          class="group flex items-center px-2 py-2 text-sm font-medium rounded-md"
          :class="[currentRouteName === 'settings' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900']"
        >
          <Cog6ToothIcon class="mr-3 h-5 w-5 flex-shrink-0" />
          {{ $t('navigation.settings') }}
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
            {{ $t('navigation.signOut') }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import {
  HomeIcon,
  UsersIcon,
  ChartBarIcon,
  Cog6ToothIcon,
  ListBulletIcon,
  PlusIcon,
  MagnifyingGlassIcon,
  ShieldCheckIcon,
  BuildingOfficeIcon,
  DocumentTextIcon,
  DocumentIcon,
  CurrencyDollarIcon,
  ScaleIcon,
  DocumentChartBarIcon,
  CalculatorIcon,
  BanknotesIcon,
  UserPlusIcon,
  ChatBubbleLeftIcon,
  BellIcon,
  IdentificationIcon
} from '@heroicons/vue/24/outline'
import { useAuthStore } from '@/stores/auth'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const { t } = useI18n()

// Use computed for reliable reactivity
const currentRouteName = computed(() => route.name as string)

const userFullName = computed(() => {
  const user = authStore.user
  if (user && user.firstName && user.lastName) {
    return `${user.firstName} ${user.lastName}`
  }
  return 'User'
})

const userInitials = computed(() => {
  const user = authStore.user
  if (user && user.firstName && user.lastName) {
    const first = user.firstName[0] || ''
    const last = user.lastName[0] || ''
    return `${first}${last}`.toUpperCase()
  }
  return 'U'
})

// Role-based access control
const isPropertyOwner = computed(() => {
  const user = authStore.user
  if (!user) return false
  
  // Check user roles for property owner
  const userRoles = user.roles || []
  return userRoles.includes('owner') || userRoles.includes('Property Owner') || user.userType === 'owner'
})

const isAdmin = computed(() => {
  return authStore.isAdmin?.() || false
})

const canManageOwners = computed(() => {
  return !isPropertyOwner.value && (isAdmin.value || authStore.hasRole?.('System Administrator', 'Agency Admin', 'Agency Manager'))
})

const canAccessFinancials = computed(() => {
  // Everyone can access financial section, but with different permissions
  return true
})

const canManagePayments = computed(() => {
  return !isPropertyOwner.value && (isAdmin.value || authStore.hasRole?.('System Administrator', 'Agency Admin', 'Agency Manager'))
})

const canManageCommissions = computed(() => {
  return !isPropertyOwner.value && (isAdmin.value || authStore.hasRole?.('System Administrator', 'Agency Admin', 'Agency Manager'))
})

const canManageTransfers = computed(() => {
  return !isPropertyOwner.value && (isAdmin.value || authStore.hasRole?.('System Administrator', 'Agency Admin', 'Agency Manager'))
})

const canManageCustomerExperience = computed(() => {
  return !isPropertyOwner.value && (isAdmin.value || authStore.hasRole?.('System Administrator', 'Agency Admin', 'Agency Manager'))
})

const canManageProperties = computed(() => {
  return !isPropertyOwner.value && (isAdmin.value || authStore.hasRole?.('System Administrator', 'Agency Admin', 'Agency Manager'))
})

const canAccessPropertyTax = computed(() => {
  // Property owners and managers can access property tax
  return true
})

const canAccessLegalProceedings = computed(() => {
  return !isPropertyOwner.value && (isAdmin.value || authStore.hasRole?.('System Administrator', 'Agency Admin', 'Agency Manager'))
})

const canAccessUsers = computed(() => {
  return !isPropertyOwner.value && (isAdmin.value || authStore.hasPermission?.('users', 'read'))
})

const canAccessRoles = computed(() => {
  return !isPropertyOwner.value && (isAdmin.value || authStore.hasPermission?.('roles', 'read'))
})

const canAccessSecurity = computed(() => {
  return !isPropertyOwner.value && isAdmin.value
})

const canAccessTenants = computed(() => {
  return !isPropertyOwner.value && isAdmin.value
})

async function handleLogout() {
  try {
    await authStore.logout()
    await router.push({ name: 'login' })
  } catch (error) {
    console.error('Logout failed:', error)
  }
}
</script>