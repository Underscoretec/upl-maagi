<template>
  <div class="min-h-screen bg-gray-50">
    <div class="mx-auto w-full min-w-0 max-w-[1600px] px-4 py-6 sm:px-6 lg:px-8">
      <!-- Header -->
      <DsPageHeader class="mb-6" :title="$t('owner.details')" :subtitle="$t('owner.subtitle')">
        <template #eyebrow>
          <DsButton variant="ghost" size="sm" :aria-label="$t('owner.backToList')" @click="goBack">
            <template #icon><ArrowLeftIcon class="h-4 w-4" /></template>
            {{ $t('owner.backToList') }}
          </DsButton>
        </template>
        <template v-if="owner" #actions>
          <DsButton data-testid="edit-owner-button" @click="router.push({ name: 'owners-edit', params: { id: owner.id } })">
            <template #icon><PencilIcon class="h-4 w-4" /></template>
            {{ $t('common.edit') }}
          </DsButton>
          <OwnerRowMenu
            :owner-id="owner.id"
            :name="identityName"
            :reference="owner.ownerCode || ''"
            :category-label="typeLabel"
            :active="owner.status === 'active'"
            :can="rowCan"
            @action="onHeaderAction"
          />
          <DsButton variant="danger" data-testid="delete-owner-button" @click="showDeleteConfirmation = true">
            <template #icon><TrashIcon class="h-4 w-4" /></template>
            {{ $t('common.delete') }}
          </DsButton>
        </template>
      </DsPageHeader>

      <DsCard v-if="owner" class="mb-6" padding="md" data-testid="owner-page-identity">
        <div class="flex flex-wrap items-start justify-between gap-3">
          <OwnerIdentity :owner="owner" size="md" />
          <div class="flex flex-wrap items-center gap-2">
            <OwnerTypePill :code="owner.ownerType" :label="typeLabel" />
            <OwnerStatusBadge :active="owner.status === 'active'" />
            <span v-if="owner.verificationStatus" :class="verificationClass">
              {{ $t(`owner.verificationStatus.${owner.verificationStatus}`) }}
            </span>
          </div>
        </div>
        <div class="mt-4 grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-4" data-testid="owner-summary">
          <DsKpiTile
            interactive
            :label="$t('ownerDirectory.quick.properties')"
            :value="owner.properties_count ?? 0"
            data-testid="summary-properties-tile"
            @select="router.push({ name: 'properties-list', query: { owner: owner.id } })"
          />
          <div class="rounded-xl border border-line p-4">
            <span class="block text-small font-medium text-secondary-500">{{ $t('ownerDirectory.quick.contact') }}</span>
            <OwnerContactCell :owner="directoryOwner" class="mt-1" />
          </div>
          <div class="rounded-xl border border-line p-4">
            <span class="block text-small font-medium text-secondary-500">{{ $t('ownerDirectory.quick.email') }}</span>
            <span class="mt-1 block break-all text-sm font-medium text-gray-900">{{ owner.email || '—' }}</span>
            <span class="mt-0.5 flex items-center gap-1 text-xs" :class="formattedPhone ? 'text-gray-600' : 'text-gray-400'">
              <PhoneIcon class="h-3.5 w-3.5 flex-none" aria-hidden="true" />{{ formattedPhone ?? $t('ownerDirectory.row.phoneUnavailable') }}
            </span>
          </div>
          <div class="space-y-2 rounded-xl border border-line p-4" data-testid="owner-profile-summary">
            <div class="flex items-center justify-between gap-2"><span class="text-small text-secondary-500">{{ $t('ownerDirectory.profile.engagements') }}</span><OwnerProfilePills :owner="directoryOwner" kind="engagements" /></div>
            <div class="flex items-center justify-between gap-2"><span class="text-small text-secondary-500">{{ $t('ownerDirectory.table.taxProfile') }}</span><OwnerProfilePills :owner="directoryOwner" kind="tax" /></div>
            <div class="flex items-center justify-between gap-2"><span class="text-small text-secondary-500">{{ $t('ownerDirectory.table.payoutStatus') }}</span><OwnerProfilePills :owner="directoryOwner" kind="payout" /></div>
          </div>
        </div>
      </DsCard>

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
        <DsTabs v-model="activeTab" id-prefix="owner" :tabs="dsTabs" :aria-label="$t('owner.details')" />

        <!-- Overview Tab -->
        <div v-show="activeTab === 'overview'" class="space-y-6">
          <!-- Basic Information -->
          <div class="grid grid-cols-1 gap-6 md:grid-cols-2">
            <!-- Contact Information -->
            <DsCard :title="$t('owner.contactInfo')" data-testid="owner-contact-card">
              <dl class="space-y-3">
                <div>
                  <dt class="text-sm font-medium text-gray-500">{{ $t('common.email') }}</dt>
                  <dd class="text-sm text-gray-900">{{ owner.email }}</dd>
                </div>
                <div v-if="owner.phone">
                  <dt class="text-sm font-medium text-gray-500">{{ $t('common.phone') }}</dt>
                  <dd class="text-sm text-gray-900">{{ displayPhone(owner.phone) ?? owner.phone }}</dd>
                </div>
                <div v-if="postalLines.length" data-testid="owner-postal-address-detail">
                  <dt class="text-sm font-medium text-gray-500">{{ $t('country_forms.postal_address.mailing_label_title') }}</dt>
                  <dd class="mt-1 text-sm">
                    <PostalMailingLabel :addressee="getOwnerDisplayName(owner)" :lines="postalLines" :country="shownPostal?.fields.country" />
                    <button v-if="legacyPostal && asksPostalAddress" type="button" class="mt-2 font-medium text-primary-700 hover:text-primary-800" data-testid="owner-postal-address-complete" @click="postalDialogOpen = true">
                      {{ $t('country_forms.postal_address.complete') }}
                    </button>
                  </dd>
                </div>
                <div v-else-if="asksPostalAddress" data-testid="owner-postal-address-pending">
                  <dt class="text-sm font-medium text-gray-500">{{ $t('country_forms.postal_address.group') }}</dt>
                  <dd class="mt-1 flex flex-wrap items-center gap-3 text-sm">
                    <span class="rounded-full bg-amber-100 px-2 py-0.5 text-xs font-medium text-amber-800">{{ $t('country_forms.postal_address.pending') }}</span>
                    <button type="button" class="font-medium text-primary-700 hover:text-primary-800" data-testid="owner-postal-address-complete" @click="postalDialogOpen = true">
                      {{ $t('country_forms.postal_address.complete') }}
                    </button>
                  </dd>
                </div>
                <div v-if="owner.secondaryPhone">
                  <dt class="text-sm font-medium text-gray-500">{{ $t('common.secondaryPhone') }}</dt>
                  <dd class="text-sm text-gray-900">{{ owner.secondaryPhone }}</dd>
                </div>
                <!-- Manager/Contact field - context-aware labeling -->
                <div v-if="owner.managerName">
                  <dt class="text-sm font-medium text-gray-500">
                    {{ isNaturalPersonCategory(owner.ownerType) ? $t('owner.designatedContact') : $t('owner.managerName') }}
                  </dt>
                  <dd class="text-sm text-gray-900">
                    {{ withSalutation(owner.managerSalutation, owner.managerName, t) }}
                    <span v-if="managerCapacityLabel" class="text-gray-500" data-testid="owner-manager-capacity">· {{ managerCapacityLabel }}</span>
                  </dd>
                </div>
              </dl>
            </DsCard>

            <!-- Identity Information -->
            <DsCard :title="$t('owner.identityInfo')" data-testid="owner-identity-card">
              <dl class="space-y-3">
                <div>
                  <dt class="text-sm font-medium text-gray-500">{{ $t('owner.ownerType.title') }}</dt>
                  <dd class="text-sm text-gray-900">{{ $t(partyCategoryLabelKey(owner.ownerType)) }}</dd>
                </div>
                <div v-if="isOrganizationCategory(owner.ownerType) && legalFormLabel" data-testid="owner-legal-form-detail">
                  <dt class="text-sm font-medium text-gray-500">{{ $t('legal_form.label') }}</dt>
                  <dd class="text-sm text-gray-900">{{ legalFormLabel }}</dd>
                </div>
                <div v-if="isNaturalPersonCategory(owner.ownerType) && owner.profession">
                  <dt class="text-sm font-medium text-gray-500">{{ $t('owner.profession') }}</dt>
                  <dd class="text-sm text-gray-900">{{ owner.profession }}</dd>
                </div>
                <div v-if="isNaturalPersonCategory(owner.ownerType) && owner.nationality">
                  <dt class="text-sm font-medium text-gray-500">{{ $t('owner.nationality') }}</dt>
                  <dd class="text-sm text-gray-900">{{ owner.nationality }}</dd>
                </div>
              </dl>
            </DsCard>
          </div>

        <!-- Identity Documents (Secure) -->
        <DsCard :title="$t('owner.identityDocuments')">
          <template #actions>
            <span class="flex items-center text-caption text-warning-700">
              <LockClosedIcon class="mr-1 h-4 w-4" aria-hidden="true" />
              {{ $t('owner.sensitiveInfo') }}
            </span>
          </template>

          <!-- Show documents if available -->
          <dl v-if="hasIdentityDocuments" class="grid grid-cols-1 md:grid-cols-2 gap-4">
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
        </DsCard>

        <!-- Tax profile -->
        <DsCard data-testid="owner-tax-profile" :title="$t('tax_number.profile')">
          <dl class="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div>
              <dt class="text-sm font-medium text-gray-500">{{ taxNumberField.label.value }}</dt>
              <dd class="text-sm text-gray-900 font-mono" data-testid="owner-tax-number-value">
                {{ taxLast4 ? '••••' + taxLast4 : $t('tax_number.notRecorded') }}
              </dd>
            </div>
            <div v-if="subcategoryLabel">
              <dt class="text-sm font-medium text-gray-500">{{ $t('legal_form.subcategory_label', { form: legalFormLabel }) }}</dt>
              <dd class="text-sm text-gray-900" data-testid="owner-legal-form-subcategory-value">{{ subcategoryLabel }}</dd>
            </div>
          </dl>
        </DsCard>

        <!-- Succession -->
        <OwnerSuccessionCard
          ref="successionCard"
          :owner-id="ownerId"
          :owner-type="owner.ownerType"
          :owner-name="personName"
          :owner-salutation="owner.salutation"
          @changed="refreshOwner"
        />

        <!-- Representatives -->
        <div id="owner-representatives" class="scroll-mt-24">
          <OwnerRepresentativesCard :owner-id="ownerId" :owner-type="owner.ownerType" @changed="onRepresentativesChanged" />
        </div>

        <!-- Payout accounts: masked destinations, added through the drawer -->
        <OwnerBankAccountsSummary :owner-id="ownerId" :owner-name="payoutOwnerName" :owner-kind="payoutOwnerKind" />

        <!-- Owner Portal Access -->
        <DsCard :title="$t('owner.portalAccess')">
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
        </DsCard>

        <!-- Address Information -->
        <DsCard v-if="owner.address" :title="$t('owner.address')">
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
        </DsCard>

        <!-- Tax Information -->
        <DsCard v-if="owner.taxInfo" :title="$t('owner.taxInfo')">
          <dl class="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div v-if="owner.taxInfo.taxManagementPreference">
              <dt class="text-sm font-medium text-gray-500">{{ $t('owner.taxManagementPreference.title') }}</dt>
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
        </DsCard>

        <!-- Metadata -->
        <DsCard :title="$t('owner.systemInfo')">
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
        </DsCard>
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
          <OwnerBankAccounts :owner-id="ownerId" :owner-name="payoutOwnerName" :owner-kind="payoutOwnerKind" />
        </div>

        <!-- Disbursements Tab -->
        <div v-if="activeTab === 'disbursements'">
          <OwnerDisbursementsTab :owner-id="ownerId" />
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
    <OwnerPostalAddressDialog
      v-if="owner"
      :open="postalDialogOpen"
      :owner-id="owner.id"
      :initial="shownPostal"
      @close="postalDialogOpen = false"
      @saved="refreshOwner"
    />

    <ConfirmationModal
      v-if="showDeleteConfirmation"
      :title="$t('owner.deleteConfirm')"
      :message="$t('owner.deleteMessage', { name: owner ? getOwnerDisplayName(owner) : '' })"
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
import { ref, onMounted, computed, onUnmounted, nextTick } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { withSalutation } from '@/utils/salutation'
import { titledPartyName } from '@/utils/partyName'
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
  ArrowsRightLeftIcon,
  BanknotesIcon,
} from '@heroicons/vue/24/outline'
import { useOwnerStore, type Owner, type OwnerType } from '@/stores/owner'
import { formatCalendarDate } from '@/utils/date'
import { isNaturalPersonCategory, isOrganizationCategory, normalizePartyCategory, partyCategoryLabelKey } from '@/utils/partyCategory'
import { useLegalForms } from '@/composables/useLegalForms'
import { usePostalAddressSchema } from '@/composables/usePostalAddressSchema'
import { ownerRepresentativesApi } from '@/services/ownerRepresentativesApi'
import { useRepresentativeCapacities } from '@/composables/useRepresentativeCapacities'
import { postalLinesOf } from '@/utils/postalAddress'
import { legacyAddressToPostal } from '@/features/owners/utils/ownerEdit'
import { usePhoneDefaults } from '@/composables/usePhoneDefaults'
import OwnerIdentity from '@/shared/components/OwnerIdentity.vue'
import { DsButton, DsCard, DsKpiTile, DsPageHeader, DsTabs } from '@/shared/components/ds'
import OwnerProfilePills from '@/features/owners/components/directory/OwnerProfilePills.vue'
import { ownerDirectoryApi } from '@/services/ownerDirectoryApi'
import OwnerTypePill from '@/features/owners/components/directory/OwnerTypePill.vue'
import OwnerStatusBadge from '@/features/owners/components/directory/OwnerStatusBadge.vue'
import OwnerContactCell from '@/features/owners/components/directory/OwnerContactCell.vue'
import OwnerRowMenu, { type RowAction } from '@/features/owners/components/directory/OwnerRowMenu.vue'
import { usePartyCategories } from '@/composables/usePartyCategories'
import { useRolePermissions } from '@/composables/useRolePermissions'
import { displayPhone } from '@/utils/phone'
import { ownerDisplayName } from '@/shared/utils/ownerIdentity'
import type { DirectoryOwner } from '@/features/owners/utils/ownerDirectory'
import { PhoneIcon } from '@heroicons/vue/24/outline'
import PostalMailingLabel from '@/shared/components/PostalMailingLabel.vue'
import OwnerPostalAddressDialog from '@/features/owners/components/OwnerPostalAddressDialog.vue'
import { useLegalFormSubcategories } from '@/composables/useLegalFormSubcategories'
import { useTaxNumberField } from '@/composables/useTaxNumberField'
import { usePropertyTaxAccount } from '@/composables/usePropertyTaxAccount'
import ConfirmationModal from '@/components/ui/ConfirmationModal.vue'
import OwnerPropertiesTab from '@/features/owners/components/tabs/OwnerPropertiesTab.vue'
import OwnerDisbursementsTab from '@/features/owners/components/tabs/OwnerDisbursementsTab.vue'
import ExpenseListView from '@/features/expenses/views/ExpenseListView.vue'
import OwnerBankAccounts from '@/features/owners/components/OwnerBankAccounts.vue'
import OwnerRepresentativesCard from '@/features/owners/components/OwnerRepresentativesCard.vue'
import OwnerSuccessionCard from '@/features/owners/components/OwnerSuccessionCard.vue'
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
const { labelFor: legalFormLabelFor } = useLegalForms()
const legalFormLabel = computed(() => legalFormLabelFor(owner.value?.legalForm))

// Check if owner has any identity documents
const hasIdentityDocuments = computed(() => {
  if (!owner.value) return false
  return !!(owner.value.passportNumber || owner.value.nationalId || owner.value.taxId)
})

// DsTabs items: the same tabs with a count where the owner payload carries one
const dsTabs = computed(() =>
  tabs.value.map((tab) => ({
    value: tab.id,
    label: tab.label,
    icon: tab.icon,
    count: tab.id === 'properties' && (owner.value?.properties_count ?? 0) > 0 ? owner.value?.properties_count : undefined,
  })),
)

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
    id: 'disbursements',
    label: t('owner.tabs.disbursements'),
    icon: BanknotesIcon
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
const ownerTypeConfig: Record<string, { class: string }> = {
  individual: { class: 'inline-flex px-2 py-1 text-xs font-semibold rounded-full bg-green-100 text-green-800' },
  individual_enterprise: { class: 'inline-flex px-2 py-1 text-xs font-semibold rounded-full bg-teal-100 text-teal-800' },
  nonprofit: { class: 'inline-flex px-2 py-1 text-xs font-semibold rounded-full bg-pink-100 text-pink-800' },
  public_body: { class: 'inline-flex px-2 py-1 text-xs font-semibold rounded-full bg-cyan-100 text-cyan-800' },
  other_organization: { class: 'inline-flex px-2 py-1 text-xs font-semibold rounded-full bg-gray-100 text-gray-800' },
  company: { class: 'inline-flex px-2 py-1 text-xs font-semibold rounded-full bg-blue-100 text-blue-800' },
  trust: { class: 'inline-flex px-2 py-1 text-xs font-semibold rounded-full bg-purple-100 text-purple-800' },
  partnership: { class: 'inline-flex px-2 py-1 text-xs font-semibold rounded-full bg-indigo-100 text-indigo-800' },
  joint_tenancy: { class: 'inline-flex px-2 py-1 text-xs font-semibold rounded-full bg-orange-100 text-orange-800' }
}

const getOwnerTypeBadgeClass = (ownerType: OwnerType): string => {
  return ownerTypeConfig[normalizePartyCategory(ownerType)]?.class || 'inline-flex px-2 py-1 text-xs font-semibold rounded-full bg-gray-100 text-gray-800'
}

const getOwnerDisplayName = (owner: Owner): string => {
  return titledPartyName(owner, t) || 'Name Not Available'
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

const taxNumberField = useTaxNumberField()
const { getAccountsByOwner } = usePropertyTaxAccount()
const taxLast4 = ref('')
const taxSubcategory = ref('')
const ownerLegalForm = computed(() => (owner.value as { legalForm?: string } | null)?.legalForm || '')
const { labelFor: subcategoryLabelFor } = useLegalFormSubcategories(ownerLegalForm)
const subcategoryLabel = computed(() => subcategoryLabelFor(taxSubcategory.value))

const loadTaxProfile = async () => {
  try {
    const res = await getAccountsByOwner(ownerId.value)
    taxLast4.value = (res.accounts || []).find((a) => a.account_number_last4)?.account_number_last4 || ''
    taxSubcategory.value = ((res.accounts || []).find((a) => a.taxpayer_subcategory) as { taxpayer_subcategory?: string } | undefined)?.taxpayer_subcategory || ''
  } catch {
    taxLast4.value = ''
  }
}

// Re-fetch the owner quietly: the manager name mirrors the primary legal representative.
const { asks: asksPostal, format: formatPostal, parseStreet } = usePostalAddressSchema()
const { defaults: phoneDefaults } = usePhoneDefaults()
const { labelFor: capacityLabelFor } = useRepresentativeCapacities()
const managerCapacity = ref('')
const managerCapacityLabel = computed(() => capacityLabelFor(managerCapacity.value))
// The legal representative's capacity lives with the representatives, not on the owner.
const loadManagerCapacity = async () => {
  managerCapacity.value = ''
  if (!owner.value || isNaturalPersonCategory(owner.value.ownerType)) return
  try {
    const reps = (await ownerRepresentativesApi.list(owner.value.id)) ?? []
    const rep = reps.find((r) => r.role === 'legal_representative' && r.is_primary) ?? reps.find((r) => r.role === 'legal_representative')
    managerCapacity.value = rep?.capacity ?? ''
  } catch {
    managerCapacity.value = ''
  }
}
const asksPostalAddress = computed(() => !!owner.value && asksPostal('owner', !isNaturalPersonCategory(owner.value.ownerType)))
// An owner without a postal address but with a legacy street address shows (and prefills from) that address.
const legacyPostal = computed(() =>
  owner.value && !owner.value.postalAddress
    ? legacyAddressToPostal(owner.value.address, {
        agencyCountry: (phoneDefaults.value.country ?? '').toUpperCase(),
        formatLine: formatPostal,
        parseStreet,
      })
    : null,
)
const shownPostal = computed(() => owner.value?.postalAddress ?? legacyPostal.value)
const postalLines = computed(() => postalLinesOf(shownPostal.value?.line))
const postalDialogOpen = ref(false)
const successionCard = ref<InstanceType<typeof OwnerSuccessionCard> | null>(null)
const personName = computed(() =>
  owner.value && isNaturalPersonCategory(owner.value.ownerType)
    ? [owner.value.firstName, owner.value.lastName].filter(Boolean).join(' ')
    : '',
)
// The owner as named in the payout account drawer: the person's name, or the organisation's.
const payoutOwnerName = computed(() => {
  const o = owner.value
  if (!o) return ''
  return isNaturalPersonCategory(o.ownerType) ? personName.value : o.companyName || ''
})
const payoutOwnerKind = computed(() => (owner.value && isNaturalPersonCategory(owner.value.ownerType) ? 'person' : 'organization'))
// A representative being verified can lift a payout hold, so the succession card is read again.
const onRepresentativesChanged = async () => {
  await refreshOwner()
  void loadPrimaryContact()
  successionCard.value?.reload()
}

// ---- header: the same identity, summary and actions as the owners list ------------------
const perms = useRolePermissions()
const { options: categoryOptions } = usePartyCategories('owner')
const typeLabel = computed(() => {
  const code = owner.value?.ownerType || 'individual'
  const o = categoryOptions.value.find((x) => x.value === code)
  return o?.shortLabel ?? o?.label ?? t(partyCategoryLabelKey(code))
})
const identityName = computed(() => ownerDisplayName(owner.value ?? undefined))
const formattedPhone = computed(() => displayPhone(owner.value?.phone))
// The owner's row of the owners list: primary contact, engagements, tax profile and payout account.
const listRow = ref<DirectoryOwner | null>(null)
async function loadPrimaryContact() {
  const code = owner.value?.ownerCode
  if (!code) return
  try {
    const page = await ownerDirectoryApi.list({ search: code, page: 1, page_size: 5 })
    listRow.value = (page.items ?? []).find((o) => o.id === ownerId.value) ?? null
  } catch {
    listRow.value = null
  }
}
// The store's owner in the list's shape, so the cells read it the same way.
const directoryOwner = computed<DirectoryOwner>(() => ({
  id: owner.value?.id ?? '',
  owner_type: owner.value?.ownerType,
  company_name: owner.value?.companyName,
  first_name: owner.value?.firstName,
  last_name: owner.value?.lastName,
  salutation: owner.value?.salutation,
  phone: owner.value?.phone,
  primary_contact: listRow.value?.primary_contact ?? null,
  engagement_types: listRow.value?.engagement_types,
  tax_profile_state: listRow.value?.tax_profile_state,
  has_payout_account: listRow.value?.has_payout_account,
}))
const allowed = (resource: string, actions: string[]) =>
  perms.isAgencyAdmin.value || perms.isSystemAdmin.value || actions.some((a) => perms.hasPermission(resource, a))
const rowCan = computed(() => ({
  edit: allowed('owners', ['update', 'write', 'manage']),
  addProperty: allowed('properties', ['create', 'write', 'manage']),
  createEngagement: allowed('engagements', ['create', 'write', 'manage']),
}))
function onHeaderAction(action: RowAction) {
  const id = ownerId.value
  if (action === 'view') activeTab.value = 'overview'
  else if (action === 'edit') router.push({ name: 'owners-edit', params: { id } })
  else if (action === 'add-property') router.push({ name: 'properties-create', params: { ownerId: id } })
  else if (action === 'create-engagement') router.push({ name: 'engagements-create', query: { owner_id: id } })
  else if (action === 'statements') activeTab.value = 'statements'
  else if (action === 'payout') activeTab.value = 'payment-destinations'
  else if (action === 'representatives') {
    activeTab.value = 'overview'
    nextTick(() => document.querySelector('#owner-representatives')?.scrollIntoView({ behavior: 'smooth', block: 'start' }))
  } else if (action === 'deactivate') showDeactivateConfirmation.value = true
  else if (action === 'activate') showReactivateConfirmation.value = true
}

const refreshOwner = async () => {
  try {
    owner.value = await ownerStore.getOwnerById(ownerId.value)
    void loadManagerCapacity()
  } catch {
    // The card already shows its own state; keep the page as it is.
  }
}

const loadOwner = async () => {
  if (!ownerId.value) return

  isLoadingOwner.value = true
  ownerError.value = null

  try {
    owner.value = await ownerStore.getOwnerById(ownerId.value)
    loadTaxProfile()
    void loadManagerCapacity()
    void loadPrimaryContact()
    // A link to a part of the page (the representatives) scrolls there once the page is drawn.
    if (route.hash) {
      await nextTick()
      setTimeout(() => document.querySelector(route.hash)?.scrollIntoView({ block: 'start' }), 250)
    }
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