import { computed, watch, nextTick } from 'vue'
import { useRouter } from 'vue-router'
import { useOnboardingTourStore, TOUR_STEPS } from '@/stores/onboardingTour'
import { useAuthStore } from '@/stores/auth'
import { useRolePermissions, CANONICAL_ROLES } from '@/composables/useRolePermissions'
import { useTourDriver } from '@/composables/useTourDriver'

export function useOnboardingTour() {
  const store = useOnboardingTourStore()
  const authStore = useAuthStore()
  const router = useRouter()
  const { hasRole } = useRolePermissions()
  const { highlightStep, startPageTour, destroy: destroyTour } = useTourDriver()

  const isAgencySetupRole = computed(() => {
    return hasRole([
      CANONICAL_ROLES.AGENCY_ADMIN,
      CANONICAL_ROLES.AGENCY_OWNER,
      CANONICAL_ROLES.AGENCY_MANAGER,
    ])
  })

  const isVisible = computed(() => isAgencySetupRole.value && store.isVisible)

  // Auto-initialize when auth is ready
  if (authStore.user?.tenantId) {
    store.initialize(authStore.user.tenantId)
  } else {
    const unwatch = watch(
      () => authStore.user?.tenantId,
      (tid) => {
        if (tid) {
          store.initialize(tid)
          unwatch()
        }
      },
    )
  }

  /**
   * Navigate to a step's target page and then highlight the relevant element.
   */
  async function navigateToStep(stepId: string) {
    const step = TOUR_STEPS.find((s) => s.id === stepId)
    if (!step) return

    // Destroy any active tour before navigating
    destroyTour()

    await router.push({ name: step.routeName })

    // Wait for the target page to render, then highlight the element
    await nextTick()
    // Small delay to let the page finish mounting (lazy components, data fetching, etc.)
    setTimeout(() => {
      highlightStep(stepId)
    }, 600)
  }

  /**
   * Start a multi-step page tour for the current route.
   */
  function tourCurrentPage(routeName: string) {
    destroyTour()
    startPageTour(routeName)
  }

  return {
    store,
    isVisible,
    navigateToStep,
    tourCurrentPage,
    destroyTour,
    steps: TOUR_STEPS,
  }
}
