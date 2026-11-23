<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useTranslation } from 'i18next-vue'
import { useRoute, useRouter } from 'vue-router'
import { authApi } from '@/services/authApi'
import { useToast } from '@/composables/useToast'
import MaagiLogo from '@/components/ui/MaagiLogo.vue'
import { Loader2, Eye, EyeOff } from 'lucide-vue-next'

const { t } = useTranslation()
const route = useRoute()
const router = useRouter()
const toast = useToast()

const getLabel = (key: string, fallback: string): string => {
  const result = t(key)
  if (typeof result === 'object' && result !== null) return fallback
  return (result as string) || fallback
}

const token = computed(() => (route.query.token as string) || '')
const password = ref('')
const confirmPassword = ref('')
const showPassword = ref(false)
const showConfirmPassword = ref(false)
const error = ref('')
const tokenError = ref('')
const tokenValid = ref(false)
const isLoading = ref(false)
const isValidating = ref(true)
const maskedEmail = ref('')

onMounted(async () => {
  if (!token.value) {
    tokenError.value = getLabel('features.auth.resetPassword.missingToken', 'Invalid or missing reset link. Please request a new one.')
    isValidating.value = false
    return
  }
  try {
    const res = await authApi.validateResetToken(token.value)
    tokenValid.value = res.valid
    if (res.masked_email) maskedEmail.value = res.masked_email
    if (!res.valid) {
      tokenError.value = res.message || getLabel('features.auth.resetPassword.invalidToken', 'This link is invalid or has expired. Please request a new password reset.')
    }
  } catch {
    tokenValid.value = false
    tokenError.value = getLabel('features.auth.resetPassword.invalidToken', 'This link is invalid or has expired. Please request a new password reset.')
  } finally {
    isValidating.value = false
  }
})

const passwordsMatch = computed(() => password.value === confirmPassword.value && password.value.length >= 6)
const canSubmit = computed(() => tokenValid.value && password.value.length >= 6 && passwordsMatch.value && !isLoading.value)

const handleSubmit = async () => {
  error.value = ''
  if (password.value.length < 6) {
    error.value = getLabel('features.auth.resetPassword.passwordTooShort', 'Password must be at least 6 characters')
    return
  }
  if (password.value !== confirmPassword.value) {
    error.value = getLabel('features.auth.resetPassword.passwordsDontMatch', 'Passwords do not match')
    return
  }
  try {
    isLoading.value = true
    await authApi.resetPassword(token.value, password.value)
    toast.success({
      key: 'toasts.auth.resetPasswordSuccess',
      fallback: 'Your password has been reset. You can now log in.',
    })
    router.replace({ name: 'login' })
  } catch (err: unknown) {
    const msg = err instanceof Error ? err.message : 'Failed to reset password. Please try again.'
    error.value = msg
    toast.error({ key: 'toasts.auth.resetPasswordFailed', fallback: msg }, { timeout: 5000 })
  } finally {
    isLoading.value = false
  }
}
</script>

<template>
  <div class="min-h-screen flex bg-zinc-50">
    <div class="flex-1 flex items-center justify-center px-8 py-16">
      <div class="w-full max-w-md rounded-lg p-8">
        <div class="mb-8">
          <MaagiLogo size="lg" variant="full" />
        </div>

        <div v-if="isValidating" class="flex items-center justify-center py-12">
          <Loader2 class="w-8 h-8 animate-spin text-primary" />
        </div>

        <template v-else-if="tokenError">
          <div class="mb-8">
            <h1 class="text-2xl font-bold text-zinc-900 mb-2">
              {{ getLabel('features.auth.resetPassword.invalidLinkTitle', 'Invalid reset link') }}
            </h1>
            <p class="text-zinc-600">{{ tokenError }}</p>
          </div>
          <router-link
            :to="{ name: 'forgot-password' }"
            class="inline-block w-full h-12 bg-primary text-white rounded-lg font-semibold text-sm flex items-center justify-center hover:bg-primary-700"
          >
            {{ getLabel('features.auth.resetPassword.requestNew', 'Request a new link') }}
          </router-link>
          <div class="mt-4 text-center">
            <router-link :to="{ name: 'login' }" class="text-sm font-medium text-primary hover:text-primary">
              {{ getLabel('features.auth.resetPassword.backToLogin', 'Back to login') }}
            </router-link>
          </div>
        </template>

        <template v-else>
          <div class="mb-8">
            <h1 class="text-[40px] font-bold leading-tight text-zinc-900 mb-2 tracking-[-0.02em]">
              {{ getLabel('features.auth.resetPassword.title', 'Set new password') }}
            </h1>
            <p class="text-base text-zinc-600">
              {{ getLabel('features.auth.resetPassword.subtitle', 'Choose a new password for your account.') }}
              <span v-if="maskedEmail" class="block mt-1 text-sm text-zinc-500">{{ maskedEmail }}</span>
            </p>
          </div>

          <form @submit.prevent="handleSubmit" class="space-y-4">
            <div class="relative">
              <input
                id="new-password"
                v-model="password"
                :type="showPassword ? 'text' : 'password'"
                :placeholder="getLabel('features.auth.resetPassword.newPassword', 'New password')"
                autocomplete="new-password"
                required
                minlength="6"
                class="w-full h-12 px-4 pr-12 border border-zinc-200 rounded-lg bg-white text-base text-zinc-900 placeholder:text-zinc-400 focus:border-primary focus:shadow-[0_0_0_4px_rgba(6,44,37,0.08)] outline-none"
              />
              <button
                type="button"
                @click="showPassword = !showPassword"
                class="absolute right-3 top-1/2 -translate-y-1/2 text-zinc-400 hover:text-zinc-600 p-1"
                :aria-label="showPassword ? 'Hide password' : 'Show password'"
              >
                <Eye v-if="!showPassword" class="w-5 h-5" />
                <EyeOff v-else class="w-5 h-5" />
              </button>
            </div>
            <div class="relative">
              <input
                id="confirm-password"
                v-model="confirmPassword"
                :type="showConfirmPassword ? 'text' : 'password'"
                :placeholder="getLabel('features.auth.resetPassword.confirmPassword', 'Confirm password')"
                autocomplete="new-password"
                required
                minlength="6"
                class="w-full h-12 px-4 pr-12 border border-zinc-200 rounded-lg bg-white text-base text-zinc-900 placeholder:text-zinc-400 focus:border-primary focus:shadow-[0_0_0_4px_rgba(6,44,37,0.08)] outline-none"
              />
              <button
                type="button"
                @click="showConfirmPassword = !showConfirmPassword"
                class="absolute right-3 top-1/2 -translate-y-1/2 text-zinc-400 hover:text-zinc-600 p-1"
                :aria-label="showConfirmPassword ? 'Hide password' : 'Show password'"
              >
                <Eye v-if="!showConfirmPassword" class="w-5 h-5" />
                <EyeOff v-else class="w-5 h-5" />
              </button>
            </div>
            <div v-if="error" class="p-3 bg-red-50 border border-[#FEE2E2] rounded-lg text-sm text-red-600">
              {{ error }}
            </div>
            <button
              type="submit"
              :disabled="!canSubmit"
              class="w-full h-12 bg-primary text-white rounded-lg font-semibold text-sm transition-colors duration-200 ease-in-out hover:bg-primary-700 disabled:bg-zinc-100 disabled:text-zinc-400 disabled:cursor-not-allowed flex items-center justify-center"
            >
              <span v-if="!isLoading">
                {{ getLabel('features.auth.resetPassword.submit', 'Reset password') }}
              </span>
              <Loader2 v-else class="w-5 h-5 animate-spin" />
            </button>
          </form>

          <div class="mt-6 text-center">
            <router-link :to="{ name: 'login' }" class="text-sm font-medium text-primary hover:text-primary">
              {{ getLabel('features.auth.resetPassword.backToLogin', 'Back to login') }}
            </router-link>
          </div>
        </template>
      </div>
    </div>

    <div class="hidden lg:flex flex-1 relative overflow-hidden bg-primary">
      <img src="/bg.jpg" alt="" class="absolute inset-0 w-full h-full object-cover object-center" />
      <div class="absolute inset-0 z-[2] bg-gradient-to-t from-[rgba(6,44,37,0.95)] via-[rgba(6,44,37,0.49)] to-transparent" />
    </div>
  </div>
</template>
