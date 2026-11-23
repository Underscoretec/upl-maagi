<template>
  <div
    v-if="isVisible && progress"
    class="onboarding-welcome-banner bg-gradient-to-r from-blue-50 to-indigo-50 border border-blue-200 rounded-lg p-6 mb-6 shadow-sm"
    role="region"
    aria-label="Onboarding Progress"
  >
    <!-- Header Section -->
    <div class="flex items-start justify-between mb-4">
      <div class="flex-1">
        <h2 class="text-xl font-semibold text-gray-900 mb-1">
          {{ t('onboarding.welcome.title') }}
        </h2>
        <p class="text-sm text-gray-600">
          {{ t('onboarding.welcome.subtitle') }}
        </p>
      </div>
      <button
        v-if="!progress.completed"
        @click="handleDismiss"
        class="ml-4 text-gray-400 hover:text-gray-600 transition-colors"
        :aria-label="t('onboarding.actions.dismiss')"
        type="button"
      >
        <svg
          class="w-5 h-5"
          fill="none"
          stroke="currentColor"
          viewBox="0 0 24 24"
          xmlns="http://www.w3.org/2000/svg"
        >
          <path
            stroke-linecap="round"
            stroke-linejoin="round"
            stroke-width="2"
            d="M6 18L18 6M6 6l12 12"
          />
        </svg>
      </button>
    </div>

    <!-- Progress Bar -->
    <div class="mb-6">
      <div class="flex items-center justify-between mb-2">
        <span class="text-sm font-medium text-gray-700">
          {{ t('onboarding.progress.label') }}
        </span>
        <span class="text-sm font-semibold text-blue-600">
          {{ progress.completionPercentage }}%
        </span>
      </div>
      <div class="w-full bg-gray-200 rounded-full h-2.5 overflow-hidden">
        <div
          class="bg-gradient-to-r from-blue-500 to-indigo-600 h-2.5 rounded-full transition-all duration-500 ease-out"
          :style="{ width: `${progress.completionPercentage}%` }"
          role="progressbar"
          :aria-valuenow="progress.completionPercentage"
          aria-valuemin="0"
          aria-valuemax="100"
        />
      </div>
    </div>

    <!-- Milestones Checklist -->
    <div class="space-y-3 mb-6">
      <h3 class="text-sm font-semibold text-gray-700 mb-3">
        {{ t('onboarding.milestones.title') }}
      </h3>

      <!-- Team Invitation Milestone -->
      <div
        v-if="shouldShowMilestone('teamInvited')"
        class="flex items-center justify-between p-3 bg-white rounded-lg border border-gray-200 hover:border-blue-300 transition-colors"
      >
        <div class="flex items-center space-x-3">
          <div
            :class="[
              'flex items-center justify-center w-6 h-6 rounded-full',
              progress.milestones.teamInvited
                ? 'bg-green-100 text-green-600'
                : 'bg-gray-100 text-gray-400'
            ]"
          >
            <svg
              v-if="progress.milestones.teamInvited"
              class="w-4 h-4"
              fill="currentColor"
              viewBox="0 0 20 20"
            >
              <path
                fill-rule="evenodd"
                d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z"
                clip-rule="evenodd"
              />
            </svg>
            <span v-else class="text-xs font-semibold">1</span>
          </div>
          <div>
            <p class="text-sm font-medium text-gray-900">
              {{ t('onboarding.milestones.teamInvited.title') }}
            </p>
            <p class="text-xs text-gray-500">
              {{ t('onboarding.milestones.teamInvited.description') }}
            </p>
          </div>
        </div>
        <button
          v-if="!progress.milestones.teamInvited"
          @click="navigateToTeamInvitation"
          class="px-4 py-2 text-sm font-medium text-blue-600 hover:text-blue-700 hover:bg-blue-50 rounded-md transition-colors"
          type="button"
        >
          {{ t('onboarding.actions.goToTask') }}
        </button>
      </div>

      <!-- First Owner Milestone -->
      <div
        v-if="shouldShowMilestone('firstOwnerAdded')"
        class="flex items-center justify-between p-3 bg-white rounded-lg border border-gray-200 hover:border-blue-300 transition-colors"
      >
        <div class="flex items-center space-x-3">
          <div
            :class="[
              'flex items-center justify-center w-6 h-6 rounded-full',
              progress.milestones.firstOwnerAdded
                ? 'bg-green-100 text-green-600'
                : 'bg-gray-100 text-gray-400'
            ]"
          >
            <svg
              v-if="progress.milestones.firstOwnerAdded"
              class="w-4 h-4"
              fill="currentColor"
              viewBox="0 0 20 20"
            >
              <path
                fill-rule="evenodd"
                d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z"
                clip-rule="evenodd"
              />
            </svg>
            <span v-else class="text-xs font-semibold">2</span>
          </div>
          <div>
            <p class="text-sm font-medium text-gray-900">
              {{ t('onboarding.milestones.firstOwnerAdded.title') }}
            </p>
            <p class="text-xs text-gray-500">
              {{ t('onboarding.milestones.firstOwnerAdded.description') }}
            </p>
          </div>
        </div>
        <button
          v-if="!progress.milestones.firstOwnerAdded"
          @click="navigateToOwners"
          class="px-4 py-2 text-sm font-medium text-blue-600 hover:text-blue-700 hover:bg-blue-50 rounded-md transition-colors"
          type="button"
        >
          {{ t('onboarding.actions.goToTask') }}
        </button>
      </div>

      <!-- First Property Milestone -->
      <div
        v-if="shouldShowMilestone('firstPropertyAdded')"
        class="flex items-center justify-between p-3 bg-white rounded-lg border border-gray-200 hover:border-blue-300 transition-colors"
      >
        <div class="flex items-center space-x-3">
          <div
            :class="[
              'flex items-center justify-center w-6 h-6 rounded-full',
              progress.milestones.firstPropertyAdded
                ? 'bg-green-100 text-green-600'
                : 'bg-gray-100 text-gray-400'
            ]"
          >
            <svg
              v-if="progress.milestones.firstPropertyAdded"
              class="w-4 h-4"
              fill="currentColor"
              viewBox="0 0 20 20"
            >
              <path
                fill-rule="evenodd"
                d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z"
                clip-rule="evenodd"
              />
            </svg>
            <span v-else class="text-xs font-semibold">3</span>
          </div>
          <div>
            <p class="text-sm font-medium text-gray-900">
              {{ t('onboarding.milestones.firstPropertyAdded.title') }}
            </p>
            <p class="text-xs text-gray-500">
              {{ t('onboarding.milestones.firstPropertyAdded.description') }}
            </p>
          </div>
        </div>
        <button
          v-if="!progress.milestones.firstPropertyAdded"
          @click="navigateToProperties"
          class="px-4 py-2 text-sm font-medium text-blue-600 hover:text-blue-700 hover:bg-blue-50 rounded-md transition-colors"
          type="button"
        >
          {{ t('onboarding.actions.goToTask') }}
        </button>
      </div>

      <!-- First Lease Milestone -->
      <div
        v-if="shouldShowMilestone('firstLeaseCreated')"
        class="flex items-center justify-between p-3 bg-white rounded-lg border border-gray-200 hover:border-blue-300 transition-colors"
      >
        <div class="flex items-center space-x-3">
          <div
            :class="[
              'flex items-center justify-center w-6 h-6 rounded-full',
              progress.milestones.firstLeaseCreated
                ? 'bg-green-100 text-green-600'
                : 'bg-gray-100 text-gray-400'
            ]"
          >
            <svg
              v-if="progress.milestones.firstLeaseCreated"
              class="w-4 h-4"
              fill="currentColor"
              viewBox="0 0 20 20"
            >
              <path
                fill-rule="evenodd"
                d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z"
                clip-rule="evenodd"
              />
            </svg>
            <span v-else class="text-xs font-semibold">4</span>
          </div>
          <div>
            <p class="text-sm font-medium text-gray-900">
              {{ t('onboarding.milestones.firstLeaseCreated.title') }}
            </p>
            <p class="text-xs text-gray-500">
              {{ t('onboarding.milestones.firstLeaseCreated.description') }}
            </p>
          </div>
        </div>
        <button
          v-if="!progress.milestones.firstLeaseCreated"
          @click="navigateToLeases"
          class="px-4 py-2 text-sm font-medium text-blue-600 hover:text-blue-700 hover:bg-blue-50 rounded-md transition-colors"
          type="button"
        >
          {{ t('onboarding.actions.goToTask') }}
        </button>
      </div>

      <!-- Subscription Setup Milestone (for solo/small teams) -->
      <div
        v-if="shouldShowMilestone('subscriptionSetup')"
        class="flex items-center justify-between p-3 bg-white rounded-lg border border-gray-200 hover:border-blue-300 transition-colors"
      >
        <div class="flex items-center space-x-3">
          <div
            :class="[
              'flex items-center justify-center w-6 h-6 rounded-full',
              progress.milestones.subscriptionSetup
                ? 'bg-green-100 text-green-600'
                : 'bg-gray-100 text-gray-400'
            ]"
          >
            <svg
              v-if="progress.milestones.subscriptionSetup"
              class="w-4 h-4"
              fill="currentColor"
              viewBox="0 0 20 20"
            >
              <path
                fill-rule="evenodd"
                d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z"
                clip-rule="evenodd"
              />
            </svg>
            <span v-else class="text-xs font-semibold">5</span>
          </div>
          <div>
            <p class="text-sm font-medium text-gray-900">
              {{ t('onboarding.milestones.subscriptionSetup.title') }}
            </p>
            <p class="text-xs text-gray-500">
              {{ t('onboarding.milestones.subscriptionSetup.description') }}
            </p>
          </div>
        </div>
        <button
          v-if="!progress.milestones.subscriptionSetup"
          @click="navigateToSubscription"
          class="px-4 py-2 text-sm font-medium text-blue-600 hover:text-blue-700 hover:bg-blue-50 rounded-md transition-colors"
          type="button"
        >
          {{ t('onboarding.actions.goToTask') }}
        </button>
      </div>
    </div>

    <!-- Completion Message -->
    <div
      v-if="progress.completed"
      class="flex items-center p-4 bg-green-50 border border-green-200 rounded-lg"
    >
      <svg
        class="w-6 h-6 text-green-500 mr-3"
        fill="currentColor"
        viewBox="0 0 20 20"
      >
        <path
          fill-rule="evenodd"
          d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z"
          clip-rule="evenodd"
        />
      </svg>
      <div class="flex-1">
        <p class="text-sm font-semibold text-green-800">
          {{ t('onboarding.completion.title') }}
        </p>
        <p class="text-xs text-green-700">
          {{ t('onboarding.completion.message') }}
        </p>
      </div>
    </div>

    <!-- Next Recommended Step -->
    <div
      v-else-if="progress.nextRecommendedStep && progress.nextRecommendedStep !== 'complete'"
      class="mt-4 p-4 bg-blue-50 border border-blue-200 rounded-lg"
    >
      <p class="text-sm text-blue-900">
        <span class="font-semibold">{{ t('onboarding.nextStep.label') }}:</span>
        {{ t(`onboarding.steps.${progress.nextRecommendedStep}`) }}
      </p>
    </div>

    <!-- Team Invitation Modal -->
    <TeamInvitationModal
      :is-open="showTeamInvitationModal"
      @close="closeTeamInvitationModal"
      @success="handleTeamInvitationSuccess"
      @open-bulk-import="openBulkImportModal"
      @refresh-progress="handleRefreshProgress"
    />

    <!-- TODO: Add BulkImportModal component when ready -->
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRouter } from 'vue-router'
import { useRoleAwareI18n } from '@/composables/useRoleAwareI18n'
import { onboardingProgressService } from '@/services/onboardingProgress.service'
import type { UserOnboardingProgress, OnboardingMilestones } from '@/types/onboarding'
import TeamInvitationModal from '@/components/team/TeamInvitationModal.vue'

// Composables
const { t } = useRoleAwareI18n()
const router = useRouter()

// State
const progress = ref<UserOnboardingProgress | null>(null)
const isVisible = ref(false)
const isLoading = ref(true)
const error = ref<string | null>(null)
const showTeamInvitationModal = ref(false)
const showBulkImportModal = ref(false)

// Computed
const shouldShowMilestone = computed(() => {
  return (milestone: keyof OnboardingMilestones) => {
    if (!progress.value) return false

    // Always show incomplete milestones
    if (!progress.value.milestones[milestone]) return true

    // For solo users, hide team invitation milestone if not started
    if (milestone === 'teamInvited' && progress.value.teamSize === 'solo') {
      return progress.value.milestones.teamInvited === true
    }

    // Show completed milestones
    return true
  }
})

// Methods
const loadOnboardingProgress = async () => {
  try {
    isLoading.value = true
    error.value = null

    const shouldShow = await onboardingProgressService.shouldShowOnboarding()
    if (!shouldShow) {
      isVisible.value = false
      return
    }

    progress.value = await onboardingProgressService.getOnboardingProgress()
    isVisible.value = !progress.value.dismissed && !progress.value.completed
  } catch (err: any) {
    if (err.message === 'ONBOARDING_NOT_INITIALIZED') {
      isVisible.value = false
      return
    }

    console.error('Failed to load onboarding progress:', err)
    error.value = err.message
    isVisible.value = false
  } finally {
    isLoading.value = false
  }
}

const handleDismiss = async () => {
  if (!progress.value) return

  try {
    await onboardingProgressService.dismissOnboarding()
    isVisible.value = false
  } catch (err: any) {
    console.error('Failed to dismiss onboarding:', err)
    error.value = err.message
  }
}

// Navigation and modal methods
const navigateToTeamInvitation = () => {
  showTeamInvitationModal.value = true
}

const closeTeamInvitationModal = () => {
  showTeamInvitationModal.value = false
}

const handleTeamInvitationSuccess = async () => {
  // Refresh onboarding progress
  await loadOnboardingProgress()
}

const handleRefreshProgress = async () => {
  // Refresh onboarding progress after user chooses to go to dashboard
  await loadOnboardingProgress()
}

const openBulkImportModal = () => {
  showBulkImportModal.value = true
}

const navigateToOwners = () => {
  router.push({ name: 'owners-list' })
}

const navigateToProperties = () => {
  router.push({ name: 'properties-list' })
}

const navigateToLeases = () => {
  router.push({ name: 'dashboard' })
}

const navigateToSubscription = () => {
  router.push({ name: 'settings' })
}

// Lifecycle
onMounted(() => {
  loadOnboardingProgress()
})

// Expose methods for parent components
defineExpose({
  refresh: loadOnboardingProgress
})
</script>

<style scoped>
.onboarding-welcome-banner {
  animation: slideIn 0.3s ease-out;
}

@keyframes slideIn {
  from {
    opacity: 0;
    transform: translateY(-10px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

/* Dark mode support */
@media (prefers-color-scheme: dark) {
  .onboarding-welcome-banner {
    background: linear-gradient(to right, rgb(239 246 255), rgb(238 242 255));
    border-color: rgb(191 219 254);
    color: #1f2937;
  }

  .bg-white {
    background-color: #ffffff;
  }

  .text-gray-900 {
    color: #111827;
  }

  .text-gray-700 {
    color: #374151;
  }

  .text-gray-600 {
    color: #4b5563;
  }

  .text-gray-500 {
    color: #6b7280;
  }

  .border-gray-200 {
    border-color: #e5e7eb;
  }

  .hover\:border-blue-300:hover {
    border-color: #93c5fd;
  }
}

/* Reduced motion support */
@media (prefers-reduced-motion: reduce) {
  .onboarding-welcome-banner {
    animation: none;
  }

  .transition-all,
  .transition-colors {
    transition: none;
  }
}

/* Print styles */
@media print {
  .onboarding-welcome-banner {
    display: none;
  }
}

/* High contrast mode support */
@media (prefers-contrast: high) {
  .onboarding-welcome-banner {
    border-width: 2px;
  }

  button {
    border: 2px solid currentColor;
  }
}
</style>
