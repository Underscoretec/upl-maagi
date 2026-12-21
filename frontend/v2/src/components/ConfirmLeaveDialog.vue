<script setup lang="ts">
import { useI18n } from 'vue-i18n'

import {
  AlertDialog,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog'
import { Button } from '@/components/ui/button'

/** "Leave without saving?" for useLeaveGuard. Escape or "Keep editing" means stay. */
defineProps<{ open: boolean }>()
const emit = defineEmits<{ stay: []; leave: [] }>()

const { t } = useI18n()
</script>

<template>
  <AlertDialog :open="open" @update:open="(value) => !value && emit('stay')">
    <AlertDialogContent class="sm:max-w-md" data-testid="confirm-leave">
      <AlertDialogHeader>
        <AlertDialogTitle>{{ t('common.leaveGuard.title') }}</AlertDialogTitle>
        <AlertDialogDescription>{{ t('common.leaveGuard.description') }}</AlertDialogDescription>
      </AlertDialogHeader>
      <AlertDialogFooter>
        <AlertDialogCancel class="rounded-full" data-testid="confirm-leave-stay">
          {{ t('common.leaveGuard.stay') }}
        </AlertDialogCancel>
        <Button
          variant="destructive"
          class="rounded-full"
          data-testid="confirm-leave-leave"
          @click="emit('leave')"
        >
          {{ t('common.leaveGuard.leave') }}
        </Button>
      </AlertDialogFooter>
    </AlertDialogContent>
  </AlertDialog>
</template>
