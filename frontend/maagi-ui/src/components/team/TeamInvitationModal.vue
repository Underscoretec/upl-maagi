<template>
  <div
    v-if="isOpen"
    class="fixed inset-0 z-50 overflow-y-auto"
    aria-labelledby="modal-title"
    role="dialog"
    aria-modal="true"
  >
    <div class="flex min-h-screen items-end justify-center px-4 pb-20 pt-4 text-center sm:block sm:p-0">
      <!-- Backdrop -->
      <div
        class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity"
        aria-hidden="true"
        @click="handleClose"
      ></div>

      <!-- Center trick -->
      <span class="hidden sm:inline-block sm:h-screen sm:align-middle" aria-hidden="true">&#8203;</span>

      <!-- Modal Panel -->
      <div class="inline-block w-full max-w-3xl transform overflow-hidden rounded-lg bg-white px-4 pb-4 pt-5 text-left align-bottom shadow-xl transition-all sm:my-8 sm:p-6 sm:align-middle">

        <!-- Success State -->
        <div v-if="showSuccess" class="text-center py-8">
          <div class="mx-auto flex h-16 w-16 items-center justify-center rounded-full bg-green-100 mb-4">
            <svg class="h-10 w-10 text-green-600" fill="currentColor" viewBox="0 0 20 20">
              <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clip-rule="evenodd" />
            </svg>
          </div>
          <h3 class="text-2xl font-bold text-gray-900 mb-2">{{ t('team.invitation.success.title') }}</h3>
          <p class="text-gray-600 mb-6">
            {{ t('team.invitation.success.message', { count: invitationsSent }) }}
          </p>

          <div class="space-y-3">
            <button
              @click="handleNextAction('import')"
              class="w-full py-3 px-4 bg-blue-600 hover:bg-blue-700 text-white font-medium rounded-lg transition-colors"
            >
              {{ t('team.invitation.success.importData') }}
            </button>
            <button
              @click="handleNextAction('dashboard')"
              class="w-full py-3 px-4 bg-white hover:bg-gray-50 border-2 border-gray-300 text-gray-700 font-medium rounded-lg transition-colors"
            >
              {{ t('team.invitation.success.goToDashboard') }}
            </button>
          </div>
        </div>

        <!-- Wizard Steps -->
        <div v-else>
          <!-- Header -->
          <div class="mb-6">
            <div class="mx-auto flex h-12 w-12 items-center justify-center rounded-full bg-blue-100">
              <svg class="h-6 w-6 text-blue-600" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" d="M18 18.72a9.094 9.094 0 003.741-.479 3 3 0 00-4.682-2.72m.94 3.198l.001.031c0 .225-.012.447-.037.666A11.944 11.944 0 0112 21c-2.17 0-4.207-.576-5.963-1.584A6.062 6.062 0 016 18.719m12 0a5.971 5.971 0 00-.941-3.197m0 0A5.995 5.995 0 0012 12.75a5.995 5.995 0 00-5.058 2.772m0 0a3 3 0 00-4.681 2.72 8.986 8.986 0 003.74.477m.94-3.197a5.971 5.971 0 00-.94 3.197M15 6.75a3 3 0 11-6 0 3 3 0 016 0zm6 3a2.25 2.25 0 11-4.5 0 2.25 2.25 0 014.5 0zm-13.5 0a2.25 2.25 0 11-4.5 0 2.25 2.25 0 014.5 0z" />
              </svg>
            </div>
            <div class="mt-3 text-center">
              <h3 id="modal-title" class="text-xl font-bold text-gray-900">
                {{ t('team.invitation.title') }}
              </h3>
              <p class="mt-1 text-sm text-gray-500">
                {{ t('team.invitation.subtitle') }}
              </p>
            </div>
          </div>

          <!-- Progress Steps -->
          <div class="mb-8">
            <div class="flex items-center justify-between">
              <div
                v-for="step in 4"
                :key="step"
                class="flex items-center"
                :class="{ 'flex-1': step < 4 }"
              >
                <div
                  class="flex h-10 w-10 items-center justify-center rounded-full font-semibold text-sm transition-colors"
                  :class="[
                    currentStep === step ? 'bg-blue-600 text-white' :
                    currentStep > step ? 'bg-green-100 text-green-600' :
                    'bg-gray-200 text-gray-600'
                  ]"
                >
                  <svg v-if="currentStep > step" class="h-6 w-6" fill="currentColor" viewBox="0 0 20 20">
                    <path fill-rule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clip-rule="evenodd" />
                  </svg>
                  <span v-else>{{ step }}</span>
                </div>
                <div v-if="step < 4" class="flex-1 h-1 mx-2" :class="currentStep > step ? 'bg-green-200' : 'bg-gray-200'"></div>
              </div>
            </div>
            <div class="mt-2 flex justify-between px-1">
              <span class="text-xs text-gray-600 w-20 text-center">{{ t('team.invitation.step1.label') }}</span>
              <span class="text-xs text-gray-600 w-20 text-center">{{ t('team.invitation.step2.label') }}</span>
              <span class="text-xs text-gray-600 w-20 text-center">{{ t('team.invitation.step3.label') }}</span>
              <span class="text-xs text-gray-600 w-20 text-center">{{ t('team.invitation.step4.label') }}</span>
            </div>
          </div>

          <!-- Step 1: Email Input -->
          <div v-if="currentStep === 1" class="space-y-4">
            <div>
              <label for="email-input" class="block text-sm font-medium text-gray-700 mb-2">
                {{ t('team.invitation.step1.emailLabel') }}
              </label>
              <textarea
                id="email-input"
                v-model="emailInput"
                rows="6"
                class="w-full px-4 py-3 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
                :placeholder="t('team.invitation.step1.emailPlaceholder')"
              />
              <p class="mt-2 text-sm text-gray-500">
                {{ t('team.invitation.step1.emailHelp') }}
              </p>
            </div>

            <div v-if="parsedEmails.length > 0" class="bg-blue-50 p-4 rounded-lg">
              <p class="text-sm font-medium text-blue-900 mb-2">
                {{ t('team.invitation.step1.found', { count: parsedEmails.length }) }}
              </p>
              <ul class="space-y-1">
                <li v-for="email in parsedEmails" :key="email" class="text-sm text-blue-700 flex items-center">
                  <svg class="h-4 w-4 mr-2" fill="currentColor" viewBox="0 0 20 20">
                    <path fill-rule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clip-rule="evenodd" />
                  </svg>
                  {{ email }}
                </li>
              </ul>
            </div>
          </div>

          <!-- Step 2: Role Assignment -->
          <div v-if="currentStep === 2" class="space-y-4 max-h-96 overflow-y-auto">
            <p class="text-sm text-gray-600">{{ t('team.invitation.step2.description') }}</p>

            <div v-for="(member, index) in invitations" :key="index" class="border border-gray-200 rounded-lg p-4 bg-white">
              <div class="flex items-center justify-between mb-3">
                <span class="font-medium text-gray-900">{{ member.email }}</span>
                <button
                  v-if="invitations.length > 1"
                  @click="removeInvitation(index)"
                  class="text-red-600 hover:text-red-800 text-sm font-medium"
                >
                  {{ t('team.invitation.step2.remove') }}
                </button>
              </div>

              <div class="grid grid-cols-2 gap-3 mb-3">
                <div>
                  <label :for="`firstName-${index}`" class="block text-sm text-gray-700 mb-1">
                    {{ t('team.invitation.step2.firstName') }}
                  </label>
                  <input
                    :id="`firstName-${index}`"
                    v-model="member.firstName"
                    type="text"
                    class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
                  />
                </div>
                <div>
                  <label :for="`lastName-${index}`" class="block text-sm text-gray-700 mb-1">
                    {{ t('team.invitation.step2.lastName') }}
                  </label>
                  <input
                    :id="`lastName-${index}`"
                    v-model="member.lastName"
                    type="text"
                    class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
                  />
                </div>
              </div>

              <div>
                <label :for="`role-${index}`" class="block text-sm font-medium text-gray-700 mb-1">
                  {{ t('team.invitation.step2.role') }} <span class="text-red-500">*</span>
                </label>
                <select
                  :id="`role-${index}`"
                  v-model="member.role"
                  required
                  class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
                >
                  <option value="">{{ t('team.invitation.step2.selectRole') }}</option>
                  <option v-for="role in availableRoles" :key="role.slug" :value="role.slug">
                    {{ roleLabel(role.slug, role.name) }}
                  </option>
                </select>

                <div v-if="member.role" class="mt-2 bg-gray-50 p-3 rounded-lg">
                  <p class="text-xs font-medium text-gray-700 mb-1">{{ t('team.invitation.step2.permissions') }}</p>
                  <ul class="text-xs text-gray-600 space-y-1">
                    <li v-for="perm in getRolePermissions(member.role)" :key="perm" class="flex items-start">
                      <span class="mr-1">•</span>
                      <span>{{ perm }}</span>
                    </li>
                  </ul>
                </div>
              </div>

              <div class="mt-3">
                <label :for="`locale-${index}`" class="block text-sm font-medium text-gray-700 mb-1">
                  {{ t('team.invitation.step2.locale') }}
                </label>
                <select
                  :id="`locale-${index}`"
                  v-model="member.locale"
                  class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
                >
                  <option value="en">English</option>
                  <option value="fr">Français</option>
                </select>
              </div>
            </div>
          </div>

          <!-- Step 3: Custom Message -->
          <div v-if="currentStep === 3" class="space-y-4">
            <div>
              <label for="custom-message" class="block text-sm font-medium text-gray-700 mb-2">
                {{ t('team.invitation.step3.messageLabel') }}
              </label>
              <textarea
                id="custom-message"
                v-model="customMessage"
                rows="6"
                class="w-full px-4 py-3 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
                :placeholder="t('team.invitation.step3.messagePlaceholder')"
              />
              <p class="mt-2 text-sm text-gray-500">
                {{ t('team.invitation.step3.messageHelp') }}
              </p>
            </div>

            <div class="bg-blue-50 p-4 rounded-lg border border-blue-200">
              <div class="flex items-start">
                <svg class="h-5 w-5 text-blue-600 mt-0.5 mr-2 flex-shrink-0" fill="currentColor" viewBox="0 0 20 20">
                  <path fill-rule="evenodd" d="M18 10a8 8 0 11-16 0 8 8 0 0116 0zm-7-4a1 1 0 11-2 0 1 1 0 012 0zM9 9a1 1 0 000 2v3a1 1 0 001 1h1a1 1 0 100-2v-3a1 1 0 00-1-1H9z" clip-rule="evenodd" />
                </svg>
                <div class="text-sm text-blue-800">
                  <p class="font-medium mb-1">{{ t('team.invitation.step3.defaultMessageInfo') }}</p>
                  <p class="text-blue-700">{{ t('team.invitation.step3.defaultMessageDescription') }}</p>
                </div>
              </div>
            </div>
          </div>

          <!-- Step 4: Review -->
          <div v-if="currentStep === 4" class="space-y-4">
            <div class="bg-green-50 p-4 rounded-lg mb-4">
              <h4 class="text-sm font-semibold text-green-900 mb-1">{{ t('team.invitation.step4.ready') }}</h4>
              <p class="text-sm text-green-700">
                {{ t('team.invitation.step4.readyMessage', { count: invitations.length }) }}
              </p>
            </div>

            <div class="space-y-3 max-h-80 overflow-y-auto">
              <div
                v-for="(member, index) in invitations"
                :key="index"
                class="flex items-center justify-between p-3 bg-gray-50 rounded-lg"
              >
                <div class="flex-1">
                  <p class="font-medium text-gray-900">{{ member.email }}</p>
                  <p class="text-sm text-gray-600">
                    {{ member.firstName || member.lastName ? `${member.firstName || ''} ${member.lastName || ''}`.trim() : t('team.invitation.step4.noName') }}
                    • {{ t(`team.invitations.roles.${member.role}`) }}
                    • {{ member.locale === 'fr' ? 'Français' : 'English' }}
                  </p>
                </div>
              </div>
            </div>

            <div v-if="customMessage" class="mt-4 p-4 bg-blue-50 rounded-lg">
              <p class="text-xs font-medium text-blue-900 mb-1">{{ t('team.invitation.step4.customMessage') }}</p>
              <p class="text-sm text-blue-700 italic">"{{ customMessage }}"</p>
            </div>
          </div>

          <!-- Error Message -->
          <div v-if="error" class="mt-4 rounded-lg bg-red-50 p-4">
            <div class="flex">
              <svg class="h-5 w-5 text-red-400" viewBox="0 0 20 20" fill="currentColor">
                <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.28 7.22a.75.75 0 00-1.06 1.06L8.94 10l-1.72 1.72a.75.75 0 101.06 1.06L10 11.06l1.72 1.72a.75.75 0 101.06-1.06L11.06 10l1.72-1.72a.75.75 0 00-1.06-1.06L10 8.94 8.28 7.22z" clip-rule="evenodd" />
              </svg>
              <div class="ml-3">
                <h3 class="text-sm font-medium text-red-800">{{ t('team.invitation.error.title') }}</h3>
                <p class="mt-1 text-sm text-red-700">{{ error }}</p>
              </div>
            </div>
          </div>

          <!-- Footer Actions -->
          <div class="mt-6 flex justify-between">
            <button
              v-if="currentStep > 1"
              @click="previousStep"
              :disabled="isLoading"
              class="px-4 py-2 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-lg hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              {{ t('team.invitation.actions.back') }}
            </button>
            <div v-else></div>

            <div class="flex space-x-3">
              <button
                @click="handleClose"
                :disabled="isLoading"
                class="px-4 py-2 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-lg hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
              >
                {{ t('team.invitation.actions.cancel') }}
              </button>

              <button
                v-if="currentStep < 4"
                @click="nextStep"
                :disabled="!canProceed || isLoading"
                class="px-6 py-2 text-sm font-medium text-white bg-blue-600 rounded-lg hover:bg-blue-700 disabled:opacity-50 disabled:cursor-not-allowed disabled:bg-gray-400"
              >
                {{ t('team.invitation.actions.next') }}
              </button>

              <button
                v-else
                @click="sendInvitations"
                :disabled="isLoading"
                class="px-6 py-2 text-sm font-medium text-white bg-blue-600 rounded-lg hover:bg-blue-700 disabled:opacity-50 disabled:cursor-not-allowed flex items-center"
              >
                <svg v-if="isLoading" class="animate-spin -ml-1 mr-2 h-4 w-4 text-white" fill="none" viewBox="0 0 24 24">
                  <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                  <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                </svg>
                {{ isLoading ? t('team.invitation.actions.sending') : t('team.invitation.actions.send') }}
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useRoleAwareI18n } from '@/composables/useRoleAwareI18n'
import { useToast } from '@/composables/useToast'
import { teamInvitationService } from '@/services/teamInvitation.service'
import type { UnifiedInvitationData } from '@/services/teamInvitation.service'
import { onboardingProgressService } from '@/services/onboardingProgress.service'
import type { CreateInvitationData } from '@/types/teamInvitation'
import { userManagementApi } from '@/services/userManagementApi'

interface Props {
  isOpen: boolean
}

interface Emits {
  (e: 'close'): void
  (e: 'success'): void
  (e: 'openBulkImport'): void
  (e: 'refreshProgress'): void
}

const props = defineProps<Props>()
const emit = defineEmits<Emits>()

const { t } = useRoleAwareI18n()
const router = useRouter()
const toast = useToast()

// State
const currentStep = ref(1)
const emailInput = ref('')
const customMessage = ref('')
const invitations = ref<Array<CreateInvitationData & { firstName?: string; lastName?: string; locale?: string }>>([])
const isLoading = ref(false)
const error = ref<string | null>(null)
const showSuccess = ref(false)
const invitationsSent = ref(0)

// Assignable agency roles, fetched dynamically (no hardcoded list) so new roles appear.
const availableRoles = ref<Array<{ slug: string; name: string }>>([])
onMounted(async () => {
  try {
    const roles = await userManagementApi.getRoles()
    availableRoles.value = roles
      .filter((r: { category?: string; isSystemRole?: boolean }) => String(r.category || '').toLowerCase() === 'agency' && !r.isSystemRole)
      .map((r: { slug: string; name: string }) => ({ slug: r.slug, name: r.name }))
  } catch { availableRoles.value = [] }
})
// Label from the i18n map, falling back to the backend role name for new roles.
function roleLabel(slug: string, name: string): string {
  const key = `team.invitations.roles.${slug}`
  const label = t(key)
  return label === key ? name : label
}

// Reset state when modal is closed (prop changes to false)
// This ensures a clean slate when reopening the modal
watch(() => props.isOpen, (newValue) => {
  if (!newValue) {
    // Modal is closing, reset all state after a brief delay
    // to allow for any closing animations
    setTimeout(() => {
      currentStep.value = 1
      emailInput.value = ''
      customMessage.value = ''
      invitations.value = []
      error.value = null
      showSuccess.value = false
      invitationsSent.value = 0
    }, 100)
  }
})

// Computed
const parsedEmails = computed(() => {
  const emails = emailInput.value
    .split(/[,\n]/)
    .map(e => e.trim())
    .filter(e => e && isValidEmail(e))

  // Remove duplicates using Set
  return Array.from(new Set(emails))
})

const canProceed = computed(() => {
  if (currentStep.value === 1) return parsedEmails.value.length > 0
  if (currentStep.value === 2) return invitations.value.every(i => i.role)
  return true
})

// Methods
function isValidEmail(email: string): boolean {
  return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email)
}

function nextStep() {
  if (currentStep.value === 1) {
    // Parse emails and create invitation objects
    invitations.value = parsedEmails.value.map(email => ({
      email,
      firstName: '',
      lastName: '',
      role: '',
      locale: 'en'
    }))
  }

  currentStep.value++
}

function previousStep() {
  currentStep.value--
}

function removeInvitation(index: number) {
  invitations.value.splice(index, 1)
}

function getRolePermissions(role: string): string[] {
  const permissionKeys = ['1', '2', '3', '4']
  const key = `team.invitation.permissions.${role}`
  const permissions = permissionKeys
    .map(k => t(`${key}.${k}`))
    .filter(p => !p.startsWith('team.invitation.permissions.'))
  return permissions
}

async function sendInvitations() {
  isLoading.value = true
  error.value = null

  try {
    // Prepare invitation data for the unified, party-type-aware surface.
    // This modal invites agency staff, so every row is party_type 'staff'.
    const invitationData: UnifiedInvitationData[] = invitations.value.map(inv => ({
      party_type: 'staff',
      email: inv.email,
      role: inv.role,
      locale: inv.locale || 'en'
    }))

    // Send invitations (POST /api/v1/invitations/bulk — partial success)
    const result = await teamInvitationService.createUnifiedBulk(invitationData)

    const successCount = result.successful.length
    const failedCount = result.failed.length
    invitationsSent.value = successCount
    showSuccess.value = true

    // Show success toast notification
    if (successCount === 1) {
      toast.success(
        t('team.invitation.toast.singleSuccess', { email: invitationData[0].email }),
        t('team.invitation.toast.successTitle')
      )
    } else if (successCount > 1) {
      toast.success(
        t('team.invitation.toast.bulkSuccess', { count: successCount }),
        t('team.invitation.toast.successTitle')
      )
    }

    // Surface any per-row failures without aborting the batch
    if (failedCount > 0) {
      toast.error(
        result.failed.map(f => `${f.target}: ${f.error}`).join('; '),
        t('team.invitation.toast.errorTitle')
      )
    }

    // Update onboarding milestone
    try {
      await onboardingProgressService.markMilestoneComplete('team_invited')
    } catch (err) {
      console.error('Failed to update onboarding milestone:', err)
      // Don't fail the whole operation if milestone update fails
    }

    emit('success')
  } catch (err: any) {
    error.value = err.message || t('team.invitation.error.generic')

    // Show error toast notification
    toast.error(
      err.message || t('team.invitation.toast.errorMessage'),
      t('team.invitation.toast.errorTitle')
    )
  } finally {
    isLoading.value = false
  }
}

async function handleNextAction(action: 'import' | 'dashboard') {
  if (action === 'import') {
    emit('openBulkImport')
    handleClose()
  } else {
    // Emit event to tell parent to refresh progress data
    emit('refreshProgress')
    handleClose()
    // Navigate to dashboard without forcing full page reload
    await router.push('/dashboard')
  }
}

function handleClose() {
  if (!isLoading.value && !showSuccess.value) {
    // Reset state
    currentStep.value = 1
    emailInput.value = ''
    customMessage.value = ''
    invitations.value = []
    error.value = null
    emit('close')
  } else if (showSuccess.value) {
    // Allow closing after success
    currentStep.value = 1
    emailInput.value = ''
    customMessage.value = ''
    invitations.value = []
    error.value = null
    showSuccess.value = false
    invitationsSent.value = 0
    emit('close')
  }
}
</script>
