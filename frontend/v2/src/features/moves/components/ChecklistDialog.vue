<script setup lang="ts">
import { ref, useTemplateRef } from 'vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { configureKeys, getChecklistEditor } from '../configure'
import ChecklistForm from './ChecklistForm.vue'
import EditorDialog from './EditorDialog.vue'

/** "Configure checklist". Mounted while open, so each opening reads the server's. */
const emit = defineEmits<{ close: [] }>()
const { t } = useI18n()

const query = useQuery({
  queryKey: configureKeys.checklist(),
  queryFn: ({ signal }) => getChecklistEditor(signal),
  gcTime: 0,
  // What is being edited is not replaced behind the person's back.
  refetchOnWindowFocus: false,
})
const dirty = ref(false)
const busy = ref(false)
const frame = useTemplateRef('frame')
function saved() {
  frame.value?.release()
  emit('close')
}
</script>

<template>
  <EditorDialog
    ref="frame"
    :title="t('moves.configure.checklist.title')"
    :description="t('moves.configure.checklist.description')"
    :ready="!!query.data.value"
    :error="query.error.value"
    :dirty="dirty"
    :busy="busy"
    data-testid="checklist-dialog"
    @retry="query.refetch()"
    @close="emit('close')"
  >
    <template #default="{ close }">
      <ChecklistForm
        :editor="query.data.value!"
        :close="close"
        @dirty="dirty = $event"
        @busy="busy = $event"
        @saved="saved"
      />
    </template>
  </EditorDialog>
</template>
