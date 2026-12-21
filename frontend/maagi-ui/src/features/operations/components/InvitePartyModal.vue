<template>
  <div
    v-if="isOpen"
    class="fixed inset-0 bg-gray-600 bg-opacity-50 overflow-y-auto h-full w-full z-50 flex items-center justify-center p-4"
    @click.self="emitClose">
    <div class="relative bg-white rounded-lg shadow-xl max-w-2xl w-full max-h-[90vh] flex flex-col">
      <!-- Header -->
      <div class="border-b border-gray-200 px-6 py-4 flex items-center justify-between">
        <div>
          <h3 class="text-lg font-semibold text-gray-900">{{ t(`invitations.selector.title.${partyType}`) }}</h3>
          <p class="text-sm text-gray-500 mt-1">{{ t('invitations.selector.subtitle') }}</p>
        </div>
        <button @click="emitClose" class="text-gray-400 hover:text-gray-500 focus:outline-none">
          <svg class="w-6 h-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
          </svg>
        </button>
      </div>

      <!-- Search + select-all -->
      <div class="px-6 py-3 border-b border-gray-100 flex items-center gap-3">
        <input
          v-model="searchQuery"
          type="text"
          :placeholder="t('invitations.selector.search')"
          class="flex-1 rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm">
        <label class="flex items-center gap-2 text-sm text-gray-600 whitespace-nowrap">
          <input type="checkbox" :checked="allVisibleSelected" @change="toggleSelectAll" class="rounded border-gray-300 text-blue-600 focus:ring-blue-500">
          {{ t('invitations.selector.selectAll') }}
        </label>
      </div>

      <!-- List -->
      <div class="flex-1 overflow-y-auto px-6 py-2 min-h-[12rem]">
        <div v-if="isLoading" class="py-10 text-center">
          <div class="inline-block animate-spin rounded-full h-7 w-7 border-b-2 border-blue-600"></div>
          <p class="mt-2 text-sm text-gray-600">{{ t('invitations.selector.loading') }}</p>
        </div>
        <div v-else-if="filteredRows.length === 0" class="py-10 text-center text-sm text-gray-500">
          {{ t('invitations.selector.empty') }}
        </div>
        <ul v-else class="divide-y divide-gray-100">
          <li v-for="row in filteredRows" :key="row.id">
            <label class="flex items-center gap-3 py-2.5 cursor-pointer">
              <input type="checkbox" v-model="selectedIds" :value="row.id" class="rounded border-gray-300 text-blue-600 focus:ring-blue-500">
              <div class="flex-shrink-0 h-9 w-9 rounded-full bg-blue-100 flex items-center justify-center">
                <span class="text-xs font-medium text-blue-600">{{ row.initials }}</span>
              </div>
              <div class="min-w-0">
                <div class="text-sm font-medium text-gray-900 truncate">{{ row.name }}</div>
                <div class="text-sm text-gray-500 truncate">{{ row.email }}</div>
              </div>
            </label>
          </li>
        </ul>
      </div>

      <!-- Footer -->
      <div class="border-t border-gray-200 px-6 py-4 flex items-center justify-between">
        <span class="text-sm text-gray-500">{{ t('invitations.selector.selected', { count: selectedIds.length }) }}</span>
        <div class="flex items-center gap-3">
          <button
            @click="emitClose"
            :disabled="isSending"
            class="px-4 py-2 border border-gray-300 rounded-md shadow-sm text-sm font-medium text-gray-700 bg-white hover:bg-gray-50 disabled:opacity-50">
            {{ t('invitations.selector.cancel') }}
          </button>
          <button
            @click="send"
            :disabled="isSending || selectedIds.length === 0"
            class="inline-flex items-center px-4 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-blue-600 hover:bg-blue-700 disabled:opacity-50 disabled:cursor-not-allowed">
            {{ isSending ? t('invitations.selector.sending') : t('invitations.selector.send') }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { matchesSearch } from '@/utils/searchKey'
import { ref, computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useToast } from '@/composables/useToast'
import { ownerService } from '@/services/ownerService'
import { renterService } from '@/services/renterService'
import { teamInvitationService } from '@/services/teamInvitation.service'
import type { UnifiedInvitationData } from '@/services/teamInvitation.service'

const props = defineProps<{
  isOpen: boolean
  partyType: 'owner' | 'renter'
  excludeEmails?: string[]
}>()
const emit = defineEmits<{ (e: 'close'): void; (e: 'success'): void }>()

const { t } = useI18n()
const { success: toastSuccess, error: toastError } = useToast()

interface SelectableRow {
  id: string
  name: string
  email: string
  initials: string
}

const isLoading = ref(false)
const isSending = ref(false)
const rows = ref<SelectableRow[]>([])
const selectedIds = ref<string[]>([])
const searchQuery = ref('')

const filteredRows = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  if (!q) return rows.value
  return rows.value.filter(r => matchesSearch(r.name, q) || matchesSearch(r.email, q))
})
const allVisibleSelected = computed(
  () => filteredRows.value.length > 0 && filteredRows.value.every(r => selectedIds.value.includes(r.id))
)

function initialsFor(name: string, email: string): string {
  const base = name?.trim() || email || '?'
  const parts = base.split(/\s+/).filter(Boolean)
  if (parts.length >= 2) return (parts[0][0] + parts[1][0]).toUpperCase()
  return base.substring(0, 2).toUpperCase()
}

function toggleSelectAll(e: Event) {
  const checked = (e.target as HTMLInputElement).checked
  const visibleIds = filteredRows.value.map(r => r.id)
  if (checked) {
    selectedIds.value = Array.from(new Set([...selectedIds.value, ...visibleIds]))
  } else {
    selectedIds.value = selectedIds.value.filter(id => !visibleIds.includes(id))
  }
}

async function loadEligible() {
  isLoading.value = true
  selectedIds.value = []
  searchQuery.value = ''
  const exclude = new Set((props.excludeEmails || []).map(e => e.toLowerCase()))
  try {
    if (props.partyType === 'owner') {
      // Only active owners are invitable; the server also gates (inactive /
      // already-linked owners are rejected on send).
      const res = await ownerService.getOwners({ status: 'active', limit: 200 })
      rows.value = res.owners
        .filter((o: any) => o.email && !exclude.has(String(o.email).toLowerCase()))
        .map((o: any) => {
          const name = o.company_name || [o.first_name, o.last_name].filter(Boolean).join(' ') || o.email
          return { id: o.id, name, email: o.email, initials: initialsFor(name, o.email) }
        })
    } else {
      // Renter invitations link an existing user — only renters without a linked
      // account (and not already pending) are eligible.
      const res = await renterService.getRenters(1, 200, { status: 'active' })
      rows.value = res.renters
        .filter((r: any) => !r.has_linked_user && r.invitation_status !== 'pending')
        .filter((r: any) => r.email && !exclude.has(String(r.email).toLowerCase()))
        .map((r: any) => {
          const name = r.company_name || [r.first_name, r.last_name].filter(Boolean).join(' ') || r.email
          return { id: r.id, name, email: r.email, initials: initialsFor(name, r.email) }
        })
    }
  } catch (err) {
    console.error(`[InvitePartyModal] failed to load eligible ${props.partyType}s:`, err)
    rows.value = []
  } finally {
    isLoading.value = false
  }
}

async function send() {
  if (selectedIds.value.length === 0) return
  isSending.value = true
  try {
    const byId = new Map(rows.value.map(r => [r.id, r]))
    const payload: UnifiedInvitationData[] = selectedIds.value.map(id => {
      const row = byId.get(id)
      if (props.partyType === 'owner') {
        return { party_type: 'owner', party_id: id, email: row?.email, role: 'property_owner' }
      }
      return { party_type: 'renter', party_id: id }
    })
    const result = await teamInvitationService.createUnifiedBulk(payload)
    const ok = result.successful.length
    const failed = result.failed.length
    if (ok > 0) {
      toastSuccess(t('invitations.toasts.bulkSentMessage', { count: ok }), t('invitations.toasts.bulkSentTitle'))
    }
    if (failed > 0) {
      toastError(result.failed.map(f => `${f.target}: ${f.error}`).join('; '), t('invitations.toasts.partialTitle'))
    }
    emit('success')
    emitClose()
  } catch (err: any) {
    toastError(err?.message || t('invitations.toasts.failedMessage'), t('invitations.toasts.failedTitle'))
  } finally {
    isSending.value = false
  }
}

function emitClose() {
  if (!isSending.value) emit('close')
}

watch(
  () => props.isOpen,
  open => { if (open) loadEligible() }
)
</script>
