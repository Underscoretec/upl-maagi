/**
 * Tour highlight definitions for Driver.js
 *
 * Each FAB step maps to a single-element highlight on its target page.
 * Page tours define multi-step walkthroughs for key pages (dashboard, etc.).
 */

import type { Side } from 'driver.js'

// ─── Single-step highlights (FAB → page element) ────────────────────────────

export interface StepHighlight {
  /** Matches TOUR_STEPS id in onboardingTour store */
  stepId: string
  /** CSS selector for the target element on the page */
  selector: string
  /** i18n key for the popover title */
  titleKey: string
  /** i18n key for the popover description */
  descriptionKey: string
  /** Preferred popover position */
  side: Side
}

export const STEP_HIGHLIGHTS: StepHighlight[] = [
  {
    stepId: 'invite-team',
    selector: '[data-tour="invite-team"]',
    titleKey: 'onboardingTour.highlights.inviteTeam.title',
    descriptionKey: 'onboardingTour.highlights.inviteTeam.description',
    side: 'bottom',
  },
  {
    stepId: 'create-owner',
    selector: '[data-tour="create-owner"]',
    titleKey: 'onboardingTour.highlights.createOwner.title',
    descriptionKey: 'onboardingTour.highlights.createOwner.description',
    side: 'bottom',
  },
  {
    stepId: 'create-property',
    selector: '[data-tour="create-property"]',
    titleKey: 'onboardingTour.highlights.createProperty.title',
    descriptionKey: 'onboardingTour.highlights.createProperty.description',
    side: 'bottom',
  },
  {
    stepId: 'create-lease',
    selector: '[data-tour="create-lease"]',
    titleKey: 'onboardingTour.highlights.createLease.title',
    descriptionKey: 'onboardingTour.highlights.createLease.description',
    side: 'bottom',
  },
  {
    stepId: 'add-renter',
    selector: '[data-tour="add-renter"]',
    titleKey: 'onboardingTour.highlights.addRenter.title',
    descriptionKey: 'onboardingTour.highlights.addRenter.description',
    side: 'bottom',
  },
  {
    stepId: 'generate-invoice',
    selector: '[data-tour="generate-invoice"]',
    titleKey: 'onboardingTour.highlights.generateInvoice.title',
    descriptionKey: 'onboardingTour.highlights.generateInvoice.description',
    side: 'bottom',
  },
]

// ─── Multi-step page tours ───────────────────────────────────────────────────

export interface PageTourStep {
  selector: string
  titleKey: string
  descriptionKey: string
  side: Side
}

export interface PageTour {
  /** Route name */
  page: string
  steps: PageTourStep[]
}

export const PAGE_TOURS: PageTour[] = [
  {
    page: 'home',
    steps: [
      {
        selector: '[data-tour="kpi-properties"]',
        titleKey: 'onboardingTour.pageTour.home.kpi.title',
        descriptionKey: 'onboardingTour.pageTour.home.kpi.description',
        side: 'bottom',
      },
      {
        selector: '[data-tour="revenue-chart"]',
        titleKey: 'onboardingTour.pageTour.home.revenue.title',
        descriptionKey: 'onboardingTour.pageTour.home.revenue.description',
        side: 'top',
      },
      {
        selector: '[data-tour="quick-actions"]',
        titleKey: 'onboardingTour.pageTour.home.quickActions.title',
        descriptionKey: 'onboardingTour.pageTour.home.quickActions.description',
        side: 'left',
      },
    ],
  },
]

// ─── Helpers ─────────────────────────────────────────────────────────────────

export function getStepHighlight(stepId: string): StepHighlight | undefined {
  return STEP_HIGHLIGHTS.find((h) => h.stepId === stepId)
}

export function getPageTour(routeName: string): PageTour | undefined {
  return PAGE_TOURS.find((t) => t.page === routeName)
}
