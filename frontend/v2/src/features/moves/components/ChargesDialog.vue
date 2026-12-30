<script setup lang="ts">
import { ref, useTemplateRef } from 'vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { configureKeys, getChargeEditor } from '../configure'
import ChargesForm from './ChargesForm.vue'
import EditorDialog from './EditorDialog.vue'

/** "Configure charges". Mounted while open, so each opening reads the server's. */
const emit = defineEmits<{ close: [] }>()
const { t } = useI18n()

const query = useQuery({
  queryKey: configureKeys.charges(),
  queryFn: ({ signal }) => getChargeEditor(signal),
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
    :title="t('moves.configure.charges.title')"
    :description="t('moves.configure.charges.description')"
    :ready="!!query.data.value"
    :error="query.error.value"
    :dirty="dirty"
    :busy="busy"
    data-testid="charges-dialog"
    @retry="query.refetch()"
    @close="emit('close')"
  >
    <template #default="{ close }">
      <ChargesForm
        :editor="query.data.value!"
        :close="close"
        @dirty="dirty = $event"
        @busy="busy = $event"
        @saved="saved"
      />
    </template>
  </EditorDialog>
</template>
