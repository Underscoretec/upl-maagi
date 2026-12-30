<script setup lang="ts">
import { CircleAlert } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { canRetry, maintenanceErrorKey } from '../errors'

/**
 * Why the figures did not load, with a retry when it could help. `stale` says
 * the figures still on screen are from before.
 */
defineProps<{ error: unknown; stale?: boolean; busy?: boolean }>()
const emit = defineEmits<{ retry: [] }>()

const { t } = useI18n()
</script>

<template>
  <Alert variant="destructive" role="alert" data-testid="maintenance-error">
    <CircleAlert />
    <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
      <span>
        {{ t(maintenanceErrorKey(error)) }}
        <template v-if="stale">{{ t('maintenance.errors.stale') }}</template>
      </span>
      <Button
        v-if="canRetry(error)"
        variant="outline"
        size="sm"
        :disabled="busy"
        data-testid="maintenance-retry"
        @click="emit('retry')"
      >
        {{ t('common.retry') }}
      </Button>
    </AlertDescription>
  </Alert>
</template>
