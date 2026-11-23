<template>
  <div class="relative" v-if="displayTenantName && displayTenantName !== 'Unknown Tenant'">
    <!-- Trigger Button -->
    <button
      @click="showDropdown = !showDropdown"
      class="flex items-center px-3 py-2 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-md hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
    >
      <div
        class="w-6 h-6 rounded flex items-center justify-center text-white text-xs font-bold mr-2"
        :style="{ backgroundColor: tenantStore.tenantBranding.primaryColor }"
      >
        {{ displayTenantName.charAt(0).toUpperCase() }}
      </div>
      <span class="hidden sm:block">{{ displayTenantName }}</span>
      <ChevronDownIcon class="ml-2 h-4 w-4" />
    </button>

    <!-- Dropdown Menu -->
    <div
      v-if="showDropdown"
      v-click-outside="closeDropdown"
      class="absolute right-0 mt-2 w-80 bg-white rounded-md shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none z-50"
    >
      <div class="py-1">
        <!-- Current Tenant Header -->
        <div class="px-4 py-3 border-b border-gray-200">
          <div class="text-xs font-semibold text-gray-500 uppercase tracking-wide">{{ t('tenants.switcher.currentTenant') }}</div>
          <div class="mt-1 flex items-center">
            <div
              class="w-8 h-8 rounded flex items-center justify-center text-white text-sm font-bold mr-3"
              :style="{ backgroundColor: tenantStore.tenantBranding.primaryColor }"
            >
              {{ displayTenantName.charAt(0).toUpperCase() }}
            </div>
            <div>
              <div class="text-sm font-medium text-gray-900">{{ displayTenantName }}</div>
              <div class="text-xs text-gray-500">{{ tenantStore.tenantDomain }}</div>
            </div>
          </div>
        </div>

        <!-- Available Tenants (only show if switching is enabled) -->
        <div v-if="tenantStore.canSwitchTenant" class="max-h-60 overflow-y-auto">
          <div class="px-4 py-2">
            <div class="text-xs font-semibold text-gray-500 uppercase tracking-wide">{{ t('tenants.switcher.switchTo') }}</div>
          </div>
          
          <div v-if="tenantStore.isLoading" class="px-4 py-8 text-center">
            <div class="animate-spin rounded-full h-6 w-6 border-b-2 border-primary-600 mx-auto"></div>
            <div class="mt-2 text-sm text-gray-500">{{ t('tenants.switcher.loading') }}</div>
          </div>
          
          <div v-else-if="availableToSwitch.length === 0" class="px-4 py-4 text-center text-sm text-gray-500">
            {{ t('tenants.switcher.noOtherTenants') }}
          </div>
          
          <div v-else>
            <button
              v-for="tenant in availableToSwitch"
              :key="tenant.id"
              @click="handleSwitchTenant(tenant)"
              :disabled="switching"
              class="w-full px-4 py-3 text-left hover:bg-gray-50 focus:bg-gray-50 focus:outline-none disabled:opacity-50 disabled:cursor-not-allowed transition-colors duration-150"
            >
              <div class="flex items-center">
                <div 
                  class="w-8 h-8 rounded flex items-center justify-center text-white text-sm font-bold mr-3"
                  :style="{ backgroundColor: tenant.settings.branding.primaryColor }"
                >
                  {{ tenant.name.charAt(0).toUpperCase() }}
                </div>
                <div class="flex-1">
                  <div class="text-sm font-medium text-gray-900">{{ tenant.name }}</div>
                  <div v-if="tenant.domain" class="text-xs text-gray-500">{{ tenant.domain }}</div>
                </div>
              </div>
            </button>
          </div>
        </div>

        <!-- Footer Actions -->
        <div class="border-t border-gray-200 px-4 py-3">
          <div class="flex items-center justify-between">
            <router-link
              v-if="isAdminUser"
              :to="{ name: 'tenants-list' }"
              @click="closeDropdown"
              class="text-xs text-primary-600 hover:text-primary-900 font-medium"
            >
              {{ t('tenants.switcher.manageTenants') }}
            </router-link>
            <span v-else></span>
            <button
              @click="refreshTenants"
              :disabled="tenantStore.isLoading"
              class="text-xs text-gray-500 hover:text-gray-700 disabled:opacity-50"
            >
              <ArrowPathIcon class="h-4 w-4" />
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  ChevronDownIcon,
  ArrowPathIcon
} from '@heroicons/vue/24/outline'
import { useTenantStore } from '@/stores/tenant'
import { useAuthStore } from '@/stores/auth'
import type { Tenant } from '@/features/tenants/types/tenant'

const { t } = useI18n()

// Click outside directive — uses requestAnimationFrame to skip the click that opened the dropdown
const vClickOutside = {
  mounted: (el: any, binding: any) => {
    // Delay attaching so the opening click doesn't immediately close the dropdown
    requestAnimationFrame(() => {
      el.clickOutsideEvent = (event: Event) => {
        if (!(el === event.target || el.contains(event.target))) {
          binding.value()
        }
      }
      document.addEventListener('click', el.clickOutsideEvent)
    })
  },
  unmounted: (el: any) => {
    if (el.clickOutsideEvent) {
      document.removeEventListener('click', el.clickOutsideEvent)
    }
  }
}

const tenantStore = useTenantStore()
const authStore = useAuthStore()

// State
const showDropdown = ref(false)
const switching = ref(false)

// Computed
// Get organization name from multiple sources with priority fallback
const displayTenantName = computed(() => {
  // Priority 1: Real tenant name from store (not placeholder)
  if (tenantStore.tenantName &&
      tenantStore.tenantName !== 'My Organization' &&
      tenantStore.tenantName !== 'Unknown Tenant') {
    return tenantStore.tenantName
  }

  // Priority 2: Get from EnhancedUser organizationContext (set from login API tenant_name)
  const user = authStore.user as any
  if (user?.organizationContext?.organizationName &&
      user.organizationContext.organizationName !== 'Organization') {
    return user.organizationContext.organizationName
  }

  // Fallback: Show MAAGI as the application name
  return 'MAAGI'
})

const availableToSwitch = computed(() => {
  return tenantStore.availableTenants.filter(
    tenant => tenant.id !== tenantStore.tenantId && tenant.status === 'active'
  )
})

const isAdminUser = computed(() => {
  const user = authStore.user as any
  const uiProfile = user?.ui_profile || user?.uiProfile || ''
  return ['ADMIN_DASHBOARD', 'AGENCY_DASHBOARD'].includes(uiProfile)
})

// Methods
const closeDropdown = () => {
  showDropdown.value = false
}

const handleSwitchTenant = async (tenant: any) => {
  switching.value = true
  try {
    const result = await tenantStore.switchTenant(tenant.id)
    closeDropdown()

    // Determine the target path from the UI profile
    const uiProfile = (result.ui_profile || '').toUpperCase().replace(/-/g, '_')

    // Map ui_profile to the correct landing page after switch
    const profilePaths: Record<string, string> = {
      'OWNER_PORTAL': '/owner/dashboard',
      'RENTER_PORTAL': '/renter/dashboard',
      'VENDOR_PORTAL': '/dashboard',
      'FINANCIAL_DASHBOARD': '/financial/overview',
      'AGENCY_DASHBOARD': '/agency/overview',
      'PROPERTY_DASHBOARD': '/property-manager/overview',
      'ADMIN_DASHBOARD': '/system/overview',
    }
    const targetPath = profilePaths[uiProfile] || '/dashboard'

    // Full page reload to ensure all components refetch with the new tenant JWT.
    // Tenant switching is infrequent enough that a reload is the right trade-off
    // over fragile SPA workarounds.
    window.location.href = targetPath
  } catch (error) {
    console.error('Failed to switch tenant:', error)
    switching.value = false
  }
}

const refreshTenants = async () => {
  await tenantStore.loadTenantContext()
}

// Lifecycle
onMounted(() => {
  tenantStore.loadTenantContext()
})
</script>