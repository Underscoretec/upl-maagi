<script setup lang="ts">
import { LoaderCircle } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'

/**
 * "Are you sure?" for an action that is hard to undo (delete, reject).
 * The default slot holds extra fields, e.g. a reason. While `pending` the
 * dialog cannot be dismissed and the buttons are locked, so the action cannot
 * be sent twice or abandoned half way. Escape or a click outside cancels.
 */
const props = defineProps<{
  open: boolean
  title: string
  description: string
  confirmLabel: string
  /** The other button, when "Cancel" would be unclear. */
  cancelLabel?: string
  destructive?: boolean
  pending?: boolean
}>()
const emit = defineEmits<{ confirm: []; cancel: [] }>()

const { t } = useI18n()

function onOpenChange(value: boolean) {
  if (!value && !props.pending) emit('cancel')
}
</script>

<template>
  <Dialog :open="open" @update:open="onOpenChange">
    <DialogContent class="sm:max-w-md" data-testid="confirm-action">
      <DialogHeader>
        <DialogTitle>{{ title }}</DialogTitle>
        <DialogDescription class="wrap-anywhere">{{ description }}</DialogDescription>
      </DialogHeader>
      <slot />
      <DialogFooter>
        <Button
          variant="outline"
          shape="pill"
          :disabled="pending"
          data-testid="confirm-action-cancel"
          @click="emit('cancel')"
        >
          {{ cancelLabel ?? t('common.cancel') }}
        </Button>
        <Button
          :variant="destructive ? 'destructive' : 'default'"
          shape="pill"
          :disabled="pending"
          data-testid="confirm-action-confirm"
          @click="emit('confirm')"
        >
          <LoaderCircle v-if="pending" class="animate-spin" aria-hidden="true" />
          {{ confirmLabel }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
