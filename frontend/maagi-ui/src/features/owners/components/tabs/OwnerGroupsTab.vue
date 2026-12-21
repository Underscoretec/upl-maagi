<template>
  <div class="owner-groups-tab">
    <!-- Actions Bar -->
    <div class="mb-6 flex items-center justify-between">
      <div class="flex items-center space-x-4">
        <div class="relative">
          <MagnifyingGlassIcon class="absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-gray-400" />
          <input
            v-model="searchQuery"
            type="text"
            :placeholder="$t('navigation.ownerGroups.searchGroups')"
            class="w-64 rounded-md border-gray-300 pl-10 pr-4 py-2 text-sm focus:border-primary-500 focus:ring-primary-500"
          />
        </div>
      </div>
      <button
        @click="showCreateModal = true"
        class="inline-flex items-center px-4 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
      >
        <PlusIcon class="h-4 w-4 mr-2" />
        {{ $t('navigation.ownerGroups.create') }}
      </button>
    </div>

    <!-- Stats Cards -->
    <div class="grid grid-cols-3 gap-4 mb-6">
      <div class="bg-white rounded-lg border border-gray-200 p-4">
        <p class="text-sm text-gray-500">{{ $t('navigation.ownerGroups.title') }}</p>
        <p class="text-2xl font-bold text-gray-900">{{ groups.length }}</p>
      </div>
      <div class="bg-white rounded-lg border border-gray-200 p-4">
        <p class="text-sm text-gray-500">{{ $t('navigation.ownerGroups.active') }}</p>
        <p class="text-2xl font-bold text-green-600">{{ groups.filter(g => g.status === 'active').length }}</p>
      </div>
      <div class="bg-white rounded-lg border border-gray-200 p-4">
        <p class="text-sm text-gray-500">{{ $t('navigation.ownerGroups.system') }}</p>
        <p class="text-2xl font-bold text-blue-600">{{ groups.filter(g => g.is_system).length }}</p>
      </div>
    </div>

    <!-- Groups List -->
    <div v-if="isLoading" class="text-center py-12">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600 mx-auto"></div>
      <p class="mt-2 text-sm text-gray-500">{{ $t('common.loading') }}</p>
    </div>

    <div v-else-if="groups.length === 0 && !selectedGroup" class="text-center py-12 bg-white rounded-lg border border-gray-200">
      <UserGroupIcon class="mx-auto h-12 w-12 text-gray-400" />
      <h3 class="mt-2 text-sm font-medium text-gray-900">{{ $t('navigation.ownerGroups.noGroups') }}</h3>
      <p class="mt-1 text-sm text-gray-500">{{ $t('navigation.ownerGroups.noGroupsDescription') }}</p>
      <div class="mt-6">
        <button
          @click="showCreateModal = true"
          class="inline-flex items-center px-4 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-primary-600 hover:bg-primary-700"
        >
          <PlusIcon class="h-4 w-4 mr-2" />
          {{ $t('navigation.ownerGroups.create') }}
        </button>
      </div>
    </div>

    <div v-else-if="filteredGroups.length === 0 && !selectedGroup" class="text-center py-12 bg-white rounded-lg border border-gray-200">
      <MagnifyingGlassIcon class="mx-auto h-12 w-12 text-gray-400" />
      <h3 class="mt-2 text-sm font-medium text-gray-900">{{ $t('navigation.ownerGroups.noSearchResults') }}</h3>
      <p class="mt-1 text-sm text-gray-500">{{ $t('navigation.ownerGroups.noSearchResultsDescription') }}</p>
    </div>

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
            class="inline-flex items-center px-3 py-1.5 border border-gray-300 rounded-md shadow-sm text-sm font-medium text-gray-700 bg-white hover:bg-gray-50"
          >
            <PencilIcon class="h-4 w-4 mr-1" />
            Edit
          </button>
          <button
            v-if="!selectedGroup.is_system"
            @click="confirmDelete(selectedGroup)"
            class="inline-flex items-center px-3 py-1.5 border border-red-300 rounded-md shadow-sm text-sm font-medium text-red-700 bg-white hover:bg-red-50"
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
                <span v-if="owner.owner_code" class="ml-2 text-xs font-mono text-gray-400">{{ owner.owner_code }}</span>
                <span v-if="owner.owner_type === 'company'" class="ml-1.5 inline-flex items-center px-1.5 py-0.5 rounded text-xs font-medium bg-blue-100 text-blue-800">Company</span>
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
              class="inline-flex items-center px-3 py-1.5 border border-gray-300 rounded-md shadow-sm text-sm font-medium text-gray-700 bg-white hover:bg-gray-50"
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
              <span v-if="member.owner_code" class="ml-2 text-xs font-mono text-gray-400">{{ member.owner_code }}</span>
              <span v-if="member.owner_type === 'company'" class="ml-1.5 inline-flex items-center px-1.5 py-0.5 rounded text-xs font-medium bg-blue-100 text-blue-800">Company</span>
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

    <!-- Groups Table (when no group selected) -->
    <div v-else class="bg-white shadow overflow-hidden rounded-lg">
      <table class="min-w-full divide-y divide-gray-200">
        <thead class="bg-gray-50">
          <tr>
            <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
              {{ $t('navigation.ownerGroups.name') }}
            </th>
            <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
              {{ $t('navigation.ownerGroups.type') }}
            </th>
            <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
              {{ $t('navigation.ownerGroups.members') }}
            </th>
            <th class="px-6 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
              Actions
            </th>
          </tr>
        </thead>
        <tbody class="bg-white divide-y divide-gray-200">
          <tr
            v-for="group in filteredGroups"
            :key="group.id"
            class="hover:bg-gray-50 cursor-pointer"
            @click="selectGroup(group)"
          >
            <td class="px-6 py-4 whitespace-nowrap">
              <div class="flex items-center">
                <div>
                  <div class="text-sm font-medium text-gray-900">{{ group.name }}</div>
                  <div class="text-sm text-gray-500">{{ group.description }}</div>
                </div>
                <span
                  v-if="group.is_system"
                  class="ml-2 inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-blue-100 text-blue-800"
                >
                  {{ $t('navigation.ownerGroups.system') }}
                </span>
              </div>
            </td>
            <td class="px-6 py-4 whitespace-nowrap">
              <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
                :class="{
                  'bg-green-100 text-green-800': group.group_type === 'manual',
                  'bg-purple-100 text-purple-800': group.group_type === 'rule_based',
                  'bg-amber-100 text-amber-800': group.group_type === 'hybrid'
                }"
              >
                {{ $t(`navigation.ownerGroups.types.${group.group_type === 'rule_based' ? 'ruleBased' : group.group_type}`) }}
              </span>
            </td>
            <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
              {{ $t('navigation.ownerGroups.memberCount', { count: group.member_count || 0 }) }}
            </td>
            <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium space-x-2">
              <button
                v-if="!group.is_system"
                @click.stop="editGroup(group)"
                class="inline-flex items-center px-3 py-1.5 border border-gray-300 rounded-md shadow-sm text-xs font-medium text-gray-700 bg-white hover:bg-gray-50"
              >
                <PencilIcon class="h-3.5 w-3.5 mr-1" />
                {{ $t('navigation.ownerGroups.edit') }}
              </button>
              <button
                v-if="!group.is_system"
                @click.stop="confirmDelete(group)"
                class="inline-flex items-center px-3 py-1.5 border border-red-300 rounded-md shadow-sm text-xs font-medium text-red-700 bg-white hover:bg-red-50"
              >
                <TrashIcon class="h-3.5 w-3.5 mr-1" />
                {{ $t('navigation.ownerGroups.delete') }}
              </button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Create/Edit Modal -->
    <div v-if="showCreateModal || showEditModal" class="fixed inset-0 z-50 overflow-y-auto">
      <div class="flex items-end justify-center min-h-screen pt-4 px-4 pb-20 text-center sm:block sm:p-0">
        <div class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity" @click="closeModal"></div>
        <div class="inline-block align-bottom bg-white rounded-lg text-left overflow-hidden shadow-xl transform transition-all sm:my-8 sm:align-middle sm:max-w-lg sm:w-full">
          <div class="bg-white px-4 pt-5 pb-4 sm:p-6 sm:pb-4">
            <h3 class="text-lg font-medium text-gray-900 mb-4">
              {{ showEditModal ? $t('navigation.ownerGroups.edit') : $t('navigation.ownerGroups.create') }}
            </h3>
            <div class="space-y-4">
              <div>
                <label class="block text-sm font-medium text-gray-700">{{ $t('navigation.ownerGroups.name') }}</label>
                <input
                  v-model="formData.name"
                  type="text"
                  class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
                />
              </div>
              <div>
                <label class="block text-sm font-medium text-gray-700">{{ $t('navigation.ownerGroups.description') }}</label>
                <textarea
                  v-model="formData.description"
                  rows="3"
                  class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
                ></textarea>
              </div>
              <div v-if="!showEditModal">
                <label class="block text-sm font-medium text-gray-700">{{ $t('navigation.ownerGroups.type') }}</label>
                <select
                  v-model="formData.group_type"
                  class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
                >
                  <option value="manual">{{ $t('navigation.ownerGroups.types.manual') }}</option>
                  <option value="rule_based">{{ $t('navigation.ownerGroups.types.ruleBased') }}</option>
                  <option value="hybrid">{{ $t('navigation.ownerGroups.types.hybrid') }}</option>
                </select>
              </div>
            </div>
          </div>
          <div class="bg-gray-50 px-4 py-3 sm:px-6 sm:flex sm:flex-row-reverse">
            <button
              @click="handleSave"
              :disabled="!formData.name || isSaving"
              class="w-full inline-flex justify-center rounded-md border border-transparent shadow-sm px-4 py-2 bg-primary-600 text-base font-medium text-white hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 sm:ml-3 sm:w-auto sm:text-sm disabled:opacity-50"
            >
              {{ isSaving ? $t('common.saving') : (showEditModal ? $t('common.save') : $t('navigation.ownerGroups.create')) }}
            </button>
            <button
              @click="closeModal"
              class="mt-3 w-full inline-flex justify-center rounded-md border border-gray-300 shadow-sm px-4 py-2 bg-white text-base font-medium text-gray-700 hover:bg-gray-50 sm:mt-0 sm:w-auto sm:text-sm"
            >
              {{ $t('common.cancel') }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { titledPartyName, titledName } from '@/utils/partyName'
import { confirmDialog } from '@/composables/useConfirmDialog'
import { matchesSearch } from '@/utils/searchKey'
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

const filteredGroups = computed(() => {
  if (!searchQuery.value) return groups.value
  const q = searchQuery.value.toLowerCase()
  return groups.value.filter(g =>
    matchesSearch(g.name, q) || matchesSearch(g.description, q)
  )
})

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
