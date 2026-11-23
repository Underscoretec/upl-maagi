<template>
  <RecordDisbursementModal
    v-model="open"
    :prefill="prefill"
    @created="onCreated"
  />
</template>

<script setup lang="ts">
/**
 * RecordOwnerPayoutModal — backwards-compat wrapper (Phase 2 Wave 3, task 2.11)
 *
 * Thin facade over RecordDisbursementModal with payee_type pre-filled to
 * "owner". Preserves the original prop/emit contract so all existing call
 * sites continue to work unchanged:
 *
 *   <RecordOwnerPayoutModal
 *     v-if="showOwnerPayoutModal"
 *     @close="showOwnerPayoutModal = false"
 *     @recorded="onRecorded"
 *   />
 *
 * Forwards:
 *   - "close"    → emitted when the inner modal closes (update:modelValue → false)
 *   - "recorded" → emitted (no payload) when the inner modal emits "created"
 */
import { ref, watch } from 'vue'
import RecordDisbursementModal from '@/features/financial/components/disbursements/RecordDisbursementModal.vue'
import type { DisbursementPayeeType } from '@/services/disbursementApi'
import type { Disbursement } from '@/stores/disbursements'

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'recorded'): void
}>()

/**
 * The inner modal is opened immediately on mount (matching the old behaviour
 * where the component was rendered with v-if and always visible).
 */
const open = ref(true)

const prefill: { payeeType: DisbursementPayeeType } = {
  payeeType: 'owner',
}

/**
 * When the inner modal closes (user clicked × or backdrop), forward "close"
 * so the parent can unmount this wrapper via v-if.
 */
watch(open, (isOpen) => {
  if (!isOpen) {
    emit('close')
  }
})

/**
 * Forward "created" as the payload-less "recorded" event the existing call
 * sites expect. The Disbursement object is intentionally dropped — callers
 * only need to know that a payout was recorded so they can refresh their list.
 */
function onCreated(_disbursement: Disbursement): void {
  emit('recorded')
}
</script>
