<template>
  <div class="invitation-list">
    <!-- Header with Filters -->
    <div class="mb-6 flex items-center justify-between gap-4">
      <h3 class="text-lg font-semibold text-gray-900">
        {{ $t('team.invitations.list.title') }}
      </h3>

      <!-- Filter Buttons -->
      <div class="flex items-center gap-2">
        <button
          v-for="status in filterOptions"
          :key="status"
          @click="selectedFilter = status"
          class="px-4 py-2 rounded-lg text-sm font-medium transition-colors"
          :class="{
            'bg-blue-600 text-white': selectedFilter === status,
            'bg-gray-100 text-gray-700 hover:bg-gray-200': selectedFilter !== status
          }"
        >
          {{ $t(`team.invitations.list.filters.${status}`) }}
        </button>
      </div>
    </div>

    <!-- Search -->
    <div class="mb-4">
      <input
        v-model="searchQuery"
        type="text"
        :placeholder="$t('team.invitations.list.filters.search')"
        class="w-full px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
      />
    </div>

    <!-- Loading State -->
    <div v-if="isLoading" class="text-center py-12">
      <svg
        class="animate-spin h-8 w-8 mx-auto text-blue-600"
        xmlns="http://www.w3.org/2000/svg"
        fill="none"
        viewBox="0 0 24 24"
      >
        <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
        <path
          class="opacity-75"
          fill="currentColor"
          d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
        ></path>
      </svg>
      <p class="mt-2 text-sm text-gray-600">{{ $t('common.loading') }}</p>
    </div>

    <!-- Empty State -->
    <div v-else-if="filteredInvitations.length === 0" class="text-center py-12">
      <svg
        class="mx-auto h-12 w-12 text-gray-400"
        fill="none"
        viewBox="0 0 24 24"
        stroke="currentColor"
      >
        <path
          stroke-linecap="round"
          stroke-linejoin="round"
          stroke-width="2"
          d="M20 13V6a2 2 0 00-2-2H6a2 2 0 00-2 2v7m16 0v5a2 2 0 01-2 2H6a2 2 0 01-2-2v-5m16 0h-2.586a1 1 0 00-.707.293l-2.414 2.414a1 1 0 01-.707.293h-3.172a1 1 0 01-.707-.293l-2.414-2.414A1 1 0 006.586 13H4"
        />
      </svg>
      <h3 class="mt-2 text-sm font-medium text-gray-900">{{ $t('team.invitations.list.empty') }}</h3>
      <p class="mt-1 text-sm text-gray-500">{{ $t('team.invitations.list.emptyDescription') }}</p>
    </div>

    <!-- Invitations Table -->
    <div v-else class="overflow-hidden border border-gray-200 rounded-lg">
      <table class="min-w-full divide-y divide-gray-200">
        <thead class="bg-gray-50">
          <tr>
            <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
              {{ $t('team.invitations.list.table.email') }}
            </th>
            <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
              {{ $t('team.invitations.list.table.role') }}
            </th>
            <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
              {{ $t('team.invitations.list.table.status') }}
            </th>
            <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
              {{ $t('team.invitations.list.table.sentDate') }}
            </th>
            <th class="px-6 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
              {{ $t('team.invitations.list.table.actions') }}
            </th>
          </tr>
        </thead>
        <tbody class="bg-white divide-y divide-gray-200">
          <tr v-for="invitation in filteredInvitations" :key="invitation.id" class="hover:bg-gray-50">
            <td class="px-6 py-4 whitespace-nowrap text-sm font-medium text-gray-900">
              {{ invitation.email }}
            </td>
            <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
              {{ $t(`team.invitations.roles.${invitation.role}`) }}
            </td>
            <td class="px-6 py-4 whitespace-nowrap">
              <span
                class="px-2 py-1 text-xs font-semibold rounded-full"
                :class="getStatusClass(invitation.status)"
              >
                {{ $t(`team.invitations.status.${invitation.status}`) }}
              </span>
            </td>
            <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
              {{ formatDate(invitation.createdAt) }}
            </td>
            <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium">
              <div class="flex items-center justify-end gap-2">
                <button
                  v-if="invitation.status === 'pending'"
                  @click="handleResend(invitation.id)"
                  class="text-blue-600 hover:text-blue-900 disabled:opacity-50"
                  :disabled="isLoading"
                >
                  {{ $t('team.invitations.list.actions.resend') }}
                </button>
                <button
                  v-if="invitation.status === 'pending'"
                  @click="handleRevoke(invitation.id)"
                  class="text-red-600 hover:text-red-900 disabled:opacity-50"
                  :disabled="isLoading"
                >
                  {{ $t('team.invitations.list.actions.revoke') }}
                </button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<script setup lang="ts">
import { matchesSearch } from '@/utils/searchKey'
import { ref, computed, onMounted } from 'vue'
import { useTeamInvitations } from '@/composables/useTeamInvitations'
import type { TeamInvitation } from '@/types/teamInvitation'
import { formatCalendarDate } from '@/utils/date'

const { invitations, isLoading, loadInvitations, resendInvitation, revokeInvitation } =
  useTeamInvitations()

const selectedFilter = ref<string>('all')
const searchQuery = ref('')

const filterOptions = ['all', 'pending', 'accepted', 'revoked', 'expired']

const filteredInvitations = computed(() => {
  let filtered = invitations.value

  // Filter by status
  if (selectedFilter.value !== 'all') {
    filtered = filtered.filter((inv) => inv.status === selectedFilter.value)
  }

  // Filter by search query
  if (searchQuery.value) {
    const query = searchQuery.value.toLowerCase()
    filtered = filtered.filter((inv) => matchesSearch(inv.email, query))
  }

  return filtered
})

const getStatusClass = (status: string): string => {
  const classes: Record<string, string> = {
    pending: 'bg-yellow-100 text-yellow-800',
    accepted: 'bg-green-100 text-green-800',
    revoked: 'bg-gray-100 text-gray-800',
    expired: 'bg-red-100 text-red-800'
  }
  return classes[status] || 'bg-gray-100 text-gray-800'
}

const formatDate = (dateString: string): string => {
  return formatCalendarDate(dateString)
}

const handleResend = async (id: string) => {
  try {
    await resendInvitation(id)
  } catch (err) {
    console.error('Failed to resend invitation:', err)
  }
}

const handleRevoke = async (id: string) => {
  try {
    await revokeInvitation(id)
  } catch (err) {
    console.error('Failed to revoke invitation:', err)
  }
}

onMounted(() => {
  loadInvitations()
})
</script>

<style scoped>
.invitation-list {
  @apply w-full;
}
</style>
