<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { authApi } from '@/services/authApi'
import { useAuthStore } from '@/stores/auth'
import MaagiLogo from '@/components/ui/MaagiLogo.vue'
import { Loader2, CheckCircle, XCircle } from 'lucide-vue-next'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()

const isVerifying = ref(true)
const verified = ref(false)
const error = ref('')

const token = computed(() => (route.query.token as string) || '')

async function verify() {
  if (!token.value) {
    error.value = 'Missing verification token. Please use the link from your email.'
    isVerifying.value = false
    return
  }
  try {
    await authApi.verifyMagicLink(token.value)
    authStore.setSessionFromStorage()
    verified.value = true
    setTimeout(() => router.replace(route.query.redirect as string || '/'), 1500)
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Verification failed. The link may have expired.'
  } finally {
    isVerifying.value = false
  }
}

function retry() {
  error.value = ''
  isVerifying.value = true
  verify()
}

onMounted(() => verify())
</script>

<template>
  <div class="min-h-screen flex items-center justify-center bg-zinc-50 px-4">
    <div class="w-full max-w-md text-center">
      <div class="mb-8 flex justify-center">
        <MaagiLogo size="lg" variant="full" />
      </div>
      <div v-if="isVerifying" class="space-y-4">
        <Loader2 class="w-16 h-16 mx-auto animate-spin text-primary" />
        <h1 class="text-2xl font-bold text-zinc-900">{{ $t('auth.magicLink.verifying') }}</h1>
        <p class="text-zinc-600">{{ $t('common.pleaseWait') }}</p>
      </div>
      <div v-else-if="verified" class="space-y-4">
        <CheckCircle class="w-16 h-16 mx-auto text-green-600" />
        <h1 class="text-2xl font-bold text-zinc-900">{{ $t('auth.magicLink.signedIn') }}</h1>
        <p class="text-zinc-600">{{ $t('common.redirecting') }}</p>
      </div>
      <div v-else class="space-y-4">
        <XCircle class="w-16 h-16 mx-auto text-red-500" />
        <h1 class="text-2xl font-bold text-zinc-900">{{ $t('auth.magicLink.failed') }}</h1>
        <p class="text-red-600">{{ error }}</p>
        <button
          type="button"
          @click="retry"
          class="inline-flex items-center justify-center h-12 px-6 bg-primary text-white rounded-lg font-semibold hover:bg-primary-700"
        >
          {{ $t('auth.magicLink.tryAgain') }}
        </button>
        <div class="pt-4">
          <router-link :to="{ name: 'login' }" class="text-sm font-medium text-primary hover:underline">
            {{ $t('auth.magicLink.backToLogin') }}
          </router-link>
        </div>
      </div>
    </div>
  </div>
</template>
