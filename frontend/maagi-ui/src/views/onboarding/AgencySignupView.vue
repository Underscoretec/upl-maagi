<template>
  <div class="min-h-screen bg-gradient-to-br from-blue-50 to-indigo-50 flex items-center justify-center px-4 py-12">
    <div class="max-w-2xl w-full">
      <!-- Header -->
      <div class="text-center mb-10">
        <h1 class="text-4xl font-bold text-gray-900 mb-3">
          Great! Let's create your agency
        </h1>
      </div>

      <div class="bg-white rounded-2xl shadow-xl p-8 md:p-10">
        <!-- Sign up label -->
        <h2 class="text-2xl font-semibold text-gray-800 mb-6">Sign up with:</h2>

        <!-- Auth method buttons -->
        <div class="space-y-3 mb-6">
          <!-- Passkey Option -->
          <button
            @click="handlePasskeySignup"
            class="w-full bg-white hover:bg-gray-50 border-2 border-gray-200 hover:border-blue-500 rounded-lg p-4 text-left transition-all duration-200 focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-2"
            disabled
          >
            <div class="flex items-center">
              <div class="flex-shrink-0 w-10 h-10 bg-blue-100 rounded-lg flex items-center justify-center mr-4">
                <span class="text-xl">🔐</span>
              </div>
              <div class="flex-1">
                <div class="font-semibold text-gray-900">Continue with Passkey</div>
                <div class="text-sm text-gray-500">(Face ID, Touch ID, or Key)</div>
              </div>
              <span class="text-xs text-gray-400 ml-2">Coming Soon</span>
            </div>
          </button>

          <!-- Magic Link Option (Active) - Navigate to dedicated page -->
          <button
            @click="handleMagicLinkSignup"
            class="w-full bg-white hover:bg-blue-50 border-2 border-gray-200 hover:border-blue-500 rounded-lg p-4 text-left transition-all duration-200 focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-2"
          >
            <div class="flex items-center">
              <div class="flex-shrink-0 w-10 h-10 bg-blue-100 rounded-lg flex items-center justify-center mr-4">
                <span class="text-xl">📧</span>
              </div>
              <div class="flex-1">
                <div class="font-semibold text-gray-900">Continue with Email</div>
                <div class="text-sm text-gray-500">(Magic link - no password)</div>
              </div>
              <svg
                class="w-5 h-5 text-gray-400"
                fill="none"
                stroke="currentColor"
                viewBox="0 0 24 24"
              >
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5l7 7-7 7" />
              </svg>
            </div>
          </button>

          <!-- Google Option -->
          <button
            @click="handleGoogleSignup"
            class="w-full bg-white hover:bg-gray-50 border-2 border-gray-200 hover:border-blue-500 rounded-lg p-4 text-left transition-all duration-200 focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-2"
            disabled
          >
            <div class="flex items-center">
              <div class="flex-shrink-0 w-10 h-10 bg-blue-100 rounded-lg flex items-center justify-center mr-4">
                <span class="text-xl">🔵</span>
              </div>
              <div class="flex-1">
                <div class="font-semibold text-gray-900">Continue with Google</div>
              </div>
              <span class="text-xs text-gray-400 ml-2">Coming Soon</span>
            </div>
          </button>

          <!-- Microsoft Option -->
          <button
            @click="handleMicrosoftSignup"
            class="w-full bg-white hover:bg-gray-50 border-2 border-gray-200 hover:border-blue-500 rounded-lg p-4 text-left transition-all duration-200 focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-2"
            disabled
          >
            <div class="flex items-center">
              <div class="flex-shrink-0 w-10 h-10 bg-blue-100 rounded-lg flex items-center justify-center mr-4">
                <span class="text-xl">🔷</span>
              </div>
              <div class="flex-1">
                <div class="font-semibold text-gray-900">Continue with Microsoft</div>
              </div>
              <span class="text-xs text-gray-400 ml-2">Coming Soon</span>
            </div>
          </button>
        </div>

        <!-- Divider -->
        <div class="relative my-6">
          <div class="absolute inset-0 flex items-center">
            <div class="w-full border-t border-gray-300"></div>
          </div>
          <div class="relative flex justify-center text-sm">
            <span class="px-4 bg-white text-gray-500">or</span>
          </div>
        </div>

        <!-- Other options -->
        <button
          @click="showOtherOptions = !showOtherOptions"
          class="w-full text-gray-600 hover:text-gray-900 text-sm font-medium flex items-center justify-center gap-2 py-2 transition-colors"
        >
          Other sign-in options
          <svg
            :class="['w-4 h-4 transition-transform', showOtherOptions ? 'rotate-180' : '']"
            fill="none"
            stroke="currentColor"
            viewBox="0 0 24 24"
          >
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7" />
          </svg>
        </button>

        <!-- Expanded other options -->
        <div v-if="showOtherOptions" class="mt-4 p-4 bg-gray-50 rounded-lg">
          <ul class="text-sm text-gray-600 space-y-2">
            <li class="flex items-center gap-2">
              <span>•</span>
              <router-link :to="{ name: 'register' }" class="text-blue-600 hover:text-blue-700 hover:underline">
                Password-based login
              </router-link>
            </li>
          </ul>
        </div>

        <!-- Back link -->
        <div class="mt-8 text-center">
          <router-link
            :to="{ name: 'signup-landing' }"
            class="text-sm text-gray-600 hover:text-gray-900 hover:underline"
          >
            ← Back to user type selection
          </router-link>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'

const router = useRouter()
const showOtherOptions = ref(false)

const handlePasskeySignup = () => {
  // TODO: Implement passkey signup
  console.log('Passkey signup - coming soon')
}

const handleMagicLinkSignup = () => {
  router.push({ name: 'signup-agency-magic-link' })
}

const handleGoogleSignup = () => {
  // TODO: Implement Google OAuth
  console.log('Google signup - coming soon')
}

const handleMicrosoftSignup = () => {
  // TODO: Implement Microsoft OAuth
  console.log('Microsoft signup - coming soon')
}
</script>
