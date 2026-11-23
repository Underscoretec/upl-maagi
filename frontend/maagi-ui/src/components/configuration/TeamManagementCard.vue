<template>
  <div class="bg-white shadow rounded-lg">
    <div class="px-6 py-5">
      <!-- Header -->
      <div class="flex items-center justify-between mb-4">
        <div class="flex items-center gap-3">
          <div class="p-2 bg-purple-50 rounded-lg">
            <svg class="w-6 h-6 text-purple-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4.354a4 4 0 110 5.292M15 21H3v-1a6 6 0 0112 0v1zm0 0h6v-1a6 6 0 00-9-5.197M13 7a4 4 0 11-8 0 4 4 0 018 0z" />
            </svg>
          </div>
          <h3 class="text-lg font-semibold text-gray-900">{{ t('configuration.team.title') }}</h3>
        </div>
        <span
          v-if="pendingCount > 0"
          class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-yellow-100 text-yellow-800">
          ⚠️ {{ pendingCount }} {{ t('configuration.team.pending') }}
        </span>
        <span
          v-else
          class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-green-100 text-green-800">
          ✅ {{ t('configuration.team.upToDate') }}
        </span>
      </div>

      <!-- Content -->
      <div class="space-y-3">
        <div class="flex justify-between items-center">
          <span class="text-sm text-gray-600">
            <span v-if="isLoading">{{ t('common.loading') }}</span>
            <span v-else>{{ t('configuration.team.activeMembers', { count: activeCount }) }}</span>
          </span>
        </div>
        <div class="flex justify-between items-center">
          <span class="text-sm text-gray-600">
            <span v-if="isLoading">{{ t('common.loading') }}</span>
            <span v-else>{{ t('configuration.team.pendingInvitations', { count: pendingCount }) }}</span>
          </span>
        </div>

        <div class="pt-3 border-t border-gray-200">
          <p class="text-xs text-gray-500">{{ t('configuration.team.totalUsers', { count: totalCount }) }}</p>
        </div>
      </div>

      <!-- Actions -->
      <div class="mt-5 pt-5 border-t border-gray-200 space-y-2">
        <button
          @click="inviteMembers"
          class="w-full inline-flex justify-center items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md text-white bg-blue-600 hover:bg-blue-700"
        >
          {{ t('configuration.team.inviteMembers') }}
        </button>
        <button
          @click="manageTeam"
          class="w-full text-sm font-medium text-blue-600 hover:text-blue-700 flex items-center justify-center gap-1"
        >
          {{ t('configuration.team.manageTeam') }}
          <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5l7 7-7 7" />
          </svg>
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { userManagementApi } from '@/services/userManagementApi'

const { t } = useI18n()
const router = useRouter()

// State
const isLoading = ref(true)
const users = ref<any[]>([])
const totalCount = ref(0)

// Computed
const activeCount = computed(() => users.value.filter(u => u.status === 'active').length)
const pendingCount = computed(() => users.value.filter(u => u.status === 'pending' || u.status === 'invited').length)

// Fetch users on mount
onMounted(async () => {
  try {
    const response = await userManagementApi.getUsers({}, {}, 1, 100)
    users.value = response.users
    totalCount.value = response.total
  } catch (error) {
    console.error('Failed to load team data:', error)
  } finally {
    isLoading.value = false
  }
})

// Actions
const inviteMembers = () => {
  // Navigate to staff management with invite action
  router.push({ name: 'staff-management', query: { action: 'invite' } })
}

const manageTeam = () => {
  // Navigate to staff management page
  router.push({ name: 'staff-management' })
}
</script>
