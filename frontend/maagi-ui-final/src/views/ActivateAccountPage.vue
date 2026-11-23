<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useTranslation } from 'i18next-vue'
import { useRoute, useRouter } from 'vue-router'
import { authApi } from '@/services/authApi'
import { useToast } from '@/composables/useToast'
import MaagiLogo from '@/components/ui/MaagiLogo.vue'
import { Loader2, Eye, EyeOff, CheckCircle2, ShieldCheck, RefreshCw, Landmark, User } from 'lucide-vue-next'

const { t } = useTranslation()
const route = useRoute()
const router = useRouter()
const toast = useToast()

const getLabel = (key: string, fallback: string): string => {
  const result = t(key)
  if (typeof result === 'object' && result !== null) return fallback
  return (result as string) || fallback
}

const email = computed(() => (route.query.email as string) || '')
const code = computed(() => (route.query.code as string) || '')
const orgName = computed(() => {
  // Prefer explicit org param; fall back to email domain
  if (route.query.org) return route.query.org as string
  const domain = email.value.split('@')[1]
  if (!domain) return ''
  // Strip common TLDs to get the org identifier, then title-case it
  const name = domain.split('.')[0] ?? ''
  return name ? name.charAt(0).toUpperCase() + name.slice(1) : ''
})
const formattedCode = computed(() => {
  const c = code.value.replace(/-/g, '')
  return c.length === 8 ? `${c.slice(0, 4)}-${c.slice(4)}` : c
})

const firstName = ref('')
const lastName = ref('')
const password = ref('')
const confirmPassword = ref('')
const showPassword = ref(false)
const showConfirmPassword = ref(false)
const error = ref('')
const isLoading = ref(false)
const isResending = ref(false)
const activated = ref(false)
const missingParams = computed(() => !email.value || !code.value)

const passwordsMatch = computed(() => password.value === confirmPassword.value)
const canSubmit = computed(
  () => !missingParams.value && firstName.value.trim().length > 0 && lastName.value.trim().length > 0 && password.value.length >= 6 && passwordsMatch.value && !isLoading.value,
)

const handleSubmit = async () => {
  error.value = ''
  if (password.value.length < 6) {
    error.value = getLabel('features.auth.activate.passwordTooShort', 'Password must be at least 6 characters')
    return
  }
  if (!passwordsMatch.value) {
    error.value = getLabel('features.auth.activate.passwordsDontMatch', 'Passwords do not match')
    return
  }
  try {
    isLoading.value = true
    await authApi.activateUser(email.value, code.value.replace(/-/g, ''), password.value)
    // Store name for post-login profile update (backend activation doesn't accept name fields)
    if (firstName.value.trim() || lastName.value.trim()) {
      localStorage.setItem('maagi_pending_name', JSON.stringify({
        email: email.value,
        firstName: firstName.value.trim(),
        lastName: lastName.value.trim(),
      }))
    }
    activated.value = true
    toast.success({
      key: 'toasts.auth.activationSuccess',
      fallback: 'Your account has been activated. You can now log in.',
    })
  } catch (err: unknown) {
    const msg = err instanceof Error ? err.message : 'Activation failed. Please try again.'
    error.value = msg
  } finally {
    isLoading.value = false
  }
}

const handleResend = async () => {
  if (!email.value) return
  try {
    isResending.value = true
    await authApi.resendActivationCode(email.value)
    toast.success({
      key: 'toasts.auth.resendActivationSuccess',
      fallback: 'A new activation code has been sent to your email.',
    })
  } catch (err: unknown) {
    const msg = err instanceof Error ? err.message : 'Failed to resend code.'
    toast.error({ key: 'toasts.auth.resendActivationFailed', fallback: msg }, { timeout: 5000 })
  } finally {
    isResending.value = false
  }
}

const goToLogin = () => router.push({ name: 'login' })
</script>

<template>
  <div class="min-h-screen flex bg-zinc-50">
    <div class="flex-1 flex items-center justify-center px-8 py-16">
      <div class="w-full max-w-md rounded-lg p-8">
        <div class="mb-8">
          <MaagiLogo size="lg" variant="full" />
        </div>

        <!-- Missing params -->
        <template v-if="missingParams">
          <div class="mb-8">
            <h1 class="text-2xl font-bold text-zinc-900 mb-2">
              {{ getLabel('features.auth.activate.invalidLinkTitle', 'Invalid activation link') }}
            </h1>
            <p class="text-zinc-600">
              {{ getLabel('features.auth.activate.invalidLinkDescription', 'This activation link is invalid or incomplete. Please check your email for the correct link.') }}
            </p>
          </div>
          <router-link
            :to="{ name: 'login' }"
            class="inline-flex w-full h-12 bg-primary text-white rounded-lg font-semibold text-sm items-center justify-center hover:bg-primary-700"
          >
            {{ getLabel('features.auth.activate.backToLogin', 'Back to login') }}
          </router-link>
        </template>

        <!-- Success state -->
        <template v-else-if="activated">
          <div class="text-center">
            <div class="mx-auto w-16 h-16 rounded-full bg-zinc-50 flex items-center justify-center mb-6">
              <CheckCircle2 class="w-8 h-8 text-primary" />
            </div>
            <h1 class="text-2xl font-bold text-zinc-900 mb-2">
              {{ getLabel('features.auth.activate.successTitle', 'Account activated') }}
            </h1>
            <p class="text-zinc-600 mb-8">
              {{ getLabel('features.auth.activate.successDescription', 'Your account is ready. You can now sign in with your new password.') }}
            </p>
            <button
              @click="goToLogin"
              class="w-full h-12 bg-primary text-white rounded-lg font-semibold text-sm hover:bg-primary-700 flex items-center justify-center"
            >
              {{ getLabel('features.auth.activate.goToLogin', 'Sign in') }}
            </button>
          </div>
        </template>

        <!-- Activation form -->
        <template v-else>
          <div class="mb-8">
            <h1 class="text-[40px] font-bold leading-tight text-zinc-900 mb-2 tracking-[-0.02em]">
              {{ getLabel('features.auth.activate.title', 'Activate your account') }}
            </h1>
            <p class="text-base text-zinc-600">
              {{ getLabel('features.auth.activate.subtitle', 'Set a password to complete your account setup.') }}
            </p>
          </div>

          <!-- Info card -->
          <div class="mb-6 p-4 bg-zinc-50 border border-primary/10 rounded-lg space-y-3">
            <div v-if="orgName" class="flex items-center gap-3">
              <Landmark class="w-5 h-5 text-primary shrink-0" />
              <p class="text-sm font-semibold text-primary">{{ orgName }}</p>
            </div>
            <div class="flex items-start gap-3">
              <ShieldCheck class="w-5 h-5 text-primary mt-0.5 shrink-0" />
              <div class="text-sm">
                <p class="font-medium text-primary">{{ email }}</p>
                <p class="text-zinc-600 mt-1">
                  {{ getLabel('features.auth.activate.codeLabel', 'Activation code') }}:
                  <span class="font-mono font-semibold text-zinc-900">{{ formattedCode }}</span>
                </p>
              </div>
            </div>
          </div>

          <form @submit.prevent="handleSubmit" class="space-y-4">
            <div class="grid grid-cols-2 gap-3">
              <div class="relative">
                <div class="absolute left-3 top-1/2 -translate-y-1/2 text-zinc-400">
                  <User class="w-4 h-4" />
                </div>
                <input
                  id="first-name"
                  v-model="firstName"
                  type="text"
                  :placeholder="getLabel('features.auth.activate.firstName', 'First name')"
                  autocomplete="given-name"
                  required
                  class="w-full h-12 pl-10 pr-4 border border-zinc-200 rounded-lg bg-white text-base text-zinc-900 placeholder:text-zinc-400 focus:border-primary focus:shadow-[0_0_0_4px_rgba(6,44,37,0.08)] outline-none"
                />
              </div>
              <input
                id="last-name"
                v-model="lastName"
                type="text"
                :placeholder="getLabel('features.auth.activate.lastName', 'Last name')"
                autocomplete="family-name"
                required
                class="w-full h-12 px-4 border border-zinc-200 rounded-lg bg-white text-base text-zinc-900 placeholder:text-zinc-400 focus:border-primary focus:shadow-[0_0_0_4px_rgba(6,44,37,0.08)] outline-none"
              />
            </div>
            <div class="relative">
              <input
                id="new-password"
                v-model="password"
                :type="showPassword ? 'text' : 'password'"
                :placeholder="getLabel('features.auth.activate.newPassword', 'Create password')"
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
                :placeholder="getLabel('features.auth.activate.confirmPassword', 'Confirm password')"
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
            <p v-if="password && password.length < 6" class="text-xs text-zinc-400">
              {{ getLabel('features.auth.activate.passwordHint', 'Minimum 6 characters') }}
            </p>
            <div v-if="error" class="p-3 bg-red-50 border border-[#FEE2E2] rounded-lg text-sm text-red-600">
              {{ error }}
            </div>
            <button
              type="submit"
              :disabled="!canSubmit"
              class="w-full h-12 bg-primary text-white rounded-lg font-semibold text-sm transition-colors duration-200 ease-in-out hover:bg-primary-700 disabled:bg-zinc-100 disabled:text-zinc-400 disabled:cursor-not-allowed flex items-center justify-center"
            >
              <span v-if="!isLoading">
                {{ getLabel('features.auth.activate.submit', 'Activate account') }}
              </span>
              <Loader2 v-else class="w-5 h-5 animate-spin" />
            </button>
          </form>

          <div class="mt-6 flex items-center justify-between">
            <button
              @click="handleResend"
              :disabled="isResending"
              class="text-sm font-medium text-primary hover:text-primary flex items-center gap-1.5 disabled:opacity-50"
            >
              <RefreshCw v-if="!isResending" class="w-3.5 h-3.5" />
              <Loader2 v-else class="w-3.5 h-3.5 animate-spin" />
              {{ getLabel('features.auth.activate.resendCode', 'Resend code') }}
            </button>
            <router-link :to="{ name: 'login' }" class="text-sm font-medium text-primary hover:text-primary">
              {{ getLabel('features.auth.activate.backToLogin', 'Back to login') }}
            </router-link>
          </div>
        </template>
      </div>
    </div>

    <div class="hidden lg:flex flex-1 relative overflow-hidden">
      <img src="/property-bg-2.jpg" :alt="$t('common.loginBackground')" class="absolute inset-0 w-full h-full object-cover object-center" />
      <div class="absolute inset-0 bg-gradient-to-r from-zinc-950/25 to-transparent" />
    </div>
  </div>
</template>
