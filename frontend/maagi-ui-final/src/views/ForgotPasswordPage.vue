<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useTranslation } from 'i18next-vue'
import { useRouter } from 'vue-router'
import { authApi } from '@/services/authApi'
import { useToast } from '@/composables/useToast'
import MaagiLogo from '@/components/ui/MaagiLogo.vue'
import { Loader2 } from 'lucide-vue-next'

const { t } = useTranslation()
const router = useRouter()
const toast = useToast()

const getLabel = (key: string, fallback: string): string => {
  const result = t(key)
  if (typeof result === 'object' && result !== null) return fallback
  return (result as string) || fallback
}

const email = ref('')
const error = ref('')
const emailExistsHint = ref<boolean | null>(null) // true = exists, false = not found, null = not checked
const isCheckingEmail = ref(false)
const isLoading = ref(false)
const submitted = ref(false)

let checkEmailTimeout: ReturnType<typeof setTimeout> | null = null

const isEmailValid = computed(() => {
  const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/
  return emailRegex.test(email.value)
})

watch(email, () => {
  emailExistsHint.value = null
})

async function checkEmailOnBlur() {
  emailExistsHint.value = null
  if (!email.value || !isEmailValid.value) return
  if (checkEmailTimeout) clearTimeout(checkEmailTimeout)
  checkEmailTimeout = setTimeout(async () => {
    try {
      isCheckingEmail.value = true
      const { exists } = await authApi.checkEmailExists(email.value)
      emailExistsHint.value = exists
    } catch {
      emailExistsHint.value = null
    } finally {
      isCheckingEmail.value = false
    }
  }, 400)
}

const handleSubmit = async () => {
  error.value = ''
  emailExistsHint.value = null
  if (!email.value || !isEmailValid.value) {
    error.value = getLabel('features.auth.forgotPassword.invalidEmail', 'Please enter a valid email address')
    return
  }
  try {
    isLoading.value = true
    await authApi.forgotPassword(email.value)
    submitted.value = true
    toast.success({
      key: 'toasts.auth.forgotPasswordSent',
      fallback: 'If an account exists with this email, you will receive a password reset link.',
    })
  } catch (err: unknown) {
    const msg = err instanceof Error ? err.message : 'Something went wrong. Please try again.'
    error.value = msg
    toast.error({ key: 'toasts.auth.forgotPasswordFailed', fallback: msg }, { timeout: 5000 })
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
        <div class="mb-8">
          <h1 class="text-[40px] font-bold leading-tight text-zinc-900 mb-2 tracking-[-0.02em]">
            {{ getLabel('features.auth.forgotPassword.title', 'Forgot password?') }}
          </h1>
          <p class="text-base font-normal leading-6 text-zinc-600">
            {{ getLabel('features.auth.forgotPassword.subtitle', 'Enter your email and we\'ll send you a link to reset your password.') }}
          </p>
        </div>

        <div v-if="!submitted" class="space-y-4">
          <form @submit.prevent="handleSubmit" class="space-y-4">
            <div>
              <input
                id="forgot-email"
                v-model="email"
                type="email"
                :placeholder="getLabel('features.auth.forgotPassword.emailPlaceholder', 'Email address')"
                autocomplete="email"
                required
                class="w-full h-12 px-4 border border-zinc-200 rounded-lg bg-white text-base font-normal text-zinc-900 placeholder:text-zinc-400 transition-all duration-200 outline-none focus:border-primary focus:shadow-[0_0_0_4px_rgba(6,44,37,0.08)]"
                :class="{ 'border-red-500': (error && !isEmailValid) || emailExistsHint === false }"
                @blur="checkEmailOnBlur"
              />
              <div v-if="error" class="mt-2 text-sm text-red-500">{{ error }}</div>
              <div v-else-if="isCheckingEmail" class="mt-2 text-sm text-zinc-500">
                {{ getLabel('features.auth.forgotPassword.checking', 'Checking...') }}
              </div>
              <div v-else-if="emailExistsHint === false" class="mt-2 text-sm text-amber-700">
                {{ getLabel('features.auth.forgotPassword.noAccountFound', 'No account found with this email.') }}
              </div>
              <div v-else-if="emailExistsHint === true" class="mt-2 text-sm text-green-800">
                {{ getLabel('features.auth.forgotPassword.accountFound', 'Account found. You can send a reset link.') }}
              </div>
            </div>
            <button
              type="submit"
              :disabled="!email || !isEmailValid || isLoading"
              class="w-full h-12 bg-primary text-white rounded-lg font-semibold text-sm transition-colors duration-200 ease-in-out hover:bg-primary-700 disabled:bg-zinc-100 disabled:text-zinc-400 disabled:cursor-not-allowed flex items-center justify-center"
            >
              <span v-if="!isLoading">
                {{ getLabel('features.auth.forgotPassword.sendLink', 'Send reset link') }}
              </span>
              <Loader2 v-else class="w-5 h-5 animate-spin" />
            </button>
          </form>
        </div>
        <div v-else class="space-y-4 p-4 bg-green-50 border border-green-200 rounded-lg">
          <p class="text-sm text-green-800">
            {{ getLabel('features.auth.forgotPassword.checkEmail', 'If an account exists with this email, you will receive a password reset link. Check your inbox and spam folder.') }}
          </p>
        </div>

        <div class="mt-6 text-center">
          <router-link
            :to="{ name: 'login' }"
            class="text-sm font-medium text-primary hover:text-primary"
          >
            {{ getLabel('features.auth.forgotPassword.backToLogin', 'Back to login') }}
          </router-link>
        </div>
      </div>
    </div>

    <div class="hidden lg:flex flex-1 relative overflow-hidden bg-primary">
      <img src="/property-bg.jpg" alt="" class="absolute inset-0 w-full h-full object-cover object-center" />
      <div class="absolute inset-0 z-[2] bg-gradient-to-t from-[rgba(6,44,37,0.95)] via-[rgba(6,44,37,0.49)] to-transparent" />
    </div>
  </div>
</template>
