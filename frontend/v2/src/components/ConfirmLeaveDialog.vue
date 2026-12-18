<script setup lang="ts">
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

/** "Leave without saving?" for useLeaveGuard. Escape or a click outside means stay. */
defineProps<{ open: boolean }>()
const emit = defineEmits<{ stay: []; leave: [] }>()

const { t } = useI18n()
</script>

<template>
  <Dialog :open="open" @update:open="(value) => !value && emit('stay')">
    <DialogContent :show-close-button="false" class="sm:max-w-md" data-testid="confirm-leave">
      <DialogHeader>
        <DialogTitle>{{ t('common.leaveGuard.title') }}</DialogTitle>
        <DialogDescription>{{ t('common.leaveGuard.description') }}</DialogDescription>
      </DialogHeader>
      <DialogFooter>
        <Button variant="outline" data-testid="confirm-leave-stay" @click="emit('stay')">
          {{ t('common.leaveGuard.stay') }}
        </Button>
        <Button variant="destructive" data-testid="confirm-leave-leave" @click="emit('leave')">
          {{ t('common.leaveGuard.leave') }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
