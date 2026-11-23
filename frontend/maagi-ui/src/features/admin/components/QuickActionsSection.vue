<template>
  <div class="bg-gradient-to-br from-primary-50 to-primary-100 rounded-lg p-4 border border-primary-200">
    <!-- Header -->
    <div class="flex items-center mb-3">
      <BoltIcon class="h-5 w-5 text-primary-600 mr-2" />
      <h3 class="text-sm font-semibold text-primary-900">
        {{ $t('admin.quickActions.title') }}
      </h3>
    </div>

    <!-- Quick Action Buttons Grid -->
    <div class="space-y-2">
      <!-- Manage Tenants -->
      <button
        @click="navigateTo('tenant-operations-center')"
        class="w-full flex items-center justify-between px-3 py-2.5 bg-white hover:bg-primary-50 rounded-lg transition-all duration-200 group border border-transparent hover:border-primary-300 shadow-sm hover:shadow"
      >
        <div class="flex items-center">
          <div class="flex-shrink-0 w-8 h-8 bg-primary-100 rounded-lg flex items-center justify-center group-hover:bg-primary-200 transition-colors">
            <BuildingOffice2Icon class="h-4 w-4 text-primary-600" />
          </div>
          <div class="ml-3 text-left">
            <p class="text-sm font-medium text-gray-900">
              {{ $t('admin.quickActions.manageTenants') }}
            </p>
            <p class="text-xs text-gray-500">
              {{ $t('admin.quickActions.manageTenantsDesc') }}
            </p>
          </div>
        </div>
        <ChevronRightIcon class="h-4 w-4 text-gray-400 group-hover:text-primary-600 transition-colors" />
      </button>

      <!-- Manage Users -->
      <button
        @click="navigateTo('system-users')"
        class="w-full flex items-center justify-between px-3 py-2.5 bg-white hover:bg-primary-50 rounded-lg transition-all duration-200 group border border-transparent hover:border-primary-300 shadow-sm hover:shadow"
      >
        <div class="flex items-center">
          <div class="flex-shrink-0 w-8 h-8 bg-purple-100 rounded-lg flex items-center justify-center group-hover:bg-purple-200 transition-colors">
            <UsersIcon class="h-4 w-4 text-purple-600" />
          </div>
          <div class="ml-3 text-left">
            <p class="text-sm font-medium text-gray-900">
              {{ $t('admin.quickActions.manageUsers') }}
            </p>
            <p class="text-xs text-gray-500">
              {{ $t('admin.quickActions.manageUsersDesc') }}
            </p>
          </div>
        </div>
        <ChevronRightIcon class="h-4 w-4 text-gray-400 group-hover:text-purple-600 transition-colors" />
      </button>

      <!-- Health Check -->
      <button
        @click="navigateTo('tenant-health-monitoring')"
        class="w-full flex items-center justify-between px-3 py-2.5 bg-white hover:bg-primary-50 rounded-lg transition-all duration-200 group border border-transparent hover:border-primary-300 shadow-sm hover:shadow"
      >
        <div class="flex items-center">
          <div class="flex-shrink-0 w-8 h-8 bg-green-100 rounded-lg flex items-center justify-center group-hover:bg-green-200 transition-colors">
            <HeartIcon class="h-4 w-4 text-green-600" />
          </div>
          <div class="ml-3 text-left">
            <p class="text-sm font-medium text-gray-900">
              {{ $t('admin.quickActions.healthCheck') }}
            </p>
            <p class="text-xs text-gray-500">
              {{ $t('admin.quickActions.healthCheckDesc') }}
            </p>
          </div>
        </div>
        <ChevronRightIcon class="h-4 w-4 text-gray-400 group-hover:text-green-600 transition-colors" />
      </button>

      <!-- System Status -->
      <button
        @click="navigateTo('system-overview')"
        class="w-full flex items-center justify-between px-3 py-2.5 bg-white hover:bg-primary-50 rounded-lg transition-all duration-200 group border border-transparent hover:border-primary-300 shadow-sm hover:shadow"
      >
        <div class="flex items-center">
          <div class="flex-shrink-0 w-8 h-8 bg-blue-100 rounded-lg flex items-center justify-center group-hover:bg-blue-200 transition-colors">
            <ServerIcon class="h-4 w-4 text-blue-600" />
          </div>
          <div class="ml-3 text-left">
            <p class="text-sm font-medium text-gray-900">
              {{ $t('admin.quickActions.systemStatus') }}
            </p>
            <p class="text-xs text-gray-500">
              {{ $t('admin.quickActions.systemStatusDesc') }}
            </p>
          </div>
        </div>
        <ChevronRightIcon class="h-4 w-4 text-gray-400 group-hover:text-blue-600 transition-colors" />
      </button>

      <!-- Maintenance Mode -->
      <button
        @click="navigateTo('platform-config')"
        class="w-full flex items-center justify-between px-3 py-2.5 bg-white hover:bg-primary-50 rounded-lg transition-all duration-200 group border border-transparent hover:border-primary-300 shadow-sm hover:shadow"
      >
        <div class="flex items-center">
          <div class="flex-shrink-0 w-8 h-8 bg-orange-100 rounded-lg flex items-center justify-center group-hover:bg-orange-200 transition-colors">
            <WrenchScrewdriverIcon class="h-4 w-4 text-orange-600" />
          </div>
          <div class="ml-3 text-left">
            <p class="text-sm font-medium text-gray-900">
              {{ $t('admin.quickActions.maintenance') }}
            </p>
            <p class="text-xs text-gray-500">
              {{ $t('admin.quickActions.maintenanceDesc') }}
            </p>
          </div>
        </div>
        <ChevronRightIcon class="h-4 w-4 text-gray-400 group-hover:text-orange-600 transition-colors" />
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useRouter } from 'vue-router'
import {
  BoltIcon,
  BuildingOffice2Icon,
  UsersIcon,
  HeartIcon,
  ServerIcon,
  WrenchScrewdriverIcon,
  ChevronRightIcon
} from '@heroicons/vue/24/outline'

const router = useRouter()

const navigateTo = (routeName: string) => {
  router.push({ name: routeName })
}
</script>
