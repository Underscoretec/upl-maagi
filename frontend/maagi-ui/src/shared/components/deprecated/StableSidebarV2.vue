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
          :class="isActiveRoute('dashboard') ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900'"
        >
          <HomeIcon class="mr-3 h-5 w-5 flex-shrink-0" />
          Dashboard
        </router-link>

        <!-- Properties Section -->
        <div class="space-y-1">
          <div class="text-xs font-semibold text-gray-400 uppercase tracking-wider px-2 py-1">
            Properties
          </div>
          
          <router-link
            :to="{ name: 'properties-list' }"
            class="group flex items-center px-2 py-2 text-sm font-medium rounded-md ml-2"
            :class="isActiveRoute('properties-list') ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900'"
          >
            <ListBulletIcon class="mr-3 h-4 w-4 flex-shrink-0" />
            View All
          </router-link>
          
          <router-link
            :to="{ name: 'properties-create' }"
            class="group flex items-center px-2 py-2 text-sm font-medium rounded-md ml-2"
            :class="isActiveRoute('properties-create') ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900'"
          >
            <PlusIcon class="mr-3 h-4 w-4 flex-shrink-0" />
            Add Property
          </router-link>
          
          <router-link
            :to="{ name: 'properties-search' }"
            class="group flex items-center px-2 py-2 text-sm font-medium rounded-md ml-2"
            :class="isActiveRoute('properties-search') ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900'"
          >
            <MagnifyingGlassIcon class="mr-3 h-4 w-4 flex-shrink-0" />
            Search Properties
          </router-link>
        </div>

        <!-- Users (if has permission) -->
        <router-link
          v-if="canAccessUsers"
          :to="{ name: 'users-list' }"
          class="group flex items-center px-2 py-2 text-sm font-medium rounded-md"
          :class="isActiveRoute('users-list') ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900'"
        >
          <UsersIcon class="mr-3 h-5 w-5 flex-shrink-0" />
          Users
        </router-link>

        <!-- Reports -->
        <router-link
          :to="{ name: 'reports' }"
          class="group flex items-center px-2 py-2 text-sm font-medium rounded-md"
          :class="isActiveRoute('reports') ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900'"
        >
          <ChartBarIcon class="mr-3 h-5 w-5 flex-shrink-0" />
          Reports
        </router-link>

        <!-- Settings -->
        <router-link
          :to="{ name: 'settings' }"
          class="group flex items-center px-2 py-2 text-sm font-medium rounded-md"
          :class="isActiveRoute('settings') ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900'"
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
  MagnifyingGlassIcon
} from '@heroicons/vue/24/outline'
import { useAuthStore } from '@/stores/auth'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()

// Stable route checking function with reactive dependency
const isActiveRoute = (routeName: string): boolean => {
  // Force reactivity by accessing route.name directly in template
  return route?.name === routeName
}

const userFullName = computed(() => {
  if (authStore.user?.firstName && authStore.user?.lastName) {
    return `${authStore.user.firstName} ${authStore.user.lastName}`
  }
  return 'User'
})

const userInitials = computed(() => {
  if (authStore.user?.firstName && authStore.user?.lastName) {
    return `${authStore.user.firstName[0]}${authStore.user.lastName[0]}`.toUpperCase()
  }
  return 'U'
})

const canAccessUsers = computed(() => {
  return authStore.hasPermission?.('users', 'read') || false
})

async function handleLogout() {
  try {
    await authStore.logout()
    router.push({ name: 'login' })
  } catch (error) {
    console.error('Logout failed:', error)
  }
}
</script>