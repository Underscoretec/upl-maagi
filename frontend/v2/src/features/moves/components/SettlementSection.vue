<script setup lang="ts">
import { computed } from 'vue'
import { useQuery } from '@tanstack/vue-query'
import { CircleAlert } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { useAuthStore } from '@/features/auth/store'
import { isApiError } from '@/lib/api'
import { getSettlement, settlementErrorKey, settlementKeys } from '../settlement'
import SettlementForm from './SettlementForm.vue'

/** The move-out's final account (GET /move-events/{id}/settlement), for move:manage. */
const props = defineProps<{ moveId: string }>()
const emit = defineEmits<{ dirty: [value: boolean] }>()

const { t } = useI18n()
const auth = useAuthStore()

const query = useQuery({
  queryKey: computed(() => settlementKeys.detail(props.moveId)),
  queryFn: ({ signal }) => getSettlement(props.moveId, signal),
  enabled: computed(() => auth.can('move:manage')),
})
const retryable = computed(
  () => !isApiError(query.error.value) || ![400, 403, 409].includes(query.error.value.status),
)
</script>

<template>
  <section
    v-if="auth.can('move:manage')"
    class="grid gap-3"
    aria-labelledby="move-settlement-title"
    data-testid="settlement-section"
  >
    <h3 id="move-settlement-title" class="flex items-center gap-2 text-sm font-semibold">
      {{ t('moves.settlement.title') }}
      <Badge
        v-if="query.data.value?.finalized"
        variant="tag-success"
        data-testid="settlement-finalized"
      >
        {{ t('moves.settlement.finalized') }}
      </Badge>
    </h3>

    <Skeleton
      v-if="query.isPending.value"
      class="h-24"
      role="status"
      :aria-label="t('moves.loading')"
    />
    <template v-else>
      <Alert
        v-if="query.isError.value"
        variant="destructive"
        role="alert"
        data-testid="settlement-load-error"
      >
        <CircleAlert />
        <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
          {{ t(settlementErrorKey(query.error.value, 'load')) }}
          <Button v-if="retryable" variant="outline" size="sm" @click="query.refetch()">
            {{ t('common.retry') }}
          </Button>
        </AlertDescription>
      </Alert>
      <!-- A failed refresh keeps the form, and what was typed in it. -->
      <SettlementForm
        v-if="query.data.value"
        :key="moveId"
        :move-id="moveId"
        :settlement="query.data.value"
        @dirty="emit('dirty', $event)"
      />
    </template>
  </section>
</template>
