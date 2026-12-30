<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'

import ConfirmLeaveDialog from '@/components/ConfirmLeaveDialog.vue'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { useLeaveGuard } from '@/composables/useLeaveGuard'
import type { Contractor } from '../requests/types'
import ContractorFields from './ContractorFields.vue'

/** "Add Contractor", or "Edit Contractor" when given one. Mounted while open. */
defineProps<{ contractor?: Contractor }>()
const emit = defineEmits<{ close: [] }>()

const { t } = useI18n()

const dirty = ref(false)
const busy = ref(false)
const closing = ref(false)
const guard = useLeaveGuard(dirty)

function requestClose() {
  // While saving, the dialog stays until the server answers.
  if (busy.value) return
  if (dirty.value) closing.value = true
  else emit('close')
}
function discard() {
  if (guard.open.value) guard.leave()
  else emit('close')
}
function stay() {
  closing.value = false
  guard.stay()
}
function saved() {
  guard.release()
  emit('close')
}
</script>

<template>
  <Dialog :open="true" @update:open="(open) => !open && requestClose()">
    <DialogContent
      class="max-h-[90dvh] overflow-y-auto sm:max-w-xl"
      data-testid="contractor-dialog"
    >
      <DialogHeader>
        <DialogTitle>{{ t(`maintenance.contractors.${contractor ? 'edit' : 'add'}`) }}</DialogTitle>
        <DialogDescription class="sr-only">
          {{ t('maintenance.contractors.subtitle') }}
        </DialogDescription>
      </DialogHeader>
      <ContractorFields
        :contractor="contractor"
        with-notes
        @saved="saved"
        @cancel="requestClose"
        @dirty="dirty = $event"
        @busy="busy = $event"
      />
    </DialogContent>
  </Dialog>
  <ConfirmLeaveDialog :open="closing || guard.open.value" @stay="stay" @leave="discard" />
</template>
