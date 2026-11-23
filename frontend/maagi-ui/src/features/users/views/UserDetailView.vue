<template>
  <div class="p-6">
    <!-- Header -->
    <div class="mb-8">
      <div class="flex items-center justify-between">
        <div class="flex items-center space-x-4">
          <button
            @click="$router.go(-1)"
            class="p-2 text-gray-400 hover:text-gray-600 rounded-md hover:bg-gray-100"
          >
            <ArrowLeftIcon class="h-5 w-5" />
          </button>
          <div>
            <h1 class="text-2xl font-bold text-gray-900">{{ $t('users.detail.title') }}</h1>
            <p class="mt-1 text-sm text-gray-500">
              {{ $t('users.detail.subtitle') }}
            </p>
          </div>
        </div>
        <div v-if="user" class="flex items-center space-x-3">
          <router-link
            :to="{ name: 'users-edit', params: { id: user.id } }"
            class="inline-flex items-center px-4 py-2 border border-gray-300 rounded-md shadow-sm text-sm font-medium text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
          >
            <PencilIcon class="h-4 w-4 mr-2" />
            {{ $t('users.detail.editUser') }}
          </router-link>
        </div>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="loading" class="flex items-center justify-center py-12">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600"></div>
    </div>

    <!-- User Details -->
    <div v-else-if="user" class="space-y-8">
      <!-- User Overview -->
      <div class="bg-white rounded-lg shadow p-6">
        <div class="flex items-start space-x-6">
          <div class="h-24 w-24 flex-shrink-0">
            <div class="h-24 w-24 rounded-full bg-primary-600 flex items-center justify-center text-white text-2xl font-bold">
              {{ user.initials }}
            </div>
          </div>
          <div class="flex-1">
            <div class="flex items-center space-x-4">
              <h2 class="text-2xl font-bold text-gray-900">{{ user.fullName }}</h2>
              <span
                class="inline-flex px-3 py-1 text-sm font-semibold rounded-full"
                :class="getStatusClass(user.status)"
              >
                {{ statusLabel(user.status) }}
              </span>
              <span
                v-if="user.isOnline"
                class="inline-flex items-center px-2 py-1 text-xs font-medium rounded-full bg-green-100 text-green-800"
              >
                <div class="w-2 h-2 bg-green-400 rounded-full mr-1"></div>
                {{ $t('users.common.online') }}
              </span>
            </div>
            <p class="text-gray-600 mt-1">{{ user.email }}</p>
            <div class="flex items-center space-x-4 mt-3">
              <span class="inline-flex px-2 py-1 text-xs font-semibold rounded-full bg-blue-100 text-blue-800">
                {{ userTypeLabel(user.userType) }}
              </span>
              <div v-if="user.phone" class="text-sm text-gray-500">
                {{ user.phone }}
              </div>
            </div>
            <div v-if="user.profile?.bio" class="mt-4">
              <p class="text-gray-700">{{ user.profile.bio }}</p>
            </div>
          </div>
        </div>
      </div>

      <!-- Quick Stats -->
      <div class="grid grid-cols-1 md:grid-cols-4 gap-6">
        <div class="bg-white rounded-lg shadow p-6 text-center">
          <div class="text-3xl font-bold text-primary-600">{{ user.loginCount || 0 }}</div>
          <div class="text-sm text-gray-500 mt-1">{{ $t('users.stats.totalLogins') }}</div>
        </div>
        <div class="bg-white rounded-lg shadow p-6 text-center">
          <div class="text-3xl font-bold text-gray-900">
            {{ user.roles?.length || 0 }}
          </div>
          <div class="text-sm text-gray-500 mt-1">{{ $t('users.stats.assignedRoles') }}</div>
        </div>
        <div class="bg-white rounded-lg shadow p-6 text-center">
          <div class="text-3xl font-bold text-gray-900">
            {{ formatDate(user.lastLoginAt) }}
          </div>
          <div class="text-sm text-gray-500 mt-1">{{ $t('users.stats.lastLogin') }}</div>
        </div>
        <div class="bg-white rounded-lg shadow p-6 text-center">
          <div class="text-3xl font-bold text-gray-900">
            {{ formatDate(user.createdAt) }}
          </div>
          <div class="text-sm text-gray-500 mt-1">{{ $t('users.stats.memberSince') }}</div>
        </div>
      </div>

      <!-- Roles & Permissions -->
      <div class="bg-white rounded-lg shadow p-6">
        <h3 class="text-lg font-medium text-gray-900 mb-6">{{ $t('users.detail.rolesPermissions') }}</h3>
        <div class="space-y-6">
          <div v-if="user.roles && user.roles.length > 0">
            <h4 class="text-sm font-medium text-gray-700 mb-3">{{ $t('users.detail.assignedRolesLabel') }}</h4>
            <div class="flex flex-wrap gap-2">
              <span
                v-for="role in user.roles"
                :key="role.id"
                class="inline-flex items-center px-3 py-1 text-sm font-medium rounded-md"
                :style="{ backgroundColor: (role.color || '#6366f1') + '20', color: role.color || '#6366f1' }"
              >
                {{ role.name }}
              </span>
            </div>
          </div>

          <div v-if="user.permissions && Object.keys(user.permissions).length > 0">
            <h4 class="text-sm font-medium text-gray-700 mb-3">{{ $t('users.detail.effectivePermissions') }}</h4>
            <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
              <div
                v-for="(actions, resource) in user.permissions"
                :key="resource"
                class="border border-gray-200 rounded-lg p-3"
              >
                <div class="font-medium text-gray-900 capitalize mb-2">{{ resource }}</div>
                <div class="flex flex-wrap gap-1">
                  <span
                    v-for="action in actions"
                    :key="action"
                    class="inline-flex px-2 py-1 text-xs font-medium rounded bg-gray-100 text-gray-700"
                  >
                    {{ action }}
                  </span>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Profile Information -->
      <div v-if="user.profile" class="bg-white rounded-lg shadow p-6">
        <h3 class="text-lg font-medium text-gray-900 mb-6">{{ $t('users.profileInformation') }}</h3>
        <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
          <div v-if="user.profile?.website">
            <div class="text-sm font-medium text-gray-700">{{ $t('users.detail.website') }}</div>
            <a
              :href="user.profile.website"
              target="_blank"
              rel="noopener noreferrer"
              class="text-primary-600 hover:text-primary-700"
            >
              {{ user.profile.website }}
            </a>
          </div>

          <div v-if="user.profile?.socialLinks?.linkedin">
            <div class="text-sm font-medium text-gray-700">{{ $t('users.detail.linkedin') }}</div>
            <a
              :href="user.profile.socialLinks.linkedin"
              target="_blank"
              rel="noopener noreferrer"
              class="text-primary-600 hover:text-primary-700"
            >
              {{ $t('users.detail.viewProfile') }}
            </a>
          </div>
        </div>

        <!-- Address -->
        <div v-if="hasAddress" class="mt-6">
          <div class="text-sm font-medium text-gray-700 mb-2">{{ $t('users.detail.address') }}</div>
          <div class="text-gray-900">
            <div v-if="user.profile?.address?.street">{{ user.profile.address.street }}</div>
            <div>
              <span v-if="user.profile?.address?.city">{{ user.profile.address.city }}</span>
              <span v-if="user.profile?.address?.state">, {{ user.profile.address.state }}</span>
              <span v-if="user.profile?.address?.postalCode"> {{ user.profile.address.postalCode }}</span>
            </div>
            <div v-if="user.profile?.address?.country">{{ user.profile.address.country }}</div>
          </div>
        </div>
      </div>

      <!-- Security Settings -->
      <div v-if="user.security" class="bg-white rounded-lg shadow p-6">
        <h3 class="text-lg font-medium text-gray-900 mb-6">{{ $t('users.detail.securitySettings') }}</h3>
        <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
          <div>
            <div class="text-sm font-medium text-gray-700">{{ $t('users.detail.twoFactor') }}</div>
            <div class="mt-1">
              <span
                class="inline-flex px-2 py-1 text-xs font-medium rounded-full"
                :class="user.security.twoFactorEnabled ? 'bg-green-100 text-green-800' : 'bg-red-100 text-red-800'"
              >
                {{ user.security.twoFactorEnabled ? $t('users.common.enabled') : $t('users.common.disabled') }}
              </span>
            </div>
          </div>

          <div v-if="user.security.lastPasswordChange">
            <div class="text-sm font-medium text-gray-700">{{ $t('users.detail.lastPasswordChange') }}</div>
            <div class="text-gray-900">{{ formatDate(user.security.lastPasswordChange) }}</div>
          </div>

          <div v-if="user.security.sessionTimeoutMinutes">
            <div class="text-sm font-medium text-gray-700">{{ $t('users.detail.sessionTimeout') }}</div>
            <div class="text-gray-900">{{ $t('users.detail.minutesSuffix', { count: user.security.sessionTimeoutMinutes }) }}</div>
          </div>

          <div v-if="user.security.maxLoginAttempts">
            <div class="text-sm font-medium text-gray-700">{{ $t('users.detail.maxLoginAttempts') }}</div>
            <div class="text-gray-900">{{ user.security.maxLoginAttempts }}</div>
          </div>
        </div>
      </div>

      <!-- Notification Settings -->
      <div v-if="user.notifications" class="bg-white rounded-lg shadow p-6">
        <h3 class="text-lg font-medium text-gray-900 mb-6">{{ $t('users.notificationPreferences') }}</h3>
        <div class="space-y-4">
          <div class="flex items-center justify-between">
            <div>
              <div class="text-sm font-medium text-gray-900">{{ $t('users.notifications.email') }}</div>
              <div class="text-sm text-gray-500">{{ $t('users.emailNotificationDesc') }}</div>
            </div>
            <span
              class="inline-flex px-2 py-1 text-xs font-medium rounded-full"
              :class="user.notifications.email ? 'bg-green-100 text-green-800' : 'bg-gray-100 text-gray-800'"
            >
              {{ user.notifications.email ? $t('users.common.enabled') : $t('users.common.disabled') }}
            </span>
          </div>

          <div class="flex items-center justify-between">
            <div>
              <div class="text-sm font-medium text-gray-900">{{ $t('users.notifications.sms') }}</div>
              <div class="text-sm text-gray-500">{{ $t('users.smsNotificationDesc') }}</div>
            </div>
            <span
              class="inline-flex px-2 py-1 text-xs font-medium rounded-full"
              :class="user.notifications.sms ? 'bg-green-100 text-green-800' : 'bg-gray-100 text-gray-800'"
            >
              {{ user.notifications.sms ? $t('users.common.enabled') : $t('users.common.disabled') }}
            </span>
          </div>

          <div class="flex items-center justify-between">
            <div>
              <div class="text-sm font-medium text-gray-900">{{ $t('users.notifications.push') }}</div>
              <div class="text-sm text-gray-500">{{ $t('users.pushNotificationDesc') }}</div>
            </div>
            <span
              class="inline-flex px-2 py-1 text-xs font-medium rounded-full"
              :class="user.notifications.push ? 'bg-green-100 text-green-800' : 'bg-gray-100 text-gray-800'"
            >
              {{ user.notifications.push ? $t('users.common.enabled') : $t('users.common.disabled') }}
            </span>
          </div>

          <div class="flex items-center justify-between">
            <div>
              <div class="text-sm font-medium text-gray-900">{{ $t('users.notifications.security') }}</div>
              <div class="text-sm text-gray-500">{{ $t('users.securityNotificationDesc') }}</div>
            </div>
            <span
              class="inline-flex px-2 py-1 text-xs font-medium rounded-full"
              :class="user.notifications.security ? 'bg-green-100 text-green-800' : 'bg-gray-100 text-gray-800'"
            >
              {{ user.notifications.security ? $t('users.common.enabled') : $t('users.common.disabled') }}
            </span>
          </div>
        </div>
      </div>

      <!-- Recent Activity -->
      <div class="bg-white rounded-lg shadow p-6">
        <div class="flex items-center justify-between mb-6">
          <h3 class="text-lg font-medium text-gray-900">{{ $t('users.detail.recentActivity') }}</h3>
          <button
            @click="loadLoginHistory"
            :disabled="loadingHistory"
            class="text-sm text-primary-600 hover:text-primary-700"
          >
            {{ loadingHistory ? $t('users.common.loading') : $t('users.common.viewAll') }}
          </button>
        </div>
        
        <div v-if="loadingHistory" class="text-center py-4">
          <div class="animate-spin rounded-full h-6 w-6 border-b-2 border-primary-600 mx-auto"></div>
        </div>
        
        <div v-else-if="loginHistory.length > 0" class="space-y-4">
          <div
            v-for="entry in loginHistory.slice(0, 5)"
            :key="entry.id"
            class="flex items-center space-x-4 p-3 border border-gray-200 rounded-lg"
          >
            <div
              class="w-2 h-2 rounded-full"
              :class="entry.success ? 'bg-green-400' : 'bg-red-400'"
            ></div>
            <div class="flex-1">
              <div class="text-sm font-medium text-gray-900">
                {{ entry.success ? $t('users.detail.successfulLogin') : $t('users.detail.failedLogin') }}
              </div>
              <div class="text-sm text-gray-500">
                {{ $t('users.detail.loginFrom', { time: formatDateTime(entry.timestamp), location: entry.location || entry.ipAddress }) }}
              </div>
            </div>
          </div>
        </div>
        
        <div v-else class="text-center py-4 text-gray-500">
          {{ $t('users.detail.noActivity') }}
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ArrowLeftIcon, PencilIcon } from '@heroicons/vue/24/outline'
import { formatTimestamp, formatDateTime as _formatDateTime } from '@/utils/date'
import { UserService } from '@/services/userService'
import type { ExtendedUser, LoginHistoryEntry } from '@/types/user'

const router = useRouter()
const route = useRoute()
const { t, te } = useI18n()

// Localize enum-like values with a graceful fallback to the raw value
const statusLabel = (s?: string) => (s && te('users.status.' + s) ? t('users.status.' + s) : s || '')
const userTypeLabel = (ty?: string) => (ty && te('users.userTypes.' + ty) ? t('users.userTypes.' + ty) : ty || '')

// Data
const user = ref<ExtendedUser | null>(null)
const loading = ref(true)
const loginHistory = ref<LoginHistoryEntry[]>([])
const loadingHistory = ref(false)

// Computed
const hasAddress = computed(() => {
  if (!user.value?.profile?.address) return false
  const address = user.value.profile.address
  return address.street || address.city || address.state || address.postalCode || address.country
})

// Methods
const loadUser = async () => {
  const userId = route.params.id as string
  if (!userId) {
    router.push({ name: 'users-list' })
    return
  }

  try {
    user.value = await UserService.getUserById(userId)
  } catch (error) {
    console.error('Failed to load user:', error)
    router.push({ name: 'users-list' })
  } finally {
    loading.value = false
  }
}

const loadLoginHistory = async () => {
  if (!user.value) return
  
  loadingHistory.value = true
  try {
    loginHistory.value = await UserService.getUserLoginHistory(user.value.id)
  } catch (error) {
    console.error('Failed to load login history:', error)
  } finally {
    loadingHistory.value = false
  }
}

const getStatusClass = (status: string) => {
  const classes = {
    active: 'bg-green-100 text-green-800',
    inactive: 'bg-gray-100 text-gray-800',
    pending: 'bg-yellow-100 text-yellow-800',
    suspended: 'bg-red-100 text-red-800',
    invited: 'bg-blue-100 text-blue-800'
  }
  return classes[status as keyof typeof classes] || 'bg-gray-100 text-gray-800'
}

const formatDate = (dateString?: string) => {
  if (!dateString) return t('users.common.never')
  return formatTimestamp(dateString)
}

const formatDateTime = (dateString: string) => _formatDateTime(dateString)

// Lifecycle
onMounted(() => {
  loadUser()
})
</script>