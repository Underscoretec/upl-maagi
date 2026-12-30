<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import { CircleAlert, LoaderCircle } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import ConfirmActionDialog from '@/components/ConfirmActionDialog.vue'
import ConfirmLeaveDialog from '@/components/ConfirmLeaveDialog.vue'
import ProgressSteps from '@/components/ProgressSteps.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { Skeleton } from '@/components/ui/skeleton'
import { useLeaveGuard } from '@/composables/useLeaveGuard'
import { useToast } from '@/composables/useToast'
import { useAuthStore } from '@/features/auth/store'
import { leaseKeys } from '@/features/leases/api'
import { isApiError } from '@/lib/api'
import { formatDate, formatDateTime } from '@/lib/format'
import { actOnMove, getMove, moveKeys } from '../api'
import { moveLabel, renterName, statusVariant } from '../display'
import { moveActionErrorKey, moveLoadErrorKey } from '../errors'
import type { MoveAction, MoveRow } from '../types'
import ConditionSection from './ConditionSection.vue'
import KeySection from './KeySection.vue'
import MeterSection from './MeterSection.vue'
import SettlementSection from './SettlementSection.vue'

/**
 * One handover, over the list: how far it has got and the next step
 * (GET and PATCH /move-events/{id}). Mounted while open. `row` is the list's,
 * for the names a single handover may come without.
 */
const props = defineProps<{ id: string; row?: MoveRow }>()
const emit = defineEmits<{ close: [] }>()

const { t, te, locale } = useI18n()
const auth = useAuthStore()
const toast = useToast()
const queryClient = useQueryClient()

const query = useQuery({
  queryKey: computed(() => moveKeys.detail(props.id)),
  queryFn: ({ signal }) => getMove(props.id, signal),
})
const move = computed(() => query.data.value)
const renter = computed(() => {
  const detail = move.value
  const named = detail?.renter ? detail : props.row
  return named ? renterName(t, named) : t('moves.unknownRenter')
})
const property = computed(() => move.value?.property || props.row?.property || '')
const direction = computed(() => move.value?.direction || props.row?.direction || '')
const title = computed(() =>
  [moveLabel(t, te, 'directions', direction.value), renter.value].filter(Boolean).join(' · '),
)

const STEPS = ['scheduled', 'in_progress', 'inspection_done', 'completed'] as const
const steps = computed(() => STEPS.map((id) => ({ id, label: t(`moves.statuses.${id}`) })))
const current = computed(() => STEPS.findIndex((step) => step === move.value?.status))

/** The steps the old app offered from each status. */
const actions = computed<MoveAction[]>(() => {
  const status = move.value?.status
  if (!auth.can('move:manage')) return []
  if (status === 'scheduled') return ['start', 'cancel']
  if (status === 'in_progress') return ['complete_inspection', 'complete', 'cancel']
  if (status === 'inspection_done') return ['complete', 'cancel']
  return []
})

/** What is not saved yet is asked about before the panel closes or the page changes. */
const unsaved = reactive({ condition: false, meter: false, key: false, settlement: false })
const dirty = computed(() => Object.values(unsaved).some(Boolean))
const guard = useLeaveGuard(dirty, {
  asksOnUpdate: (to, from) => to.query.move !== from.query.move,
})

/** Completing and cancelling cannot be undone: they are asked about first. */
const confirming = ref<'complete' | 'cancel' | null>(null)
const confirmText = computed(() => {
  if (confirming.value === 'cancel') return t('moves.detail.confirm.cancel')
  return t(`moves.detail.confirm.${direction.value === 'move_in' ? 'completeIn' : 'complete'}`)
})

const mutation = useMutation({
  mutationFn: (action: MoveAction) => actOnMove(props.id, action),
  onSuccess: (_, action) => {
    void queryClient.invalidateQueries({ queryKey: moveKeys.all })
    // Completing a move-in can activate its lease.
    if (action === 'complete') void queryClient.invalidateQueries({ queryKey: leaseKeys.all })
    toast.success(t(`moves.detail.done.${action}`))
  },
  // Someone else may have moved it on: show what the server holds now.
  onError: () => queryClient.invalidateQueries({ queryKey: moveKeys.all }),
  onSettled: () => (confirming.value = null),
})

function act(action: MoveAction) {
  if (mutation.isPending.value) return
  if (action === 'complete' || action === 'cancel') {
    mutation.reset()
    confirming.value = action
  } else mutation.mutate(action)
}
const retryable = computed(
  () => !isApiError(query.error.value) || ![400, 403, 404].includes(query.error.value.status),
)
const facts = computed(() => {
  const detail = move.value
  if (!detail) return []
  return [
    { id: 'property', value: property.value },
    { id: 'scheduled', value: formatDate(detail.scheduledAt, locale.value) },
    { id: 'started', value: formatDateTime(detail.startedAt, locale.value) },
    { id: 'completed', value: formatDateTime(detail.completedAt, locale.value) },
  ]
})
</script>

<template>
  <Sheet :open="true" @update:open="(open) => !open && !mutation.isPending.value && emit('close')">
    <!-- The primitive sets its widths per side, so ours have to as well. -->
    <SheetContent
      class="gap-0 overflow-y-auto data-[side=right]:w-full data-[side=right]:sm:max-w-2xl"
      data-testid="move-panel"
    >
      <SheetHeader class="border-b">
        <SheetTitle class="pr-8 wrap-anywhere">{{ title }}</SheetTitle>
        <SheetDescription class="wrap-anywhere">{{ property || '—' }}</SheetDescription>
      </SheetHeader>

      <div
        v-if="query.isPending.value"
        class="grid gap-3 p-4"
        role="status"
        :aria-label="t('moves.loading')"
      >
        <Skeleton v-for="n in 4" :key="n" class="h-10" />
      </div>

      <div v-else class="grid gap-5 p-4">
        <Alert
          v-if="query.isError.value"
          variant="destructive"
          role="alert"
          data-testid="move-panel-error"
        >
          <CircleAlert />
          <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
            {{ t(moveLoadErrorKey(query.error.value)) }}
            <Button v-if="retryable" variant="outline" size="sm" @click="query.refetch()">
              {{ t('common.retry') }}
            </Button>
          </AlertDescription>
        </Alert>

        <template v-if="move">
          <ProgressSteps
            v-if="current >= 0"
            :label="t('moves.detail.progress')"
            :steps="steps"
            :current="current"
          />
          <p v-else data-testid="move-panel-status">
            <Badge :variant="statusVariant(move.status)">
              {{ moveLabel(t, te, 'statuses', move.status) }}
            </Badge>
          </p>

          <Alert
            v-if="mutation.error.value"
            variant="destructive"
            role="alert"
            data-testid="move-action-error"
          >
            <CircleAlert />
            <AlertDescription>
              {{ t(moveActionErrorKey(mutation.error.value)) }}
            </AlertDescription>
          </Alert>

          <div v-if="actions.length" class="flex flex-wrap gap-2">
            <Button
              v-for="action in actions"
              :key="action"
              shape="pill"
              size="sm"
              :variant="
                action === 'cancel' || action === 'complete_inspection' ? 'outline' : 'default'
              "
              :disabled="mutation.isPending.value"
              :data-testid="`move-action-${action}`"
              @click="act(action)"
            >
              <LoaderCircle
                v-if="mutation.isPending.value && mutation.variables.value === action"
                class="animate-spin"
                aria-hidden="true"
              />
              {{ t(`moves.detail.actions.${action}`) }}
            </Button>
          </div>

          <dl class="grid gap-3 rounded-xl border p-4 text-sm sm:grid-cols-2">
            <div v-for="fact in facts" :key="fact.id" class="grid gap-0.5">
              <dt class="text-xs text-muted-foreground">
                {{ t(`moves.detail.facts.${fact.id}`) }}
              </dt>
              <dd class="wrap-anywhere">{{ fact.value || '—' }}</dd>
            </div>
            <div v-if="move.notes" class="grid gap-0.5 sm:col-span-2">
              <dt class="text-xs text-muted-foreground">{{ t('moves.detail.facts.notes') }}</dt>
              <dd class="whitespace-pre-line wrap-anywhere">{{ move.notes }}</dd>
            </div>
          </dl>

          <ConditionSection
            :move="move"
            :renter="move.renter || row?.renter || ''"
            @dirty="unsaved.condition = $event"
          />
          <MeterSection :move="move" @dirty="unsaved.meter = $event" />
          <KeySection :move="move" @dirty="unsaved.key = $event" />
          <SettlementSection
            v-if="move.direction === 'move_out'"
            :move-id="move.id"
            @dirty="unsaved.settlement = $event"
          />
        </template>
      </div>
    </SheetContent>
  </Sheet>

  <ConfirmActionDialog
    :open="!!confirming"
    :title="confirming ? t(`moves.detail.actions.${confirming}`) : ''"
    :description="confirming ? confirmText : ''"
    :confirm-label="confirming ? t(`moves.detail.actions.${confirming}`) : ''"
    :destructive="confirming === 'cancel'"
    :pending="mutation.isPending.value"
    @confirm="confirming && mutation.mutate(confirming)"
    @cancel="confirming = null"
  />
  <ConfirmLeaveDialog :open="guard.open.value" @stay="guard.stay()" @leave="guard.leave()" />
</template>
