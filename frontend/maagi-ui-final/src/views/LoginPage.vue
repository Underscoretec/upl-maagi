<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useTranslation } from 'i18next-vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useFeatureFlags } from '@/composables/useFeatureFlags'
import { useToast } from '@/composables/useToast'
import MaagiLogo from '@/components/ui/MaagiLogo.vue'
import { Loader2, Eye, EyeOff, KeyRound, Handshake } from 'lucide-vue-next'
import { passkeyService } from '@/services/passkeyService'

const { t } = useTranslation()
const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const { webauthnEnabled, magicLinkEnabled, oauthEnabled } = useFeatureFlags()
const toast = useToast()

// Helper to safely get translation strings
const getLabel = (key: string, fallback: string): string => {
  const result = t(key)
  if (typeof result === 'object' && result !== null) {
    return fallback
  }
  return result || fallback
}

const email = ref('')
const password = ref('')
const showPassword = ref(false)
const error = ref('')
const isLoading = ref(false)
const authMethod = ref<'select' | 'email' | 'password'>('select')

const isEmailValid = computed(() => {
  const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/
  return emailRegex.test(email.value)
})

const isPasskeySupported = ref(false)

onMounted(() => {
  isPasskeySupported.value = passkeyService.isSupported()
})

const handlePasskeyLogin = async () => {
  error.value = ''
  isLoading.value = true

  try {
    if (!isPasskeySupported.value) {
      error.value = getLabel('features.auth.passkey.notSupported', 'Passkey authentication is not supported in your browser')
      toast.error({
        key: 'toasts.auth.passkeyNotSupported',
        fallback: 'Passkey authentication is not supported in your browser',
      }, {
        timeout: 5000,
      })
      return
    }

    // Attempt passkey login
    // If we had an email field visible, we could pass it here: passkeyService.login(email.value)
    // But since it's "Continue with Passkey", we try discoverable credential first
    await passkeyService.login()

    toast.success({
      key: 'toasts.auth.passkeySuccess',
      fallback: 'Successfully logged in with passkey',
    })

    // Redirect after successful login
    const redirectPath = route.query.redirect as string | undefined
    router.push(redirectPath || '/')
  } catch (err: unknown) {
    console.error('Passkey login error:', err)
    error.value = err instanceof Error ? err.message : getLabel('features.auth.passkey.failed', 'Passkey authentication failed.')
    toast.error({
      key: 'toasts.auth.passkeyFailed',
      fallback: error.value,
    }, {
      timeout: 5000,
    })
  } finally {
    isLoading.value = false
  }
}

const handleEmailContinue = () => {
  error.value = ''

  if (!email.value || !isEmailValid.value) {
    error.value = getLabel('features.auth.login.invalidEmail', 'Please enter a valid email address')
    return
  }

  // Switch to password auth instead of sending magic link
  authMethod.value = 'password'
}

const handlePasswordLogin = async () => {
  error.value = ''

  if (!email.value || !isEmailValid.value) {
    error.value = getLabel('features.auth.login.invalidEmail', 'Please enter a valid email address')
    return
  }

  if (!password.value || password.value.length < 6) {
    error.value = getLabel('features.auth.login.passwordTooShort', 'Password must be at least 6 characters')
    return
  }

  try {
    isLoading.value = true
    const redirectPath = route.query.redirect as string | undefined
    await authStore.login({
      email: email.value,
      password: password.value,
    }, redirectPath)
  } catch (err: unknown) {
    const errorMessage = err instanceof Error ? err.message : getLabel('features.auth.login.loginFailed', 'Login failed. Please try again.')
    error.value = errorMessage
    toast.error({
      key: 'toasts.auth.loginFailed',
      fallback: getLabel('features.auth.login.loginFailed', 'Login failed'),
    }, {
      timeout: 5000,
    })
  } finally {
    isLoading.value = false
  }
}

const resetAuthMethod = () => {
  authMethod.value = 'select'
  error.value = ''
}
</script>

<template>
  <div class="min-h-screen flex bg-[#FBFBFA] overflow-hidden">

    <!-- ═══ LEFT: Hero + Login Card ═══ -->
    <div class="w-full lg:w-1/2 flex flex-col justify-center px-8 md:px-20 lg:px-28 relative">

      <!-- Logo (absolute top-left) -->
      <div class="absolute top-12 left-8 md:left-20 lg:left-28">
        <MaagiLogo size="md" variant="full" />
      </div>

      <!-- Decorative icons -->
      <KeyRound
        :stroke-width="0.7"
        class="pointer-events-none select-none absolute -bottom-24 -left-24 w-[420px] h-[420px] text-slate-900/[0.02] login-sway"
        aria-hidden="true"
      />

      <!-- Hero heading -->
      <div class="mb-10">
        <h1 class="text-4xl sm:text-5xl font-bold text-[#1E293B] leading-[1.1] tracking-tight mb-4">
          {{ getLabel('features.auth.login.title', 'Manage Properties. Simplified.') }}
        </h1>
        <p class="text-[#64748B] text-lg font-normal">
          {{ getLabel('features.auth.login.subtitle', 'Your complete property management platform') }}
        </p>
      </div>

      <!-- Premium Midnight Navy Card -->
      <div class="w-full max-w-md">
        <form @submit.prevent="handlePasswordLogin" class="space-y-4">

          <!-- Passkey (if enabled) -->
          <button
            v-if="webauthnEnabled"
            type="button"
            @click="handlePasskeyLogin"
            :disabled="isLoading"
            class="w-full bg-zinc-900 text-white font-bold py-3.5 rounded-2xl text-sm flex items-center justify-center gap-2 hover:bg-zinc-800 disabled:opacity-50 disabled:cursor-not-allowed transition-colors shadow-sm"
          >
            <span v-if="!isLoading" class="flex items-center gap-2">
              <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 7a2 2 0 012 2m4 0a6 6 0 01-7.743 5.743L11 17H9v2H7v2H4a1 1 0 01-1-1v-2.586a1 1 0 01.293-.707l5.964-5.964A6 6 0 1121 9z" /></svg>
              {{ getLabel('features.auth.login.continueWithPasskey', 'Continue with Passkey') }}
            </span>
            <Loader2 v-else class="w-5 h-5 animate-spin" />
          </button>

          <!-- OR Divider -->
          <div v-if="webauthnEnabled" class="flex items-center gap-3">
            <div class="flex-1 h-px bg-zinc-200"></div>
            <span class="text-[10px] font-medium text-zinc-400 uppercase tracking-widest">{{ getLabel('features.auth.login.or', 'or') }}</span>
            <div class="flex-1 h-px bg-zinc-200"></div>
          </div>

          <!-- Email -->
          <input
            id="email"
            v-model="email"
            type="email"
            :placeholder="getLabel('features.auth.magicLink.emailPlaceholder', 'Enter your email')"
            autocomplete="email"
            required
            class="w-full bg-zinc-50 border border-zinc-200 text-zinc-900 px-5 py-4 rounded-2xl text-sm outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all placeholder:text-zinc-400"
            :class="{ 'border-red-400 focus:ring-red-500/20': error && !isEmailValid }"
          />

          <!-- Password -->
          <div class="relative">
            <input
              id="password"
              v-model="password"
              :type="showPassword ? 'text' : 'password'"
              :placeholder="getLabel('features.auth.login.password', 'Password')"
              autocomplete="current-password"
              required
              class="w-full bg-zinc-50 border border-zinc-200 text-zinc-900 px-5 py-4 pr-12 rounded-2xl text-sm outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all placeholder:text-zinc-400"
            />
            <button
              type="button"
              @click="showPassword = !showPassword"
              class="absolute right-5 top-1/2 -translate-y-1/2 text-zinc-400 hover:text-primary transition-colors"
            >
              <Eye v-if="!showPassword" class="w-5 h-5" />
              <EyeOff v-else class="w-5 h-5" />
            </button>
          </div>

          <!-- Error -->
          <div v-if="error" class="text-xs text-red-500">{{ error }}</div>

          <!-- Submit -->
          <button
            type="submit"
            :disabled="isLoading || !email || !password"
            class="w-full bg-primary text-white font-bold py-4 rounded-2xl hover:bg-primary/90 disabled:opacity-40 disabled:cursor-not-allowed transition-colors shadow-sm flex items-center justify-center"
          >
            <span v-if="!isLoading">{{ getLabel('features.auth.login.signIn', 'Login') }}</span>
            <Loader2 v-else class="w-5 h-5 animate-spin" />
          </button>

          <!-- Forgot password -->
          <div class="text-center pt-2">
            <router-link :to="{ name: 'forgot-password' }" class="text-sm text-zinc-400 hover:text-primary transition-colors">
              {{ getLabel('features.auth.login.forgotPassword', 'Forgot password?') }}
            </router-link>
          </div>
        </form>
      </div>

      <!-- Privacy Policy -->
      <p class="mt-12 text-xs text-slate-400">
        {{ getLabel('features.auth.login.privacyPolicy', 'By continuing, you acknowledge MAAGI\'s') }}
        <router-link to="/privacy" class="underline hover:text-slate-600 transition-colors">{{ getLabel('features.auth.login.privacyPolicyLink', 'Privacy Policy') }}</router-link>
      </p>
    </div>

    <!-- ═══ RIGHT: Hero Image ═══ -->
    <div class="hidden lg:block lg:w-1/2 relative">
      <img
        src="/property-bg-2.jpg"
        :alt="$t('common.loginBackground')"
        class="absolute inset-0 w-full h-full object-cover"
      />

      <!-- Gradient overlay -->
      <div class="absolute inset-0 bg-gradient-to-t from-black/60 via-transparent to-transparent"></div>

      <!-- Glass quote card -->
      <div class="absolute bottom-12 left-12 right-12 login-glass p-8 rounded-3xl">
        <p class="text-white text-lg font-medium leading-relaxed mb-4">
          {{ getLabel('features.auth.login.heroQuote', 'Trusted by property managers across Africa and beyond to simplify operations.') }}
        </p>
        <div class="flex items-center gap-2">
          <div class="w-6 h-1 bg-primary rounded-full"></div>
          <span class="text-white font-bold tracking-widest text-xs uppercase">MAAGI</span>
        </div>
      </div>
    </div>

  </div>
</template>

<style scoped>
.login-glass {
  background: rgba(255, 255, 255, 0.05);
  backdrop-filter: blur(12px);
  -webkit-backdrop-filter: blur(12px);
  border: 1px solid rgba(255, 255, 255, 0.1);
}

@keyframes login-sway {
  0% { transform: rotate(-10deg); }
  50% { transform: rotate(10deg); }
  100% { transform: rotate(-10deg); }
}
.login-sway {
  animation: login-sway 120s ease-in-out infinite;
}
</style>
