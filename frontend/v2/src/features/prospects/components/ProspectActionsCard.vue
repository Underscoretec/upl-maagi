<script setup lang="ts">
import { computed, useTemplateRef } from 'vue'
import { ArrowRight, CircleAlert, RotateCcw, X } from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { getProspectTransitions, prospectKeys } from '../api'
import { offeredActions, prospectEnumLabel } from '../display'
import type { ApiProspect } from '../types'
import ProspectStepRunner from './ProspectStepRunner.vue'

/**
 * What can happen next to this prospect, as the agency's prospect workflow
 * says (GET /prospects/:id/transitions): the next step first, then reopen and
 * reject. ProspectStepRunner runs the step (its dialog, page or confirmation).
 * Closing has no working endpoint yet (backend request #28) and is not offered.
 */
const props = defineProps<{ prospect: ApiProspect }>()

const { t, te } = useI18n()
const runner = useTemplateRef<InstanceType<typeof ProspectStepRunner>>('runner')

const transitions = useQuery({
  queryKey: computed(() => prospectKeys.transitions(props.prospect.id)),
  queryFn: ({ signal }) => getProspectTransitions(props.prospect.id, signal),
})
const offered = computed(() =>
  transitions.data.value ? offeredActions(transitions.data.value) : null,
)
const nothing = computed(
  () =>
    !!offered.value &&
    !offered.value.steps.length &&
    !offered.value.reject &&
    !offered.value.reopen,
)
const label = (action: string) => prospectEnumLabel(t, te, 'actions', action)
const primary = computed(() => offered.value?.steps[0] ?? null)
const secondary = computed(() => offered.value?.steps.slice(1) ?? [])
</script>


<template>
  <Card class="py-4 sm:py-6" data-testid="prospect-actions">
    <CardHeader class="px-4 sm:px-6">
      <CardTitle>
        <h2 class="text-base">{{ t('prospects.detail.sections.next') }}</h2>
      </CardTitle>
      <CardDescription>
        {{
          t('prospects.detail.currentStage', {
            stage: prospectEnumLabel(t, te, 'statuses', prospect.status),
          })
        }}
      </CardDescription>
    </CardHeader>
    <CardContent class="grid gap-3 px-4 sm:px-6">
      <Alert
        v-if="runner?.visibleError"
        variant="destructive"
        role="alert"
        data-testid="prospect-action-error"
      >
        <CircleAlert />
        <AlertDescription class="grid gap-2">
          {{ t(runner.visibleError) }}
          <Button
            v-if="runner.paymentRecorded"
            variant="outline"
            size="sm"
            class="w-fit"
            :disabled="!!runner?.busy"
            data-testid="prospect-payment-stage-retry"
            @click="runner.afterPayment()"
          >
            {{ t('prospects.actions.record_payment_stage') }}
          </Button>
        </AlertDescription>
      </Alert>

      <template v-if="transitions.isPending.value">
        <Skeleton class="h-9 w-full rounded-full" />
        <Skeleton class="h-9 w-full rounded-full" />
      </template>

      <Alert
        v-else-if="transitions.isError.value && !transitions.data.value"
        variant="destructive"
        role="alert"
        data-testid="prospect-transitions-error"
      >
        <CircleAlert />
        <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
          {{ t('prospects.errors.transitions') }}
          <Button
            variant="outline"
            size="sm"
            :disabled="transitions.isFetching.value"
            @click="transitions.refetch()"
          >
            {{ t('common.retry') }}
          </Button>
        </AlertDescription>
      </Alert>

      <template v-else-if="offered">
        <Button
          v-if="primary"
          class="w-full rounded-full"
          :disabled="!!runner?.busy"
          :data-testid="`prospect-action-${primary}`"
          @click="runner?.start(primary)"
        >
          {{ label(primary) }}
          <ArrowRight />
        </Button>
        <Button
          v-for="step in secondary"
          :key="step"
          variant="outline"
          class="w-full rounded-full"
          :disabled="!!runner?.busy"
          :data-testid="`prospect-action-${step}`"
          @click="runner?.start(step)"
        >
          {{ label(step) }}
        </Button>

        <Button
          v-if="offered.reopen"
          variant="outline"
          class="w-full rounded-full"
          data-testid="prospect-action-reopen"
          @click="runner?.start('reopen')"
        >
          <RotateCcw />
          {{ t('prospects.actions.reopen') }}
        </Button>

        <Button
          v-if="offered.reject"
          variant="outline"
          class="w-full rounded-full text-destructive hover:text-destructive"
          data-testid="prospect-action-reject"
          @click="runner?.openReject()"
        >
          <X />
          {{ t('prospects.actions.reject') }}
        </Button>

        <p v-if="nothing" class="text-sm text-muted-foreground" data-testid="prospect-no-actions">
          {{ t('prospects.detail.noActions') }}
        </p>
      </template>
    </CardContent>
  </Card>

  <ProspectStepRunner ref="runner" :prospect="prospect" />
</template>
