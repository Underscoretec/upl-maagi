<script setup lang="ts">
import { inject, shallowRef } from 'vue'
import { CircleAlert, RotateCcw } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import ConfirmActionDialog from '@/components/ConfirmActionDialog.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { useToast } from '@/composables/useToast'
import { resetBrand } from '@/features/branding/api'
import { SETTINGS_ACTIONS } from '../actions'
import { brandErrorKey } from './errors'

/** "Reset to defaults": deletes the whole brand, so it asks first. */
defineProps<{ disabled?: boolean }>()
const emit = defineEmits<{ done: [] }>()

const { t } = useI18n()
const toast = useToast()
/** On the tab row when there is one, otherwise where this component is. */
const place = inject(SETTINGS_ACTIONS, shallowRef(null))

const open = shallowRef(false)
const pending = shallowRef(false)
const failure = shallowRef('')

function ask() {
  failure.value = ''
  open.value = true
}

async function reset() {
  if (pending.value) return
  pending.value = true
  failure.value = ''
  try {
    await resetBrand()
  } catch (error) {
    failure.value = brandErrorKey(error, 'reset')
    return
  } finally {
    pending.value = false
  }
  open.value = false
  toast.success(t('settings.brand.reset.done'))
  emit('done')
}
</script>

<template>
  <Teleport :to="place ?? 'body'" :disabled="!place">
    <Button
      type="button"
      variant="outline"
      shape="pill"
      class="min-h-11 sm:min-h-9"
      :disabled="disabled"
      data-testid="brand-reset"
      @click="ask"
    >
      <RotateCcw aria-hidden="true" />{{ t('settings.brand.reset.button') }}
    </Button>
  </Teleport>

  <ConfirmActionDialog
    :open="open"
    :title="t('settings.brand.reset.confirmTitle')"
    :description="t('settings.brand.reset.confirmText')"
    :confirm-label="t('settings.brand.reset.button')"
    :pending="pending"
    destructive
    @confirm="reset"
    @cancel="open = false"
  >
    <Alert v-if="failure" variant="destructive" role="alert" data-testid="brand-reset-error">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ t(failure) }}</AlertDescription>
    </Alert>
  </ConfirmActionDialog>
</template>
