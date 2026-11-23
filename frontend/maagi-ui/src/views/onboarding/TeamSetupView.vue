<template>
  <div class="team-setup-view min-h-screen bg-gray-50 py-8 px-4 sm:px-6 lg:px-8">
    <div class="max-w-6xl mx-auto">
      <!-- Header -->
      <div class="mb-8 text-center">
        <h1 class="text-3xl font-bold text-gray-900">
          {{ $t('team.invitations.title') }}
        </h1>
        <p class="mt-2 text-gray-600">
          {{ $t('team.invitations.subtitle') }}
        </p>
      </div>

      <!-- Main Content -->
      <div class="grid md:grid-cols-2 gap-8">
        <!-- Left Column: Invitation Form -->
        <div class="bg-white rounded-xl shadow-lg p-6">
          <InvitationForm @success="handleInvitationSuccess" />
        </div>

        <!-- Right Column: Invitation List -->
        <div class="bg-white rounded-xl shadow-lg p-6">
          <InvitationList />
        </div>
      </div>

      <!-- Navigation Buttons -->
      <div class="mt-8 flex justify-between">
        <button
          @click="handleSkip"
          class="px-6 py-3 border border-gray-300 text-gray-700 font-medium rounded-lg hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 transition-colors"
        >
          {{ $t('team.invitations.skipForNow') }}
        </button>

        <button
          @click="handleContinue"
          class="px-6 py-3 bg-blue-600 hover:bg-blue-700 text-white font-medium rounded-lg focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 transition-colors"
        >
          {{ $t('team.invitations.continueToNext') }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useRouter } from 'vue-router'
import InvitationForm from '@/components/team/InvitationForm.vue'
import InvitationList from '@/components/team/InvitationList.vue'

const router = useRouter()

const handleInvitationSuccess = () => {
  // Invitation sent successfully
  // List will auto-refresh via composable
}

const handleSkip = () => {
  // Skip team invitations and proceed to next step
  router.push({ name: 'import' })
}

const handleContinue = () => {
  // Continue to next onboarding step (import)
  router.push({ name: 'import' })
}
</script>

<style scoped>
.team-setup-view {
  min-height: 100vh;
}
</style>
