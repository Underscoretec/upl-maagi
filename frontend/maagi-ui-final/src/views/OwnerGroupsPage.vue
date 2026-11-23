<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { Plus, Users, Pencil, Archive, ArrowLeft, UserPlus, UserMinus } from 'lucide-vue-next'
import PageHeader from '@/components/ui/PageHeader.vue'
import Button from '@/components/ui/Button.vue'
import Card from '@/components/ui/card/Card.vue'
import CardHeader from '@/components/ui/card/CardHeader.vue'
import CardTitle from '@/components/ui/card/CardTitle.vue'
import CardContent from '@/components/ui/card/CardContent.vue'
import { ownerGroupApi } from '@/services/ownerGroupApi'
import { ownerApi } from '@/services/ownerApi'
import type { OwnerGroup, Owner, CreateOwnerGroupInput } from '@/types/owner'
import { useToast } from '@/composables/useToast'
import { customConfirm } from '@/utils/confirm'
import { useRolePermissions } from '@/composables/useRolePermissions'

const { t } = useTranslation()
const { record403Permission } = useRolePermissions()
const router = useRouter()
const toast = useToast()

const groups = ref<OwnerGroup[]>([])
const total = ref(0)
const isLoading = ref(true)
const searchQuery = ref('')
const page = ref(1)
const limit = ref(20)
const selectedGroup = ref<OwnerGroup | null>(null)
const isDetailLoading = ref(false)
const showCreateModal = ref(false)
const showEditModal = ref(false)
const editingGroup = ref<OwnerGroup | null>(null)
const formName = ref('')
const formDescription = ref('')
const formType = ref<'manual' | 'rule_based' | 'hybrid'>('manual')
const isSaving = ref(false)
const ownerSearchQuery = ref('')
const ownerSearchResults = ref<Owner[]>([])
const isSearchingOwners = ref(false)
const showAddMembersModal = ref(false)
const selectedOwnerIdsToAdd = ref<Set<string>>(new Set())
const isAddingMembers = ref(false)

const breadcrumbItems = computed(() => [
  { label: t('owners.title', 'Property Owners'), path: '/property-owners' },
  { label: t('ownerGroups.title', 'Owner Groups'), path: '/property-owners/groups' },
])

const filteredGroups = computed(() => {
  if (!searchQuery.value.trim()) return groups.value
  const q = searchQuery.value.toLowerCase()
  return groups.value.filter(
    (g) =>
      g.name.toLowerCase().includes(q) ||
      (g.description || '').toLowerCase().includes(q),
  )
})

async function loadGroups() {
  isLoading.value = true
  try {
    const res = await ownerGroupApi.listGroups({
      page: page.value,
      limit: limit.value,
      search: searchQuery.value.trim() || undefined,
    })
    groups.value = res.groups
    total.value = res.total
  } catch (e: unknown) {
    const err = e as { response?: { status?: number } }
    if (err?.response?.status === 403) record403Permission('owners:read')
    else {
      console.error('Failed to load owner groups:', e)
      toast.error(t('ownerGroups.loadError', 'Failed to load owner groups'))
    }
    groups.value = []
  } finally {
    isLoading.value = false
  }
}

async function loadGroupDetail(groupId: string) {
  isDetailLoading.value = true
  selectedGroup.value = null
  try {
    const group = await ownerGroupApi.getGroup(groupId)
    selectedGroup.value = group
  } catch (e) {
    console.error('Failed to load group:', e)
    toast.error(t('ownerGroups.loadError', 'Failed to load group'))
  } finally {
    isDetailLoading.value = false
  }
}

function openCreateModal() {
  editingGroup.value = null
  formName.value = ''
  formDescription.value = ''
  formType.value = 'manual'
  showCreateModal.value = true
}

function openEditModal(group: OwnerGroup) {
  editingGroup.value = group
  formName.value = group.name
  formDescription.value = group.description || ''
  formType.value = group.group_type
  showEditModal.value = true
}

async function saveCreate() {
  if (!formName.value.trim()) {
    toast.error(t('ownerGroups.nameRequired', 'Name is required'))
    return
  }
  isSaving.value = true
  try {
    const input: CreateOwnerGroupInput = {
      name: formName.value.trim(),
      description: formDescription.value.trim() || undefined,
      group_type: formType.value,
    }
    await ownerGroupApi.createGroup(input)
    toast.success(t('ownerGroups.created', 'Owner group created'))
    showCreateModal.value = false
    loadGroups()
  } catch (e) {
    console.error('Failed to create group:', e)
    toast.error(t('ownerGroups.saveError', 'Failed to save group'))
  } finally {
    isSaving.value = false
  }
}

async function saveEdit() {
  if (!editingGroup.value || !formName.value.trim()) return
  isSaving.value = true
  try {
    await ownerGroupApi.updateGroup(editingGroup.value.id, {
      name: formName.value.trim(),
      description: formDescription.value.trim() || undefined,
    })
    toast.success(t('ownerGroups.updated', 'Owner group updated'))
    showEditModal.value = false
    if (selectedGroup.value?.id === editingGroup.value.id) {
      loadGroupDetail(editingGroup.value.id)
    }
    loadGroups()
  } catch (e) {
    console.error('Failed to update group:', e)
    toast.error(t('ownerGroups.saveError', 'Failed to save group'))
  } finally {
    isSaving.value = false
  }
}

async function archiveGroup(group: OwnerGroup) {
  const ok = await customConfirm(t('ownerGroups.archiveConfirm', 'Archive this owner group? It will be removed from your list.'), {
    title: t('ownerGroups.archiveConfirmTitle', 'Archive group'),
    type: 'warning',
    confirmText: t('ownerGroups.archive', 'Archive'),
    cancelText: t('common.buttons.cancel', 'Cancel'),
  })
  if (!ok) return
  try {
    await ownerGroupApi.archiveGroup(group.id)
    toast.success(t('ownerGroups.archived', 'Group archived'))
    if (selectedGroup.value?.id === group.id) selectedGroup.value = null
    loadGroups()
  } catch (e) {
    console.error('Failed to archive group:', e)
    toast.error(t('ownerGroups.archiveError', 'Failed to archive group'))
  }
}

let searchOwnersTimeout: ReturnType<typeof setTimeout> | null = null
function onOwnerSearchInput() {
  if (searchOwnersTimeout) clearTimeout(searchOwnersTimeout)
  searchOwnersTimeout = setTimeout(() => searchOwners(), 300)
}
async function searchOwners() {
  const q = ownerSearchQuery.value.trim()
  if (q.length < 2) {
    ownerSearchResults.value = []
    return
  }
  isSearchingOwners.value = true
  try {
    const { owners } = await ownerApi.getOwners({ page: 1, page_size: 100 })
    const lower = q.toLowerCase()
    ownerSearchResults.value = owners.filter(
      (o) =>
        (o.first_name + ' ' + o.last_name).toLowerCase().includes(lower) ||
        (o.company_name || '').toLowerCase().includes(lower) ||
        (o.email || '').toLowerCase().includes(lower) ||
        (o.owner_code || '').toLowerCase().includes(lower),
    )
  } catch {
    ownerSearchResults.value = []
  } finally {
    isSearchingOwners.value = false
  }
}

function isOwnerInGroup(ownerId: string) {
  return selectedGroup.value?.members?.some((m) => m.owner_id === ownerId)
}

async function openAddMembersModal() {
  ownerSearchQuery.value = ''
  ownerSearchResults.value = []
  selectedOwnerIdsToAdd.value = new Set()
  showAddMembersModal.value = true
  isSearchingOwners.value = true
  try {
    const { owners } = await ownerApi.getOwners({ page: 1, page_size: 100 })
    ownerSearchResults.value = owners
  } catch {
    ownerSearchResults.value = []
  } finally {
    isSearchingOwners.value = false
  }
}

function toggleOwnerToAdd(ownerId: string) {
  if (isOwnerInGroup(ownerId)) return
  const set = new Set(selectedOwnerIdsToAdd.value)
  if (set.has(ownerId)) set.delete(ownerId)
  else set.add(ownerId)
  selectedOwnerIdsToAdd.value = set
}

function isSelectedToAdd(ownerId: string) {
  return selectedOwnerIdsToAdd.value.has(ownerId)
}

const selectedToAddCount = computed(() => selectedOwnerIdsToAdd.value.size)

const selectedCountLabel = computed(() =>
  t('ownerGroups.selectedCount', '{{count}} selected', { count: selectedToAddCount.value }),
)
const addSelectedButtonLabel = computed(() =>
  t('ownerGroups.addSelected', 'Add selected ({{count}})', { count: selectedToAddCount.value }),
)

async function addSelectedMembers() {
  const group = selectedGroup.value
  const ids = Array.from(selectedOwnerIdsToAdd.value)
  if (!group || ids.length === 0) return
  isAddingMembers.value = true
  try {
    const res = await ownerGroupApi.addMembers(group.id, ids)
    const count = res.added_count ?? ids.length
    toast.success(t('ownerGroups.membersAdded', '{{count}} member(s) added.', { count }))
    showAddMembersModal.value = false
    selectedOwnerIdsToAdd.value = new Set()
    loadGroupDetail(group.id)
  } catch (e) {
    console.error('Failed to add members:', e)
    toast.error(t('ownerGroups.memberAddError', 'Failed to add member'))
  } finally {
    isAddingMembers.value = false
  }
}

async function addMember(ownerId: string) {
  if (!selectedGroup.value) return
  try {
    await ownerGroupApi.addMembers(selectedGroup.value.id, [ownerId])
    toast.success(t('ownerGroups.memberAdded', 'Member added'))
    loadGroupDetail(selectedGroup.value.id)
    ownerSearchQuery.value = ''
    ownerSearchResults.value = []
  } catch (e) {
    console.error('Failed to add member:', e)
    toast.error(t('ownerGroups.memberAddError', 'Failed to add member'))
  }
}

async function removeMember(ownerId: string) {
  if (!selectedGroup.value) return
  try {
    await ownerGroupApi.removeMember(selectedGroup.value.id, ownerId)
    toast.success(t('ownerGroups.memberRemoved', 'Member removed'))
    loadGroupDetail(selectedGroup.value.id)
  } catch (e) {
    console.error('Failed to remove member:', e)
    toast.error(t('ownerGroups.memberRemoveError', 'Failed to remove member'))
  }
}

function goToOwner(ownerId: string) {
  router.push({ name: 'owner-detail', params: { id: ownerId } })
}

function getGroupTypeLabel(gt: string) {
  const key = gt === 'rule_based' ? 'ruleBased' : gt
  return t(`ownerGroups.types.${key}`, gt)
}

onMounted(() => {
  loadGroups()
})
</script>

<template>
  <div class="relative max-w-7xl mx-auto">
    <PageHeader
      :title="t('ownerGroups.title', 'Owner Groups')"
      :description="t('ownerGroups.description', 'Organize owners into groups for bulk operations.')"
      :breadcrumbs="breadcrumbItems"
    >
      <template #actions>
        <Button variant="default" class="gap-2" @click="openCreateModal">
          <Plus class="h-4 w-4" />
          {{ t('ownerGroups.create', 'Create group') }}
        </Button>
      </template>
    </PageHeader>

    <!-- Back from detail -->
    <div v-if="selectedGroup" class="mb-4">
      <Button variant="ghost" size="sm" class="gap-2" @click="selectedGroup = null">
        <ArrowLeft class="h-4 w-4" />
        {{ t('ownerGroups.backToList', 'Back to groups') }}
      </Button>
    </div>

    <!-- Detail panel -->
    <Card v-if="selectedGroup" class="mb-6">
      <CardHeader class="flex flex-row items-center justify-between">
        <CardTitle class="flex items-center gap-2">
          <Users class="h-5 w-5" />
          {{ selectedGroup.name }}
        </CardTitle>
        <div class="flex gap-2">
          <Button variant="default" size="sm" :disabled="selectedGroup.is_system" class="gap-2" @click="openAddMembersModal">
            <UserPlus class="h-4 w-4" />
            {{ t('ownerGroups.addMembers', 'Add members') }}
          </Button>
          <Button variant="outline" size="sm" :disabled="selectedGroup.is_system" @click="openEditModal(selectedGroup)">
            <Pencil class="h-4 w-4" />
            {{ t('common.buttons.edit', 'Edit') }}
          </Button>
          <Button variant="outline" size="sm" :disabled="selectedGroup.is_system" @click="archiveGroup(selectedGroup)">
            <Archive class="h-4 w-4" />
            {{ t('ownerGroups.archive', 'Archive') }}
          </Button>
        </div>
      </CardHeader>
      <CardContent class="space-y-4">
        <p v-if="selectedGroup.description" class="text-sm text-zinc-600">{{ selectedGroup.description }}</p>
        <p class="text-xs text-zinc-500">
          {{ getGroupTypeLabel(selectedGroup.group_type) }} · {{ selectedGroup.members?.length ?? 0 }} {{ t('ownerGroups.members', 'members') }}
        </p>

        <!-- Quick add one (inline search) -->
        <div class="border-t pt-4">
          <h4 class="text-sm font-medium text-zinc-900 mb-2">{{ t('ownerGroups.quickAddOne', 'Quick add one') }}</h4>
          <div class="relative max-w-md">
            <input
              v-model="ownerSearchQuery"
              type="text"
              class="w-full rounded-lg border border-zinc-300 pl-4 pr-4 py-2 text-sm"
              :placeholder="t('ownerGroups.searchOwners', 'Search owners by name or email...')"
              @input="onOwnerSearchInput"
            />
            <div
              v-if="ownerSearchResults.length > 0 && ownerSearchQuery.length >= 2"
              class="absolute z-10 mt-1 w-full max-h-48 overflow-y-auto rounded-lg border bg-white shadow-lg"
            >
              <button
                v-for="owner in ownerSearchResults"
                :key="owner.id"
                type="button"
                class="w-full text-left px-4 py-2 text-sm hover:bg-zinc-50 flex items-center justify-between"
                :disabled="isOwnerInGroup(owner.id)"
                :class="{ 'opacity-50 cursor-not-allowed': isOwnerInGroup(owner.id) }"
                @click="addMember(owner.id)"
              >
                <span>{{ owner.company_name || `${owner.first_name} ${owner.last_name}` }}</span>
                <span v-if="isOwnerInGroup(owner.id)" class="text-xs text-zinc-400">{{ t('ownerGroups.alreadyAdded', 'Already added') }}</span>
              </button>
            </div>
          </div>
        </div>

        <!-- Members list -->
        <div class="border-t pt-4">
          <h4 class="text-sm font-medium text-zinc-900 mb-2">{{ t('ownerGroups.members', 'Members') }}</h4>
          <div v-if="isDetailLoading" class="py-4 text-center text-sm text-zinc-500">{{ t('common.loading', 'Loading...') }}</div>
          <ul v-else-if="selectedGroup.members?.length" class="divide-y divide-zinc-200 rounded-lg border">
            <li
              v-for="m in selectedGroup.members"
              :key="m.id"
              class="flex items-center justify-between px-4 py-3 hover:bg-zinc-50"
            >
              <div class="flex items-center gap-2">
                <span class="font-medium text-zinc-900">{{ m.owner_name || m.owner_id }}</span>
                <span v-if="m.owner_email" class="text-sm text-zinc-500">{{ m.owner_email }}</span>
              </div>
              <div class="flex items-center gap-2">
                <Button variant="ghost" size="sm" @click="goToOwner(m.owner_id)">{{ t('common.buttons.view', 'View') }}</Button>
                <Button variant="ghost" size="sm" class="text-red-600" :disabled="selectedGroup.is_system" @click="removeMember(m.owner_id)">
                  <UserMinus class="h-4 w-4" />
                </Button>
              </div>
            </li>
          </ul>
          <p v-else class="text-sm text-zinc-500 py-2">{{ t('ownerGroups.noMembers', 'No members yet.') }}</p>
        </div>
      </CardContent>
    </Card>

    <!-- List -->
    <Card v-if="!selectedGroup">
      <CardHeader class="flex flex-row items-center justify-between">
        <CardTitle>{{ t('ownerGroups.listTitle', 'Groups') }}</CardTitle>
        <div class="flex items-center gap-2">
          <div class="relative">
            <input
              v-model="searchQuery"
              type="text"
              class="w-full sm:w-64 rounded-lg border border-zinc-300 pl-10 pr-4 py-2 text-sm"
              :placeholder="t('ownerGroups.searchGroups', 'Search groups...')"
              @keydown.enter="loadGroups"
            />
          </div>
        </div>
      </CardHeader>
      <CardContent>
        <div v-if="isLoading" class="py-12 text-center text-sm text-zinc-500">{{ t('common.loading', 'Loading...') }}</div>
        <div v-else-if="filteredGroups.length === 0" class="py-12 text-center text-zinc-500">
          <Users class="mx-auto h-12 w-12 text-zinc-400 mb-2" />
          <p>{{ t('ownerGroups.noGroups', 'No owner groups yet.') }}</p>
          <p class="text-sm mt-1">{{ t('ownerGroups.noGroupsDescription', 'Create a group to organize owners for statements and reporting.') }}</p>
          <Button variant="default" class="mt-4 gap-2" @click="openCreateModal">
            <Plus class="h-4 w-4" />
            {{ t('ownerGroups.create', 'Create group') }}
          </Button>
        </div>
        <div v-else class="overflow-x-auto">
          <table class="w-full">
            <thead class="bg-zinc-50 border-b text-left text-xs font-medium text-zinc-500 uppercase">
              <tr>
                <th class="px-4 py-3">{{ t('ownerGroups.name', 'Name') }}</th>
                <th class="hidden sm:table-cell px-4 py-3">{{ t('ownerGroups.type', 'Type') }}</th>
                <th class="px-4 py-3">{{ t('ownerGroups.members', 'Members') }}</th>
                <th class="hidden sm:table-cell px-4 py-3">{{ t('ownerGroups.status', 'Status') }}</th>
                <th class="px-4 py-3">{{ t('common.actions', 'Actions') }}</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-zinc-200">
              <tr
                v-for="g in filteredGroups"
                :key="g.id"
                class="hover:bg-zinc-50 cursor-pointer"
                @click="loadGroupDetail(g.id)"
              >
                <td class="px-4 py-3 font-medium text-zinc-900">{{ g.name }}</td>
                <td class="hidden sm:table-cell px-4 py-3 text-sm text-zinc-600">{{ getGroupTypeLabel(g.group_type) }}</td>
                <td class="px-4 py-3 text-sm">{{ g.member_count ?? 0 }}</td>
                <td class="hidden sm:table-cell px-4 py-3">
                  <span
                    :class="g.status === 'active' ? 'bg-green-100 text-green-800' : 'bg-zinc-100 text-zinc-600'"
                    class="inline-flex px-2 py-0.5 rounded text-xs font-medium"
                  >
                    {{ g.status }}
                  </span>
                </td>
                <td class="px-4 py-3" @click.stop>
                  <Button variant="ghost" size="sm" @click="openEditModal(g)">{{ t('common.buttons.edit', 'Edit') }}</Button>
                  <Button variant="ghost" size="sm" class="text-red-600" :disabled="g.is_system" @click="archiveGroup(g)">{{ t('ownerGroups.archive', 'Archive') }}</Button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </CardContent>
    </Card>

    <!-- Create modal -->
    <div
      v-if="showCreateModal"
      class="fixed inset-0 z-50 flex items-center justify-center bg-zinc-900/30"
      @click.self="showCreateModal = false"
    >
      <div class="bg-white rounded-lg shadow-xl max-w-md w-full mx-4 p-6">
        <h3 class="text-lg font-semibold text-zinc-900 mb-4">{{ t('ownerGroups.create', 'Create group') }}</h3>
        <div class="space-y-4">
          <div>
            <label class="block text-sm font-medium text-zinc-700 mb-1">{{ t('ownerGroups.name', 'Name') }} *</label>
            <input v-model="formName" type="text" class="w-full rounded-lg border border-zinc-300 px-3 py-2 text-sm" />
          </div>
          <div>
            <label class="block text-sm font-medium text-zinc-700 mb-1">{{ t('ownerGroups.descriptionLabel', 'Description') }}</label>
            <textarea v-model="formDescription" rows="2" class="w-full rounded-lg border border-zinc-300 px-3 py-2 text-sm" />
          </div>
          <div>
            <label class="block text-sm font-medium text-zinc-700 mb-1">{{ t('ownerGroups.type', 'Type') }}</label>
            <select v-model="formType" class="w-full rounded-lg border border-zinc-300 px-3 py-2 text-sm">
              <option value="manual">{{ t('ownerGroups.types.manual', 'Manual') }}</option>
              <option value="rule_based">{{ t('ownerGroups.types.ruleBased', 'Rule-based') }}</option>
              <option value="hybrid">{{ t('ownerGroups.types.hybrid', 'Hybrid') }}</option>
            </select>
          </div>
        </div>
        <div class="mt-6 flex justify-end gap-2">
          <Button variant="outline" @click="showCreateModal = false">{{ t('common.buttons.cancel', 'Cancel') }}</Button>
          <Button variant="default" :disabled="isSaving" @click="saveCreate">{{ isSaving ? t('common.saving', 'Saving...') : t('ownerGroups.create', 'Create group') }}</Button>
        </div>
      </div>
    </div>

    <!-- Edit modal -->
    <div
      v-if="showEditModal"
      class="fixed inset-0 z-50 flex items-center justify-center bg-zinc-900/30"
      @click.self="showEditModal = false"
    >
      <div class="bg-white rounded-lg shadow-xl max-w-md w-full mx-4 p-6">
        <h3 class="text-lg font-semibold text-zinc-900 mb-4">{{ t('ownerGroups.edit', 'Edit group') }}</h3>
        <div class="space-y-4">
          <div>
            <label class="block text-sm font-medium text-zinc-700 mb-1">{{ t('ownerGroups.name', 'Name') }} *</label>
            <input v-model="formName" type="text" class="w-full rounded-lg border border-zinc-300 px-3 py-2 text-sm" />
          </div>
          <div>
            <label class="block text-sm font-medium text-zinc-700 mb-1">{{ t('ownerGroups.descriptionLabel', 'Description') }}</label>
            <textarea v-model="formDescription" rows="2" class="w-full rounded-lg border border-zinc-300 px-3 py-2 text-sm" />
          </div>
        </div>
        <div class="mt-6 flex justify-end gap-2">
          <Button variant="outline" @click="showEditModal = false">{{ t('common.buttons.cancel', 'Cancel') }}</Button>
          <Button variant="default" :disabled="isSaving" @click="saveEdit">{{ isSaving ? t('common.saving', 'Saving...') : t('common.save', 'Save') }}</Button>
        </div>
      </div>
    </div>

    <!-- Add members modal -->
    <div
      v-if="showAddMembersModal && selectedGroup"
      class="fixed inset-0 z-50 flex items-center justify-center bg-zinc-900/30 p-4"
      @click.self="showAddMembersModal = false"
    >
      <div class="bg-white rounded-lg shadow-xl max-w-lg w-full max-h-[85vh] flex flex-col">
        <div class="p-4 border-b border-zinc-200">
          <h3 class="text-lg font-semibold text-zinc-900">{{ t('ownerGroups.addMembersToGroup', 'Add members to group') }}</h3>
          <p class="text-sm text-zinc-500 mt-0.5">{{ selectedGroup.name }}</p>
        </div>
        <div class="p-4 border-b border-zinc-200">
          <div class="relative">
            <input
              v-model="ownerSearchQuery"
              type="text"
              class="w-full rounded-lg border border-zinc-300 pl-4 pr-4 py-2 text-sm"
              :placeholder="t('ownerGroups.searchOwners', 'Search owners by name or email...')"
              @input="onOwnerSearchInput"
            />
          </div>
          <p class="text-xs text-zinc-500 mt-2">{{ t('ownerGroups.addMembersHint', 'Search and select owners, then click Add selected.') }}</p>
        </div>
        <div class="flex-1 overflow-y-auto p-4 min-h-[200px]">
          <div v-if="isSearchingOwners" class="py-8 text-center text-sm text-zinc-500">{{ t('common.loading', 'Loading...') }}</div>
          <div v-else-if="ownerSearchResults.length === 0" class="py-8 text-center text-sm text-zinc-500">
            {{ ownerSearchQuery.length >= 2 ? t('ownerGroups.noOwnersMatch', 'No owners match your search.') : t('ownerGroups.typeToSearch', 'Type to search owners.') }}
          </div>
          <ul v-else class="space-y-1">
            <li
              v-for="owner in ownerSearchResults"
              :key="owner.id"
              class="flex items-center gap-3 rounded-lg border p-3"
              :class="isOwnerInGroup(owner.id) ? 'bg-zinc-50 border-zinc-200' : 'hover:bg-zinc-50'"
            >
              <input
                v-if="!isOwnerInGroup(owner.id)"
                type="checkbox"
                :checked="isSelectedToAdd(owner.id)"
                class="h-4 w-4 rounded border-zinc-300 text-primary focus:ring-primary"
                @change="toggleOwnerToAdd(owner.id)"
              />
              <span v-else class="w-4 h-4 flex items-center justify-center text-zinc-400" :title="$t('ownerGroups.alreadyInGroup')">✓</span>
              <div class="flex-1 min-w-0">
                <p class="font-medium text-zinc-900 truncate">{{ owner.company_name || `${owner.first_name} ${owner.last_name}`.trim() || t('common.unknown', 'Unknown') }}</p>
                <p v-if="owner.email" class="text-xs text-zinc-500 truncate">{{ owner.email }}</p>
                <p v-if="owner.owner_code" class="text-xs text-zinc-400 font-mono">{{ owner.owner_code }}</p>
              </div>
              <span v-if="isOwnerInGroup(owner.id)" class="text-xs text-zinc-500 shrink-0">{{ t('ownerGroups.alreadyInGroup', 'In group') }}</span>
            </li>
          </ul>
        </div>
        <div class="p-4 border-t border-zinc-200 flex items-center justify-between gap-4">
          <p class="text-sm text-zinc-600">
            <span v-if="selectedToAddCount > 0">{{ selectedCountLabel }}</span>
            <span v-else>{{ t('ownerGroups.selectOwnersToAdd', 'Select owners to add.') }}</span>
          </p>
          <div class="flex gap-2">
            <Button variant="outline" @click="showAddMembersModal = false">{{ t('common.buttons.cancel', 'Cancel') }}</Button>
            <Button variant="default" :disabled="selectedToAddCount === 0 || isAddingMembers" class="gap-2" @click="addSelectedMembers">
              <UserPlus v-if="!isAddingMembers" class="h-4 w-4" />
              <span v-else class="inline-block h-4 w-4 animate-spin rounded-full border-2 border-white border-t-transparent" />
              {{ isAddingMembers ? t('common.loading', 'Adding...') : addSelectedButtonLabel }}
            </Button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
