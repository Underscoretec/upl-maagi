<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { CircleAlert } from '@lucide/vue'
import { useMutation, useQueryClient } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import ConfirmActionDialog from '@/components/ConfirmActionDialog.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { useToast } from '@/composables/useToast'
import { deleteRenter, renterKeys } from '../api'
import { renterDisplayName } from '../display'
import { renterErrorKey } from '../errors'
import type { ApiRenter } from '../types'

/** Delete the renter in `renter`; a refusal stays in the dialog. */
const renter = defineModel<ApiRenter | null>('renter', { required: true })

const emit = defineEmits<{ deleted: [] }>()

const { t } = useI18n()
const toast = useToast()
const queryClient = useQueryClient()

/** Kept while the dialog closes, so its text does not blank out. */
const name = ref('')
const errorKey = ref<string | null>(null)
watch(renter, (value) => {
  if (value) name.value = renterDisplayName(value)
  errorKey.value = null
})

const remove = useMutation({ mutationFn: (id: string) => deleteRenter(id) })
const open = computed(() => !!renter.value)

async function confirm() {
  const target = renter.value
  if (!target || remove.isPending.value) return
  errorKey.value = null
  try {
    await remove.mutateAsync(target.id)
    renter.value = null
    toast.success(t('renters.delete.done', { name: name.value }))
    // Dropped, so the reload below does not ask for a renter that is gone.
    queryClient.removeQueries({ queryKey: renterKeys.detail(target.id) })
    emit('deleted')
  } catch (error) {
    errorKey.value = renterErrorKey(error, 'delete')
  }
  // Also after a failure: the renter may be gone or have changed.
  void queryClient.invalidateQueries({ queryKey: renterKeys.all })
}
</script>

<template>
  <ConfirmActionDialog
    :open="open"
    :title="t('renters.delete.title')"
    :description="t('renters.delete.description', { name })"
    :confirm-label="t('renters.delete.confirm')"
    destructive
    :pending="remove.isPending.value"
    @confirm="confirm"
    @cancel="renter = null"
  >
    <Alert v-if="errorKey" variant="destructive" role="alert" data-testid="renter-delete-error">
      <CircleAlert />
      <AlertDescription>{{ t(errorKey) }}</AlertDescription>
    </Alert>
  </ConfirmActionDialog>
</template>
