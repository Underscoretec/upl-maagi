<template>
  <div class="min-h-screen bg-gray-50 flex items-center justify-center py-12 px-4 sm:px-6 lg:px-8">
    <div class="max-w-md w-full">
      <div class="bg-white rounded-xl shadow-lg p-8">
        <!-- Header -->
        <div class="text-center mb-8">
          <h2 class="text-2xl font-bold text-gray-900">
            {{ $t('team.invitations.accept.title') }}
          </h2>
          <p class="mt-2 text-sm text-gray-600">
            {{ $t('team.invitations.accept.subtitle', { agencyName: 'Agency Name' }) }}
          </p>
        </div>

        <!-- Loading State -->
        <div v-if="isAccepting" class="text-center py-8">
          <svg
            class="animate-spin h-12 w-12 mx-auto text-blue-600"
            xmlns="http://www.w3.org/2000/svg"
            fill="none"
            viewBox="0 0 24 24"
          >
            <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
            <path
              class="opacity-75"
              fill="currentColor"
              d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
            ></path>
          </svg>
          <p class="mt-4 text-sm text-gray-600">{{ $t('team.invitations.accept.loading') }}</p>
        </div>

        <!-- Success State -->
        <div v-else-if="isSuccess" class="text-center py-8">
          <div class="inline-flex items-center justify-center w-16 h-16 bg-green-100 rounded-full mb-4">
            <svg class="w-10 h-10 text-green-600" fill="currentColor" viewBox="0 0 20 20">
              <path
                fill-rule="evenodd"
                d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z"
                clip-rule="evenodd"
              />
            </svg>
          </div>
          <h3 class="text-lg font-semibold text-gray-900 mb-2">
            {{ $t('team.invitations.accept.success.title') }}
          </h3>
          <p class="text-sm text-gray-600">
            {{ $t('team.invitations.accept.success.message', { agencyName: 'Agency Name' }) }}
          </p>
        </div>

        <!-- Error Message -->
        <div
          v-else-if="error"
          class="mb-6 p-4 bg-red-50 border border-red-200 rounded-lg"
          role="alert"
        >
          <div class="flex items-start">
            <svg class="w-5 h-5 text-red-600 mt-0.5 mr-3 flex-shrink-0" fill="currentColor" viewBox="0 0 20 20">
              <path
                fill-rule="evenodd"
                d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z"
                clip-rule="evenodd"
              />
            </svg>
            <p class="text-sm font-medium text-red-800">{{ error }}</p>
          </div>
        </div>

        <!-- Accept Form -->
        <form v-else @submit.prevent="handleAccept" class="space-y-4">
          <div class="grid grid-cols-2 gap-4">
            <div>
              <label for="firstName" class="block text-sm font-medium text-gray-700 mb-2">
                {{ $t('team.invitations.accept.form.firstName') }}
                <span class="text-red-500">*</span>
              </label>
              <input
                id="firstName"
                v-model="formData.firstName"
                type="text"
                required
                class="w-full px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
                :placeholder="$t('team.invitations.accept.form.firstNamePlaceholder')"
              />
            </div>
            <div>
              <label for="lastName" class="block text-sm font-medium text-gray-700 mb-2">
                {{ $t('team.invitations.accept.form.lastName') }}
                <span class="text-red-500">*</span>
              </label>
              <input
                id="lastName"
                v-model="formData.lastName"
                type="text"
                required
                class="w-full px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
                :placeholder="$t('team.invitations.accept.form.lastNamePlaceholder')"
              />
            </div>
          </div>

          <div>
            <label for="password" class="block text-sm font-medium text-gray-700 mb-2">
              {{ $t('team.invitations.accept.form.password') }}
              <span class="text-red-500">*</span>
            </label>
            <input
              id="password"
              v-model="formData.password"
              type="password"
              required
              minlength="8"
              class="w-full px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
              :placeholder="$t('team.invitations.accept.form.passwordPlaceholder')"
            />
          </div>

          <div>
            <label for="confirmPassword" class="block text-sm font-medium text-gray-700 mb-2">
              {{ $t('team.invitations.accept.form.confirmPassword') }}
              <span class="text-red-500">*</span>
            </label>
            <input
              id="confirmPassword"
              v-model="formData.confirmPassword"
              type="password"
              required
              minlength="8"
              class="w-full px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
              :placeholder="$t('team.invitations.accept.form.confirmPasswordPlaceholder')"
            />
          </div>

          <button
            type="submit"
            :disabled="!canSubmit"
            class="w-full py-3 px-4 bg-blue-600 hover:bg-blue-700 disabled:bg-gray-400 text-white font-medium rounded-lg focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 transition-colors disabled:cursor-not-allowed"
          >
            {{ $t('team.invitations.accept.form.acceptButton') }}
          </button>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useTeamInvitations } from '@/composables/useTeamInvitations'

const route = useRoute()
const router = useRouter()

const { isAccepting, error, acceptInvitation } = useTeamInvitations()

const formData = ref({
  firstName: '',
  lastName: '',
  password: '',
  confirmPassword: ''
})

const isSuccess = ref(false)

const canSubmit = computed(() => {
  return (
    formData.value.firstName &&
    formData.value.lastName &&
    formData.value.password.length >= 8 &&
    formData.value.password === formData.value.confirmPassword
  )
})

const handleAccept = async () => {
  try {
    const token = route.query.token as string
    if (!token) {
      error.value = 'Invalid invitation link'
      return
    }

    await acceptInvitation({
      token,
      firstName: formData.value.firstName,
      lastName: formData.value.lastName,
      password: formData.value.password
    })

    isSuccess.value = true

    // Redirect after 2 seconds
    setTimeout(() => {
      router.push({ name: 'dashboard' })
    }, 2000)
  } catch (err) {
    console.error('Failed to accept invitation:', err)
  }
}

onMounted(() => {
  const token = route.query.token
  if (!token) {
    error.value = 'Invalid invitation link'
  }
})
</script>
