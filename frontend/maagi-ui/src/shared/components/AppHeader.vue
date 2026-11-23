<template>
  <div class="bg-white shadow">
    <div class="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
      <div class="flex h-16 justify-between">
        <div class="flex items-center">
          <!-- Page title -->
          <h1 class="text-lg font-semibold text-gray-900">
            {{ pageTitle }}
          </h1>
        </div>

        <div class="flex items-center space-x-4">
          <!-- Language Switcher -->
          <LanguageSwitcher />

          <!-- Notifications -->
          <div class="relative">
            <button
              type="button"
              @click="goToNotifications"
              class="rounded-full bg-white p-1 text-gray-400 hover:text-gray-500 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2"
            >
              <BellIcon class="h-6 w-6" />
              <!-- Notification Badge -->
              <span
                v-if="unreadCount > 0"
                class="absolute -top-1 -right-1 flex h-5 w-5 items-center justify-center rounded-full bg-red-500 text-xs font-bold text-white"
              >
                {{ unreadCount > 9 ? '9+' : unreadCount }}
              </span>
            </button>
          </div>

          <!-- Tenant Switcher -->
          <TenantSwitcher />

          <!-- Profile dropdown -->
          <div class="relative">
            <button
              type="button"
              class="flex rounded-full bg-white text-sm focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2"
              id="user-menu-button"
              aria-expanded="false"
              aria-haspopup="true"
              @click="toggleUserMenu"
            >
              <span class="sr-only">Open user menu</span>
              <img
                class="h-8 w-8 rounded-full"
                :src="userAvatar"
                :alt="userFullName"
              />
            </button>

            <Transition
              enter-active-class="transition ease-out duration-100"
              enter-from-class="transform opacity-0 scale-95"
              enter-to-class="transform opacity-100 scale-100"
              leave-active-class="transition ease-in duration-75"
              leave-from-class="transform opacity-100 scale-100"
              leave-to-class="transform opacity-0 scale-95"
            >
              <div
                v-show="userMenuOpen"
                class="absolute right-0 z-10 mt-2 w-48 origin-top-right rounded-md bg-white py-1 shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none"
                role="menu"
                aria-orientation="vertical"
                aria-labelledby="user-menu-button"
                tabindex="-1"
              >
                <div class="px-4 py-2 border-b border-gray-100">
                  <p class="text-sm font-medium text-gray-900">{{ userFullName }}</p>
                  <p class="text-sm text-gray-500">{{ authStore.user?.email }}</p>
                </div>

                <router-link
                  :to="{ name: 'profile' }"
                  class="block px-4 py-2 text-sm text-gray-700 hover:bg-gray-100"
                  role="menuitem"
                  @click="userMenuOpen = false"
                >
                  {{ $t('user.profile') }}
                </router-link>

                <router-link
                  :to="{ name: 'settings' }"
                  class="block px-4 py-2 text-sm text-gray-700 hover:bg-gray-100"
                  role="menuitem"
                  @click="userMenuOpen = false"
                >
                  {{ $t('navigation.settings') }}
                </router-link>

                <button
                  type="button"
                  class="block w-full text-left px-4 py-2 text-sm text-gray-700 hover:bg-gray-100"
                  role="menuitem"
                  @click="logout"
                >
                  {{ $t('auth.logout') }}
                </button>
              </div>
            </Transition>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { BellIcon } from '@heroicons/vue/24/outline'
import { useAuthStore } from '@/stores/auth'
import { useBulkImportRealtime } from '@/composables/useBulkImportRealtime'
import LanguageSwitcher from './LanguageSwitcher.vue'
import TenantSwitcher from '@/features/tenants/components/TenantSwitcher.vue'

const route = useRoute()
const router = useRouter()
const { t } = useI18n()
const authStore = useAuthStore()
const { jobStatuses } = useBulkImportRealtime()

const userMenuOpen = ref(false)

// Computed property for active import jobs count
const unreadCount = computed(() => {
  // Count jobs that are pending or processing
  let count = 0
  jobStatuses.value.forEach((status) => {
    if (status.new_status === 'pending' || status.new_status === 'processing') {
      count++
    }
  })
  return count
})

const pageTitle = computed(() => {
  // Generate page title based on route
  const routeName = route.name?.toString() || ''
  
  if (routeName === 'dashboard') {
    return t('navigation.dashboard')
  } else if (routeName.startsWith('properties')) {
    return t('navigation.properties')
  } else if (routeName.startsWith('users')) {
    return t('navigation.users')
  } else if (routeName === 'reports') {
    return t('navigation.reports')
  } else if (routeName === 'settings') {
    return t('navigation.settings')
  }
  
  return 'MAAGI'
})

const userFullName = computed(() => {
  const user = authStore.user
  if (user && user.firstName && user.lastName) {
    return `${user.firstName} ${user.lastName}`
  }
  return 'User'
})

const userAvatar = computed(() => {
  // Generate avatar URL based on user initials or use default
  const user = authStore.user
  if (user && user.firstName && user.lastName) {
    const initials = `${user.firstName[0]}${user.lastName[0]}`
    return `https://ui-avatars.com/api/?name=${initials}&background=3b82f6&color=fff`
  }
  return 'https://ui-avatars.com/api/?name=U&background=3b82f6&color=fff'
})

const toggleUserMenu = () => {
  userMenuOpen.value = !userMenuOpen.value
}

const logout = async () => {
  userMenuOpen.value = false
  await authStore.logout()
  router.push('/login')
}

const goToNotifications = () => {
  router.push('/notifications')
}

// Close dropdown when clicking outside
const handleClickOutside = (event: Event) => {
  const target = event.target as HTMLElement
  if (!target.closest('#user-menu-button')) {
    userMenuOpen.value = false
  }
}

onMounted(() => {
  document.addEventListener('click', handleClickOutside)
})

onUnmounted(() => {
  document.removeEventListener('click', handleClickOutside)
})
</script>