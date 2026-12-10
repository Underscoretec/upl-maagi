<template>
  <div class="min-h-screen bg-gray-50">
    <div class="container mx-auto px-4 py-8">
      <!-- Header -->
      <div class="mb-8">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <button
              @click="goBack"
              class="text-gray-400 hover:text-gray-600"
            >
              <ArrowLeftIcon class="h-6 w-6" />
            </button>
            <div>
              <h1 class="text-3xl font-bold text-gray-900">{{ $t('owner.details') }}</h1>
              <p class="mt-2 text-gray-600">{{ $t('owner.subtitle') }}</p>
            </div>
          </div>

          <!-- Action Buttons -->
          <div class="flex space-x-3" v-if="owner">
            <router-link
              :to="{ name: 'owners-detail', params: { id: owner.id }, query: { tab: 'statements' } }"
              class="inline-flex items-center px-4 py-2 border border-gray-300 rounded-md shadow-sm text-sm font-medium text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
              data-testid="view-statements-button"
            >
              <DocumentTextIcon class="h-5 w-5 mr-2" />
              {{ $t('owner.viewStatements') }}
            </router-link>
            <router-link
              :to="{ name: 'owners-edit', params: { id: owner.id } }"
              class="btn-primary"
              data-testid="edit-owner-button"
            >
              <PencilIcon class="h-5 w-5 mr-2" />
              {{ $t('common.edit') }}
            </router-link>

            <!-- Deactivate/Reactivate Button -->
            <button
              v-if="owner.status === 'active'"
              @click="showDeactivateConfirmation = true"
              class="inline-flex items-center px-4 py-2 border border-gray-300 rounded-md shadow-sm text-sm font-medium text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-gray-500"
              data-testid="deactivate-owner-button"
            >
              <XCircleIcon class="h-5 w-5 mr-2 text-gray-400" />
              {{ $t('owner.actions.deactivate') }}
            </button>
            <button
              v-if="owner.status === 'inactive'"
              @click="showReactivateConfirmation = true"
              class="inline-flex items-center px-4 py-2 border border-green-300 rounded-md shadow-sm text-sm font-medium text-green-700 bg-white hover:bg-green-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-green-500"
              data-testid="reactivate-owner-button"
            >
              <CheckCircleIcon class="h-5 w-5 mr-2 text-green-500" />
              {{ $t('owner.actions.reactivate') }}
            </button>

            <!-- Delete Button -->
            <button
              @click="showDeleteConfirmation = true"
              class="inline-flex items-center px-4 py-2 border border-red-300 rounded-md shadow-sm text-sm font-medium text-red-700 bg-white hover:bg-red-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-red-500"
              data-testid="delete-owner-button"
            >
              <TrashIcon class="h-5 w-5 mr-2 text-red-400" />
              {{ $t('common.delete') }}
            </button>
          </div>
        </div>
      </div>

      <!-- Loading State -->
      <div v-if="isLoadingOwner" class="flex justify-center items-center py-12">
        <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600"></div>
      </div>

      <!-- Error State -->
      <div v-else-if="ownerError" class="card p-6">
        <div class="text-center py-12">
          <ExclamationTriangleIcon class="mx-auto h-12 w-12 text-red-400" />
          <h3 class="mt-4 text-lg font-medium text-gray-900">{{ $t('common.error') }}</h3>
          <p class="mt-2 text-gray-500">{{ ownerError }}</p>
          <div class="mt-6">
            <button @click="loadOwner" class="btn-primary">
              {{ $t('common.retry') }}
            </button>
          </div>
        </div>
      </div>

      <!-- Owner Not Found -->
      <div v-else-if="!owner" class="card p-6">
        <div class="text-center py-12">
          <UserIcon class="mx-auto h-12 w-12 text-gray-400" />
          <h3 class="mt-4 text-lg font-medium text-gray-900">{{ $t('owner.notFound') }}</h3>
          <p class="mt-2 text-gray-500">{{ $t('owner.notFoundMessage') }}</p>
          <div class="mt-6">
            <button @click="goBack" class="btn-primary">
              {{ $t('owner.backToList') }}
            </button>
          </div>
        </div>
      </div>

      <!-- Owner Details -->
      <div v-else class="space-y-6">
        <!-- Tabs Navigation -->
        <div class="card">
          <div class="border-b border-gray-200">
            <nav class="-mb-px flex space-x-8 px-6" aria-label="Tabs">
              <button
                v-for="tab in tabs"
                :key="tab.id"
                @click="activeTab = tab.id"
                :class="[
                  activeTab === tab.id
                    ? 'border-primary-500 text-primary-600'
                    : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300',
                  'whitespace-nowrap py-4 px-1 border-b-2 font-medium text-sm'
                ]"
              >
                <component :is="tab.icon" class="h-5 w-5 inline-block mr-2" />
                {{ tab.label }}
              </button>
            </nav>
          </div>
        </div>

        <!-- Overview Tab -->
        <div v-show="activeTab === 'overview'" class="space-y-6">
          <!-- Basic Information -->
          <div class="card p-6">
          <div class="flex items-center space-x-4 mb-6">
            <div class="flex-shrink-0">
              <div class="w-16 h-16 bg-blue-100 rounded-full flex items-center justify-center">
                <UserIcon class="w-8 h-8 text-blue-600" />
              </div>
            </div>
            <div class="flex-1">
              <div class="flex items-center gap-3">
                <h2 class="text-2xl font-bold text-gray-900">
                  {{ ['corporate', 'company', 'trust', 'partnership', 'joint_tenancy'].includes(owner.ownerType) ? owner.companyName : withSalutation(owner.salutation, `${owner.firstName} ${owner.lastName}`, t) }}
                </h2>
                <button
                  v-if="owner.ownerCode"
                  @click="copyOwnerCode"
                  class="inline-flex items-center gap-1.5 px-3 py-1 rounded-md text-sm font-mono bg-primary-50 text-primary-700 hover:bg-primary-100 transition-colors cursor-pointer"
                  :title="$t('common.clickToCopy')"
                >
                  {{ owner.ownerCode }}
                  <ClipboardDocumentIcon class="h-4 w-4" />
                </button>
              </div>
              <div class="flex items-center space-x-4 mt-2">
                <span :class="getOwnerTypeBadgeClass(owner.ownerType)">
                  {{ $t(`owner.ownerType.${owner.ownerType}`) }}
                </span>
                <span :class="statusClass">
                  {{ $t(`owner.status.${owner.status}`) }}
                </span>
                <span v-if="owner.verificationStatus" :class="verificationClass">
                  {{ $t(`owner.verificationStatus.${owner.verificationStatus}`) }}
                </span>
              </div>
            </div>
          </div>

          <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
            <!-- Contact Information -->
            <div>
              <h3 class="text-lg font-medium text-gray-900 mb-4">{{ $t('owner.contactInfo') }}</h3>
              <dl class="space-y-3">
                <div>
                  <dt class="text-sm font-medium text-gray-500">{{ $t('common.email') }}</dt>
                  <dd class="text-sm text-gray-900">{{ owner.email }}</dd>
                </div>
                <div v-if="owner.phone">
                  <dt class="text-sm font-medium text-gray-500">{{ $t('common.phone') }}</dt>
                  <dd class="text-sm text-gray-900">{{ owner.phone }}</dd>
                </div>
                <div v-if="owner.secondaryPhone">
                  <dt class="text-sm font-medium text-gray-500">{{ $t('common.secondaryPhone') }}</dt>
                  <dd class="text-sm text-gray-900">{{ owner.secondaryPhone }}</dd>
                </div>
                <!-- Manager/Contact field - context-aware labeling -->
                <div v-if="owner.managerName">
                  <dt class="text-sm font-medium text-gray-500">
                    {{ owner.ownerType === 'individual' ? $t('owner.designatedContact') : $t('owner.managerName') }}
                  </dt>
                  <dd class="text-sm text-gray-900">{{ withSalutation(owner.managerSalutation, owner.managerName, t) }}</dd>
                </div>
              </dl>
            </div>

            <!-- Identity Information -->
            <div>
              <h3 class="text-lg font-medium text-gray-900 mb-4">{{ $t('owner.identityInfo') }}</h3>
              <dl class="space-y-3">
                <div>
                  <dt class="text-sm font-medium text-gray-500">{{ $t('owner.ownerType.title') }}</dt>
                  <dd class="text-sm text-gray-900">{{ $t(`owner.ownerType.${owner.ownerType}`) }}</dd>
                </div>
                <div v-if="owner.ownerType === 'individual' && owner.profession">
                  <dt class="text-sm font-medium text-gray-500">{{ $t('owner.profession') }}</dt>
                  <dd class="text-sm text-gray-900">{{ owner.profession }}</dd>
                </div>
                <div v-if="owner.ownerType === 'individual' && owner.nationality">
                  <dt class="text-sm font-medium text-gray-500">{{ $t('owner.nationality') }}</dt>
                  <dd class="text-sm text-gray-900">{{ owner.nationality }}</dd>
                </div>
              </dl>
            </div>
          </div>
        </div>

        <!-- Identity Documents (Secure) -->
        <div class="card p-6">
          <div class="flex items-center justify-between mb-4">
            <div class="flex items-center">
              <IdentificationIcon class="h-6 w-6 text-gray-400 mr-2" />
              <h3 class="text-lg font-medium text-gray-900">{{ $t('owner.identityDocuments') }}</h3>
            </div>
            <div class="flex items-center text-xs text-amber-600">
              <LockClosedIcon class="h-4 w-4 mr-1" />
              {{ $t('owner.sensitiveInfo') }}
            </div>
          </div>

          <!-- Show documents if available -->
          <dl v-if="hasIdentityDocuments" class="grid grid-cols-1 md:grid-cols-3 gap-4">
            <div v-if="owner.passportNumber">
              <dt class="text-sm font-medium text-gray-500">{{ $t('owner.passportNumber') }}</dt>
              <dd class="text-sm text-gray-900 font-mono flex items-center">
                {{ owner.passportNumber }}
                <LockClosedIcon class="h-3 w-3 text-gray-400 ml-2" />
              </dd>
            </div>
            <div v-if="owner.nationalId">
              <dt class="text-sm font-medium text-gray-500">{{ $t('owner.nationalId') }}</dt>
              <dd class="text-sm text-gray-900 font-mono flex items-center">
                {{ owner.nationalId }}
                <LockClosedIcon class="h-3 w-3 text-gray-400 ml-2" />
              </dd>
            </div>
            <div v-if="owner.taxId">
              <dt class="text-sm font-medium text-gray-500">{{ $t('owner.taxId') }}</dt>
              <dd class="text-sm text-gray-900 font-mono flex items-center">
                {{ owner.taxId }}
                <LockClosedIcon class="h-3 w-3 text-gray-400 ml-2" />
              </dd>
            </div>
          </dl>

          <!-- Empty state when no documents -->
          <div v-else class="text-center py-4">
            <IdentificationIcon class="mx-auto h-8 w-8 text-gray-300" />
            <p class="mt-2 text-sm text-gray-500">{{ $t('owner.noIdentityDocs') }}</p>
            <router-link
              :to="{ name: 'owners-edit', params: { id: owner.id } }"
              class="mt-2 inline-flex items-center text-sm text-primary-600 hover:text-primary-500"
            >
              {{ $t('owner.addIdentityDocs') }}
              <ArrowRightIcon class="ml-1 h-4 w-4" />
            </router-link>
          </div>
        </div>

        <!-- Bank Accounts (Read-only summary with masked values) -->
        <OwnerBankAccountsSummary :owner-id="ownerId" />

        <!-- Owner Portal Access -->
        <div class="card p-6">
          <h3 class="text-lg font-medium text-gray-900 mb-4">{{ $t('owner.portalAccess') || 'Owner Portal Access' }}</h3>
          <div class="flex items-center justify-between">
            <div class="space-y-2">
              <div class="flex items-center space-x-3">
                <span class="text-sm font-medium text-gray-500">{{ $t('owner.invitationStatus') || 'Invitation Status' }}:</span>
                <span :class="invitationStatusClass">
                  {{ getInvitationStatusLabel(owner.invitationStatus) }}
                </span>
              </div>
              <div v-if="owner.hasLinkedUser" class="flex items-center space-x-2 text-green-600">
                <CheckCircleIcon class="h-5 w-5" />
                <span class="text-sm">{{ $t('owner.hasPortalAccess') || 'Owner has portal access' }}</span>
              </div>
              <div v-else class="flex items-center space-x-2 text-gray-500">
                <XCircleIcon class="h-5 w-5" />
                <span class="text-sm">{{ $t('owner.noPortalAccess') || 'Owner has not accessed the portal yet' }}</span>
              </div>
            </div>
            <div>
              <button
                v-if="!owner.hasLinkedUser"
                @click="handleSendInvitation"
                :disabled="isSendingInvitation"
                class="inline-flex items-center px-4 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 disabled:opacity-50 disabled:cursor-not-allowed"
                data-testid="send-invitation-button"
              >
                <EnvelopeIcon class="h-5 w-5 mr-2" />
                <span v-if="isSendingInvitation">{{ $t('common.sending') || 'Sending...' }}</span>
                <span v-else-if="owner.invitationStatus === 'pending'">{{ $t('owner.resendInvitation') || 'Resend Invitation' }}</span>
                <span v-else>{{ $t('owner.sendInvitation') || 'Send Invitation' }}</span>
              </button>
            </div>
          </div>
        </div>

        <!-- Address Information -->
        <div v-if="owner.address" class="card p-6">
          <h3 class="text-lg font-medium text-gray-900 mb-4">{{ $t('owner.address') }}</h3>
          <dl class="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div v-if="owner.address.street">
              <dt class="text-sm font-medium text-gray-500">{{ $t('common.street') }}</dt>
              <dd class="text-sm text-gray-900">{{ owner.address.street }}</dd>
            </div>
            <div v-if="owner.address.city">
              <dt class="text-sm font-medium text-gray-500">{{ $t('common.city') }}</dt>
              <dd class="text-sm text-gray-900">{{ owner.address.city }}</dd>
            </div>
            <div v-if="owner.address.region">
              <dt class="text-sm font-medium text-gray-500">{{ $t('common.region') }}</dt>
              <dd class="text-sm text-gray-900">{{ owner.address.region }}</dd>
            </div>
            <div v-if="owner.address.postalCode">
              <dt class="text-sm font-medium text-gray-500">{{ $t('common.postalCode') }}</dt>
              <dd class="text-sm text-gray-900">{{ owner.address.postalCode }}</dd>
            </div>
            <div v-if="owner.address.country">
              <dt class="text-sm font-medium text-gray-500">{{ $t('common.country') }}</dt>
              <dd class="text-sm text-gray-900">{{ owner.address.country }}</dd>
            </div>
          </dl>
        </div>

        <!-- Tax Information -->
        <div v-if="owner.taxInfo" class="card p-6">
          <h3 class="text-lg font-medium text-gray-900 mb-4">{{ $t('owner.taxInfo') }}</h3>
          <dl class="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div v-if="owner.taxInfo.taxManagementPreference">
              <dt class="text-sm font-medium text-gray-500">{{ $t('owner.taxManagementPreference') }}</dt>
              <dd class="text-sm text-gray-900">{{ $t(`owner.taxManagementPreference.${owner.taxInfo.taxManagementPreference}`) }}</dd>
            </div>
            <div v-if="owner.taxInfo.defaultCommissionType">
              <dt class="text-sm font-medium text-gray-500">{{ $t('owner.defaultCommissionType') }}</dt>
              <dd class="text-sm text-gray-900">
                {{ $t(`owner.commissionType.${owner.taxInfo.defaultCommissionType}`) }}
                <span v-if="owner.taxInfo.defaultCommissionValue"> - {{ owner.taxInfo.defaultCommissionValue }}%</span>
              </dd>
            </div>
          </dl>
        </div>

        <!-- Metadata -->
        <div class="card p-6">
          <h3 class="text-lg font-medium text-gray-900 mb-4">{{ $t('owner.systemInfo') }}</h3>
          <dl class="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div>
              <dt class="text-sm font-medium text-gray-500">{{ $t('common.createdAt') }}</dt>
              <dd class="text-sm text-gray-900">{{ formatDate(owner.createdAt) }}</dd>
            </div>
            <div>
              <dt class="text-sm font-medium text-gray-500">{{ $t('common.updatedAt') }}</dt>
              <dd class="text-sm text-gray-900">{{ formatDate(owner.updatedAt) }}</dd>
            </div>
            <div v-if="owner.version !== undefined">
              <dt class="text-sm font-medium text-gray-500">{{ $t('common.version') }}</dt>
              <dd class="text-sm text-gray-900">{{ owner.version }}</dd>
            </div>
          </dl>
        </div>
        </div>

        <!-- Properties Tab -->
        <OwnerPropertiesTab
          v-show="activeTab === 'properties'"
          :owner-id="ownerId"
        />

        <!-- Expenses Tab -->
        <div v-show="activeTab === 'expenses'">
          <ExpenseListView :pre-filter="{ bearer_id: ownerId, bearer_type: 'owner' }" />
        </div>

        <!-- Bank Accounts Tab -->
        <div v-if="activeTab === 'payment-destinations'" class="card p-6">
          <OwnerBankAccounts :owner-id="ownerId" />
        </div>

        <!-- Advances Tab -->
        <div v-if="activeTab === 'advances'" class="card p-6">
          <OwnerAdvancesPanel :owner-id="ownerId" />
        </div>

        <!-- Statements Tab -->
        <div v-if="activeTab === 'statements'">
          <OwnerStatementsTab :owner-id="ownerId" />
        </div>
      </div>
    </div>

    <!-- Delete Confirmation Modal -->
    <ConfirmationModal
      v-if="showDeleteConfirmation"
      :title="$t('owner.deleteConfirm')"
      :message="$t('owner.deleteMessage', { name: ['corporate', 'company', 'trust', 'partnership', 'joint_tenancy'].includes(owner?.ownerType || '') ? owner?.companyName : (owner?.firstName + ' ' + owner?.lastName) })"
      :confirmText="$t('common.delete')"
      :cancelText="$t('common.cancel')"
      :isDestructive="true"
      :isLoading="isDeletingOwner"
      @confirm="handleDeleteOwner"
      @cancel="showDeleteConfirmation = false"
    >
      <template #form>
        <div class="mt-4">
          <label class="block text-sm font-medium text-gray-700 mb-2">
            {{ $t('owner.deleteReason') }}
          </label>
          <textarea
            v-model="deleteReason"
            rows="3"
            class="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
            :placeholder="$t('owner.deleteReasonPlaceholder')"
          ></textarea>
        </div>
      </template>
    </ConfirmationModal>

    <!-- Deactivate Confirmation Modal -->
    <ConfirmationModal
      v-if="showDeactivateConfirmation && owner"
      :title="$t('owner.deactivation.title')"
      :message="$t('owner.deactivation.confirmMessage', { name: getOwnerDisplayName(owner) })"
      :confirmText="$t('owner.deactivation.confirmButton')"
      :cancelText="$t('common.cancel')"
      :isDestructive="false"
      :isLoading="isDeactivating"
      @confirm="handleDeactivateOwner"
      @cancel="showDeactivateConfirmation = false"
    >
      <template #form>
        <div class="mt-4 space-y-3">
          <div class="bg-yellow-50 border border-yellow-200 rounded-md p-3">
            <p class="text-sm text-yellow-800">
              <strong>{{ $t('owner.deactivation.consequences') }}</strong>
            </p>
            <p class="text-sm text-yellow-700 mt-1">
              {{ $t('owner.deactivation.reactivateNote') }}
            </p>
          </div>
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-2">
              {{ $t('owner.deactivation.reasonLabel') }}
            </label>
            <textarea
              v-model="deactivationReason"
              rows="3"
              class="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
              :placeholder="$t('owner.deactivation.reasonPlaceholder')"
            ></textarea>
          </div>
        </div>
      </template>
    </ConfirmationModal>

    <!-- Reactivate Confirmation Modal -->
    <ConfirmationModal
      v-if="showReactivateConfirmation && owner"
      :title="$t('owner.reactivation.title')"
      :message="$t('owner.reactivation.confirmMessage', { name: getOwnerDisplayName(owner) })"
      :confirmText="$t('owner.reactivation.confirmButton')"
      :cancelText="$t('common.cancel')"
      :isDestructive="false"
      :isLoading="isReactivating"
      @confirm="handleReactivateOwner"
      @cancel="showReactivateConfirmation = false"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { withSalutation } from '@/utils/salutation'
import { useToast } from '@/composables/useToast'
import {
  ArrowLeftIcon,
  ArrowRightIcon,
  UserIcon,
  PencilIcon,
  TrashIcon,
  ExclamationTriangleIcon,
  DocumentTextIcon,
  InformationCircleIcon,
  BuildingOffice2Icon,
  ReceiptPercentIcon,
  EnvelopeIcon,
  CheckCircleIcon,
  XCircleIcon,
  IdentificationIcon,
  LockClosedIcon,
  ChevronDownIcon,
  ClipboardDocumentIcon,
  CreditCardIcon,
  ArrowsRightLeftIcon
} from '@heroicons/vue/24/outline'
import { useOwnerStore, type Owner, type OwnerType } from '@/stores/owner'
import { formatCalendarDate } from '@/utils/date'
import ConfirmationModal from '@/components/ui/ConfirmationModal.vue'
import OwnerPropertiesTab from '@/features/owners/components/tabs/OwnerPropertiesTab.vue'
import ExpenseListView from '@/features/expenses/views/ExpenseListView.vue'
import OwnerBankAccounts from '@/features/owners/components/OwnerBankAccounts.vue'
import OwnerBankAccountsSummary from '@/features/owners/components/OwnerBankAccountsSummary.vue'
import OwnerAdvancesPanel from '@/features/owners/components/OwnerAdvancesPanel.vue'
import OwnerStatementsTab from '@/features/owners/components/statements/OwnerStatementsTab.vue'

const route = useRoute()
const router = useRouter()
const { t } = useI18n()
const toast = useToast()
const ownerStore = useOwnerStore()

function goBack() {
  // Use browser history to preserve list filters (e.g. status=inactive)
  if (window.history.length > 1) {
    router.back()
  } else {
    router.push({ name: 'owners-list' })
  }
}

const owner = ref<Owner | null>(null)
const showDeleteConfirmation = ref(false)
const deleteReason = ref('')
const isDeletingOwner = ref(false)
// ?tab= opens a tab directly (e.g. Statements from Finance › Statements).
const activeTab = ref(typeof route.query.tab === 'string' ? route.query.tab : 'overview')
const isLoadingOwner = ref(false)
const ownerError = ref<string | null>(null)
const isSendingInvitation = ref(false)

// Actions dropdown
const showActionsMenu = ref(false)
const actionsMenuRef = ref<HTMLElement | null>(null)

// Deactivation/Reactivation
const showDeactivateConfirmation = ref(false)
const showReactivateConfirmation = ref(false)
const deactivationReason = ref('')
const isDeactivating = ref(false)
const isReactivating = ref(false)

const ownerId = computed(() => route.params.id as string)

// Check if owner has any identity documents
const hasIdentityDocuments = computed(() => {
  if (!owner.value) return false
  return !!(owner.value.passportNumber || owner.value.nationalId || owner.value.taxId)
})

// Define tabs
const tabs = computed(() => [
  {
    id: 'overview',
    label: t('owner.tabs.overview'),
    icon: InformationCircleIcon
  },
  {
    id: 'properties',
    label: t('owner.tabs.properties'),
    icon: BuildingOffice2Icon
  },
  {
    id: 'expenses',
    label: t('expenses.list.title'),
    icon: ReceiptPercentIcon
  },
  {
    id: 'payment-destinations',
    label: t('owner.tabs.bankAccounts'),
    icon: CreditCardIcon
  },
  {
    id: 'advances',
    label: t('owner.tabs.advances'),
    icon: ArrowsRightLeftIcon
  },
  {
    id: 'statements',
    label: t('ownerStatements.tab.title'),
    icon: DocumentTextIcon
  }
])

const statusClass = computed(() => {
  if (!owner.value) return ''
  
  switch (owner.value.status) {
    case 'active': return 'inline-flex px-2 py-1 text-xs font-semibold rounded-full bg-green-100 text-green-800'
    case 'inactive': return 'inline-flex px-2 py-1 text-xs font-semibold rounded-full bg-red-100 text-red-800'
    case 'pending': return 'inline-flex px-2 py-1 text-xs font-semibold rounded-full bg-yellow-100 text-yellow-800'
    default: return 'inline-flex px-2 py-1 text-xs font-semibold rounded-full bg-gray-100 text-gray-800'
  }
})

const verificationClass = computed(() => {
  if (!owner.value?.verificationStatus) return ''

  switch (owner.value.verificationStatus) {
    case 'verified': return 'inline-flex px-2 py-1 text-xs font-semibold rounded-full bg-green-100 text-green-800'
    case 'pending': return 'inline-flex px-2 py-1 text-xs font-semibold rounded-full bg-yellow-100 text-yellow-800'
    case 'rejected': return 'inline-flex px-2 py-1 text-xs font-semibold rounded-full bg-red-100 text-red-800'
    default: return 'inline-flex px-2 py-1 text-xs font-semibold rounded-full bg-gray-100 text-gray-800'
  }
})

const invitationStatusClass = computed(() => {
  if (!owner.value) return ''

  switch (owner.value.invitationStatus) {
    case 'accepted': return 'inline-flex px-2 py-1 text-xs font-semibold rounded-full bg-green-100 text-green-800'
    case 'pending': return 'inline-flex px-2 py-1 text-xs font-semibold rounded-full bg-yellow-100 text-yellow-800'
    case 'expired': return 'inline-flex px-2 py-1 text-xs font-semibold rounded-full bg-red-100 text-red-800'
    case 'none':
    default: return 'inline-flex px-2 py-1 text-xs font-semibold rounded-full bg-gray-100 text-gray-800'
  }
})

const getInvitationStatusLabel = (status?: string): string => {
  switch (status) {
    case 'accepted': return t('owner.invitation.accepted') || 'Accepted'
    case 'pending': return t('owner.invitation.pending') || 'Pending'
    case 'expired': return t('owner.invitation.expired') || 'Expired'
    case 'none':
    default: return t('owner.invitation.none') || 'Not Invited'
  }
}

const formatDate = (dateString: string): string => {
  return formatCalendarDate(dateString)
}

// Owner type badge styling
const ownerTypeConfig: Record<OwnerType, { class: string }> = {
  individual: { class: 'inline-flex px-2 py-1 text-xs font-semibold rounded-full bg-green-100 text-green-800' },
  company: { class: 'inline-flex px-2 py-1 text-xs font-semibold rounded-full bg-blue-100 text-blue-800' },
  trust: { class: 'inline-flex px-2 py-1 text-xs font-semibold rounded-full bg-purple-100 text-purple-800' },
  partnership: { class: 'inline-flex px-2 py-1 text-xs font-semibold rounded-full bg-indigo-100 text-indigo-800' },
  joint_tenancy: { class: 'inline-flex px-2 py-1 text-xs font-semibold rounded-full bg-orange-100 text-orange-800' }
}

const getOwnerTypeBadgeClass = (ownerType: OwnerType): string => {
  return ownerTypeConfig[ownerType]?.class || 'inline-flex px-2 py-1 text-xs font-semibold rounded-full bg-gray-100 text-gray-800'
}

const getOwnerDisplayName = (owner: Owner): string => {
  const nonIndividualTypes = ['corporate', 'company', 'trust', 'partnership', 'joint_tenancy']
  if (nonIndividualTypes.includes(owner.ownerType)) {
    return owner.companyName || 'Company Name Not Available'
  } else {
    if (owner.firstName || owner.lastName) {
      return `${owner.firstName || ''} ${owner.lastName || ''}`.trim()
    }
    return 'Name Not Available'
  }
}

// Copy owner code to clipboard
const copyOwnerCode = async () => {
  if (!owner.value?.ownerCode) return

  try {
    await navigator.clipboard.writeText(owner.value.ownerCode)
    toast.success(t('common.copiedToClipboard'))
  } catch (err) {
    console.error('Failed to copy:', err)
    toast.error(t('common.copyFailed'))
  }
}

const loadOwner = async () => {
  if (!ownerId.value) return

  isLoadingOwner.value = true
  ownerError.value = null

  try {
    owner.value = await ownerStore.getOwnerById(ownerId.value)
  } catch (err: any) {
    ownerError.value = err.message || 'Failed to load owner'
    console.error('Failed to load owner:', err)
  } finally {
    isLoadingOwner.value = false
  }
}

const handleDeleteOwner = async () => {
  if (!owner.value) return

  isDeletingOwner.value = true

  try {
    const success = await ownerStore.deleteOwner(owner.value.id, deleteReason.value || undefined)

    if (success) {
      router.push({ name: 'owners-list' })
    }
  } catch (error) {
    console.error('Failed to delete owner:', error)
  } finally {
    isDeletingOwner.value = false
    showDeleteConfirmation.value = false
    deleteReason.value = ''
  }
}

const handleSendInvitation = async () => {
  if (!owner.value) return

  isSendingInvitation.value = true

  try {
    const success = await ownerStore.sendOwnerInvitation(owner.value.id)

    if (success) {
      // Update the local owner state
      owner.value.invitationStatus = 'pending'
      toast.success(t('owner.invitation.sent') || 'Invitation sent successfully')
    }
  } catch (error) {
    console.error('Failed to send invitation:', error)
    toast.error(t('owner.invitation.failed') || 'Failed to send invitation')
  } finally {
    isSendingInvitation.value = false
  }
}

const handleDeactivateOwner = async () => {
  if (!owner.value) return

  isDeactivating.value = true

  try {
    const success = await ownerStore.deactivateOwner(
      owner.value.id,
      deactivationReason.value || undefined
    )

    if (success) {
      // Update the local owner state
      owner.value.status = 'inactive'
      toast.success(t('owner.messages.deactivateSuccess'))
      showDeactivateConfirmation.value = false
      deactivationReason.value = ''
    }
  } catch (error) {
    console.error('Failed to deactivate owner:', error)
    toast.error(t('common.error') || 'Failed to deactivate owner')
  } finally {
    isDeactivating.value = false
  }
}

const handleReactivateOwner = async () => {
  if (!owner.value) return

  isReactivating.value = true

  try {
    const success = await ownerStore.reactivateOwner(owner.value.id)

    if (success) {
      // Update the local owner state
      owner.value.status = 'active'
      toast.success(t('owner.messages.reactivateSuccess'))
      showReactivateConfirmation.value = false
    }
  } catch (error) {
    console.error('Failed to reactivate owner:', error)
    toast.error(t('common.error') || 'Failed to reactivate owner')
  } finally {
    isReactivating.value = false
  }
}

// Close dropdown when clicking outside
const handleClickOutside = (event: MouseEvent) => {
  if (actionsMenuRef.value && !actionsMenuRef.value.contains(event.target as Node)) {
    showActionsMenu.value = false
  }
}

onMounted(() => {
  loadOwner()
  document.addEventListener('click', handleClickOutside)
})

onUnmounted(() => {
  document.removeEventListener('click', handleClickOutside)
})
</script>