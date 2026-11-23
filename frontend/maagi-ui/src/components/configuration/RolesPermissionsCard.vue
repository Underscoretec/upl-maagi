<template>
  <div class="bg-white shadow rounded-lg">
    <div class="px-6 py-5">
      <div class="flex items-center justify-between mb-4">
        <div class="flex items-center gap-3">
          <div class="p-2 bg-green-50 rounded-lg">
            <svg class="w-6 h-6 text-green-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m5.618-4.016A11.955 11.955 0 0112 2.944a11.955 11.955 0 01-8.618 3.04A12.02 12.02 0 003 9c0 5.591 3.824 10.29 9 11.622 5.176-1.332 9-6.03 9-11.622 0-1.042-.133-2.052-.382-3.016z" />
            </svg>
          </div>
          <h3 class="text-lg font-semibold text-gray-900">{{ t('configuration.roles.title') }}</h3>
        </div>
        <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-green-100 text-green-800">
          ✅ {{ t('configuration.roles.rolesCount', { count: totalRoles }) }}
        </span>
      </div>

      <div class="space-y-3">
        <div v-if="isLoading" class="text-sm text-gray-600">{{ t('configuration.roles.loading') }}</div>
        <template v-else>
          <div class="flex justify-between items-center">
            <span class="text-sm text-gray-600">{{ t('configuration.roles.systemRoles', { count: systemRolesCount }) }}</span>
          </div>
          <div class="flex justify-between items-center">
            <span class="text-sm text-gray-600">{{ t('configuration.roles.customRoles', { count: customRolesCount }) }}</span>
          </div>
          <div class="pt-3 border-t border-gray-200">
            <p class="text-xs text-gray-500">{{ t('configuration.roles.totalUsers', { count: totalUserCount }) }}</p>
          </div>
        </template>
      </div>

      <div class="mt-5 pt-5 border-t border-gray-200 space-y-2">
        <button
          @click="createRole"
          class="w-full inline-flex justify-center items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md text-white bg-blue-600 hover:bg-blue-700">
          {{ t('configuration.roles.createCustomRole') }}
        </button>
        <button
          @click="viewRoles"
          class="w-full text-sm font-medium text-blue-600 hover:text-blue-700 flex items-center justify-center gap-1">
          {{ t('configuration.roles.viewAllRoles') }}
          <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5l7 7-7 7" />
          </svg>
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { userManagementApi } from '@/services/userManagementApi'

const { t } = useI18n()
const router = useRouter()

// State
const isLoading = ref(true)
const roles = ref<any[]>([])

// Computed
const systemRolesCount = computed(() => roles.value.filter(r => r.isSystemRole).length)
const customRolesCount = computed(() => roles.value.filter(r => !r.isSystemRole).length)
const totalRoles = computed(() => roles.value.length)
const totalUserCount = computed(() => roles.value.reduce((sum, r) => sum + (r.userCount || 0), 0))

// Fetch roles on mount
onMounted(async () => {
  try {
    roles.value = await userManagementApi.getRoles()
  } catch (error) {
    console.error('Failed to load roles:', error)
  } finally {
    isLoading.value = false
  }
})

// Actions
const createRole = () => {
  router.push({ name: 'roles-create' })
}

const viewRoles = () => {
  router.push({ name: 'roles-list' })
}
</script>
