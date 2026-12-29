<template>
  <div class="min-h-screen bg-gray-50">
    <div class="container mx-auto px-4 py-8">
      <!-- Header -->
      <div class="mb-8">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <router-link
              :to="{ name: 'renters' }"
              class="text-gray-400 hover:text-gray-600"
            >
              <ArrowLeftIcon class="h-6 w-6" />
            </router-link>
            <div>
              <h1 class="text-3xl font-bold text-gray-900">Renter Details</h1>
              <p class="mt-2 text-gray-600">View and manage renter information</p>
            </div>
          </div>

          <!-- Action Buttons -->
          <div class="flex space-x-3" v-if="renter">
            <!-- New Lease preselects this renter (proposal §5 — one "New Lease"
                 workflow entered from context). -->
            <router-link
              :to="{ name: 'leases-create', query: { renterId: renter.id } }"
              class="btn-primary"
              data-testid="renter-new-lease"
            >
              <PlusIcon class="h-5 w-5 mr-2" />
              {{ $t('leases.actions.create') }}
            </router-link>
            <router-link
              :to="{ name: 'renters-edit', params: { id: renter.id } }"
              class="btn-secondary"
            >
              <PencilIcon class="h-5 w-5 mr-2" />
              Edit
            </router-link>
            <button
              @click="showDeleteConfirmation = true"
              class="btn-danger"
            >
              <TrashIcon class="h-5 w-5 mr-2" />
              Delete
            </button>
          </div>
        </div>
      </div>

      <!-- Loading State -->
      <div v-if="isLoading" class="flex justify-center items-center py-12">
        <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600"></div>
      </div>

      <!-- Error State -->
      <div v-else-if="error" class="card p-6">
        <div class="text-center py-12">
          <ExclamationTriangleIcon class="mx-auto h-12 w-12 text-red-400" />
          <h3 class="mt-4 text-lg font-medium text-gray-900">Error</h3>
          <p class="mt-2 text-gray-500">{{ error }}</p>
          <div class="mt-6">
            <button @click="loadRenter" class="btn-primary">
              Try Again
            </button>
          </div>
        </div>
      </div>

      <!-- Renter Not Found -->
      <div v-else-if="!renter" class="card p-6">
        <div class="text-center py-12">
          <UserIcon class="mx-auto h-12 w-12 text-gray-400" />
          <h3 class="mt-4 text-lg font-medium text-gray-900">Renter Not Found</h3>
          <p class="mt-2 text-gray-500">The renter you're looking for doesn't exist or has been removed.</p>
          <div class="mt-6">
            <router-link :to="{ name: 'renters' }" class="btn-primary">
              Back to Renters
            </router-link>
          </div>
        </div>
      </div>

      <!-- Renter Details -->
      <div v-else class="space-y-6">
        <!-- Basic Information Card -->
        <div class="card p-6">
          <div class="flex items-center space-x-4 mb-6">
            <div class="flex-shrink-0">
              <div
                class="w-16 h-16 rounded-full flex items-center justify-center text-white text-xl font-medium"
                :class="getTypeColor(renter.renter_type)"
              >
                {{ getInitials(renter) }}
              </div>
            </div>
            <div class="flex-1">
              <div class="flex items-center gap-3">
                <h2 class="text-2xl font-bold text-gray-900">
                  {{ getDisplayName(renter) }}
                </h2>
                <button
                  v-if="renter.renter_code"
                  @click="copyRenterCode"
                  class="inline-flex items-center gap-1.5 px-3 py-1 rounded-md text-sm font-mono bg-primary-50 text-primary-700 hover:bg-primary-100 transition-colors cursor-pointer"
                  title="Click to copy"
                >
                  {{ renter.renter_code }}
                  <ClipboardDocumentIcon class="h-4 w-4" />
                </button>
              </div>
              <div class="flex items-center space-x-4 mt-2">
                <span
                  class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
                  :class="getTypeBadgeClass(renter.renter_type)"
                >
                  {{ t(partyCategoryLabelKey(renter.renter_type)) }}
                </span>
                <span
                  class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
                  :class="getStatusBadgeClass(renter.status)"
                >
                  {{ t(`renter.status.${renter.status}`, renter.status) }}
                </span>
                <span
                  class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
                  :class="getVerificationBadgeClass(renter.verification_status)"
                >
                  <ShieldCheckIcon v-if="renter.verification_status === 'verified'" class="h-3.5 w-3.5 mr-1" />
                  <ClockIcon v-else-if="renter.verification_status === 'pending'" class="h-3.5 w-3.5 mr-1" />
                  <ExclamationTriangleIcon v-else class="h-3.5 w-3.5 mr-1" />
                  {{ t(`renter.verification.${renter.verification_status || 'pending'}`) }}
                </span>
                <button
                  v-if="renter.verification_status !== 'verified' && renter.status === 'active'"
                  @click="handleVerifyRenter"
                  :disabled="isVerifying"
                  class="inline-flex items-center px-2.5 py-1 rounded-md text-xs font-medium text-white bg-green-600 hover:bg-green-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
                >
                  <ShieldCheckIcon class="h-3.5 w-3.5 mr-1" />
                  {{ isVerifying ? t('renter.verification.verifying') : t('renter.verification.verifyButton') }}
                </button>
              </div>
            </div>
          </div>

          <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
            <!-- Contact Information -->
            <div>
              <h3 class="text-lg font-medium text-gray-900 mb-4">Contact Information</h3>
              <dl class="space-y-3">
                <div>
                  <dt class="text-sm font-medium text-gray-500">Phone</dt>
                  <dd class="text-sm text-gray-900">{{ renter.phone || '-' }}</dd>
                </div>
                <div v-if="postalLines.length" data-testid="renter-postal-address-detail">
                  <dt class="text-sm font-medium text-gray-500">{{ t('country_forms.postal_address.mailing_label_title') }}</dt>
                  <dd class="mt-1 text-sm">
                    <PostalMailingLabel :addressee="partyName(renter)" :lines="postalLines" :country="postalAddress?.fields.country" />
                    <button v-if="asksPostalAddress" type="button" class="mt-2 font-medium text-primary-700 hover:text-primary-800" data-testid="renter-postal-address-edit" @click="postalDialogOpen = true">
                      {{ t('country_forms.postal_address.edit') }}
                    </button>
                  </dd>
                </div>
                <div v-else-if="asksPostalAddress" data-testid="renter-postal-address-pending">
                  <dt class="text-sm font-medium text-gray-500">{{ t('country_forms.postal_address.group') }}</dt>
                  <dd class="mt-1 flex flex-wrap items-center gap-3 text-sm">
                    <span class="rounded-full bg-amber-100 px-2 py-0.5 text-xs font-medium text-amber-800">{{ t('country_forms.postal_address.pending') }}</span>
                    <button type="button" class="font-medium text-primary-700 hover:text-primary-800" data-testid="renter-postal-address-complete" @click="postalDialogOpen = true">
                      {{ t('country_forms.postal_address.complete') }}
                    </button>
                  </dd>
                </div>
                <div v-if="renter.secondary_phone">
                  <dt class="text-sm font-medium text-gray-500">Secondary Phone</dt>
                  <dd class="text-sm text-gray-900">{{ renter.secondary_phone }}</dd>
                </div>
                <div>
                  <dt class="text-sm font-medium text-gray-500">Email</dt>
                  <dd class="text-sm text-gray-900">{{ renter.email || '-' }}</dd>
                </div>
                <div v-if="renter.contact_person_name">
                  <dt class="text-sm font-medium text-gray-500">Contact Person</dt>
                  <dd class="text-sm text-gray-900">{{ withSalutation(renter.salutation, renter.contact_person_name, t) }}</dd>
                </div>
              </dl>
            </div>

            <!-- Identity Information -->
            <div>
              <h3 class="text-lg font-medium text-gray-900 mb-4">Identity Information</h3>
              <dl class="space-y-3">
                <div>
                  <dt class="text-sm font-medium text-gray-500">Renter Type</dt>
                  <dd class="text-sm text-gray-900">{{ t(partyCategoryLabelKey(renter.renter_type)) }}</dd>
                </div>
                <div v-if="!isNaturalPersonCategory(renter.renter_type) && legalFormLabel" data-testid="renter-legal-form-detail">
                  <dt class="text-sm font-medium text-gray-500">{{ t('legal_form.label') }}</dt>
                  <dd class="text-sm text-gray-900">{{ legalFormLabel }}</dd>
                </div>
                <div v-if="!isNaturalPersonCategory(renter.renter_type) && renter.registration_number">
                  <dt class="text-sm font-medium text-gray-500">Registration Number</dt>
                  <dd class="text-sm text-gray-900">{{ renter.registration_number }}</dd>
                </div>
                <div v-if="renter.tax_number" data-testid="renter-tax-number-detail">
                  <dt class="text-sm font-medium text-gray-500">{{ taxNumberField.label.value }}</dt>
                  <dd class="text-sm text-gray-900 font-mono">{{ renter.tax_number }}</dd>
                </div>
                <div v-if="renter.date_of_birth">
                  <dt class="text-sm font-medium text-gray-500">Date of Birth</dt>
                  <dd class="text-sm text-gray-900">{{ formatDate(renter.date_of_birth) }}</dd>
                </div>
                <div v-if="renter.id_type">
                  <dt class="text-sm font-medium text-gray-500">ID Type</dt>
                  <dd class="text-sm text-gray-900 capitalize">{{ renter.id_type.replace('_', ' ') }}</dd>
                </div>
                <div v-if="renter.id_number">
                  <dt class="text-sm font-medium text-gray-500">ID Number</dt>
                  <dd class="text-sm text-gray-900 font-mono">{{ renter.id_number }}</dd>
                </div>
              </dl>
            </div>
          </div>
        </div>

        <!-- Representatives: contact person follows the primary legal representative -->
        <RenterRepresentativesCard
          :renter-id="renterId"
          :renter-type="renter.renter_type"
          :can-edit="canEditRenter"
          @changed="refreshRenter"
        />

        <!-- Employment Information (for individuals) -->
        <div v-if="isNaturalPersonCategory(renter.renter_type) && (renter.employer_name || renter.job_title || renter.monthly_income)" class="card p-6">
          <h3 class="text-lg font-medium text-gray-900 mb-4">Employment Information</h3>
          <dl class="grid grid-cols-1 md:grid-cols-3 gap-4">
            <div v-if="renter.employer_name">
              <dt class="text-sm font-medium text-gray-500">Employer</dt>
              <dd class="text-sm text-gray-900">{{ renter.employer_name }}</dd>
            </div>
            <div v-if="renter.job_title">
              <dt class="text-sm font-medium text-gray-500">Job Title</dt>
              <dd class="text-sm text-gray-900">{{ renter.job_title }}</dd>
            </div>
            <div v-if="renter.monthly_income">
              <dt class="text-sm font-medium text-gray-500">Monthly Income</dt>
              <dd class="text-sm text-gray-900">{{ formatCurrency(renter.monthly_income, renter.income_currency) }}</dd>
            </div>
          </dl>
        </div>

        <!-- Emergency Contact -->
        <div v-if="renter.emergency_contact_name || renter.emergency_contact_phone" class="card p-6">
          <h3 class="text-lg font-medium text-gray-900 mb-4">Emergency Contact</h3>
          <dl class="grid grid-cols-1 md:grid-cols-3 gap-4">
            <div v-if="renter.emergency_contact_name">
              <dt class="text-sm font-medium text-gray-500">Name</dt>
              <dd class="text-sm text-gray-900">{{ renter.emergency_contact_name }}</dd>
            </div>
            <div v-if="renter.emergency_contact_phone">
              <dt class="text-sm font-medium text-gray-500">Phone</dt>
              <dd class="text-sm text-gray-900">{{ renter.emergency_contact_phone }}</dd>
            </div>
            <div v-if="renter.emergency_contact_relationship">
              <dt class="text-sm font-medium text-gray-500">Relationship</dt>
              <dd class="text-sm text-gray-900 capitalize">{{ renter.emergency_contact_relationship }}</dd>
            </div>
          </dl>
        </div>

        <!-- Lease Information -->
        <RenterLeaseSection :renter-id="renter.id" />

        <!-- Portal Access -->
        <div class="card p-6">
          <h3 class="text-lg font-medium text-gray-900 mb-4">{{ $t('renter.portalAccess', 'Renter Portal Access') }}</h3>

          <div class="flex items-center justify-between">
            <div class="space-y-2">
              <div class="flex items-center space-x-3">
                <span class="text-sm font-medium text-gray-500">{{ $t('renter.invitationStatus', 'Invitation Status') }}:</span>
                <span :class="getInvitationStatusClass(renter.invitation_status)">
                  {{ getInvitationStatusLabel(renter.invitation_status) }}
                </span>
              </div>
              <div v-if="renter.has_linked_user" class="flex items-center space-x-2 text-green-600">
                <CheckCircleIcon class="h-5 w-5" />
                <span class="text-sm">{{ $t('renter.hasPortalAccess', 'Renter has portal access') }}</span>
              </div>
              <div v-else class="flex items-center space-x-2 text-gray-500">
                <XCircleIcon class="h-5 w-5" />
                <span class="text-sm">{{ $t('renter.noPortalAccess', 'Renter has not accessed the portal yet') }}</span>
              </div>
              <div v-if="!renter.email" class="flex items-center space-x-2 text-amber-600">
                <ExclamationTriangleIcon class="h-5 w-5" />
                <span class="text-sm">{{ $t('renter.emailRequired', 'Email address required to send invitation') }}</span>
              </div>
            </div>
            <div class="flex space-x-2">
              <button
                v-if="(!renter.invitation_status || renter.invitation_status === 'none') && !renter.has_linked_user && renter.email"
                @click="handleSendInvitation"
                :disabled="isSendingInvitation"
                class="inline-flex items-center px-4 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50 disabled:cursor-not-allowed"
              >
                <EnvelopeIcon class="h-5 w-5 mr-2" />
                <span v-if="isSendingInvitation">{{ $t('common.sending', 'Sending...') }}</span>
                <span v-else>{{ $t('renter.sendInvitation', 'Send Invitation') }}</span>
              </button>
              <button
                v-if="renter.invitation_status === 'pending' && renter.email"
                @click="handleSendInvitation"
                :disabled="isSendingInvitation"
                class="inline-flex items-center px-4 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50 disabled:cursor-not-allowed"
              >
                <EnvelopeIcon class="h-5 w-5 mr-2" />
                <span v-if="isSendingInvitation">{{ $t('common.sending', 'Sending...') }}</span>
                <span v-else>{{ $t('renter.resendInvitation', 'Resend Invitation') }}</span>
              </button>
              <button
                v-if="renter.invitation_status === 'pending'"
                @click="handleCancelInvitation"
                :disabled="isSendingInvitation"
                class="inline-flex items-center px-4 py-2 border border-gray-300 rounded-md shadow-sm text-sm font-medium text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50 disabled:cursor-not-allowed"
              >
                <XCircleIcon class="h-5 w-5 mr-2" />
                {{ $t('renter.cancelInvitation', 'Cancel Invitation') }}
              </button>
            </div>
          </div>
        </div>

        <!-- System Information -->
        <div class="card p-6">
          <h3 class="text-lg font-medium text-gray-900 mb-4">System Information</h3>
          <dl class="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div>
              <dt class="text-sm font-medium text-gray-500">Created</dt>
              <dd class="text-sm text-gray-900">{{ formatDateTime(renter.created_at) }}</dd>
            </div>
            <div>
              <dt class="text-sm font-medium text-gray-500">Last Updated</dt>
              <dd class="text-sm text-gray-900">{{ formatDateTime(renter.updated_at) }}</dd>
            </div>
            <div>
              <dt class="text-sm font-medium text-gray-500">Renter ID</dt>
              <dd class="text-sm text-gray-900 font-mono text-xs">{{ renter.id }}</dd>
            </div>
          </dl>
        </div>
      </div>
    </div>

    <!-- Delete Confirmation Modal -->
    <div v-if="showDeleteConfirmation" class="fixed inset-0 z-50 overflow-y-auto">
      <div class="flex items-center justify-center min-h-screen px-4 py-6 text-center">
        <div class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity" @click="showDeleteConfirmation = false"></div>
        <div class="relative bg-white rounded-lg text-left overflow-hidden shadow-xl transform transition-all sm:max-w-lg sm:w-full">
          <div class="bg-white px-4 pt-5 pb-4 sm:p-6 sm:pb-4">
            <div class="sm:flex sm:items-start">
              <div class="mx-auto flex-shrink-0 flex items-center justify-center h-12 w-12 rounded-full bg-red-100 sm:mx-0 sm:h-10 sm:w-10">
                <ExclamationTriangleIcon class="h-6 w-6 text-red-600" />
              </div>
              <div class="mt-3 text-center sm:mt-0 sm:ml-4 sm:text-left">
                <h3 class="text-lg leading-6 font-medium text-gray-900">Delete Renter</h3>
                <div class="mt-2">
                  <p class="text-sm text-gray-500">
                    Are you sure you want to delete {{ getDisplayName(renter!) }}? This action cannot be undone.
                  </p>
                </div>
              </div>
            </div>
          </div>
          <div class="bg-gray-50 px-4 py-3 sm:px-6 sm:flex sm:flex-row-reverse">
            <button
              type="button"
              @click="handleDelete"
              :disabled="isDeleting"
              class="w-full inline-flex justify-center rounded-md border border-transparent shadow-sm px-4 py-2 bg-red-600 text-base font-medium text-white hover:bg-red-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-red-500 sm:ml-3 sm:w-auto sm:text-sm disabled:opacity-50"
            >
              {{ isDeleting ? 'Deleting...' : 'Delete' }}
            </button>
            <button
              type="button"
              @click="showDeleteConfirmation = false"
              class="mt-3 w-full inline-flex justify-center rounded-md border border-gray-300 shadow-sm px-4 py-2 bg-white text-base font-medium text-gray-700 hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 sm:mt-0 sm:ml-3 sm:w-auto sm:text-sm"
            >
              Cancel
            </button>
          </div>
        </div>
      </div>
    </div>
    <RenterPostalAddressDialog
      v-if="renter"
      :open="postalDialogOpen"
      :renter-id="renter.id"
      :initial="postalAddress"
      @close="postalDialogOpen = false"
      @saved="loadRenter"
    />
  </div>
</template>

<script setup lang="ts">
import { partyName, titledPartyName } from '@/utils/partyName'
import { isNaturalPersonCategory, normalizePartyCategory, partyCategoryLabelKey } from '@/utils/partyCategory'
import { useLegalForms } from '@/composables/useLegalForms'
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { withSalutation } from '@/utils/salutation'
import { formatCalendarDate, formatDateTime as _formatDateTime } from '@/utils/date'
import {
  ArrowLeftIcon,
  UserIcon,
  TrashIcon,
  ExclamationTriangleIcon,
  EnvelopeIcon,
  CheckCircleIcon,
  XCircleIcon,
  PencilIcon,
  PlusIcon,
  ClipboardDocumentIcon,
  ShieldCheckIcon,
  ClockIcon
} from '@heroicons/vue/24/outline'
import { renterService } from '@/services/renterService'
import { useTaxNumberField } from '@/composables/useTaxNumberField'
import RenterLeaseSection from '../components/RenterLeaseSection.vue'
import RenterRepresentativesCard from '../components/RenterRepresentativesCard.vue'
import RenterPostalAddressDialog from '../components/RenterPostalAddressDialog.vue'
import PostalMailingLabel from '@/shared/components/PostalMailingLabel.vue'
import { usePostalAddressSchema } from '@/composables/usePostalAddressSchema'
import { postalAddressFromWire, postalLinesOf } from '@/utils/postalAddress'
import { useRolePermissions } from '@/composables/useRolePermissions'
import { useToast } from '@/composables/useToast'
import { formatMoney, getDefaultCurrency } from '@/utils/currency'

const { t } = useI18n()
const taxNumberField = useTaxNumberField()
const { labelFor: legalFormLabelFor } = useLegalForms()
const route = useRoute()
const router = useRouter()
const toast = useToast()

const renter = ref<any>(null)
// An organisation renter's postal address (when the agency's country asks it): shown as a mailing label, else pending.
const { asks: asksPostal } = usePostalAddressSchema()
const asksPostalAddress = computed(() => !!renter.value && asksPostal('renter', !isNaturalPersonCategory(renter.value.renter_type)))
const postalAddress = computed(() => postalAddressFromWire(renter.value?.postal_address))
const postalLines = computed(() => postalLinesOf(postalAddress.value?.line))
const postalDialogOpen = ref(false)
const isLoading = ref(true)
const error = ref<string | null>(null)
const showDeleteConfirmation = ref(false)
const isDeleting = ref(false)
const isSendingInvitation = ref(false)
const isVerifying = ref(false)

const renterId = computed(() => route.params.id as string)
const { hasPermission } = useRolePermissions()
const canEditRenter = computed(() => hasPermission('renters', 'write'))

// Re-fetch the renter quietly: the contact person mirrors the primary legal representative.
async function refreshRenter() {
  if (!renterId.value) return
  try {
    renter.value = await renterService.getRenter(renterId.value)
  } catch {
    // keep the page as it was
  }
}
const legalFormLabel = computed(() => legalFormLabelFor(renter.value?.legal_form))

async function loadRenter() {
  if (!renterId.value) return

  isLoading.value = true
  error.value = null

  try {
    renter.value = await renterService.getRenter(renterId.value)
  } catch (err: any) {
    error.value = err.message || 'Failed to load renter'
    console.error('Failed to load renter:', err)
  } finally {
    isLoading.value = false
  }
}

async function handleDelete() {
  if (!renter.value) return

  isDeleting.value = true

  try {
    await renterService.deleteRenter(renter.value.id)
    router.push({ name: 'renters' })
  } catch (err: any) {
    console.error('Failed to delete renter:', err)
    error.value = err.message || 'Failed to delete renter'
  } finally {
    isDeleting.value = false
    showDeleteConfirmation.value = false
  }
}

async function copyRenterCode() {
  if (!renter.value?.renter_code) return

  try {
    await navigator.clipboard.writeText(renter.value.renter_code)
    toast.success('Renter code copied to clipboard')
  } catch (err) {
    console.error('Failed to copy:', err)
  }
}

function getDisplayName(renter: any): string {
  return titledPartyName(renter, t) || 'Unknown'
}

function getInitials(renter: any): string {
  const name = partyName(renter) || 'Unknown'
  return name.split(' ').map(n => n[0]).join('').substring(0, 2).toUpperCase()
}

function getTypeColor(type: string): string {
  const colors: Record<string, string> = {
    individual: 'bg-green-500',
    individual_enterprise: 'bg-teal-500',
    company: 'bg-blue-500',
    nonprofit: 'bg-purple-500',
    public_body: 'bg-amber-500',
    other_organization: 'bg-gray-500'
  }
  return colors[normalizePartyCategory(type)] || 'bg-gray-500'
}

function getTypeBadgeClass(type: string): string {
  const classes: Record<string, string> = {
    individual: 'bg-green-100 text-green-800',
    individual_enterprise: 'bg-teal-100 text-teal-800',
    company: 'bg-blue-100 text-blue-800',
    nonprofit: 'bg-purple-100 text-purple-800',
    public_body: 'bg-amber-100 text-amber-800',
    other_organization: 'bg-gray-100 text-gray-800'
  }
  return classes[normalizePartyCategory(type)] || 'bg-gray-100 text-gray-800'
}

function getStatusBadgeClass(status: string): string {
  const classes: Record<string, string> = {
    active: 'bg-green-100 text-green-800',
    pending: 'bg-yellow-100 text-yellow-800',
    inactive: 'bg-gray-100 text-gray-800',
    suspended: 'bg-red-100 text-red-800'
  }
  return classes[status] || 'bg-gray-100 text-gray-800'
}

function formatDate(dateStr: string): string {
  return formatCalendarDate(dateStr)
}

const formatDateTime = (dateStr: string) => _formatDateTime(dateStr)

// formatCurrency delegates to centralized utility
function formatCurrency(amount: number, currency: string = getDefaultCurrency()): string {
  return formatMoney(amount, currency)
}

function getVerificationBadgeClass(status?: string): string {
  const classes: Record<string, string> = {
    verified: 'bg-green-100 text-green-800',
    pending: 'bg-yellow-100 text-yellow-800',
    incomplete: 'bg-orange-100 text-orange-800',
    rejected: 'bg-red-100 text-red-800',
    expired: 'bg-gray-100 text-gray-800'
  }
  return classes[status || 'pending'] || 'bg-gray-100 text-gray-800'
}

function getVerificationLabel(status?: string): string {
  const labels: Record<string, string> = {
    verified: 'Verified',
    pending: 'Pending Verification',
    incomplete: 'Incomplete',
    rejected: 'Rejected',
    expired: 'Expired'
  }
  return labels[status || 'pending'] || 'Unknown'
}

async function handleVerifyRenter() {
  if (!renter.value) return

  isVerifying.value = true
  try {
    await renterService.verifyRenter(renter.value.id)
    renter.value.verification_status = 'verified'
    toast.success('Renter verified successfully')
  } catch (err: any) {
    console.error('Failed to verify renter:', err)
    toast.error(err.message || 'Failed to verify renter')
  } finally {
    isVerifying.value = false
  }
}

function getInvitationStatusLabel(status?: string): string {
  switch (status) {
    case 'accepted': return 'Accepted'
    case 'pending': return 'Pending'
    case 'expired': return 'Expired'
    case 'none':
    default: return 'Not Invited'
  }
}

function getInvitationStatusClass(status?: string): string {
  switch (status) {
    case 'accepted': return 'inline-flex px-2 py-1 text-xs font-semibold rounded-full bg-green-100 text-green-800'
    case 'pending': return 'inline-flex px-2 py-1 text-xs font-semibold rounded-full bg-yellow-100 text-yellow-800'
    case 'expired': return 'inline-flex px-2 py-1 text-xs font-semibold rounded-full bg-red-100 text-red-800'
    case 'none':
    default: return 'inline-flex px-2 py-1 text-xs font-semibold rounded-full bg-gray-100 text-gray-800'
  }
}

async function handleSendInvitation() {
  if (!renter.value) return

  isSendingInvitation.value = true

  try {
    const isPending = renter.value.invitation_status === 'pending'
    isPending
      ? await renterService.resendInvitation(renter.value.id)
      : await renterService.sendInvitation(renter.value.id)

    toast.success(t('renter.invitation.sentSuccess'), t('renter.invitation.title'))
    renter.value.invitation_status = 'pending'
  } catch (err: any) {
    toast.error(err.message || t('renter.invitation.sentFailed'), t('renter.invitation.title'))
    console.error('Failed to send invitation:', err)
  } finally {
    isSendingInvitation.value = false
  }
}

async function handleCancelInvitation() {
  if (!renter.value) return

  isSendingInvitation.value = true

  try {
    await renterService.cancelInvitation(renter.value.id)
    toast.success(t('renter.invitation.cancelledSuccess'), t('renter.invitation.title'))
    renter.value.invitation_status = 'none'
  } catch (err: any) {
    toast.error(err.message || t('renter.invitation.cancelledFailed'), t('renter.invitation.title'))
    console.error('Failed to cancel invitation:', err)
  } finally {
    isSendingInvitation.value = false
  }
}

onMounted(() => {
  loadRenter()
})
</script>

<style scoped>
.btn-primary {
  @apply inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md shadow-sm text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500;
}

.btn-danger {
  @apply inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md shadow-sm text-white bg-red-600 hover:bg-red-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-red-500;
}

.card {
  @apply bg-white rounded-lg shadow;
}
</style>
