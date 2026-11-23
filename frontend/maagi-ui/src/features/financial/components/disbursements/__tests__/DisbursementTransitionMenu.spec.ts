/**
 * DisbursementTransitionMenu.spec.ts
 *
 * Covers:
 *  - Each action button only shown for the appropriate source status
 *  - Action click fires store.transition with the right payload
 */

import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import DisbursementTransitionMenu from '../DisbursementTransitionMenu.vue'
import type { Disbursement } from '@/stores/disbursements'

// ─── Mocks ────────────────────────────────────────────────────────────────────

const mockTransition = vi.fn().mockResolvedValue(null)

vi.mock('@/stores/disbursements', () => ({
  useDisbursementsStore: () => ({
    transition: mockTransition,
    items: [],
    loading: false,
    error: null,
  }),
}))

// ─── Helpers ──────────────────────────────────────────────────────────────────

function makeDisbursement(status: Disbursement['status']): Disbursement {
  return {
    id: 'test-id',
    tenantId: 't1',
    payeeType: 'owner',
    payeeId: 'o1',
    payeeSnapshot: {},
    amount: { amount: 50000, currency: 'XOF' },
    method: 'bank_transfer',
    destinationId: null,
    destinationSnapshot: null,
    referencePeriodStart: null,
    referencePeriodEnd: null,
    linkedArtefactType: null,
    linkedArtefactId: null,
    status,
    notes: '',
    pendingSignatureAt: null,
    depositedAt: null,
    depositDocumentId: null,
    confirmedAt: null,
    confirmationDocumentId: null,
    validatedAt: null,
    validatedBy: null,
    cancelledAt: null,
    cancelReason: null,
    failedAt: null,
    failureReason: null,
    createdAt: new Date().toISOString(),
    updatedAt: new Date().toISOString(),
  }
}

function mountMenu(status: Disbursement['status']) {
  return mount(DisbursementTransitionMenu, {
    props: { disbursement: makeDisbursement(status) },
    global: {
      plugins: [createPinia()],
      stubs: {
        Teleport: true,
        Transition: { template: '<div><slot /></div>' },
      },
    },
  })
}

async function openMenu(wrapper: ReturnType<typeof mountMenu>) {
  const trigger = wrapper.find('button')
  await trigger.trigger('click')
  return wrapper
}

// ─── Tests ────────────────────────────────────────────────────────────────────

describe('DisbursementTransitionMenu', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    mockTransition.mockReset()
  })

  describe('Status: draft', () => {
    it('shows request-signature action', async () => {
      const wrapper = await openMenu(mountMenu('draft'))
      expect(wrapper.find(`[data-testid="action-request-signature-test-id"]`).exists()).toBe(true)
    })

    it('does NOT show confirm action', async () => {
      const wrapper = await openMenu(mountMenu('draft'))
      expect(wrapper.find(`[data-testid="action-confirm-test-id"]`).exists()).toBe(false)
    })

    it('does NOT show validate action', async () => {
      const wrapper = await openMenu(mountMenu('draft'))
      expect(wrapper.find(`[data-testid="action-validate-test-id"]`).exists()).toBe(false)
    })

    it('shows cancel action', async () => {
      const wrapper = await openMenu(mountMenu('draft'))
      expect(wrapper.find(`[data-testid="action-cancel-test-id"]`).exists()).toBe(true)
    })

    it('clicking request-signature calls store.transition with request_signature', async () => {
      const wrapper = await openMenu(mountMenu('draft'))
      await wrapper.find(`[data-testid="action-request-signature-test-id"]`).trigger('click')
      expect(mockTransition).toHaveBeenCalledWith('test-id', 'request_signature', undefined)
    })
  })

  describe('Status: pending_signature', () => {
    it('shows mark-deposited action', async () => {
      const wrapper = await openMenu(mountMenu('pending_signature'))
      expect(wrapper.find(`[data-testid="action-mark-deposited-test-id"]`).exists()).toBe(true)
    })

    it('does NOT show request-signature action', async () => {
      const wrapper = await openMenu(mountMenu('pending_signature'))
      expect(wrapper.find(`[data-testid="action-request-signature-test-id"]`).exists()).toBe(false)
    })

    it('clicking mark-deposited opens dialog (no immediate store call)', async () => {
      const wrapper = await openMenu(mountMenu('pending_signature'))
      await wrapper.find(`[data-testid="action-mark-deposited-test-id"]`).trigger('click')
      // Dialog should open, not immediate store call
      expect(mockTransition).not.toHaveBeenCalled()
    })
  })

  describe('Status: deposited', () => {
    it('shows confirm action', async () => {
      const wrapper = await openMenu(mountMenu('deposited'))
      expect(wrapper.find(`[data-testid="action-confirm-test-id"]`).exists()).toBe(true)
    })

    it('does NOT show mark-deposited action', async () => {
      const wrapper = await openMenu(mountMenu('deposited'))
      expect(wrapper.find(`[data-testid="action-mark-deposited-test-id"]`).exists()).toBe(false)
    })
  })

  describe('Status: confirmed', () => {
    it('shows validate action', async () => {
      const wrapper = await openMenu(mountMenu('confirmed'))
      expect(wrapper.find(`[data-testid="action-validate-test-id"]`).exists()).toBe(true)
    })

    it('clicking validate calls store.transition with validate', async () => {
      const wrapper = await openMenu(mountMenu('confirmed'))
      await wrapper.find(`[data-testid="action-validate-test-id"]`).trigger('click')
      expect(mockTransition).toHaveBeenCalledWith('test-id', 'validate', undefined)
    })
  })

  describe('Status: validated', () => {
    it('does NOT show any transition action (final state)', async () => {
      const wrapper = await openMenu(mountMenu('validated'))
      expect(wrapper.find(`[data-testid="action-request-signature-test-id"]`).exists()).toBe(false)
      expect(wrapper.find(`[data-testid="action-mark-deposited-test-id"]`).exists()).toBe(false)
      expect(wrapper.find(`[data-testid="action-confirm-test-id"]`).exists()).toBe(false)
      expect(wrapper.find(`[data-testid="action-validate-test-id"]`).exists()).toBe(false)
      // Cancel and Fail should also be hidden (post-validated)
      expect(wrapper.find(`[data-testid="action-cancel-test-id"]`).exists()).toBe(false)
      expect(wrapper.find(`[data-testid="action-fail-test-id"]`).exists()).toBe(false)
    })
  })

  describe('Cancel and Fail actions', () => {
    const preValidatedStatuses: Disbursement['status'][] = ['draft', 'pending_signature', 'deposited', 'confirmed']

    for (const status of preValidatedStatuses) {
      it(`shows cancel action for status "${status}"`, async () => {
        const wrapper = await openMenu(mountMenu(status))
        expect(wrapper.find(`[data-testid="action-cancel-test-id"]`).exists()).toBe(true)
      })

      it(`shows fail action for status "${status}"`, async () => {
        const wrapper = await openMenu(mountMenu(status))
        expect(wrapper.find(`[data-testid="action-fail-test-id"]`).exists()).toBe(true)
      })
    }
  })
})
