<template>
  <div class="invitation-form">
    <!-- Header -->
    <div class="mb-6">
      <h3 class="text-lg font-semibold text-gray-900">
        {{ $t('team.invitations.form.title') }}
      </h3>
    </div>

    <!-- Success Message -->
    <div
      v-if="successMessage"
      class="mb-6 p-4 bg-green-50 border border-green-200 rounded-lg"
      role="alert"
      aria-live="polite"
    >
      <div class="flex items-start">
        <svg
          class="w-5 h-5 text-green-600 mt-0.5 mr-3 flex-shrink-0"
          fill="currentColor"
          viewBox="0 0 20 20"
          aria-hidden="true"
        >
          <path
            fill-rule="evenodd"
            d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z"
            clip-rule="evenodd"
          />
        </svg>
        <p class="text-sm font-medium text-green-800">{{ successMessage }}</p>
      </div>
    </div>

    <!-- Error Message -->
    <div
      v-if="error"
      class="mb-6 p-4 bg-red-50 border border-red-200 rounded-lg"
      role="alert"
      aria-live="assertive"
    >
      <div class="flex items-start">
        <svg
          class="w-5 h-5 text-red-600 mt-0.5 mr-3 flex-shrink-0"
          fill="currentColor"
          viewBox="0 0 20 20"
          aria-hidden="true"
        >
          <path
            fill-rule="evenodd"
            d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z"
            clip-rule="evenodd"
          />
        </svg>
        <p class="text-sm font-medium text-red-800">{{ error }}</p>
      </div>
    </div>

    <!-- Form -->
    <form @submit.prevent="handleSubmit" class="space-y-6">
      <!-- Invitation Rows -->
      <div class="space-y-4">
        <div
          v-for="(invitation, index) in invitationRows"
          :key="index"
          class="flex items-start gap-4 p-4 border border-gray-200 rounded-lg bg-white"
        >
          <!-- Email Input -->
          <div class="flex-1">
            <label :for="`email-${index}`" class="block text-sm font-medium text-gray-700 mb-2">
              {{ $t('team.invitations.form.emailLabel') }}
              <span class="text-red-500">*</span>
            </label>
            <input
              :id="`email-${index}`"
              v-model="invitation.email"
              type="email"
              required
              :disabled="isCreating"
              class="w-full px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500 disabled:bg-gray-100 disabled:cursor-not-allowed"
              :placeholder="$t('team.invitations.form.emailPlaceholder')"
              @input="validateEmail(index)"
            />
            <p v-if="invitation.error" class="mt-1 text-sm text-red-600">{{ invitation.error }}</p>
          </div>

          <!-- Role Select -->
          <div class="flex-1">
            <label :for="`role-${index}`" class="block text-sm font-medium text-gray-700 mb-2">
              {{ $t('team.invitations.form.roleLabel') }}
              <span class="text-red-500">*</span>
            </label>
            <select
              :id="`role-${index}`"
              v-model="invitation.role"
              required
              :disabled="isCreating"
              class="w-full px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500 disabled:bg-gray-100 disabled:cursor-not-allowed"
            >
              <option value="">{{ $t('team.invitations.form.rolePlaceholder') }}</option>
              <option v-for="role in availableRoles" :key="role.slug" :value="role.slug">
                {{ roleLabel(role.slug, role.name) }}
              </option>
            </select>
          </div>

          <!-- Remove Button -->
          <div class="pt-7">
            <button
              v-if="invitationRows.length > 1"
              type="button"
              @click="removeInvitation(index)"
              :disabled="isCreating"
              class="p-2 text-red-600 hover:bg-red-50 rounded-lg transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
              :aria-label="$t('team.invitations.form.remove')"
            >
              <svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path
                  stroke-linecap="round"
                  stroke-linejoin="round"
                  stroke-width="2"
                  d="M6 18L18 6M6 6l12 12"
                />
              </svg>
            </button>
          </div>
        </div>
      </div>

      <!-- Add Another Button -->
      <button
        type="button"
        @click="addInvitation"
        :disabled="isCreating"
        class="w-full py-2 px-4 border-2 border-dashed border-gray-300 text-gray-600 hover:border-blue-500 hover:text-blue-600 rounded-lg transition-colors disabled:opacity-50 disabled:cursor-not-allowed flex items-center justify-center gap-2"
      >
        <svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4v16m8-8H4" />
        </svg>
        {{ $t('team.invitations.form.addAnother') }}
      </button>

      <!-- Submit Button -->
      <button
        type="submit"
        :disabled="!canSubmit || isCreating"
        class="w-full py-3 px-4 bg-blue-600 hover:bg-blue-700 disabled:bg-gray-400 text-white font-medium rounded-lg focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 transition-colors disabled:cursor-not-allowed flex items-center justify-center"
      >
        <span v-if="isCreating" class="flex items-center">
          <svg
            class="animate-spin -ml-1 mr-3 h-5 w-5 text-white"
            xmlns="http://www.w3.org/2000/svg"
            fill="none"
            viewBox="0 0 24 24"
            aria-hidden="true"
          >
            <circle
              class="opacity-25"
              cx="12"
              cy="12"
              r="10"
              stroke="currentColor"
              stroke-width="4"
            ></circle>
            <path
              class="opacity-75"
              fill="currentColor"
              d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
            ></path>
          </svg>
          {{ $t('team.invitations.form.sending') }}
        </span>
        <span v-else>
          {{ $t('team.invitations.form.send') }}
        </span>
      </button>
    </form>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useTeamInvitations } from '@/composables/useTeamInvitations'
import { userManagementApi } from '@/services/userManagementApi'

const emit = defineEmits<{
  success: []
}>()

const { isCreating, error, successMessage, createBulkInvitations, clearMessages } =
  useTeamInvitations()

interface InvitationRow {
  email: string
  role: string
  error?: string
}

const { t } = useI18n()

// Assignable agency roles, fetched dynamically (no hardcoded list).
const availableRoles = ref<Array<{ slug: string; name: string }>>([])
onMounted(async () => {
  try {
    const roles = await userManagementApi.getRoles()
    availableRoles.value = roles
      .filter((r: { category?: string; isSystemRole?: boolean }) => String(r.category || '').toLowerCase() === 'agency' && !r.isSystemRole)
      .map((r: { slug: string; name: string }) => ({ slug: r.slug, name: r.name }))
  } catch { availableRoles.value = [] }
})
function roleLabel(slug: string, name: string): string {
  const key = `team.invitations.roles.${slug}`
  const label = t(key)
  return label === key ? name : label
}

const invitationRows = ref<InvitationRow[]>([{ email: '', role: '' }])

const canSubmit = computed(() => {
  return invitationRows.value.every(
    (row) => row.email && row.role && !row.error && isValidEmail(row.email)
  )
})

const isValidEmail = (email: string): boolean => {
  const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/
  return emailRegex.test(email)
}

const validateEmail = (index: number) => {
  const invitation = invitationRows.value[index]
  invitation.error = undefined

  if (invitation.email && !isValidEmail(invitation.email)) {
    invitation.error = 'Invalid email address'
    return
  }

  // Check for duplicates
  const emails = invitationRows.value.map((row) => row.email.toLowerCase())
  const duplicates = emails.filter((email, i) => email === invitation.email.toLowerCase() && i !== index)
  if (duplicates.length > 0) {
    invitation.error = 'This email has already been added'
  }
}

const addInvitation = () => {
  invitationRows.value.push({ email: '', role: '' })
}

const removeInvitation = (index: number) => {
  invitationRows.value.splice(index, 1)
}

const handleSubmit = async () => {
  clearMessages()

  try {
    const invitations = invitationRows.value.map((row) => ({
      email: row.email,
      role: row.role
    }))

    await createBulkInvitations(invitations)

    // Reset form on success
    invitationRows.value = [{ email: '', role: '' }]

    emit('success')
  } catch (err) {
    console.error('Failed to send invitations:', err)
  }
}
</script>

<style scoped>
.invitation-form {
  @apply w-full;
}
</style>
