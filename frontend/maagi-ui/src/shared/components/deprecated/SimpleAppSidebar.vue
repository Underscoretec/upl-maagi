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
          :class="$route.name === 'dashboard' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900'"
        >
          <HomeIcon class="mr-3 h-5 w-5 flex-shrink-0" />
          Dashboard
        </router-link>

        <!-- Properties -->
        <div class="space-y-1">
          <button
            type="button"
            class="w-full group flex items-center px-2 py-2 text-sm font-medium rounded-md text-gray-600 hover:bg-gray-50 hover:text-gray-900"
            @click="togglePropertiesMenu"
          >
            <BuildingOfficeIcon class="mr-3 h-5 w-5 flex-shrink-0" />
            <span class="flex-1 text-left">Properties</span>
            <ChevronRightIcon
              class="h-5 w-5 transform transition-transform duration-200"
              :class="{ 'rotate-90': propertiesMenuOpen }"
            />
          </button>
          
          <div v-show="propertiesMenuOpen" class="space-y-1 pl-8">
            <router-link
              :to="{ name: 'properties-list' }"
              class="group flex items-center px-2 py-2 text-sm font-medium rounded-md"
              :class="$route.name === 'properties-list' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900'"
            >
              <ListBulletIcon class="mr-3 h-4 w-4 flex-shrink-0" />
              View All
            </router-link>
            
            <router-link
              :to="{ name: 'properties-create' }"
              class="group flex items-center px-2 py-2 text-sm font-medium rounded-md"
              :class="$route.name === 'properties-create' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900'"
            >
              <PlusIcon class="mr-3 h-4 w-4 flex-shrink-0" />
              Add Property
            </router-link>
            
            <router-link
              :to="{ name: 'properties-search' }"
              class="group flex items-center px-2 py-2 text-sm font-medium rounded-md"
              :class="$route.name === 'properties-search' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900'"
            >
              <MagnifyingGlassIcon class="mr-3 h-4 w-4 flex-shrink-0" />
              Search Properties
            </router-link>
          </div>
        </div>

        <!-- Users (if has permission) -->
        <router-link
          v-if="canAccessUsers"
          :to="{ name: 'users-list' }"
          class="group flex items-center px-2 py-2 text-sm font-medium rounded-md"
          :class="$route.name === 'users-list' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900'"
        >
          <UsersIcon class="mr-3 h-5 w-5 flex-shrink-0" />
          Users
        </router-link>

        <!-- Reports -->
        <router-link
          :to="{ name: 'reports' }"
          class="group flex items-center px-2 py-2 text-sm font-medium rounded-md"
          :class="$route.name === 'reports' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900'"
        >
          <ChartBarIcon class="mr-3 h-5 w-5 flex-shrink-0" />
          Reports
        </router-link>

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
import { ref, computed, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  HomeIcon,
  BuildingOfficeIcon,
  UsersIcon,
  ChartBarIcon,
  Cog6ToothIcon,
  ChevronRightIcon,
  ListBulletIcon,
  PlusIcon,
  MagnifyingGlassIcon
} from '@heroicons/vue/24/outline'
import { useAuthStore } from '@/stores/auth'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()

const propertiesMenuOpen = ref(false)

// Auto-expand Properties menu if on a properties page
const currentRouteName = computed(() => route.name as string)
const isPropertiesSection = computed(() => 
  currentRouteName.value?.startsWith('properties-') || false
)

// Watch for route changes to manage menu state
watch(isPropertiesSection, (isInPropertiesSection) => {
  if (isInPropertiesSection) {
    propertiesMenuOpen.value = true
  }
}, { immediate: true })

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
  authStore.hasPermission('users', 'read')
)

function togglePropertiesMenu() {
  propertiesMenuOpen.value = !propertiesMenuOpen.value
}

async function handleLogout() {
  await authStore.logout()
  router.push({ name: 'login' })
}
</script>