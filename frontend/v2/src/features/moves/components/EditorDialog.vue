<script setup lang="ts">
import { computed, ref } from 'vue'
import { CircleAlert } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import ConfirmLeaveDialog from '@/components/ConfirmLeaveDialog.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Skeleton } from '@/components/ui/skeleton'
import { useLeaveGuard } from '@/composables/useLeaveGuard'
import { isApiError } from '@/lib/api'
import { configureErrorKey } from '../configure'

/**
 * The frame of a configuration dialog: loading, a failed load with retry, and
 * the question before unsaved changes are lost. The slot is the form, mounted
 * once there is something to edit; it calls `close` to cancel.
 */
// The root is a fragment: what the caller adds (data-testid) goes on the dialog itself.
defineOptions({ inheritAttrs: false })
const props = defineProps<{
  title: string
  description: string
  ready: boolean
  error: unknown
  dirty: boolean
  busy: boolean
}>()
const emit = defineEmits<{ close: []; retry: [] }>()

const { t } = useI18n()

const dirty = computed(() => props.dirty)
const guard = useLeaveGuard(dirty)
const closing = ref(false)
function requestClose() {
  // While saving, the dialog stays until the server answers.
  if (props.busy) return
  if (props.dirty) closing.value = true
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
const retryable = computed(() => !isApiError(props.error) || props.error.status !== 403)

defineExpose({ release: () => guard.release() })
</script>

<template>
  <Dialog :open="true" @update:open="(open) => !open && requestClose()">
    <DialogContent
      v-bind="$attrs"
      class="max-h-[90dvh] grid-cols-1 overflow-y-auto sm:max-w-[min(64rem,calc(100%-2rem))]"
    >
      <DialogHeader class="-mx-4 border-b px-4 pr-12 pb-3">
        <DialogTitle>{{ title }}</DialogTitle>
        <DialogDescription>{{ description }}</DialogDescription>
      </DialogHeader>

      <slot v-if="ready" :close="requestClose" />
      <Alert
        v-else-if="error"
        variant="destructive"
        role="alert"
        data-testid="configure-load-error"
      >
        <CircleAlert />
        <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
          {{ t(configureErrorKey(error, 'load')) }}
          <Button v-if="retryable" variant="outline" size="sm" @click="emit('retry')">
            {{ t('common.retry') }}
          </Button>
        </AlertDescription>
      </Alert>
      <div
        v-else
        class="grid gap-4 lg:grid-cols-2"
        role="status"
        :aria-label="t('moves.configure.loading')"
      >
        <Skeleton v-for="n in 4" :key="n" class="h-32 rounded-xl" />
      </div>
    </DialogContent>
  </Dialog>
  <ConfirmLeaveDialog :open="closing || guard.open.value" @stay="stay" @leave="discard" />
</template>
