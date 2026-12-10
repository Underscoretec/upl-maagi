<template>
  <div class="space-y-6">
    <!-- Header -->
    <div class="text-center">
      <div class="rounded-full bg-primary-100 p-3 mx-auto w-16 h-16 flex items-center justify-center mb-4">
        <svg class="h-8 w-8 text-primary-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 18h.01M8 21h8a2 2 0 002-2V5a2 2 0 00-2-2H8a2 2 0 00-2 2v14a2 2 0 002 2z" />
        </svg>
      </div>
      <h3 class="text-lg font-medium text-gray-900">
        {{ t('auth.otp.title') }}
      </h3>
      <p class="mt-2 text-sm text-gray-600">
        {{ codeSent ? t('auth.otp.enterCode') : t('auth.otp.sendingCode') }}
      </p>
      <p class="text-sm font-medium text-gray-900 mt-1" data-testid="otp-phone">
        {{ displayPhone }}
        <button type="button" class="ml-2 font-normal text-primary-600 hover:text-primary-700 underline" data-testid="otp-change-number" @click="$emit('back')">
          {{ t('auth.otp.changeNumber') }}
        </button>
      </p>
    </div>

    <!-- Account choice: a correct code, and several accounts share the phone -->
    <div v-if="accounts.length > 0" class="space-y-3" data-testid="otp-account-choice">
      <div class="text-center">
        <h4 class="text-base font-medium text-gray-900">{{ t('auth.otp.chooseAccount.title') }}</h4>
        <p class="mt-1 text-sm text-gray-600">{{ t('auth.otp.chooseAccount.description') }}</p>
      </div>
      <button
        v-for="account in accounts"
        :key="account.user_id"
        type="button"
        :data-testid="`otp-account-${account.user_id}`"
        class="w-full text-left px-4 py-3 rounded-lg border-2 border-gray-200 bg-white transition-colors hover:border-primary-400 hover:bg-primary-50 focus:outline-none focus:ring-2 focus:ring-primary-500 disabled:opacity-50"
        :disabled="isVerifying"
        @click="chooseAccount(account.user_id)"
      >
        <p class="font-medium text-gray-900">{{ accountName(account) }}</p>
        <p class="text-sm text-gray-500">
          {{ account.tenant_name || t('auth.otp.chooseAccount.unnamedAgency') }}<template v-if="accountRole(account)"> · {{ accountRole(account) }}</template>
        </p>
      </button>
      <p v-if="errorMessage" class="text-sm font-medium text-red-800">{{ errorMessage }}</p>
    </div>

    <!-- OTP Input -->
    <div v-else-if="codeSent" class="space-y-4">
      <div class="flex justify-center space-x-2">
        <input
          v-for="(_, index) in 6"
          :key="index"
          :ref="el => { if (el) inputRefs[index] = el as HTMLInputElement }"
          type="text"
          inputmode="numeric"
          maxlength="1"
          class="w-12 h-14 text-center text-2xl font-bold border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500"
          :value="otpDigits[index]"
          @input="handleInput(index, $event)"
          @keydown="handleKeydown(index, $event)"
          @paste="handlePaste"
          :disabled="isVerifying"
        />
      </div>

      <!-- Timer and resend -->
      <div class="text-center text-sm">
        <p v-if="expiryRemaining > 0" class="text-gray-500">
          {{ t('auth.otp.expiresIn', { seconds: formatTime(expiryRemaining) }) }}
        </p>
        <p v-else class="text-red-600">
          {{ t('auth.otp.expired') }}
        </p>

        <button
          v-if="canResend"
          @click="resendCode"
          :disabled="isResending"
          class="mt-2 text-primary-600 hover:text-primary-500 font-medium"
        >
          {{ isResending ? t('auth.otp.resending') : t('auth.otp.resendCode') }}
        </button>
        <p v-else-if="resendCooldown > 0" class="mt-2 text-gray-500">
          {{ t('auth.otp.resendIn', { seconds: resendCooldown }) }}
        </p>
      </div>

      <!-- Error Message -->
      <div v-if="errorMessage" class="rounded-md bg-red-50 p-4">
        <div class="flex">
          <div class="flex-shrink-0">
            <svg class="h-5 w-5 text-red-400" viewBox="0 0 20 20" fill="currentColor">
              <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z" clip-rule="evenodd" />
            </svg>
          </div>
          <div class="ml-3">
            <p class="text-sm font-medium text-red-800">
              {{ errorMessage }}
            </p>
            <p v-if="attemptsRemaining !== null && attemptsRemaining > 0" class="mt-1 text-sm text-red-700">
              {{ t('auth.otp.attemptsRemaining', { count: attemptsRemaining }) }}
            </p>
          </div>
        </div>
      </div>

      <!-- Verify Button -->
      <button
        @click="verifyCode"
        :disabled="!isCodeComplete || isVerifying"
        class="w-full flex justify-center py-3 px-4 border border-transparent text-sm font-medium rounded-md text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50"
      >
        <span v-if="isVerifying" class="flex items-center">
          <svg class="animate-spin -ml-1 mr-2 h-4 w-4 text-white" fill="none" viewBox="0 0 24 24">
            <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
            <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
          </svg>
          {{ t('auth.otp.verifying') }}
        </span>
        <span v-else>{{ t('auth.otp.verify') }}</span>
      </button>
    </div>

    <!-- Loading state while sending initial code -->
    <div v-else class="flex justify-center py-8">
      <svg class="animate-spin h-8 w-8 text-primary-600" fill="none" viewBox="0 0 24 24">
        <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
        <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
      </svg>
    </div>

    <!-- Back button -->
    <button
      @click="$emit('back')"
      class="w-full text-sm text-gray-600 hover:text-gray-900"
    >
      {{ t('auth.otp.tryAnotherMethod') }}
    </button>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { otpService, type OTPVerificationResult, type PhoneAccountOption } from '@/services/otp.service'
import { authDiscoveryService } from '@/services/authDiscovery.service'
import { formatInternational } from '@/utils/phone'

interface Props {
  phoneNumber: string
}

const props = defineProps<Props>()

const emit = defineEmits<{
  (e: 'verified', result: OTPVerificationResult): void
  (e: 'back'): void
  (e: 'error', message: string): void
}>()

const { t, te } = useI18n()

// State
const codeSent = ref(false)
const otpDigits = ref<string[]>(['', '', '', '', '', ''])
const inputRefs = ref<HTMLInputElement[]>([])
const isVerifying = ref(false)
const isResending = ref(false)
const errorMessage = ref('')
const attemptsRemaining = ref<number | null>(null)
const expiryRemaining = ref(0)
const resendCooldown = ref(0)
// Accounts sharing the phone, offered after a correct code; the code is kept to
// send again with the chosen account.
const accounts = ref<PhoneAccountOption[]>([])
const verifiedCode = ref('')

// Timers
let expiryTimer: ReturnType<typeof setInterval> | null = null
let cooldownTimer: ReturnType<typeof setInterval> | null = null

// Computed
const isCodeComplete = computed(() => otpDigits.value.every(d => d !== ''))
const canResend = computed(() => resendCooldown.value === 0 && codeSent.value)

// The number the code goes to, as the person can check it (+225 07 07 08 0021).
const displayPhone = computed(() => formatInternational(props.phoneNumber))

// Format time as MM:SS
function formatTime(seconds: number): string {
  const mins = Math.floor(seconds / 60)
  const secs = seconds % 60
  return mins > 0 ? `${mins}:${secs.toString().padStart(2, '0')}` : `${secs}s`
}

// Handle input in OTP fields
function handleInput(index: number, event: Event) {
  const input = event.target as HTMLInputElement
  const value = input.value.replace(/\D/g, '')

  if (value.length > 0) {
    otpDigits.value[index] = value[0]
    // Move to next input
    if (index < 5 && inputRefs.value[index + 1]) {
      inputRefs.value[index + 1].focus()
    }
  } else {
    otpDigits.value[index] = ''
  }

  clearError()
}

// Handle keydown for navigation
function handleKeydown(index: number, event: KeyboardEvent) {
  if (event.key === 'Backspace' && otpDigits.value[index] === '' && index > 0) {
    inputRefs.value[index - 1].focus()
  } else if (event.key === 'ArrowLeft' && index > 0) {
    inputRefs.value[index - 1].focus()
  } else if (event.key === 'ArrowRight' && index < 5) {
    inputRefs.value[index + 1].focus()
  }
}

// Handle paste
function handlePaste(event: ClipboardEvent) {
  event.preventDefault()
  const pastedData = event.clipboardData?.getData('text') || ''
  const digits = pastedData.replace(/\D/g, '').slice(0, 6)

  for (let i = 0; i < 6; i++) {
    otpDigits.value[i] = digits[i] || ''
  }

  // Focus the last filled input or first empty one
  const lastFilledIndex = Math.min(digits.length - 1, 5)
  if (inputRefs.value[lastFilledIndex]) {
    inputRefs.value[lastFilledIndex].focus()
  }

  clearError()
}

function clearError() {
  errorMessage.value = ''
}

function accountName(account: PhoneAccountOption): string {
  return [account.first_name, account.last_name].filter(Boolean).join(' ')
}

function accountRole(account: PhoneAccountOption): string {
  const key = `auth.tenantSelect.roles.${account.user_role_slug}`
  if (account.user_role_slug && te(key)) return t(key)
  return account.user_role || ''
}

// A correct code that opens no account says why, in the reader's language.
function refusedMessage(result: OTPVerificationResult): string {
  const key = `auth.otp.errors.${result.errorCode}`
  return te(key) ? t(key) : result.message || t('auth.otp.errors.phone_sign_in_unavailable')
}

// Apply a verification result: signed in, choose an account, or an error.
function applyResult(result: OTPVerificationResult, code: string): void {
  if (result.success) {
    accounts.value = []
    emit('verified', result)
    return
  }
  if (result.accounts && result.accounts.length > 0) {
    accounts.value = result.accounts
    verifiedCode.value = code
    return
  }
  if (result.errorCode) {
    accounts.value = []
    errorMessage.value = refusedMessage(result)
    return
  }
  errorMessage.value = result.message || 'Verification failed'
  attemptsRemaining.value = result.attemptsRemaining ?? null

  // Clear inputs on failure
  otpDigits.value = ['', '', '', '', '', '']
  if (inputRefs.value[0]) {
    inputRefs.value[0].focus()
  }
}

// Open the account the person chose, with the code they already entered.
async function chooseAccount(userId: string) {
  if (isVerifying.value) return
  isVerifying.value = true
  clearError()
  try {
    applyResult(await otpService.verifyOTP(verifiedCode.value, userId), verifiedCode.value)
  } catch (error) {
    const message = error instanceof Error ? error.message : String(error)
    errorMessage.value = message
    emit('error', message)
  } finally {
    isVerifying.value = false
  }
}

// Start timers
function startTimers() {
  // Expiry timer
  expiryTimer = setInterval(() => {
    expiryRemaining.value = otpService.getExpiryRemaining()
    if (expiryRemaining.value === 0) {
      stopTimers()
    }
  }, 1000)

  // Cooldown timer
  cooldownTimer = setInterval(() => {
    resendCooldown.value = otpService.getResendCooldownRemaining()
  }, 1000)
}

function stopTimers() {
  if (expiryTimer) {
    clearInterval(expiryTimer)
    expiryTimer = null
  }
  if (cooldownTimer) {
    clearInterval(cooldownTimer)
    cooldownTimer = null
  }
}

// Send initial OTP
async function sendInitialCode() {
  try {
    // Format phone number
    // The sign-in screen passes the number in international form.
    const formattedPhone = authDiscoveryService.formatPhoneNumber(props.phoneNumber)

    await otpService.sendOTP(formattedPhone, 'login')
    codeSent.value = true

    // Initialize timers
    expiryRemaining.value = otpService.getExpiryRemaining()
    resendCooldown.value = otpService.getResendCooldownRemaining()
    startTimers()

    // Focus first input
    setTimeout(() => {
      if (inputRefs.value[0]) {
        inputRefs.value[0].focus()
      }
    }, 100)
  } catch (error: any) {
    errorMessage.value = error.message
    emit('error', error.message)
  }
}

// Resend OTP
async function resendCode() {
  if (!canResend.value) return

  isResending.value = true
  clearError()

  try {
    await otpService.resendOTP()

    // Reset inputs
    otpDigits.value = ['', '', '', '', '', '']

    // Update timers
    expiryRemaining.value = otpService.getExpiryRemaining()
    resendCooldown.value = otpService.getResendCooldownRemaining()

    // Focus first input
    if (inputRefs.value[0]) {
      inputRefs.value[0].focus()
    }
  } catch (error: any) {
    errorMessage.value = error.message
  } finally {
    isResending.value = false
  }
}

// Verify OTP
async function verifyCode() {
  if (!isCodeComplete.value || isVerifying.value) return

  isVerifying.value = true
  clearError()

  try {
    const code = otpDigits.value.join('')
    applyResult(await otpService.verifyOTP(code), code)
  } catch (error: any) {
    errorMessage.value = error.message
    emit('error', error.message)
  } finally {
    isVerifying.value = false
  }
}

// Auto-verify when code is complete
watch(isCodeComplete, (complete) => {
  if (complete && !isVerifying.value) {
    verifyCode()
  }
})

// Lifecycle
onMounted(() => {
  sendInitialCode()
})

onUnmounted(() => {
  stopTimers()
  otpService.clearSession()
})
</script>
