/**
 * Composable wrapping Driver.js for MAAGI's interactive tour system.
 *
 * Two modes:
 *  1. `highlightStep(stepId)` — single-element spotlight triggered from the FAB panel
 *  2. `startPageTour(routeName)` — multi-step walkthrough of a page
 */

import { driver, type Driver } from 'driver.js'
import 'driver.js/dist/driver.css'
import '@/assets/tour.css'
import { useTranslation } from 'i18next-vue'
import { getStepHighlight, getPageTour, type PageTourStep } from '@/data/tourDefinitions'

let activeDriver: Driver | null = null

function destroyActive() {
  if (activeDriver) {
    activeDriver.destroy()
    activeDriver = null
  }
}

/**
 * Wait for an element to appear in the DOM (max ~3 seconds).
 * Needed because the target page may still be rendering after a route change.
 */
function waitForSelector(selector: string, timeout = 3000): Promise<Element | null> {
  return new Promise((resolve) => {
    const el = document.querySelector(selector)
    if (el) return resolve(el)

    const interval = 100
    let elapsed = 0
    const timer = setInterval(() => {
      elapsed += interval
      const found = document.querySelector(selector)
      if (found || elapsed >= timeout) {
        clearInterval(timer)
        resolve(found)
      }
    }, interval)
  })
}

export function useTourDriver() {
  const { t } = useTranslation()

  /**
   * Highlight a single element for an onboarding FAB step.
   * Called after navigating to the target page.
   */
  async function highlightStep(stepId: string): Promise<void> {
    destroyActive()

    const highlight = getStepHighlight(stepId)
    if (!highlight) return

    const el = await waitForSelector(highlight.selector)
    if (!el) return // element not on the page — fail silently

    activeDriver = driver({
      showProgress: false,
      showButtons: ['close'],
      overlayColor: 'rgba(0, 0, 0, 0.55)',
      stagePadding: 12,
      stageRadius: 12,
      popoverOffset: 14,
      animate: true,
      steps: [
        {
          element: highlight.selector,
          popover: {
            title: t(highlight.titleKey, ''),
            description: t(highlight.descriptionKey, ''),
            side: highlight.side,
            align: 'center',
          },
        },
      ],
    })

    activeDriver.drive()
  }

  /**
   * Start a multi-step tour for the current page.
   * Reads steps from PAGE_TOURS in tourDefinitions.ts.
   */
  async function startPageTour(routeName: string): Promise<void> {
    destroyActive()

    const pageTour = getPageTour(routeName)
    if (!pageTour || pageTour.steps.length === 0) return

    // Wait for the first element to appear so the tour doesn't start on an empty page
    const firstStep = pageTour.steps[0] as PageTourStep
    const el = await waitForSelector(firstStep.selector)
    if (!el) return

    activeDriver = driver({
      showProgress: true,
      showButtons: ['next', 'previous', 'close'],
      overlayColor: 'rgba(0, 0, 0, 0.55)',
      stagePadding: 12,
      stageRadius: 12,
      popoverOffset: 14,
      animate: true,
      nextBtnText: t('onboardingTour.tourNav.next', 'Next'),
      prevBtnText: t('onboardingTour.tourNav.prev', 'Back'),
      doneBtnText: t('onboardingTour.tourNav.done', 'Got it'),
      progressText: `{{current}} ${t('onboardingTour.tourNav.of', 'of')} {{total}}`,
      steps: pageTour.steps.map((step) => ({
        element: step.selector,
        popover: {
          title: t(step.titleKey, ''),
          description: t(step.descriptionKey, ''),
          side: step.side,
          align: 'center' as const,
        },
      })),
    })

    activeDriver.drive()
  }

  /**
   * Destroy any active tour overlay.
   */
  function destroy(): void {
    destroyActive()
  }

  return {
    highlightStep,
    startPageTour,
    destroy,
  }
}
