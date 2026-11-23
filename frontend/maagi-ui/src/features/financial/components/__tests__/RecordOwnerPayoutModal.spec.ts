/**
 * RecordOwnerPayoutModal — compat-wrapper unit tests (Phase 2 Wave 3, task 2.11)
 *
 * These tests validate the thin-facade contract:
 *   1. The wrapper renders <RecordDisbursementModal> with prefill payeeType=owner.
 *   2. The wrapper forwards update:modelValue → false as "close".
 *   3. The wrapper re-emits "recorded" (no payload) when the inner modal emits "created".
 *
 * The inner RecordDisbursementModal is fully mocked — we don't re-test its
 * 5-step logic here (that lives in RecordDisbursementModal.spec.ts).
 */

import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'

// ---------------------------------------------------------------------------
// Mock RecordDisbursementModal so we control its interface precisely.
// The stub exposes a "triggerClose" and "triggerCreated" helper on its
// exposed interface so tests can simulate inner-modal events without
// needing to render the full 5-step form.
// ---------------------------------------------------------------------------

const mockUpdateModelValue = vi.fn()
const mockCreatedEmit = vi.fn()

vi.mock(
  '@/features/financial/components/disbursements/RecordDisbursementModal.vue',
  () => ({
    default: {
      name: 'RecordDisbursementModal',
      props: {
        modelValue: { type: Boolean, required: true },
        prefill: { type: Object, default: undefined },
      },
      emits: ['update:modelValue', 'created'],
      setup(props: { modelValue: boolean; prefill?: unknown }, { emit }: { emit: (event: string, ...args: unknown[]) => void }) {
        mockUpdateModelValue.mockImplementation((val: boolean) => emit('update:modelValue', val))
        mockCreatedEmit.mockImplementation((disbursement: unknown) => emit('created', disbursement))
      },
      template: `<div data-testid="inner-modal" :data-open="modelValue" :data-prefill="JSON.stringify(prefill)" />`,
    },
  }),
)

// ---------------------------------------------------------------------------
// Import wrapper after mocks
// ---------------------------------------------------------------------------

import RecordOwnerPayoutModal from '../RecordOwnerPayoutModal.vue'

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

function mountWrapper() {
  return mount(RecordOwnerPayoutModal, {
    global: { plugins: [createPinia()] },
    attachTo: document.body,
  })
}

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------

describe('RecordOwnerPayoutModal (compat wrapper)', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    mockUpdateModelValue.mockReset()
    mockCreatedEmit.mockReset()
  })

  it('renders the inner RecordDisbursementModal', () => {
    const wrapper = mountWrapper()
    expect(wrapper.find('[data-testid="inner-modal"]').exists()).toBe(true)
  })

  it('passes modelValue=true on mount (inner modal is open immediately)', () => {
    const wrapper = mountWrapper()
    const inner = wrapper.find('[data-testid="inner-modal"]')
    expect(inner.attributes('data-open')).toBe('true')
  })

  it('prefills payeeType="owner"', () => {
    const wrapper = mountWrapper()
    const inner = wrapper.find('[data-testid="inner-modal"]')
    const prefill = JSON.parse(inner.attributes('data-prefill') ?? '{}')
    expect(prefill.payeeType).toBe('owner')
  })

  it('does NOT pre-fill payeeId (owner is selected inside the inner modal)', () => {
    const wrapper = mountWrapper()
    const inner = wrapper.find('[data-testid="inner-modal"]')
    const prefill = JSON.parse(inner.attributes('data-prefill') ?? '{}')
    expect(prefill.payeeId).toBeUndefined()
  })

  it('emits "close" when the inner modal emits update:modelValue=false', async () => {
    const wrapper = mountWrapper()
    await flushPromises()

    // Simulate the inner modal requesting close
    const innerModal = wrapper.findComponent({ name: 'RecordDisbursementModal' })
    await innerModal.vm.$emit('update:modelValue', false)
    await flushPromises()

    expect(wrapper.emitted('close')).toBeTruthy()
    expect(wrapper.emitted('close')!.length).toBe(1)
  })

  it('does NOT emit "close" when the inner modal emits update:modelValue=true', async () => {
    const wrapper = mountWrapper()
    await flushPromises()

    const innerModal = wrapper.findComponent({ name: 'RecordDisbursementModal' })
    // Re-open signal (edge case — shouldn't happen in practice)
    await innerModal.vm.$emit('update:modelValue', true)
    await flushPromises()

    expect(wrapper.emitted('close')).toBeFalsy()
  })

  it('emits "recorded" (no payload) when the inner modal emits "created"', async () => {
    const wrapper = mountWrapper()
    await flushPromises()

    const mockDisbursement = {
      id: 'disb-001',
      payeeType: 'owner',
      payeeId: 'owner-abc',
      amount: 100000,
      currency: 'XOF',
      method: 'bank_transfer',
      status: 'draft',
    }

    const innerModal = wrapper.findComponent({ name: 'RecordDisbursementModal' })
    await innerModal.vm.$emit('created', mockDisbursement)
    await flushPromises()

    expect(wrapper.emitted('recorded')).toBeTruthy()
    expect(wrapper.emitted('recorded')!.length).toBe(1)
    // Backward-compat: "recorded" carries no payload (callers only refresh their list)
    expect(wrapper.emitted('recorded')![0]).toEqual([])
  })

  it('does not emit "recorded" unless "created" fires', async () => {
    const wrapper = mountWrapper()
    await flushPromises()
    expect(wrapper.emitted('recorded')).toBeFalsy()
  })
})
