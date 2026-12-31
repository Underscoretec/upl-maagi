<script setup lang="ts">
import { CircleAlert } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { homeErrorKey, isForbidden } from '../display'

/**
 * Why a part of a Home page did not load. `stale`: what is still on screen is
 * from before. `area`: whose words to use.
 */
const props = withDefaults(
  defineProps<{ error: unknown; stale?: boolean; busy?: boolean; area?: 'dashboard' | 'myWork' }>(),
  { area: 'dashboard' },
)
const emit = defineEmits<{ retry: [] }>()

const { t } = useI18n()
</script>

<template>
  <Alert variant="destructive" role="alert" data-testid="dashboard-error">
    <CircleAlert />
    <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
      <span>
        {{ t(homeErrorKey(error, props.area)) }}
        <template v-if="stale">{{ t(`${area}.errors.stale`) }}</template>
      </span>
      <Button
        v-if="!isForbidden(error)"
        variant="outline"
        size="sm"
        :disabled="busy"
        data-testid="dashboard-retry"
        @click="emit('retry')"
      >
        {{ t('common.retry') }}
      </Button>
    </AlertDescription>
  </Alert>
</template>
