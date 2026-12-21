<script setup lang="ts">
import { CircleAlert } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { Empty, EmptyDescription } from '@/components/ui/empty'

/** Loading rows, an error with a retry, or an empty message: the states every tab list shares. */
defineProps<{
  state: 'pending' | 'error' | 'empty'
  /** i18n key of the empty message. */
  emptyKey: string
  /** i18n key of the error message. */
  errorKey: string
  retrying?: boolean
}>()
const emit = defineEmits<{ retry: [] }>()

const { t } = useI18n()
</script>

<template>
  <div v-if="state === 'pending'" class="grid gap-2" data-testid="tab-loading">
    <Skeleton v-for="n in 3" :key="n" class="h-12 w-full" />
  </div>
  <Alert v-else-if="state === 'error'" variant="destructive" role="alert" data-testid="tab-error">
    <CircleAlert />
    <AlertDescription class="flex flex-wrap items-center gap-3">
      {{ t(errorKey) }}
      <Button variant="outline" size="sm" :disabled="retrying" @click="emit('retry')">
        {{ t('common.retry') }}
      </Button>
    </AlertDescription>
  </Alert>
  <Empty v-else data-testid="tab-empty" class="border py-10"
    ><EmptyDescription>{{ t(emptyKey) }}</EmptyDescription></Empty
  >
</template>
