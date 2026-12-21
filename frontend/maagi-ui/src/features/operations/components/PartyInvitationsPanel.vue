<template>
  <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
    <!-- Vendors: infra-ready, not active yet -->
    <div v-if="partyType === 'vendor'" class="bg-white rounded-lg shadow p-10 text-center">
      <svg class="mx-auto h-12 w-12 text-gray-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 7v10a2 2 0 002 2h14a2 2 0 002-2V7M3 7l2-4h14l2 4M3 7h18M9 11h6" />
      </svg>
      <h3 class="mt-3 text-lg font-medium text-gray-900">{{ t('invitations.vendors.comingSoonTitle') }}</h3>
      <p class="mt-2 text-sm text-gray-500 max-w-2xl mx-auto">{{ t('invitations.vendors.comingSoonBody') }}</p>
    </div>

    <template v-else>
      <!-- Header: stats + invite -->
      <div class="flex items-end justify-between mb-6 gap-4">
        <div class="grid grid-cols-2 gap-5 flex-1 max-w-md">
          <div class="bg-blue-50 overflow-hidden rounded-lg px-4 py-3">
            <div class="text-sm font-medium text-blue-600">{{ t('invitations.panel.stats.total') }}</div>
            <div class="mt-1 text-2xl font-semibold text-blue-900">{{ invitations.length }}</div>
          </div>
          <div class="bg-yellow-50 overflow-hidden rounded-lg px-4 py-3">
            <div class="text-sm font-medium text-yellow-600">{{ t('invitations.panel.stats.pending') }}</div>
            <div class="mt-1 text-2xl font-semibold text-yellow-900">{{ pendingCount }}</div>
          </div>
        </div>
        <button
          @click="showInviteModal = true"
          class="inline-flex items-center px-4 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500">
          <svg class="w-5 h-5 mr-2" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 6v6m0 0v6m0-6h6m-6 0H6" />
          </svg>
          {{ t('invitations.panel.invite') }}
        </button>
      </div>

      <!-- Current invitations table -->
      <div class="bg-white shadow rounded-lg">
        <div v-if="isLoading" class="p-8 text-center">
          <div class="inline-block animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600"></div>
          <p class="mt-2 text-sm text-gray-600">{{ t('invitations.panel.loading') }}</p>
        </div>

        <div v-else-if="invitations.length === 0" class="p-8 text-center text-sm text-gray-500">
          {{ t('invitations.panel.empty') }}
        </div>

        <table v-else class="min-w-full divide-y divide-gray-200">
          <thead class="bg-gray-50">
            <tr>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('invitations.panel.table.invitee') }}
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('invitations.panel.table.role') }}
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('invitations.panel.table.status') }}
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('invitations.panel.table.sent') }}
              </th>
              <th scope="col" class="px-6 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('invitations.panel.table.actions') }}
              </th>
            </tr>
          </thead>
          <tbody class="bg-white divide-y divide-gray-200">
            <tr v-for="inv in invitations" :key="inv.id" class="hover:bg-gray-50">
              <td class="px-6 py-4">
                <div class="flex items-center min-w-0">
                  <div class="flex-shrink-0 h-10 w-10 rounded-full bg-yellow-100 flex items-center justify-center">
                    <span class="text-sm font-medium text-yellow-600">{{ initialsFor(inv.target || inv.email) }}</span>
                  </div>
                  <div class="ml-4 min-w-0">
                    <div class="text-sm font-medium text-gray-900 truncate">{{ inv.target || inv.email }}</div>
                    <div v-if="inv.email && inv.email !== inv.target" class="text-sm text-gray-500 truncate">{{ inv.email }}</div>
                  </div>
                </div>
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <span v-if="inv.role" class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-blue-100 text-blue-800">
                  {{ roleLabel(inv.role) }}
                </span>
                <span v-else class="text-sm text-gray-400">—</span>
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <span :class="statusClass(inv.status)" class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium">
                  {{ statusLabel(inv.status) }}
                </span>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                {{ inv.sent_at ? formatTimestamp(new Date(inv.sent_at)) : '—' }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium">
                <div class="relative inline-block text-left">
                  <button
                    @click.stop="toggleMenu(inv.id)"
                    class="inline-flex items-center p-1.5 rounded-md text-gray-400 hover:bg-gray-100 hover:text-gray-600"
                    :title="t('invitations.panel.table.actions')">
                    <svg class="w-5 h-5" fill="currentColor" viewBox="0 0 20 20">
                      <path d="M10 6a2 2 0 110-4 2 2 0 010 4zM10 12a2 2 0 110-4 2 2 0 010 4zM10 18a2 2 0 110-4 2 2 0 010 4z" />
                    </svg>
                  </button>
                  <div
                    v-if="activeMenuId === inv.id"
                    class="absolute right-0 mt-1 w-52 bg-white rounded-md shadow-lg ring-1 ring-black ring-opacity-5 z-50">
                    <div class="py-1">
                      <template v-if="inv.status === 'pending'">
                        <button @click="resend(inv)" :disabled="busyId === inv.id" class="flex w-full px-4 py-2 text-sm text-gray-700 hover:bg-gray-100 disabled:opacity-50">
                          {{ t('invitations.panel.resend') }}
                        </button>
                        <button @click="revoke(inv)" :disabled="busyId === inv.id" class="flex w-full px-4 py-2 text-sm text-red-600 hover:bg-red-50 disabled:opacity-50">
                          {{ t('invitations.panel.revoke') }}
                        </button>
                      </template>
                      <template v-else-if="inv.user_id">
                        <button @click="resetPassword(inv)" class="flex w-full px-4 py-2 text-sm text-gray-700 hover:bg-gray-100">
                          {{ t('invitations.panel.resetPassword') }}
                        </button>
                        <button
                          @click="toggleActive(inv)"
                          :disabled="busyId === inv.id"
                          class="flex w-full px-4 py-2 text-sm hover:bg-gray-100 disabled:opacity-50"
                          :class="inv.user_active ? 'text-red-600' : 'text-green-700'">
                          {{ inv.user_active ? t('invitations.panel.deactivate') : t('invitations.panel.activate') }}
                        </button>
                      </template>
                      <div v-else class="px-4 py-2 text-sm text-gray-400">{{ t('invitations.panel.noActions') }}</div>
                    </div>
                  </div>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <InvitePartyModal
        :is-open="showInviteModal"
        :party-type="partyType"
        :exclude-emails="pendingEmails"
        @close="showInviteModal = false"
        @success="onInvited" />
    </template>
  </div>
</template>

<script setup lang="ts">
import { confirmDialog } from '@/composables/useConfirmDialog'
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useToast } from '@/composables/useToast'
import { formatTimestamp } from '@/utils/date'
import { teamInvitationService } from '@/services/teamInvitation.service'
import type { InvitationPartyType, UnifiedInvitationListItem } from '@/services/teamInvitation.service'
import { userManagementApi } from '@/services/userManagementApi'
import InvitePartyModal from './InvitePartyModal.vue'

const props = defineProps<{ partyType: Extract<InvitationPartyType, 'owner' | 'renter' | 'vendor'> }>()

const { t } = useI18n()
const { success: toastSuccess, error: toastError, info: toastInfo } = useToast()

const isLoading = ref(false)
const invitations = ref<UnifiedInvitationListItem[]>([])
const busyId = ref<string | null>(null)
const showInviteModal = ref(false)
const activeMenuId = ref<string | null>(null)

function toggleMenu(id: string) {
  activeMenuId.value = activeMenuId.value === id ? null : id
}
function closeMenus() {
  activeMenuId.value = null
}
function handleClickOutside() {
  if (activeMenuId.value) closeMenus()
}

const pendingCount = computed(() => invitations.value.filter(i => i.status === 'pending').length)
const pendingEmails = computed(() =>
  invitations.value.filter(i => i.status === 'pending').map(i => i.email || i.target)
)

function initialsFor(label: string): string {
  const base = label?.trim() || '?'
  const parts = base.split(/\s+/).filter(Boolean)
  if (parts.length >= 2) return (parts[0][0] + parts[1][0]).toUpperCase()
  return base.substring(0, 2).toUpperCase()
}

function roleLabel(slug: string): string {
  const key = `team.invitations.roles.${slug}`
  const translated = t(key)
  if (translated !== key) return translated
  return slug.replace(/_/g, ' ').replace(/\b\w/g, c => c.toUpperCase())
}

function statusLabel(status: string): string {
  const key = `invitations.panel.statuses.${status}`
  const translated = t(key)
  if (translated !== key) return translated
  return status.replace(/_/g, ' ').replace(/\b\w/g, c => c.toUpperCase())
}

function statusClass(status: string): string {
  const map: Record<string, string> = {
    pending: 'bg-yellow-100 text-yellow-800',
    accepted: 'bg-green-100 text-green-800',
    expired: 'bg-gray-100 text-gray-700',
    revoked: 'bg-red-100 text-red-800',
    cancelled: 'bg-red-100 text-red-800'
  }
  return map[status] || 'bg-gray-100 text-gray-700'
}

async function fetchInvitations() {
  if (props.partyType === 'vendor') return
  isLoading.value = true
  try {
    invitations.value = await teamInvitationService.listUnifiedInvitations(props.partyType)
  } catch (err) {
    console.error(`[PartyInvitationsPanel] failed to load ${props.partyType} invitations:`, err)
    invitations.value = []
  } finally {
    isLoading.value = false
  }
}

async function revoke(inv: UnifiedInvitationListItem) {
  closeMenus()
  busyId.value = inv.id
  try {
    await teamInvitationService.invitationAction(inv.id, 'revoke', props.partyType)
    toastSuccess(
      t('invitations.toasts.revokedMessage', { email: inv.email || inv.target }),
      t('invitations.toasts.revokedTitle')
    )
    await fetchInvitations()
  } catch (err: any) {
    toastError(err?.message || t('invitations.toasts.failedMessage'), t('invitations.toasts.actionFailedTitle'))
  } finally {
    busyId.value = null
  }
}

async function resend(inv: UnifiedInvitationListItem) {
  closeMenus()
  busyId.value = inv.id
  try {
    await teamInvitationService.invitationAction(inv.id, 'resend', props.partyType)
    toastSuccess(
      t('invitations.toasts.resentMessage', { email: inv.email || inv.target }),
      t('invitations.toasts.resentTitle')
    )
  } catch (err: any) {
    toastError(err?.message || t('invitations.toasts.failedMessage'), t('invitations.toasts.actionFailedTitle'))
  } finally {
    busyId.value = null
  }
}

// Reset password has no admin endpoint yet (the Staff tab stubs it too). Surface
// an honest notice rather than pretending; tracked as a backend follow-up.
function resetPassword(inv: UnifiedInvitationListItem) {
  closeMenus()
  toastInfo(
    t('invitations.toasts.resetPasswordUnavailable', { email: inv.email || inv.target }),
    t('invitations.panel.resetPassword')
  )
}

// Deactivate = block portal access; activate = restore it. Operates on the linked
// user account (accepted rows only).
async function toggleActive(inv: UnifiedInvitationListItem) {
  closeMenus()
  if (!inv.user_id) return
  const activating = !inv.user_active
  const newStatus = activating ? 'active' : 'inactive'
  const confirmKey = activating ? 'invitations.panel.confirmActivate' : 'invitations.panel.confirmDeactivate'
  if (!(await confirmDialog({ message: t(confirmKey, { email: inv.email || inv.target }), tone: activating ? 'default' : 'danger', confirmLabel: activating ? undefined : t('common.confirmDialog.confirm') }))) return
  busyId.value = inv.id
  try {
    await userManagementApi.updateUser(inv.user_id, { status: newStatus })
    toastSuccess(
      t(activating ? 'invitations.toasts.activatedMessage' : 'invitations.toasts.deactivatedMessage', { email: inv.email || inv.target }),
      t(activating ? 'invitations.toasts.activatedTitle' : 'invitations.toasts.deactivatedTitle')
    )
    await fetchInvitations()
  } catch (err: any) {
    toastError(err?.message || t('invitations.toasts.failedMessage'), t('invitations.toasts.actionFailedTitle'))
  } finally {
    busyId.value = null
  }
}

function onInvited() {
  fetchInvitations()
}

onMounted(() => {
  document.addEventListener('click', handleClickOutside)
  fetchInvitations()
})
onUnmounted(() => {
  document.removeEventListener('click', handleClickOutside)
})
</script>
