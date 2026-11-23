<template>
  <div class="renter-preferences-view">
    <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
      <!-- Header -->
      <div class="mb-8">
        <h1 class="text-3xl font-bold text-gray-900 dark:text-white">
          {{ $t('renter.preferences.title') }}
        </h1>
        <p class="mt-2 text-gray-600 dark:text-gray-300">
          {{ $t('renter.preferences.subtitle') }}
        </p>
      </div>

      <!-- Settings Sections -->
      <div class="space-y-6">
        <!-- Communication Preferences -->
        <div class="bg-white dark:bg-gray-800 shadow rounded-lg">
          <div class="px-6 py-4 border-b border-gray-200 dark:border-gray-700">
            <h2 class="text-lg font-medium text-gray-900 dark:text-white">
              {{ $t('renter.preferences.communication.title') }}
            </h2>
          </div>
          <div class="p-6 space-y-4">
            <div class="flex items-center justify-between">
              <div>
                <label class="text-sm font-medium text-gray-900 dark:text-white">
                  {{ $t('renter.preferences.communication.emailNotifications') }}
                </label>
                <p class="text-sm text-gray-500 dark:text-gray-400">
                  {{ $t('renter.preferences.communication.emailDesc') }}
                </p>
              </div>
              <input type="checkbox" class="toggle" checked>
            </div>
            
            <div class="flex items-center justify-between">
              <div>
                <label class="text-sm font-medium text-gray-900 dark:text-white">
                  {{ $t('renter.preferences.communication.smsNotifications') }}
                </label>
                <p class="text-sm text-gray-500 dark:text-gray-400">
                  {{ $t('renter.preferences.communication.smsDesc') }}
                </p>
              </div>
              <input type="checkbox" class="toggle">
            </div>
          </div>
        </div>

        <!-- Payment Preferences -->
        <div class="bg-white dark:bg-gray-800 shadow rounded-lg">
          <div class="px-6 py-4 border-b border-gray-200 dark:border-gray-700">
            <h2 class="text-lg font-medium text-gray-900 dark:text-white">
              {{ $t('renter.preferences.payment.title') }}
            </h2>
          </div>
          <div class="p-6 space-y-4">
            <div class="flex items-center justify-between">
              <div>
                <label class="text-sm font-medium text-gray-900 dark:text-white">
                  {{ $t('renter.preferences.payment.autoPayReminders') }}
                </label>
                <p class="text-sm text-gray-500 dark:text-gray-400">
                  {{ $t('renter.preferences.payment.autoPayDesc') }}
                </p>
              </div>
              <input type="checkbox" class="toggle" checked>
            </div>
          </div>
        </div>

        <!-- Maintenance Preferences -->
        <div class="bg-white dark:bg-gray-800 shadow rounded-lg">
          <div class="px-6 py-4 border-b border-gray-200 dark:border-gray-700">
            <h2 class="text-lg font-medium text-gray-900 dark:text-white">
              {{ $t('renter.preferences.maintenance.title') }}
            </h2>
          </div>
          <div class="p-6 space-y-4">
            <div class="flex items-center justify-between">
              <div>
                <label class="text-sm font-medium text-gray-900 dark:text-white">
                  {{ $t('renter.preferences.maintenance.updates') }}
                </label>
                <p class="text-sm text-gray-500 dark:text-gray-400">
                  {{ $t('renter.preferences.maintenance.updatesDesc') }}
                </p>
              </div>
              <input type="checkbox" class="toggle" checked>
            </div>
          </div>
        </div>

        <!-- Save Button -->
        <div class="flex justify-end">
          <button 
            class="px-4 py-2 bg-blue-600 text-white rounded-md hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-blue-500"
            @click="savePreferences"
          >
            {{ $t('common.actions.save') }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'

// Methods
const savePreferences = () => {
  // Implementation for saving preferences
  console.log('Saving preferences...')
}
</script>

<style scoped>
.toggle {
  @apply relative inline-flex h-6 w-11 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent bg-gray-200 transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-2;
}

.toggle:checked {
  @apply bg-blue-600;
}

.toggle::after {
  content: '';
  @apply pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out;
}

.toggle:checked::after {
  @apply translate-x-5;
}
</style>