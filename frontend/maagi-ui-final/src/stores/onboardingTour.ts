import { defineStore } from 'pinia'
import { ref, computed } from 'vue'

export interface TourStep {
  id: string
  titleKey: string
  descriptionKey: string
  routeName: string
  icon: string
}

export const TOUR_STEPS: TourStep[] = [
  {
    id: 'invite-team',
    titleKey: 'onboardingTour.steps.inviteTeam.title',
    descriptionKey: 'onboardingTour.steps.inviteTeam.description',
    routeName: 'agency-operations',
    icon: 'UserPlus',
  },
  {
    id: 'create-owner',
    titleKey: 'onboardingTour.steps.createOwner.title',
    descriptionKey: 'onboardingTour.steps.createOwner.description',
    routeName: 'owner-onboard',
    icon: 'UserCheck',
  },
  {
    id: 'create-property',
    titleKey: 'onboardingTour.steps.createProperty.title',
    descriptionKey: 'onboardingTour.steps.createProperty.description',
    routeName: 'create-property',
    icon: 'Home',
  },
  {
    id: 'create-lease',
    titleKey: 'onboardingTour.steps.createLease.title',
    descriptionKey: 'onboardingTour.steps.createLease.description',
    routeName: 'lease-create',
    icon: 'FileSignature',
  },
  {
    id: 'add-renter',
    titleKey: 'onboardingTour.steps.addRenter.title',
    descriptionKey: 'onboardingTour.steps.addRenter.description',
    routeName: 'renter-onboard',
    icon: 'Users',
  },
  {
    id: 'generate-invoice',
    titleKey: 'onboardingTour.steps.generateInvoice.title',
    descriptionKey: 'onboardingTour.steps.generateInvoice.description',
    routeName: 'generate-invoice',
    icon: 'Receipt',
  },
]

function storageKey(tenantId: string) {
  return `onboarding_tour_${tenantId}`
}

export const useOnboardingTourStore = defineStore('onboardingTour', () => {
  const completedStepIds = ref<string[]>([])
  const isDismissed = ref(false)
  const isPanelOpen = ref(false)
  const tenantId = ref<string | null>(null)

  function persist() {
    if (!tenantId.value) return
    localStorage.setItem(
      storageKey(tenantId.value),
      JSON.stringify({
        completedSteps: completedStepIds.value,
        dismissed: isDismissed.value,
      }),
    )
  }

  function initialize(tid: string) {
    tenantId.value = tid
    try {
      const raw = localStorage.getItem(storageKey(tid))
      if (raw) {
        const data = JSON.parse(raw)
        completedStepIds.value = Array.isArray(data.completedSteps) ? data.completedSteps : []
        isDismissed.value = !!data.dismissed
      }
    } catch {
      // corrupted data — start fresh
      completedStepIds.value = []
      isDismissed.value = false
    }

    // Auto-open the panel when user lands on the dashboard right after completing onboarding
    const autoOpenKey = `onboarding_tour_autoopen_${tid}`
    if (localStorage.getItem(autoOpenKey) === 'true') {
      isPanelOpen.value = true
      localStorage.removeItem(autoOpenKey)
    }
  }

  function markStepComplete(stepId: string) {
    if (!completedStepIds.value.includes(stepId)) {
      completedStepIds.value.push(stepId)
      persist()
    }
  }

  function dismiss() {
    isDismissed.value = true
    isPanelOpen.value = false
    persist()
  }

  function togglePanel() {
    isPanelOpen.value = !isPanelOpen.value
  }

  function reset() {
    completedStepIds.value = []
    isDismissed.value = false
    isPanelOpen.value = false
    persist()
  }

  const progress = computed(() => ({
    completed: completedStepIds.value.length,
    total: TOUR_STEPS.length,
  }))

  const isAllComplete = computed(() => completedStepIds.value.length >= TOUR_STEPS.length)

  const currentStep = computed(() => {
    return TOUR_STEPS.find((s) => !completedStepIds.value.includes(s.id)) ?? null
  })

  const isVisible = computed(() => !isDismissed.value && !isAllComplete.value)

  return {
    completedStepIds,
    isDismissed,
    isPanelOpen,
    initialize,
    markStepComplete,
    dismiss,
    togglePanel,
    reset,
    progress,
    isAllComplete,
    currentStep,
    isVisible,
  }
})
