<template>
  <div class="owner-groups-tab">
    <!-- Toolbar: only on the list, like the owners list -->
    <div v-if="!selectedGroup" class="mb-3 flex flex-wrap items-center gap-3" data-testid="groups-toolbar">
      <label class="relative min-w-0 flex-1 basis-48 sm:basis-64">
        <span class="sr-only">{{ $t('navigation.ownerGroups.searchGroups') }}</span>
        <MagnifyingGlassIcon class="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-gray-400" aria-hidden="true" />
        <input
          v-model="searchQuery"
          type="search"
          :placeholder="$t('navigation.ownerGroups.searchGroups')"
          class="h-11 w-full rounded-lg border border-gray-300 bg-white pl-9 pr-3 text-sm text-gray-900 placeholder-gray-500 focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
          data-testid="groups-search"
        />
      </label>
      <DsButton data-testid="groups-create" @click="showCreateModal = true">
        <template #icon><PlusIcon class="h-4 w-4" /></template>
        {{ $t('navigation.ownerGroups.create') }}
      </DsButton>
    </div>

    <!-- Loading -->
    <div v-if="isLoading" class="rounded-xl border border-gray-200 bg-white p-4" aria-busy="true" data-testid="groups-loading">
      <div v-for="n in 5" :key="n" class="my-2 h-10 animate-pulse rounded-lg bg-gray-100" />
    </div>

    <DsEmptyState v-else-if="groups.length === 0 && !selectedGroup" :title="$t('navigation.ownerGroups.noGroups')" :description="$t('navigation.ownerGroups.noGroupsDescription')" data-testid="groups-empty">
      <template #icon><UserGroupIcon class="h-10 w-10" /></template>
      <template #actions>
        <DsButton @click="showCreateModal = true">
          <template #icon><PlusIcon class="h-4 w-4" /></template>
          {{ $t('navigation.ownerGroups.create') }}
        </DsButton>
      </template>
    </DsEmptyState>

    <DsEmptyState v-else-if="filteredGroups.length === 0 && !selectedGroup" :title="$t('navigation.ownerGroups.noSearchResults')" :description="$t('navigation.ownerGroups.noSearchResultsDescription')" data-testid="groups-no-match">
      <template #icon><MagnifyingGlassIcon class="h-10 w-10" /></template>
      <template #actions><DsButton variant="secondary" @click="searchQuery = ''">{{ $t('ownerDirectory.chips.clear') }}</DsButton></template>
    </DsEmptyState>

    <!-- Group Detail Panel (when a group is selected) -->
    <div v-else-if="selectedGroup" class="space-y-4">
      <div class="flex items-center justify-between">
        <button
          @click="selectedGroup = null"
          class="inline-flex items-center text-sm text-gray-600 hover:text-gray-900"
        >
          <ArrowLeftIcon class="h-4 w-4 mr-1" />
          Back to groups
        </button>
        <div class="flex items-center space-x-2">
          <button
            v-if="!selectedGroup.is_system"
            @click="editGroup(selectedGroup)"
            class="btn-outline inline-flex min-h-[44px] items-center"
          >
            <PencilIcon class="h-4 w-4 mr-1" />
            Edit
          </button>
          <button
            v-if="!selectedGroup.is_system"
            @click="confirmDelete(selectedGroup)"
            class="inline-flex min-h-[44px] items-center rounded-md border border-red-300 bg-white px-3 text-sm font-medium text-red-700 hover:bg-red-50"
          >
            <TrashIcon class="h-4 w-4 mr-1" />
            Delete
          </button>
        </div>
      </div>

      <!-- Group Info -->
      <div class="bg-white rounded-lg border border-gray-200 p-4">
        <div class="flex items-center justify-between">
          <div>
            <h3 class="text-lg font-medium text-gray-900">{{ selectedGroup.name }}</h3>
            <p class="text-sm text-gray-500">{{ selectedGroup.description }}</p>
          </div>
          <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
            :class="{
              'bg-green-100 text-green-800': selectedGroup.group_type === 'manual',
              'bg-purple-100 text-purple-800': selectedGroup.group_type === 'rule_based',
              'bg-amber-100 text-amber-800': selectedGroup.group_type === 'hybrid'
            }"
          >
            {{ $t(`navigation.ownerGroups.types.${selectedGroup.group_type === 'rule_based' ? 'ruleBased' : selectedGroup.group_type}`) }}
          </span>
        </div>
      </div>

      <!-- Add Members Section -->
      <div class="bg-white rounded-lg border border-gray-200 p-4">
        <h4 class="text-sm font-medium text-gray-900 mb-3">Add Members</h4>
        <div class="relative">
          <MagnifyingGlassIcon class="absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-gray-400" />
          <input
            v-model="ownerSearchQuery"
            type="text"
            placeholder="Search owners by name or email..."
            class="w-full rounded-md border-gray-300 pl-10 pr-4 py-2 text-sm focus:border-primary-500 focus:ring-primary-500"
            @input="debouncedSearchOwners"
          />
          <!-- Search Results Dropdown -->
          <div
            v-if="ownerSearchResults.length > 0 && ownerSearchQuery.length >= 2"
            class="absolute z-10 mt-1 w-full bg-white rounded-md shadow-lg border border-gray-200 max-h-48 overflow-y-auto"
          >
            <button
              v-for="owner in ownerSearchResults"
              :key="owner.id"
              class="w-full text-left px-4 py-2 text-sm hover:bg-gray-50 flex items-center justify-between"
              :disabled="isOwnerInGroup(owner.id) || isOwnerPending(owner.id)"
              :class="{ 'opacity-50 cursor-not-allowed': isOwnerInGroup(owner.id) || isOwnerPending(owner.id) }"
              @click="stageOwner(owner)"
            >
              <div>
                <span class="font-medium text-gray-900">{{ titledPartyName(owner, t) }}</span>
                <span v-if="owner.owner_code" class="ml-2 rounded bg-primary-50 px-2 py-0.5 text-xs font-mono text-primary-700">{{ owner.owner_code }}</span>
                <span v-if="isOrganizationCategory(owner.owner_type)" class="ml-1.5 inline-flex items-center px-1.5 py-0.5 rounded text-xs font-medium bg-blue-100 text-blue-800">{{ $t(partyCategoryLabelKey(owner.owner_type)) }}</span>
                <br v-if="owner.email" />
                <span v-if="owner.email" class="text-gray-500 text-xs">{{ owner.email }}</span>
              </div>
              <span v-if="isOwnerInGroup(owner.id)" class="text-xs text-gray-400">Already added</span>
              <span v-else-if="isOwnerPending(owner.id)" class="text-xs text-green-600">Selected</span>
              <PlusIcon v-else class="h-4 w-4 text-primary-600" />
            </button>
          </div>
          <div
            v-if="ownerSearchQuery.length >= 2 && ownerSearchResults.length === 0 && !isSearchingOwners"
            class="absolute z-10 mt-1 w-full bg-white rounded-md shadow-lg border border-gray-200 px-4 py-3 text-sm text-gray-500"
          >
            No owners found
          </div>
        </div>

        <!-- Staged Members (pending addition) -->
        <div v-if="pendingMembers.length > 0" class="mt-3">
          <div class="flex flex-wrap gap-2 mb-3">
            <span
              v-for="owner in pendingMembers"
              :key="owner.id"
              class="inline-flex items-center gap-1 px-2.5 py-1 rounded-full text-xs font-medium bg-primary-50 text-primary-700 border border-primary-200"
            >
              {{ titledPartyName(owner, t) }}
              <button
                @click="unstageMember(owner.id)"
                class="ml-0.5 inline-flex items-center justify-center w-4 h-4 rounded-full hover:bg-primary-200 transition-colors"
              >
                <XMarkIcon class="h-3 w-3" />
              </button>
            </span>
          </div>
          <div class="flex items-center gap-2">
            <button
              @click="commitPendingMembers"
              :disabled="isAddingMembers"
              class="inline-flex items-center px-3 py-1.5 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 disabled:opacity-50"
            >
              <span v-if="isAddingMembers" class="animate-spin rounded-full h-3.5 w-3.5 border-b-2 border-white mr-2"></span>
              Add {{ pendingMembers.length }} {{ pendingMembers.length === 1 ? 'Member' : 'Members' }}
            </button>
            <button
              @click="pendingMembers = []"
              class="btn-outline inline-flex min-h-[44px] items-center"
            >
              Cancel
            </button>
          </div>
        </div>
      </div>

      <!-- Members List -->
      <div class="bg-white rounded-lg border border-gray-200">
        <div class="px-4 py-3 border-b border-gray-200">
          <h4 class="text-sm font-medium text-gray-900">
            Members ({{ groupMembers.length }})
          </h4>
        </div>
        <div v-if="isLoadingMembers" class="text-center py-8">
          <div class="animate-spin rounded-full h-6 w-6 border-b-2 border-primary-600 mx-auto"></div>
        </div>
        <div v-else-if="groupMembers.length === 0" class="text-center py-8 text-sm text-gray-500">
          No members yet. Use the search above to add owners to this group.
        </div>
        <ul v-else class="divide-y divide-gray-200">
          <li
            v-for="member in groupMembers"
            :key="member.id"
            class="px-4 py-3 flex items-center justify-between"
          >
            <div>
              <span class="text-sm font-medium text-gray-900">{{ member.company_name || titledName(member.owner_name, member.owner_salutation, t) || `${member.first_name || ''} ${member.last_name || ''}`.trim() || 'Unknown' }}</span>
              <span v-if="member.owner_code" class="ml-2 rounded bg-primary-50 px-2 py-0.5 text-xs font-mono text-primary-700">{{ member.owner_code }}</span>
              <span v-if="isOrganizationCategory(member.owner_type)" class="ml-1.5 inline-flex items-center px-1.5 py-0.5 rounded text-xs font-medium bg-blue-100 text-blue-800">{{ $t(partyCategoryLabelKey(member.owner_type)) }}</span>
              <span v-if="member.email" class="ml-2 text-sm text-gray-500">{{ member.email }}</span>
            </div>
            <button
              @click="removeMember(member)"
              class="inline-flex items-center px-2.5 py-1 border border-red-300 rounded-md text-xs font-medium text-red-700 bg-white hover:bg-red-50"
            >
              <XMarkIcon class="h-3.5 w-3.5 mr-1" />
              Remove
            </button>
          </li>
        </ul>
      </div>
    </div>

    <!-- Groups table (when no group selected) -->
    <div v-else class="rounded-xl border border-gray-200 bg-white p-3 sm:p-4">
      <p class="mb-2 text-right text-sm font-medium text-gray-600" data-testid="groups-count">{{ $t('ownerDirectory.groupsCount', { count: filteredGroups.length }, filteredGroups.length) }}</p>
      <div class="overflow-x-auto">
        <table class="w-full table-fixed border-collapse text-left" data-testid="groups-table">
          <caption class="sr-only">{{ $t('navigation.ownerGroups.title') }}</caption>
          <colgroup>
            <col />
            <col style="width: 150px" />
            <col style="width: 130px" />
            <col style="width: 56px" />
          </colgroup>
          <thead class="bg-gray-50 text-xs font-medium uppercase tracking-wider text-gray-500">
            <tr>
              <th scope="col" class="px-3 py-3">{{ $t('navigation.ownerGroups.name') }}</th>
              <th scope="col" class="px-3 py-3">{{ $t('navigation.ownerGroups.type') }}</th>
              <th scope="col" class="px-3 py-3">{{ $t('navigation.ownerGroups.members') }}</th>
              <th scope="col" class="py-3 pr-2"><span class="sr-only">{{ $t('ownerDirectory.table.actions') }}</span></th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="group in pagedGroups" :key="group.id" class="border-t border-gray-100 align-middle hover:bg-gray-50" :data-testid="`group-row-${group.id}`">
              <td class="px-3 py-3">
                <button type="button" class="block max-w-full break-words text-left text-sm font-semibold text-gray-900 hover:text-primary-700 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500" @click="selectGroup(group)">
                  {{ group.name }}
                </button>
                <span v-if="group.description" class="block break-words text-xs text-gray-500">{{ group.description }}</span>
                <DsBadge v-if="group.is_system" tone="info" size="sm" class="mt-1">{{ $t('navigation.ownerGroups.system') }}</DsBadge>
              </td>
              <td class="px-3 py-3">
                <DsBadge :tone="typeTone(group.group_type)">
                  {{ $t(`navigation.ownerGroups.types.${group.group_type === 'rule_based' ? 'ruleBased' : group.group_type}`) }}
                </DsBadge>
              </td>
              <td class="px-3 py-3 text-sm text-gray-700">{{ $t('navigation.ownerGroups.memberCount', { count: group.member_count || 0 }) }}</td>
              <td class="py-2 pr-2 text-right">
                <RowActionMenu
                  :label="`${$t('ownerDirectory.table.actions')}: ${group.name}`"
                  :title="group.name"
                  :items="groupMenu(group)"
                  :testid="`group-menu-${group.id}`"
                  @action="(a) => onGroupAction(a, group)"
                />
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <div class="mt-3 flex flex-wrap items-center justify-between gap-3 border-t border-gray-100 pt-3" data-testid="groups-pager">
        <p class="text-sm text-gray-500">{{ $t('ownerDirectory.pager.range', { from: rangeFrom, to: rangeTo, total: filteredGroups.length }) }}</p>
        <div class="flex items-center gap-2">
          <SelectMenu v-model="pageSizeValue" :options="pageSizeOptions" :aria-label="$t('ownerDirectory.pager.pageSize')" class="w-40" data-testid="groups-page-size" />
          <button type="button" class="pager-btn" :disabled="page <= 1" :aria-label="$t('ownerDirectory.pager.previous')" @click="page--"><ChevronLeftIcon class="h-5 w-5" aria-hidden="true" /></button>
          <button type="button" class="pager-btn" :disabled="page >= pageCount" :aria-label="$t('ownerDirectory.pager.next')" @click="page++"><ChevronRightIcon class="h-5 w-5" aria-hidden="true" /></button>
        </div>
      </div>
    </div>

    <!-- Create / edit group: the drawer of the owners list -->
    <DsDrawer :model-value="showCreateModal || showEditModal" :title="showEditModal ? $t('navigation.ownerGroups.edit') : $t('navigation.ownerGroups.create')" :close-label="$t('common.close')" @close="closeModal">
      <form id="group-form" class="space-y-4" novalidate data-testid="group-drawer" @submit.prevent="handleSave">
        <div>
          <label for="groupName" class="label">{{ $t('navigation.ownerGroups.name') }} *</label>
          <input id="groupName" v-model="formData.name" type="text" class="input min-h-[44px]" data-testid="group-name" />
        </div>
        <div>
          <label for="groupDescription" class="label">{{ $t('navigation.ownerGroups.description') }}</label>
          <textarea id="groupDescription" v-model="formData.description" rows="3" class="input"></textarea>
        </div>
        <div v-if="!showEditModal">
          <label id="groupTypeLabel" class="label">{{ $t('navigation.ownerGroups.type') }}</label>
          <SelectMenu v-model="formData.group_type" :options="typeOptions" aria-labelledby="groupTypeLabel" data-testid="group-type" />
        </div>
      </form>
      <template #footer>
        <DsButton variant="secondary" class="flex-1" @click="closeModal">{{ $t('common.cancel') }}</DsButton>
        <DsButton type="submit" form="group-form" class="flex-1" :disabled="!formData.name" :loading="isSaving" data-testid="group-save">
          {{ showEditModal ? $t('common.save') : $t('navigation.ownerGroups.create') }}
        </DsButton>
      </template>
    </DsDrawer>
  </div>
</template>

<script setup lang="ts">
import { titledPartyName, titledName } from '@/utils/partyName'
import { confirmDialog } from '@/composables/useConfirmDialog'
import { matchesSearch } from '@/utils/searchKey'
import { isOrganizationCategory, partyCategoryLabelKey } from '@/utils/partyCategory'
import { ref, computed, onMounted, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  MagnifyingGlassIcon,
  PlusIcon,
  UserGroupIcon,
  PencilIcon,
  TrashIcon,
  XMarkIcon,
  ArrowLeftIcon
} from '@heroicons/vue/24/outline'
import { apiClient } from '@/services/apiClient'
import SelectMenu from '@/shared/components/ui/SelectMenu.vue'
import { DsBadge, DsButton, DsDrawer, DsEmptyState } from '@/shared/components/ds'
import RowActionMenu from '@/features/owners/components/directory/RowActionMenu.vue'
import { ChevronLeftIcon, ChevronRightIcon } from '@heroicons/vue/24/outline'

const { t } = useI18n()

interface OwnerGroup {
  id: string
  name: string
  description: string
  group_type: 'manual' | 'rule_based' | 'hybrid'
  status: 'active' | 'archived'
  is_system: boolean
  member_count: number
  created_at: string
}

interface Owner {
  id: string
  first_name: string
  last_name: string
  company_name?: string
  owner_type?: string
  owner_code?: string
  email?: string
}

interface GroupMember extends Owner {
  membership_type?: string
}

const groups = ref<OwnerGroup[]>([])
const isLoading = ref(false)
const isSaving = ref(false)
const searchQuery = ref('')
const showCreateModal = ref(false)
const showEditModal = ref(false)
const selectedGroup = ref<OwnerGroup | null>(null)
const formData = ref({
  name: '',
  description: '',
  group_type: 'manual' as string
})

// Member management state
const groupMembers = ref<GroupMember[]>([])
const isLoadingMembers = ref(false)
const ownerSearchQuery = ref('')
const ownerSearchResults = ref<Owner[]>([])
const isSearchingOwners = ref(false)
const pendingMembers = ref<Owner[]>([])
const isAddingMembers = ref(false)
let searchTimeout: ReturnType<typeof setTimeout> | null = null

// ---- list paging (25 by default, like the owners list) ----
const page = ref(1)
const pageSize = ref(25)
const pageSizeValue = computed({
  get: () => String(pageSize.value),
  set: (v: string) => {
    pageSize.value = Number(v)
    page.value = 1
  },
})
const pageSizeOptions = [25, 50, 100].map((n) => ({ value: String(n), label: t('ownerDirectory.pager.perPage', { count: n }) }))
const typeOptions = computed(() => [
  { value: 'manual', label: t('navigation.ownerGroups.types.manual') },
  { value: 'rule_based', label: t('navigation.ownerGroups.types.ruleBased') },
  { value: 'hybrid', label: t('navigation.ownerGroups.types.hybrid') },
])
const typeTone = (type: string) => (({ manual: 'emerald', rule_based: 'violet', hybrid: 'amber' }) as const)[type as 'manual'] ?? 'slate'

const filteredGroups = computed(() => {
  if (!searchQuery.value) return groups.value
  const q = searchQuery.value.toLowerCase()
  return groups.value.filter(g =>
    matchesSearch(g.name, q) || matchesSearch(g.description, q)
  )
})

const pageCount = computed(() => Math.max(1, Math.ceil(filteredGroups.value.length / pageSize.value)))
const pagedGroups = computed(() => filteredGroups.value.slice((page.value - 1) * pageSize.value, page.value * pageSize.value))
const rangeFrom = computed(() => (filteredGroups.value.length === 0 ? 0 : (page.value - 1) * pageSize.value + 1))
const rangeTo = computed(() => Math.min(filteredGroups.value.length, page.value * pageSize.value))
watch(searchQuery, () => (page.value = 1))

function groupMenu(group: OwnerGroup) {
  const items = [{ id: 'open', label: t('ownerDirectory.menu.view') }]
  if (!group.is_system) {
    items.push({ id: 'edit', label: t('navigation.ownerGroups.edit') })
    items.push({ id: 'delete', label: t('navigation.ownerGroups.delete'), danger: true } as never)
  }
  return items
}
function onGroupAction(action: string, group: OwnerGroup) {
  if (action === 'open') selectGroup(group)
  else if (action === 'edit') editGroup(group)
  else if (action === 'delete') confirmDelete(group)
}

const isOwnerInGroup = (ownerId: string) => {
  return groupMembers.value.some(m => m.id === ownerId)
}

const fetchGroups = async () => {
  isLoading.value = true
  try {
    const response = await apiClient.get('/owners/groups', {
      params: { limit: 100, status: 'active' }
    })
    groups.value = response.data?.data?.groups || []
  } catch (error) {
    console.error('Failed to fetch owner groups:', error)
    groups.value = []
  } finally {
    isLoading.value = false
  }
}

const selectGroup = async (group: OwnerGroup) => {
  selectedGroup.value = group
  await fetchGroupMembers(group.id)
}

const fetchGroupMembers = async (groupId: string) => {
  isLoadingMembers.value = true
  try {
    const response = await apiClient.get(`/owners/groups/${groupId}`)
    const data = response.data?.data
    // Map backend member fields (owner_name, owner_email, owner_type) to Owner shape
    groupMembers.value = (data?.members || []).map((m: any) => ({
      id: m.owner_id || m.id,
      first_name: m.first_name,
      last_name: m.last_name,
      company_name: m.company_name,
      owner_name: m.owner_name,
      owner_type: m.owner_type,
      owner_code: m.owner_code,
      email: m.owner_email || m.email,
      membership_type: m.membership_type,
    }))
  } catch (error) {
    console.error('Failed to fetch group members:', error)
    groupMembers.value = []
  } finally {
    isLoadingMembers.value = false
  }
}

const searchOwners = async () => {
  if (ownerSearchQuery.value.length < 2) {
    ownerSearchResults.value = []
    return
  }
  isSearchingOwners.value = true
  try {
    const response = await apiClient.get('/owners', {
      params: { search: ownerSearchQuery.value, limit: 10, status: 'active' }
    })
    // Paginated payload nests the list under `items` (see SendPaginatedResponse);
    // fall back to `owners` for resilience, matching the owner store's read.
    const owners = response.data?.data?.items || response.data?.data?.owners || []
    const seen = new Set<string>()
    ownerSearchResults.value = owners.filter((o: Owner) => {
      if (seen.has(o.id)) return false
      seen.add(o.id)
      return true
    })
  } catch (error) {
    console.error('Failed to search owners:', error)
    ownerSearchResults.value = []
  } finally {
    isSearchingOwners.value = false
  }
}

const debouncedSearchOwners = () => {
  if (searchTimeout) clearTimeout(searchTimeout)
  searchTimeout = setTimeout(searchOwners, 300)
}

const isOwnerPending = (ownerId: string) => {
  return pendingMembers.value.some(m => m.id === ownerId)
}

const stageOwner = (owner: Owner) => {
  if (isOwnerInGroup(owner.id) || isOwnerPending(owner.id)) return
  pendingMembers.value.push(owner)
}

const unstageMember = (ownerId: string) => {
  pendingMembers.value = pendingMembers.value.filter(m => m.id !== ownerId)
}

const commitPendingMembers = async () => {
  if (!selectedGroup.value || pendingMembers.value.length === 0) return
  isAddingMembers.value = true
  try {
    const ownerIds = pendingMembers.value.map(m => m.id)
    await apiClient.post(`/owners/groups/${selectedGroup.value.id}/members`, {
      owner_ids: ownerIds
    })
    // Add to local list
    for (const owner of pendingMembers.value) {
      groupMembers.value.push({
        id: owner.id,
        first_name: owner.first_name,
        last_name: owner.last_name,
        company_name: owner.company_name,
        owner_type: owner.owner_type,
        owner_code: owner.owner_code,
        email: owner.email,
        membership_type: 'manual'
      })
    }
    selectedGroup.value.member_count = (selectedGroup.value.member_count || 0) + ownerIds.length
    pendingMembers.value = []
    ownerSearchQuery.value = ''
    ownerSearchResults.value = []
  } catch (error) {
    console.error('Failed to add members:', error)
  } finally {
    isAddingMembers.value = false
  }
}

const removeMember = async (member: GroupMember) => {
  if (!selectedGroup.value) return
  try {
    await apiClient.delete(`/owners/groups/${selectedGroup.value.id}/members/${member.id}`)
    groupMembers.value = groupMembers.value.filter(m => m.id !== member.id)
    selectedGroup.value.member_count = Math.max(0, (selectedGroup.value.member_count || 1) - 1)
  } catch (error) {
    console.error('Failed to remove member:', error)
  }
}

const handleSave = async () => {
  isSaving.value = true
  try {
    if (showEditModal.value && selectedGroup.value) {
      await apiClient.put(`/owners/groups/${selectedGroup.value.id}`, {
        name: formData.value.name,
        description: formData.value.description
      })
    } else {
      await apiClient.post('/owners/groups', {
        name: formData.value.name,
        description: formData.value.description,
        group_type: formData.value.group_type
      })
    }
    const editedGroupId = selectedGroup.value?.id
    closeModal()
    await fetchGroups()
    // Refresh selectedGroup with updated data from the fetched list
    if (editedGroupId) {
      selectedGroup.value = groups.value.find(g => g.id === editedGroupId) || null
    }
  } catch (error) {
    console.error('Failed to save owner group:', error)
  } finally {
    isSaving.value = false
  }
}

const editGroup = (group: OwnerGroup) => {
  formData.value = {
    name: group.name,
    description: group.description,
    group_type: group.group_type
  }
  showEditModal.value = true
}

const confirmDelete = async (group: OwnerGroup) => {
  if (await confirmDialog({ message: t('navigation.ownerGroups.deleteConfirm'), tone: 'danger' })) {
    try {
      await apiClient.delete(`/owners/groups/${group.id}`)
      if (selectedGroup.value?.id === group.id) {
        selectedGroup.value = null
      }
      await fetchGroups()
    } catch (error) {
      console.error('Failed to archive owner group:', error)
    }
  }
}

const closeModal = () => {
  showCreateModal.value = false
  showEditModal.value = false
  formData.value = { name: '', description: '', group_type: 'manual' }
}

onMounted(() => {
  fetchGroups()
})
</script>

<style scoped>
.pager-btn {
  @apply flex h-11 w-11 items-center justify-center rounded-lg border border-gray-200 bg-white text-primary-700 hover:bg-gray-50 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500 disabled:cursor-not-allowed disabled:opacity-40;
}
</style>
