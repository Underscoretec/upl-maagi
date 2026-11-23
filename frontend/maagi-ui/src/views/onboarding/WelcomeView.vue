<template>
  <div class="min-h-screen bg-gray-50 flex items-center justify-center px-4 py-12">
    <div class="max-w-2xl w-full">
      <!-- Header -->
      <div class="text-center mb-12">
        <h1 class="text-5xl font-bold text-gray-900 mb-4">
          Welcome to MAAGI 👋
        </h1>
        <p class="text-xl text-gray-600 mb-2">
          The modern way to manage properties
        </p>
        <p class="text-lg text-gray-500">
          Let's get you set up in 60 seconds
        </p>
      </div>

      <!-- Selection prompt -->
      <p class="text-center text-lg font-medium text-gray-700 mb-8">
        First, what best describes you?
      </p>

      <!-- User type selection cards -->
      <div class="space-y-4">
        <!-- Agency Option -->
        <button
          @click="selectUserType('agency')"
          class="animated-card w-full bg-white hover:bg-blue-50 border-2 border-gray-200 hover:border-blue-500 rounded-xl p-6 text-left transition-all duration-300 focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-2 shadow-sm hover:shadow-lg group"
        >
          <div class="flex items-start">
            <div class="h-14 w-14 mr-4 rounded-full bg-blue-100 flex items-center justify-center flex-shrink-0 group-hover:scale-110 transition-transform duration-300">
              <svg class="h-7 w-7 text-blue-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path
                  stroke-linecap="round"
                  stroke-linejoin="round"
                  stroke-width="2"
                  d="M19 21V5a2 2 0 00-2-2H7a2 2 0 00-2 2v16m14 0h2m-2 0h-5m-9 0H3m2 0h5M9 7h1m-1 4h1m4-4h1m-1 4h1m-5 10v-5a1 1 0 011-1h2a1 1 0 011 1v5m-4 0h4"
                />
              </svg>
            </div>
            <div>
              <h3 class="text-xl font-semibold text-gray-900 mb-1">
                I run a property agency
              </h3>
              <p class="text-gray-600">
                Manage properties for multiple owners, handle rentals, and streamline operations
              </p>
            </div>
          </div>
        </button>

        <!-- Owner Option -->
        <button
          @click="selectUserType('owner')"
          class="animated-card w-full bg-white hover:bg-green-50 border-2 border-gray-200 hover:border-green-500 rounded-xl p-6 text-left transition-all duration-300 focus:outline-none focus:ring-2 focus:ring-green-500 focus:ring-offset-2 shadow-sm hover:shadow-lg group"
        >
          <div class="flex items-start">
            <div class="h-14 w-14 mr-4 rounded-full bg-green-100 flex items-center justify-center flex-shrink-0 group-hover:scale-110 transition-transform duration-300">
              <svg class="h-7 w-7 text-green-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path
                  stroke-linecap="round"
                  stroke-linejoin="round"
                  stroke-width="2"
                  d="M3 12l2-2m0 0l7-7 7 7M5 10v10a1 1 0 001 1h3m10-11l2 2m-2-2v10a1 1 0 01-1 1h-3m-6 0a1 1 0 001-1v-4a1 1 0 011-1h2a1 1 0 011 1v4a1 1 0 001 1m-6 0h6"
                />
              </svg>
            </div>
            <div>
              <h3 class="text-xl font-semibold text-gray-900 mb-1">
                I own rental properties
              </h3>
              <p class="text-gray-600">
                Track income, manage tenants, and keep your properties running smoothly
              </p>
            </div>
          </div>
        </button>

        <!-- Renter Option -->
        <button
          @click="selectUserType('renter')"
          class="animated-card w-full bg-white hover:bg-purple-50 border-2 border-gray-200 hover:border-purple-500 rounded-xl p-6 text-left transition-all duration-300 focus:outline-none focus:ring-2 focus:ring-purple-500 focus:ring-offset-2 shadow-sm hover:shadow-lg group"
        >
          <div class="flex items-start">
            <div class="h-14 w-14 mr-4 rounded-full bg-purple-100 flex items-center justify-center flex-shrink-0 group-hover:scale-110 transition-transform duration-300">
              <svg class="h-7 w-7 text-purple-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path
                  stroke-linecap="round"
                  stroke-linejoin="round"
                  stroke-width="2"
                  d="M16 7a4 4 0 11-8 0 4 4 0 018 0zM12 14a7 7 0 00-7 7h14a7 7 0 00-7-7z"
                />
              </svg>
            </div>
            <div>
              <h3 class="text-xl font-semibold text-gray-900 mb-1">
                I'm a renter
              </h3>
              <p class="text-gray-600">
                Pay rent online, submit maintenance requests, and communicate with your landlord
              </p>
            </div>
          </div>
        </button>
      </div>

      <!-- Sign-in link at bottom -->
      <div class="mt-12 text-center">
        <p class="text-gray-600">
          Already have an account?
          <router-link
            :to="{ name: 'login' }"
            class="text-indigo-600 hover:text-indigo-700 font-semibold ml-1 transition-colors"
          >
            Sign in here
          </router-link>
        </p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useRouter } from 'vue-router'

const router = useRouter()

const selectUserType = (type: 'agency' | 'owner' | 'renter') => {
  switch (type) {
    case 'agency':
      router.push({ name: 'signup-agency' })
      break
    case 'owner':
      // TODO: Implement owner onboarding flow
      router.push({ name: 'signup-owner' })
      break
    case 'renter':
      // TODO: Implement renter onboarding flow
      router.push({ name: 'signup-renter' })
      break
  }
}
</script>

<style scoped>
/* Animated card with hover scale effect */
.animated-card {
  transform: translateZ(0);
  will-change: transform, box-shadow;
}

.animated-card:hover {
  transform: scale(1.02) translateZ(0);
}

/* Respect reduced motion preference */
@media (prefers-reduced-motion: reduce) {
  .animated-card,
  .animated-card:hover {
    transform: none !important;
  }

  .animated-card .group-hover\:scale-110 {
    transform: none !important;
  }
}
</style>
