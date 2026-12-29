<script setup lang="ts">
import { CircleAlert } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { canRetry, vendorLoadErrorKey } from '../errors'

/** Why something did not load, with a retry when it could help. */
defineProps<{ error: unknown; what: 'vendor' | 'account' | 'expenses' | 'aging'; busy?: boolean }>()
const emit = defineEmits<{ retry: [] }>()

const { t } = useI18n()
</script>

<template>
  <Alert variant="destructive" role="alert">
    <CircleAlert />
    <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
      {{ t(vendorLoadErrorKey(error, what)) }}
      <Button
        v-if="canRetry(error)"
        variant="outline"
        size="sm"
        :disabled="busy"
        @click="emit('retry')"
      >
        {{ t('common.retry') }}
      </Button>
    </AlertDescription>
  </Alert>
</template>
