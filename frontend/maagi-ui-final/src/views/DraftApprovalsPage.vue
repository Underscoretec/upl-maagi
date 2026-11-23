<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useTranslation } from 'i18next-vue'
import { CheckCircle, XCircle, FileText, Building, Users, CheckSquare, Square } from 'lucide-vue-next'
import { propertyApi } from '@/services/propertyApi'
import { ownerApi } from '@/services/ownerApi'
import type { Property } from '@/types/property'
import type { Owner } from '@/types/owner'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { useToast } from '@/composables/useToast'

import PageHeader from '@/components/ui/PageHeader.vue'
import { customConfirm } from '@/utils/confirm'

const { t } = useTranslation()
const toast = useToast()

const activeTab = ref<'properties' | 'owners'>('properties')
const draftProperties = ref<Property[]>([])
const draftOwners = ref<Owner[]>([])
const selectedPropertyIds = ref<Set<string>>(new Set())
const selectedOwnerIds = ref<Set<string>>(new Set())
const isLoading = ref(true)
const isProcessing = ref(false)

// Required documents
const requiredPropertyDocs = ['title_deed', 'survey_plan', 'building_permit']
const requiredOwnerDocs = ['identity_card', 'title_deed', 'bank_statement']

onMounted(async () => {
  await Promise.all([fetchDraftProperties(), fetchDraftOwners()])
})

const fetchDraftProperties = async () => {
  isLoading.value = true
  try {
    // Fetch both inactive (draft) and under_construction properties
    const [draftResponse, underConstructionResponse] = await Promise.all([
      propertyApi.getProperties({ status: 'inactive', page_size: 100 }).catch((err) => {
        console.warn('Failed to fetch inactive properties:', err)
        return {
          success: true,
          data: { properties: [], total: 0 },
        }
      }),
      propertyApi.getProperties({ status: 'under_construction', page_size: 100 }).catch((err) => {
        console.warn('Failed to fetch under_construction properties:', err)
        return {
          success: true,
          data: { properties: [], total: 0 },
        }
      }),
    ])

    // Combine both lists
    const draftProps = draftResponse.data?.properties || []
    const underConstructionProps = underConstructionResponse.data?.properties || []
    draftProperties.value = [...draftProps, ...underConstructionProps]
  } catch (error) {
    console.error('Failed to fetch draft properties:', error)
    draftProperties.value = []
  } finally {
    isLoading.value = false
  }
}

const fetchDraftOwners = async () => {
  isLoading.value = true
  try {
    // Fetch all owners and filter by verification_status: 'pending' on client side
    // since ownerApi doesn't support verification_status filter yet
    const response = await ownerApi.getOwners({ page_size: 100 })
    const allOwners = response.owners || []
    draftOwners.value = allOwners.filter((owner) => owner.verification_status === 'pending')
  } catch (error) {
    console.error('Failed to fetch draft owners:', error)
    draftOwners.value = []
  } finally {
    isLoading.value = false
  }
}

const togglePropertySelection = (propertyId: string) => {
  const next = new Set(selectedPropertyIds.value)
  if (next.has(propertyId)) {
    next.delete(propertyId)
  } else {
    next.add(propertyId)
  }
  selectedPropertyIds.value = next
}

const toggleOwnerSelection = (ownerId: string) => {
  const next = new Set(selectedOwnerIds.value)
  if (next.has(ownerId)) {
    next.delete(ownerId)
  } else {
    next.add(ownerId)
  }
  selectedOwnerIds.value = next
}

const selectAllProperties = () => {
  if (selectedPropertyIds.value.size === draftProperties.value.length) {
    selectedPropertyIds.value = new Set()
  } else {
    selectedPropertyIds.value = new Set(draftProperties.value.map((p) => p.id))
  }
}

const selectAllOwners = () => {
  if (selectedOwnerIds.value.size === draftOwners.value.length) {
    selectedOwnerIds.value = new Set()
  } else {
    selectedOwnerIds.value = new Set(draftOwners.value.map((o) => o.id))
  }
}

const setOnlyPropertySelection = (propertyId: string) => {
  selectedPropertyIds.value = new Set([propertyId])
}

const setOnlyOwnerSelection = (ownerId: string) => {
  selectedOwnerIds.value = new Set([ownerId])
}

const clearSelectionProperties = () => {
  selectedPropertyIds.value = new Set()
}

const clearSelectionOwners = () => {
  selectedOwnerIds.value = new Set()
}

const showBulkActionsProperties = computed(() => selectedPropertyIds.value.size > 0)
const showBulkActionsOwners = computed(() => selectedOwnerIds.value.size > 0)
const isSelectingAllProperties = computed(
  () =>
    draftProperties.value.length > 0 &&
    selectedPropertyIds.value.size === draftProperties.value.length &&
    draftProperties.value.every((p) => selectedPropertyIds.value.has(p.id)),
)
const isSelectingAllOwners = computed(
  () =>
    draftOwners.value.length > 0 &&
    selectedOwnerIds.value.size === draftOwners.value.length &&
    draftOwners.value.every((o) => selectedOwnerIds.value.has(o.id)),
)

const getMissingDocs = (item: Property | Owner, type: 'property' | 'owner') => {
  const metadata = (item as unknown as { metadata?: { documents?: Record<string, boolean> } })?.metadata
  const docs = metadata?.documents || {}
  // If backend doesn't send document flags, we can't know; treat as no missing docs so approve is possible
  if (Object.keys(docs).length === 0) {
    return []
  }
  const required = type === 'property' ? requiredPropertyDocs : requiredOwnerDocs
  return required.filter((doc) => !docs[`has_${doc}`])
}

const hasAllRequiredDocs = (item: Property | Owner, type: 'property' | 'owner') => {
  return getMissingDocs(item, type).length === 0
}

const canApproveProperty = (property: Property) => {
  return hasAllRequiredDocs(property, 'property')
}

const canApproveOwner = (owner: Owner) => {
  return hasAllRequiredDocs(owner, 'owner')
}

const selectedPropertiesCount = computed(() => selectedPropertyIds.value.size)
const selectedOwnersCount = computed(() => selectedOwnerIds.value.size)

const approvablePropertiesCount = computed(() => {
  return Array.from(selectedPropertyIds.value).filter((id) => {
    const property = draftProperties.value.find((p) => p.id === id)
    return property && canApproveProperty(property)
  }).length
})

const approvableOwnersCount = computed(() => {
  return Array.from(selectedOwnerIds.value).filter((id) => {
    const owner = draftOwners.value.find((o) => o.id === id)
    return owner && canApproveOwner(owner)
  }).length
})

const handleBulkApproveProperties = async () => {
  if (selectedPropertiesCount.value === 0) return

  const confirmMessage = t('admin.draftApprovals.confirmApproveProperties', {
    count: approvablePropertiesCount.value,
  })
  const confirmed = await customConfirm(confirmMessage, {
    title: t('admin.draftApprovals.approveTitle', 'Approve Properties'),
    type: 'default',
    confirmText: t('common.buttons.approve', 'Approve'),
    cancelText: t('common.buttons.cancel', 'Cancel'),
  })
  if (!confirmed) return

  isProcessing.value = true
  try {
    const propertyIds = Array.from(selectedPropertyIds.value).filter((id) => {
      const property = draftProperties.value.find((p) => p.id === id)
      return property && canApproveProperty(property)
    })

    await Promise.all(
      propertyIds.map((id) =>
        propertyApi.changePropertyStatus(id, 'available', t('admin.draftApprovals.approvedReason', 'Approved from draft approvals')),
      ),
    )

    selectedPropertyIds.value = new Set()
    await fetchDraftProperties()
    toast.success(
      t('admin.draftApprovals.propertiesApprovedSuccess', { count: propertyIds.length }),
    )
  } catch (error) {
    console.error('Failed to approve properties:', error)
    toast.error(t('admin.draftApprovals.approveFailed'))
  } finally {
    isProcessing.value = false
  }
}

const handleBulkApproveOwners = async () => {
  if (selectedOwnersCount.value === 0) return

  const confirmMessage = t('admin.draftApprovals.confirmApproveOwners', {
    count: approvableOwnersCount.value,
  })
  const confirmed = await customConfirm(confirmMessage, {
    title: t('admin.draftApprovals.approveTitle', 'Approve Properties'),
    type: 'default',
    confirmText: t('common.buttons.approve', 'Approve'),
    cancelText: t('common.buttons.cancel', 'Cancel'),
  })
  if (!confirmed) return

  isProcessing.value = true
  try {
    const ownerIds = Array.from(selectedOwnerIds.value).filter((id) => {
      const owner = draftOwners.value.find((o) => o.id === id)
      return owner && canApproveOwner(owner)
    })

    // POST /owners/:id/verify is the canonical approval path. The previous
    // pattern of patching `verification_status` via updateOwner was a no-op
    // because the backend's UpdateOwner DTO doesn't honour that field.
    await Promise.all(ownerIds.map((id) => ownerApi.verifyOwner(id)))

    selectedOwnerIds.value = new Set()
    await fetchDraftOwners()
    toast.success(t('admin.draftApprovals.ownersApprovedSuccess', { count: ownerIds.length }))
  } catch (error) {
    console.error('Failed to approve owners:', error)
    toast.error(t('admin.draftApprovals.approveFailed'))
  } finally {
    isProcessing.value = false
  }
}

const handleRejectProperty = async (propertyId: string) => {
  const confirmed = await customConfirm(
    t('admin.draftApprovals.confirmReject', 'Are you sure you want to reject this?'),
    {
      title: t('admin.draftApprovals.rejectTitle', 'Reject'),
      type: 'danger',
      confirmText: t('common.buttons.reject', 'Reject'),
      cancelText: t('common.buttons.cancel', 'Cancel'),
    }
  )
  if (!confirmed) return

  try {
    await propertyApi.changePropertyStatus(
      propertyId,
      'inactive',
      t('admin.draftApprovals.rejectedReason', 'Rejected from draft approvals'),
    )
    await fetchDraftProperties()
    toast.success(t('admin.draftApprovals.propertyRejected', 'Property kept as draft'))
  } catch (error) {
    console.error('Failed to reject property:', error)
    toast.error(t('admin.draftApprovals.approveFailed'))
  }
}

const handleRejectOwner = async (ownerId: string) => {
  const confirmed = await customConfirm(
    t('admin.draftApprovals.confirmReject', 'Are you sure you want to reject this?'),
    {
      title: t('admin.draftApprovals.rejectTitle', 'Reject'),
      type: 'danger',
      confirmText: t('common.buttons.reject', 'Reject'),
      cancelText: t('common.buttons.cancel', 'Cancel'),
    }
  )
  if (!confirmed) return

  try {
    await ownerApi.rejectOwner(ownerId)
    await fetchDraftOwners()
  } catch (error) {
    console.error('Failed to reject owner:', error)
  }
}

const formatDocName = (docKey: string) => {
  return docKey
    .replace('has_', '')
    .split('_')
    .map((word) => word.charAt(0).toUpperCase() + word.slice(1))
    .join(' ')
}
</script>

<template>
  <div class="max-w-7xl mx-auto">
    <!-- Header -->
    <PageHeader
      :title="t('admin.draftApprovals.title')"
      :description="t('admin.draftApprovals.description')"
      :breadcrumbs="[{ label: t('admin.draftApprovals.title') }]"
    />

    <!-- Summary Cards -->
    <div class="grid grid-cols-1 md:grid-cols-2 gap-4 mb-6">
      <Card class="bg-yellow-50 dark:bg-yellow-950/10 border-yellow-200 dark:border-yellow-800">
        <CardContent class="pt-6">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-sm text-yellow-700 dark:text-yellow-600 font-medium mb-1">
                {{ t('admin.draftApprovals.draftProperties') }}
              </p>
              <p class="text-3xl font-bold text-yellow-900 dark:text-yellow-700">
                {{ draftProperties.length }}
              </p>
            </div>
            <Building class="w-10 h-10 text-yellow-600 dark:text-yellow-500" />
          </div>
        </CardContent>
      </Card>

      <Card class="bg-primary-50 dark:bg-primary-700/10 border-primary-200 dark:border-primary-800">
        <CardContent class="pt-6">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-sm text-primary-700 dark:text-primary font-medium mb-1">
                {{ t('admin.draftApprovals.pendingOwners') }}
              </p>
              <p class="text-3xl font-bold text-primary-700 dark:text-primary-700">
                {{ draftOwners.length }}
              </p>
            </div>
            <Users class="w-10 h-10 text-primary dark:text-primary-500" />
          </div>
        </CardContent>
      </Card>
    </div>

    <!-- Tabs -->
    <div class="border-b border-border mb-6">
      <nav class="flex space-x-4" :aria-label="$t('common.tabs')">
        <button
          @click="activeTab = 'properties'"
          :class="[
            'flex items-center gap-2 py-2 px-4 text-sm font-medium rounded-t-md transition-colors',
            activeTab === 'properties'
              ? 'text-primary border-b-2 border-primary'
              : 'text-muted-foreground hover:text-foreground',
          ]"
        >
          <Building class="w-4 h-4" />
          <span>{{ t('admin.draftApprovals.properties') }}</span>
          <span
            v-if="draftProperties.length > 0"
            class="inline-flex items-center justify-center min-w-6 px-2 py-0.5 text-xs font-medium rounded-full bg-muted text-muted-foreground ml-1"
          >
            {{ draftProperties.length }}
          </span>
        </button>

        <button
          @click="activeTab = 'owners'"
          :class="[
            'flex items-center gap-2 py-2 px-4 text-sm font-medium rounded-t-md transition-colors',
            activeTab === 'owners'
              ? 'text-primary border-b-2 border-primary'
              : 'text-muted-foreground hover:text-foreground',
          ]"
        >
          <Users class="w-4 h-4" />
          <span>{{ t('admin.draftApprovals.owners') }}</span>
          <span
            v-if="draftOwners.length > 0"
            class="inline-flex items-center justify-center min-w-6 px-2 py-0.5 text-xs font-medium rounded-full bg-muted text-muted-foreground ml-1"
          >
            {{ draftOwners.length }}
          </span>
        </button>
      </nav>
    </div>

    <!-- Tab Content -->
    <div v-if="activeTab === 'properties'" class="mt-6">
      <!-- Bulk Actions Toolbar (Lease Management style) -->
      <div
        v-if="showBulkActionsProperties"
        class="bg-primary text-white rounded-lg p-4 mb-6 flex items-center justify-between shadow-sm"
      >
        <div class="flex items-center gap-4">
          <span class="text-sm font-medium">
            {{ selectedPropertyIds.size }} {{ t('admin.draftApprovals.selected', 'selected') }}
          </span>
          <button
            @click="handleBulkApproveProperties"
            :disabled="approvablePropertiesCount === 0 || isProcessing"
            class="px-4 py-1.5 bg-white text-primary rounded text-sm font-medium hover:bg-white/90 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
          >
            {{ isProcessing ? t('common.updating', 'Updating...') : t('admin.draftApprovals.approveSelected', 'Approve Selected') }} ({{ approvablePropertiesCount }})
          </button>
        </div>
        <button
          @click="clearSelectionProperties"
          class="text-sm text-white/80 hover:text-white underline"
        >
          {{ t('admin.draftApprovals.clearSelection', 'Clear selection') }}
        </button>
      </div>

      <!-- Properties Tab Content -->
      <Card>
        <CardHeader>
          <CardTitle>{{ t('admin.draftApprovals.draftProperties') }}</CardTitle>
          <CardDescription>{{ t('admin.draftApprovals.description') }}</CardDescription>
        </CardHeader>
        <CardContent>
          <!-- Loading State -->
          <div v-if="isLoading" class="flex items-center justify-center py-12">
            <div
              class="animate-spin rounded-full h-12 w-12 border-4 border-border border-t-primary"
            ></div>
          </div>

          <!-- Empty State -->
          <div v-else-if="draftProperties.length === 0" class="text-center py-12">
            <FileText class="w-12 h-12 text-muted-foreground mx-auto mb-4" />
            <p class="text-muted-foreground">{{ t('admin.draftApprovals.noDraftProperties') }}</p>
          </div>

          <!-- Properties List -->
          <div v-else class="space-y-4">
            <!-- Select all row -->
            <div class="flex items-center gap-3 pb-3 border-b border-zinc-200">
              <button
                type="button"
                @click="selectAllProperties()"
                class="p-1 hover:bg-zinc-200 rounded transition-colors"
                :title="isSelectingAllProperties ? t('leases.bulk.deselectAll', 'Deselect all') : t('leases.bulk.selectAll', 'Select all')"
              >
                <CheckSquare v-if="isSelectingAllProperties" class="w-4 h-4 text-primary" />
                <Square v-else class="w-4 h-4 text-zinc-400" />
              </button>
              <span class="text-sm font-medium text-zinc-600">
                {{ t('admin.draftApprovals.selectAll', 'Select All') }}
              </span>
            </div>
            <Card
              v-for="property in draftProperties"
              :key="property.id"
              class="hover:border-border transition-colors"
              :class="{ 'bg-zinc-50 border-primary/20': selectedPropertyIds.has(property.id) }"
            >
              <CardContent class="pt-6">
                <div class="flex items-start gap-4">
                  <button
                    type="button"
                    @click="togglePropertySelection(property.id)"
                    class="p-1 mt-0.5 hover:bg-zinc-200 rounded transition-colors shrink-0"
                    :title="selectedPropertyIds.has(property.id) ? t('leases.bulk.deselectAll', 'Deselect') : t('leases.bulk.selectAll', 'Select all')"
                  >
                    <CheckSquare v-if="selectedPropertyIds.has(property.id)" class="w-4 h-4 text-primary" />
                    <Square v-else class="w-4 h-4 text-zinc-400" />
                  </button>

                  <div class="flex-1">
                    <div class="flex items-start justify-between mb-3">
                      <div>
                        <h3 class="text-lg font-semibold text-foreground mb-1">
                          {{ property.title }}
                        </h3>
                        <p class="text-sm text-muted-foreground">
                          {{ property.property_type }} • {{ property.city }},
                          {{ property.country }}
                        </p>
                      </div>
                      <span
                        :class="[
                          'inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium border',
                          canApproveProperty(property)
                            ? 'bg-primary/10 text-primary border-primary/20'
                            : 'bg-destructive/10 text-destructive border-destructive/20',
                        ]"
                      >
                        {{
                          canApproveProperty(property)
                            ? t('admin.draftApprovals.readyToApprove')
                            : t('admin.draftApprovals.missingDocs')
                        }}
                      </span>
                    </div>

                    <div class="border-t border-border my-4"></div>

                    <!-- Document Checklist -->
                    <div class="bg-muted/30 rounded-lg p-3 mb-4">
                      <p class="text-xs font-semibold text-foreground mb-3">
                        {{ t('admin.draftApprovals.requiredDocuments') }}:
                      </p>
                      <div class="grid grid-cols-1 sm:grid-cols-3 gap-2">
                        <div
                          v-for="doc in requiredPropertyDocs"
                          :key="doc"
                          class="flex items-center gap-2"
                        >
                          <CheckCircle
                            v-if="((property as unknown as { metadata?: { documents?: Record<string, boolean> } })?.metadata?.documents?.[`has_${doc}`])"
                            class="w-4 h-4 text-primary"
                          />
                          <XCircle v-else class="w-4 h-4 text-destructive" />
                          <span class="text-xs text-foreground">{{ formatDocName(doc) }}</span>
                        </div>
                      </div>
                    </div>

                    <!-- Actions -->
                    <div class="flex items-center gap-2">
                      <button
                        v-if="canApproveProperty(property)"
                        @click="
                          () => {
                            setOnlyPropertySelection(property.id)
                            handleBulkApproveProperties()
                          }
                        "
                        class="inline-flex items-center gap-2 px-3 py-1.5 text-sm font-medium rounded-md bg-primary text-white hover:bg-primary/90 transition-colors"
                      >
                        <CheckCircle class="w-4 h-4" />
                        {{ t('admin.draftApprovals.approve') }}
                      </button>
                      <button
                        @click="handleRejectProperty(property.id)"
                        class="inline-flex items-center px-3 py-1.5 text-sm font-medium rounded-md border border-zinc-200/60 hover:bg-accent transition-colors"
                      >
                        {{ t('admin.draftApprovals.reject') }}
                      </button>
                    </div>
                  </div>
                </div>
              </CardContent>
            </Card>
          </div>
        </CardContent>
      </Card>
    </div>

    <!-- Owners Tab Content -->
    <div v-else-if="activeTab === 'owners'" class="mt-6">
      <!-- Bulk Actions Toolbar (Lease Management style) -->
      <div
        v-if="showBulkActionsOwners"
        class="bg-primary text-white rounded-lg p-4 mb-6 flex items-center justify-between shadow-sm"
      >
        <div class="flex items-center gap-4">
          <span class="text-sm font-medium">
            {{ selectedOwnerIds.size }} {{ t('admin.draftApprovals.selected', 'selected') }}
          </span>
          <button
            @click="handleBulkApproveOwners"
            :disabled="approvableOwnersCount === 0 || isProcessing"
            class="px-4 py-1.5 bg-white text-primary rounded text-sm font-medium hover:bg-white/90 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
          >
            {{ isProcessing ? t('common.updating', 'Updating...') : t('admin.draftApprovals.approveSelected', 'Approve Selected') }} ({{ approvableOwnersCount }})
          </button>
        </div>
        <button
          @click="clearSelectionOwners"
          class="text-sm text-white/80 hover:text-white underline"
        >
          {{ t('admin.draftApprovals.clearSelection', 'Clear selection') }}
        </button>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>{{ t('admin.draftApprovals.pendingOwners') }}</CardTitle>
          <CardDescription>
            {{ t('admin.draftApprovals.description') }}
          </CardDescription>
          <p class="text-xs text-amber-600 dark:text-amber-500 mt-2 bg-amber-50 dark:bg-amber-950/30 px-3 py-2 rounded border border-amber-200 dark:border-amber-800">
            {{ t('admin.draftApprovals.ownerVerificationBackendNote') }}
          </p>
        </CardHeader>
        <CardContent>
          <!-- Loading State -->
          <div v-if="isLoading" class="flex items-center justify-center py-12">
            <div
              class="animate-spin rounded-full h-12 w-12 border-4 border-border border-t-primary"
            ></div>
          </div>

          <!-- Empty State -->
          <div v-else-if="draftOwners.length === 0" class="text-center py-12">
            <FileText class="w-12 h-12 text-muted-foreground mx-auto mb-4" />
            <p class="text-muted-foreground">{{ t('admin.draftApprovals.noPendingOwners') }}</p>
          </div>

          <!-- Owners List -->
          <div v-else class="space-y-4">
            <!-- Select all row -->
            <div class="flex items-center gap-3 pb-3 border-b border-zinc-200">
              <button
                type="button"
                @click="selectAllOwners()"
                class="p-1 hover:bg-zinc-200 rounded transition-colors"
                :title="isSelectingAllOwners ? t('leases.bulk.deselectAll', 'Deselect all') : t('leases.bulk.selectAll', 'Select all')"
              >
                <CheckSquare v-if="isSelectingAllOwners" class="w-4 h-4 text-primary" />
                <Square v-else class="w-4 h-4 text-zinc-400" />
              </button>
              <span class="text-sm font-medium text-zinc-600">
                {{ t('admin.draftApprovals.selectAll', 'Select All') }}
              </span>
            </div>
            <Card
              v-for="owner in draftOwners"
              :key="owner.id"
              class="hover:border-border transition-colors"
              :class="{ 'bg-zinc-50 border-primary/20': selectedOwnerIds.has(owner.id) }"
            >
              <CardContent class="pt-6">
                <div class="flex items-start gap-4">
                  <button
                    type="button"
                    @click="toggleOwnerSelection(owner.id)"
                    class="p-1 mt-0.5 hover:bg-zinc-200 rounded transition-colors shrink-0"
                    :title="selectedOwnerIds.has(owner.id) ? t('leases.bulk.deselectAll', 'Deselect') : t('leases.bulk.selectAll', 'Select all')"
                  >
                    <CheckSquare v-if="selectedOwnerIds.has(owner.id)" class="w-4 h-4 text-primary" />
                    <Square v-else class="w-4 h-4 text-zinc-400" />
                  </button>

                  <div class="flex-1">
                    <div class="flex items-start justify-between mb-3">
                      <div>
                        <h3 class="text-lg font-semibold text-foreground mb-1">
                          {{ owner.first_name }} {{ owner.last_name }}
                          <span v-if="owner.company_name" class="text-muted-foreground"
                            >({{ owner.company_name }})</span
                          >
                        </h3>
                        <p class="text-sm text-muted-foreground">
                          {{ owner.email }} • {{ owner.owner_type }}
                        </p>
                      </div>
                      <span
                        :class="[
                          'inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium border',
                          canApproveOwner(owner)
                            ? 'bg-primary/10 text-primary border-primary/20'
                            : 'bg-destructive/10 text-destructive border-destructive/20',
                        ]"
                      >
                        {{
                          canApproveOwner(owner)
                            ? t('admin.draftApprovals.readyToApprove')
                            : t('admin.draftApprovals.missingDocs')
                        }}
                      </span>
                    </div>

                    <div class="border-t border-border my-4"></div>

                    <!-- Document Checklist -->
                    <div class="bg-muted/30 rounded-lg p-3 mb-4">
                      <p class="text-xs font-semibold text-foreground mb-3">
                        {{ t('admin.draftApprovals.requiredDocuments') }}:
                      </p>
                      <div class="grid grid-cols-1 sm:grid-cols-3 gap-2">
                        <div
                          v-for="doc in requiredOwnerDocs"
                          :key="doc"
                          class="flex items-center gap-2"
                        >
                          <CheckCircle
                            v-if="((owner as unknown as { metadata?: { documents?: Record<string, boolean> } })?.metadata?.documents?.[`has_${doc}`])"
                            class="w-4 h-4 text-primary"
                          />
                          <XCircle v-else class="w-4 h-4 text-destructive" />
                          <span class="text-xs text-foreground">{{ formatDocName(doc) }}</span>
                        </div>
                      </div>
                    </div>

                    <!-- Actions -->
                    <div class="flex items-center gap-2">
                      <button
                        v-if="canApproveOwner(owner)"
                        @click="
                          () => {
                            setOnlyOwnerSelection(owner.id)
                            handleBulkApproveOwners()
                          }
                        "
                        class="inline-flex items-center gap-2 px-3 py-1.5 text-sm font-medium rounded-md bg-primary text-white hover:bg-primary/90 transition-colors"
                      >
                        <CheckCircle class="w-4 h-4" />
                        {{ t('admin.draftApprovals.approve') }}
                      </button>
                      <button
                        @click="handleRejectOwner(owner.id)"
                        class="inline-flex items-center px-3 py-1.5 text-sm font-medium rounded-md border border-zinc-200/60 hover:bg-accent transition-colors"
                      >
                        {{ t('admin.draftApprovals.reject') }}
                      </button>
                    </div>
                  </div>
                </div>
              </CardContent>
            </Card>
          </div>
        </CardContent>
      </Card>
    </div>
  </div>
</template>
