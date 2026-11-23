<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { useAuthStore } from '@/stores/auth'
import teamInvitationApi, {
  type ValidateInvitationResponse,
  type AcceptInvitationPayload,
} from '@/services/teamInvitationApi'
import MaagiLogo from '@/components/ui/MaagiLogo.vue'
import { Loader2, Eye, EyeOff, CheckCircle, Circle } from 'lucide-vue-next'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const { t } = useTranslation()

const isValidating = ref(true)
const isSubmitting = ref(false)
const errorMessage = ref('')
const successMessage = ref('')

const invitation = ref<ValidateInvitationResponse | null>(null)

const firstName = ref('')
const lastName = ref('')
const password = ref('')
const confirmPassword = ref('')
const showPassword = ref(false)
const showConfirmPassword = ref(false)

const token = computed(() => (route.query.token as string | undefined) || '')

const hasToken = computed(() => !!token.value)

// const canSubmit = computed(() => {
//   const checklist = passwordChecklist.value
//   return (
//     !isSubmitting.value &&
//     !!firstName.value &&
//     !!lastName.value &&
//     password.value.length >= 8 &&
//     password.value === confirmPassword.value &&
//     checklist.hasMinLength &&
//     checklist.hasLetter &&
//     checklist.hasNumber
//   )
// })

// Dynamic password checklist: 8+ chars, letters, numbers (no symbol required)
const passwordChecklist = computed(() => {
  const p = password.value
  return {
    hasMinLength: p.length >= 8,
    hasLetter: /[a-zA-Z]/.test(p),
    hasNumber: /[0-9]/.test(p),
  }
})

const welcomeGreeting = computed(() => {
  if (!invitation.value) return ''
  const org = invitation.value.organization_name || t('features.invitations.accept.yourOrganization', 'your organization')
  const name = invitation.value.first_name
  if (name) {
    return t('features.invitations.accept.welcomeNamed', 'Hello {{name}}, {{org}} has invited you to join as {{role}}.', {
      name,
      org,
      role: invitation.value.role_name || invitation.value.role,
    })
  }
  return t('features.invitations.accept.welcomeGeneric', '{{org}} has invited you to join as {{role}}.', {
    org,
    role: invitation.value.role_name || invitation.value.role,
  })
})

const validateInvitation = async () => {
  if (!hasToken.value) {
    isValidating.value = false
    errorMessage.value = t(
      'features.invitations.accept.missingToken',
      'Missing invitation token. Please use the link from your email.',
    ) as string
    return
  }

  try {
    isValidating.value = true
    errorMessage.value = ''

    const details = await teamInvitationApi.validateInvitation(token.value)
    invitation.value = details

    if (details.first_name) {
      firstName.value = details.first_name
    }
    if (details.last_name) {
      lastName.value = details.last_name
    }
  } catch (error: unknown) {
    console.error('Invitation validation failed:', error)
    errorMessage.value =
      error instanceof Error
        ? error.message
        : (t(
            'features.invitations.accept.invalidOrExpired',
            'This invitation link is invalid or has expired.',
          ) as string)
  } finally {
    isValidating.value = false
  }
}

const handleSubmit = async () => {
  if (!invitation.value || !hasToken.value) {
    return
  }

  errorMessage.value = ''
  successMessage.value = ''

  if (password.value.length < 8) {
    errorMessage.value = t(
      'features.invitations.accept.passwordTooShort',
      'Password must be at least 8 characters long.',
    ) as string
    return
  }

  if (password.value !== confirmPassword.value) {
    errorMessage.value = t(
      'features.invitations.accept.passwordsDoNotMatch',
      'Passwords do not match. Please confirm your password.',
    ) as string
    return
  }

  try {
    isSubmitting.value = true

    const payload: AcceptInvitationPayload = {
      token: token.value,
      first_name: firstName.value,
      last_name: lastName.value,
      password: password.value,
    }

    await teamInvitationApi.acceptInvitation(payload)

    await authStore.login(
      {
        email: invitation.value.email,
        password: password.value,
      },
      '/',
    )

    successMessage.value = t(
      'features.invitations.accept.success',
      'Your account has been created and you are now logged in.',
    ) as string
  } catch (error: unknown) {
    console.error('Failed to accept invitation:', error)
    errorMessage.value =
      error instanceof Error
        ? error.message
        : (t(
            'features.invitations.accept.failed',
            'We were unable to complete your invitation. Please try again or contact support.',
          ) as string)
  } finally {
    isSubmitting.value = false
  }
}

onMounted(async () => {
  await validateInvitation()
})
</script>

<template>
  <div class="min-h-screen flex">
    <!-- Left panel: 60% - value proposition / imagery -->
    <div class="relative hidden lg:flex lg:w-[60%] min-h-screen overflow-hidden">
      <img
        src="/property-bg.jpg"
        alt=""
        class="absolute inset-0 w-full h-full object-cover object-center"
        role="presentation"
      />
      <div class="absolute inset-0 bg-zinc-900/70 lg:bg-zinc-900/60 pointer-events-none" aria-hidden="true" />
      <div class="relative z-10 flex flex-col justify-end p-12 xl:p-16 max-w-lg">
        <h2 class="text-2xl xl:text-3xl font-bold text-white leading-tight">
          {{ t('features.invitations.accept.headline', 'The future of property management starts here.') }}
        </h2>
        <p class="mt-4 text-primary-50 text-base">
          {{ t('features.invitations.accept.headlineSub', 'Join your organization on MAAGI to manage portfolios, documents, and communications in one place.') }}
        </p>
      </div>
    </div>

    <!-- Right panel: 40% - form card -->
    <div class="w-full lg:w-[40%] flex items-center justify-center p-6 sm:p-8 lg:p-12 bg-zinc-50">
      <div class="w-full max-w-md">
        <!-- Card: crisp border, generous padding, no heavy shadow -->
        <div class="bg-white rounded-3xl border border-zinc-100 shadow-sm p-10 sm:p-12 ">
          <!-- Logo: larger, clear whitespace -->
          <div class="flex justify-center mb-8">
            <MaagiLogo size="lg" variant="full" class="shrink-0" />
          </div>

          <!-- Dynamic welcome (inviter / org context) -->
          <div class="mb-6">
            <h1 class="text-xl font-semibold text-zinc-900 tracking-tight">
              {{ invitation ? welcomeGreeting : t('features.invitations.accept.title', 'Accept your invitation') }}
            </h1>
            <p v-if="invitation" class="mt-2 text-sm text-zinc-500">
              {{ t('features.invitations.accept.subtitleEmail', 'You\'re signing up with') }}
              <span class="font-bold text-zinc-700">{{ invitation.email }}</span>
            </p>
          </div>

          <!-- Loading state -->
          <div v-if="isValidating" class="flex items-center justify-center py-12">
            <Loader2 class="w-6 h-6 animate-spin text-zinc-400" />
            <span class="ml-2 text-sm text-zinc-500">
              {{ t('features.invitations.accept.loading', 'Validating your invitation...') }}
            </span>
          </div>

          <!-- Error state -->
          <div v-else-if="errorMessage && !invitation" class="py-6">
            <p class="text-sm text-red-600 mb-4">
              {{ errorMessage }}
            </p>
            <button
              type="button"
              class="w-full h-11 rounded-2xl border border-zinc-200 text-sm font-medium text-zinc-700 hover:bg-zinc-50 transition-colors"
              @click="router.push({ name: 'login' })"
            >
              {{ t('features.invitations.accept.backToLogin', 'Back to login') }}
            </button>
          </div>

          <!-- Acceptance form -->
          <div v-else>
            <form @submit.prevent="handleSubmit" class="space-y-5">
              <div class="grid grid-cols-1 sm:grid-cols-2 gap-5">
                <div>
                  <label class="block text-xs font-semibold text-zinc-500 uppercase tracking-wider mb-1.5">
                    {{ t('features.invitations.accept.firstName', 'First name') }}
                  </label>
                  <input
                    v-model="firstName"
                    type="text"
                    class="input-field w-full h-11 px-3 rounded-2xl border border-zinc-200 text-zinc-900 text-sm placeholder:text-zinc-400 focus:outline-none focus:ring-2 focus:ring-primary focus:border-primary transition-shadow"
                    required
                  />
                </div>
                <div>
                  <label class="block text-xs font-semibold text-zinc-500 uppercase tracking-wider mb-1.5">
                    {{ t('features.invitations.accept.lastName', 'Last name') }}
                  </label>
                  <input
                    v-model="lastName"
                    type="text"
                    class="input-field w-full h-11 px-3 rounded-2xl border border-zinc-200 text-zinc-900 text-sm placeholder:text-zinc-400 focus:outline-none focus:ring-2 focus:ring-primary focus:border-primary transition-shadow"
                    required
                  />
                </div>
              </div>

              <div>
                <label class="block text-xs font-semibold text-zinc-500 uppercase tracking-wider mb-1.5">
                  {{ t('features.invitations.accept.password', 'Create a password') }}
                </label>
                <div class="relative">
                  <input
                    v-model="password"
                    :type="showPassword ? 'text' : 'password'"
                    class="input-field w-full h-11 px-3 pr-10 rounded-2xl border border-zinc-200 text-zinc-900 text-sm placeholder:text-zinc-400 focus:outline-none focus:ring-2 focus:ring-primary focus:border-primary transition-shadow"
                    minlength="8"
                    required
                  />
                  <button
                    type="button"
                    class="absolute right-2.5 top-1/2 -translate-y-1/2 p-1 text-zinc-400 hover:text-zinc-600"
                    :aria-label="showPassword ? 'Hide password' : 'Show password'"
                    @click="showPassword = !showPassword"
                  >
                    <Eye v-if="!showPassword" class="w-5 h-5" />
                    <EyeOff v-else class="w-5 h-5" />
                  </button>
                </div>
                <!-- Dynamic password checklist -->
                <ul class="mt-2 space-y-1.5" role="list">
                  <li class="flex items-center gap-2 text-xs" :class="passwordChecklist.hasMinLength ? 'text-primary' : 'text-zinc-400'">
                    <CheckCircle v-if="passwordChecklist.hasMinLength" class="w-4 h-4 shrink-0" />
                    <Circle v-else class="w-4 h-4 shrink-0" />
                    <span>{{ t('features.invitations.accept.check8Chars', '8 characters') }}</span>
                  </li>
                  <li class="flex items-center gap-2 text-xs" :class="passwordChecklist.hasLetter ? 'text-primary' : 'text-zinc-400'">
                    <CheckCircle v-if="passwordChecklist.hasLetter" class="w-4 h-4 shrink-0" />
                    <Circle v-else class="w-4 h-4 shrink-0" />
                    <span>{{ t('features.invitations.accept.checkLetters', 'Letters') }}</span>
                  </li>
                  <li class="flex items-center gap-2 text-xs" :class="passwordChecklist.hasNumber ? 'text-primary' : 'text-zinc-400'">
                    <CheckCircle v-if="passwordChecklist.hasNumber" class="w-4 h-4 shrink-0" />
                    <Circle v-else class="w-4 h-4 shrink-0" />
                    <span>{{ t('features.invitations.accept.checkNumbers', 'Numbers') }}</span>
                  </li>
                </ul>
              </div>

              <div>
                <label class="block text-xs font-semibold text-zinc-500 uppercase tracking-wider mb-1.5">
                  {{ t('features.invitations.accept.confirmPassword', 'Confirm password') }}
                </label>
                <div class="relative">
                  <input
                    v-model="confirmPassword"
                    :type="showConfirmPassword ? 'text' : 'password'"
                    class="input-field w-full h-11 px-3 pr-10 rounded-2xl border border-zinc-200 text-zinc-900 text-sm placeholder:text-zinc-400 focus:outline-none focus:ring-2 focus:ring-primary focus:border-primary transition-shadow"
                    minlength="8"
                    required
                  />
                  <button
                    type="button"
                    class="absolute right-2.5 top-1/2 -translate-y-1/2 p-1 text-zinc-400 hover:text-zinc-600"
                    :aria-label="showConfirmPassword ? 'Hide password' : 'Show password'"
                    @click="showConfirmPassword = !showConfirmPassword"
                  >
                    <Eye v-if="!showConfirmPassword" class="w-5 h-5" />
                    <EyeOff v-else class="w-5 h-5" />
                  </button>
                </div>
              </div>

              <p v-if="errorMessage" class="text-sm text-red-600">
                {{ errorMessage }}
              </p>
              <p v-if="successMessage" class="text-sm text-primary">
                {{ successMessage }}
              </p>

              <!-- Join button: teal-900, shadow-sm, loading state -->
              <button
                type="submit"
                class="w-full h-11 mt-1 rounded-2xl bg-primary text-white text-sm font-medium hover:bg-primary-700 disabled:opacity-60 disabled:cursor-not-allowed flex items-center justify-center gap-2 transition-colors"
                :disabled="isSubmitting"
              >
                <Loader2 v-if="isSubmitting" class="w-5 h-5 animate-spin" />
                <span v-if="isSubmitting">{{ t('features.invitations.accept.joining', 'Joining...') }}</span>
                <span v-else>{{ t('features.invitations.accept.cta', 'Join MAAGI') }}</span>
              </button>
            </form>
          </div>

          <!-- Social proof / trust line -->
          <p class="mt-8 pt-6 border-t border-slate-100 text-center text-xs text-zinc-400">
            {{ t('features.invitations.accept.trustLine', 'Trusted by 500+ Property Managers in North America.') }}
          </p>
        </div>
      </div>
    </div>
  </div>
</template>
