<template>
  <div class="min-h-screen bg-gray-50 py-8 px-4 sm:px-6 lg:px-8">
    <div class="max-w-2xl mx-auto">
      <!-- Header -->
      <div class="text-center mb-8">
        <router-link :to="{ name: 'signup-landing' }" class="inline-flex items-center text-indigo-600 hover:text-indigo-500 mb-4">
          <svg class="h-4 w-4 mr-2" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 19l-7-7 7-7" />
          </svg>
          Back to user type selection
        </router-link>
        <h1 class="text-3xl font-bold text-gray-900">Property Owner Registration</h1>
        <p class="text-gray-600 mt-2">Join an existing agency or create your own</p>
      </div>

      <!-- Option Selection -->
      <div class="bg-white rounded-xl shadow-lg p-8">
        <h2 class="text-xl font-semibold text-gray-900 mb-6 text-center">How would you like to get started?</h2>
        
        <div class="grid grid-cols-1 md:grid-cols-2 gap-6 mb-8">
          <!-- Join Existing Agency -->
          <div 
            class="border-2 rounded-lg p-6 cursor-pointer transition-colors hover:border-indigo-300"
            :class="selectedOption === 'join' ? 'border-indigo-500 bg-indigo-50' : 'border-gray-200'"
            @click="selectedOption = 'join'"
          >
            <div class="text-center">
              <div class="mx-auto h-12 w-12 bg-blue-100 rounded-full flex items-center justify-center mb-4">
                <svg class="h-6 w-6 text-blue-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17 20h5v-2a3 3 0 00-5.356-1.857M17 20H7m10 0v-2c0-.656-.126-1.283-.356-1.857M7 20H2v-2a3 3 0 015.356-1.857M7 20v-2c0-.656.126-1.283.356-1.857m0 0a5.002 5.002 0 019.288 0M15 7a3 3 0 11-6 0 3 3 0 016 0zm6 3a2 2 0 11-4 0 2 2 0 014 0zM7 10a2 2 0 11-4 0 2 2 0 014 0z" />
                </svg>
              </div>
              <h3 class="text-lg font-semibold text-gray-900 mb-2">Join Existing Agency</h3>
              <p class="text-sm text-gray-600 mb-4">Work with a professional property management company</p>
              <ul class="text-xs text-gray-500 text-left space-y-1">
                <li>• Professional management services</li>
                <li>• Shared expertise and resources</li>
                <li>• Established tenant relationships</li>
                <li>• Marketing and leasing support</li>
              </ul>
            </div>
          </div>

          <!-- Create Own Agency -->
          <div 
            class="border-2 rounded-lg p-6 cursor-pointer transition-colors hover:border-indigo-300"
            :class="selectedOption === 'create' ? 'border-indigo-500 bg-indigo-50' : 'border-gray-200'"
            @click="selectedOption = 'create'"
          >
            <div class="text-center">
              <div class="mx-auto h-12 w-12 bg-green-100 rounded-full flex items-center justify-center mb-4">
                <svg class="h-6 w-6 text-green-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 21V5a2 2 0 00-2-2H7a2 2 0 00-2 2v16m14 0h2m-2 0h-5m-9 0H3m2 0h5M9 7h1m-1 4h1m4-4h1m-1 4h1m-5 10v-5a1 1 0 011-1h2a1 1 0 011 1v5m-4 0h4" />
                </svg>
              </div>
              <h3 class="text-lg font-semibold text-gray-900 mb-2">Create Your Own Agency</h3>
              <p class="text-sm text-gray-600 mb-4">Manage your properties independently</p>
              <ul class="text-xs text-gray-500 text-left space-y-1">
                <li>• Full control over your properties</li>
                <li>• Direct tenant relationships</li>
                <li>• Keep all rental income</li>
                <li>• Set your own policies</li>
              </ul>
            </div>
          </div>
        </div>

        <!-- Continue Button -->
        <div class="text-center">
          <button
            @click="handleContinue"
            :disabled="!selectedOption"
            class="inline-flex items-center px-8 py-3 border border-transparent text-base font-medium rounded-lg text-white bg-indigo-600 hover:bg-indigo-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-indigo-500 disabled:opacity-50"
          >
            Continue
            <svg class="h-4 w-4 ml-2" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5l7 7-7 7" />
            </svg>
          </button>
        </div>

        <!-- Help Text -->
        <div class="mt-8 p-4 bg-blue-50 rounded-lg">
          <div class="flex items-start">
            <svg class="h-5 w-5 text-blue-600 mr-2 mt-0.5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
            </svg>
            <div class="text-sm">
              <p class="font-medium text-blue-900 mb-1">Not sure which option to choose?</p>
              <p class="text-blue-700">
                If you're new to property management or own just a few properties, joining an existing agency 
                might be the best option. If you have experience and want full control, creating your own agency 
                gives you maximum flexibility.
              </p>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'

const router = useRouter()
const selectedOption = ref<'join' | 'create' | null>(null)

function handleContinue() {
  if (selectedOption.value === 'join') {
    // Navigate to agency search and join flow
    router.push({ name: 'signup-success', query: { type: 'owner', flow: 'join' } })
  } else if (selectedOption.value === 'create') {
    // Navigate to agency creation flow (similar to agency signup)
    router.push({ name: 'signup-agency', query: { ownerMode: 'true' } })
  }
}
</script>