<script setup lang="ts">
import { computed, shallowRef } from 'vue'
import {
  CircleAlert,
  FileSignature,
  HandCoins,
  Info,
  UserCheck,
  Wallet,
  Workflow,
} from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import ConfirmActionDialog from '@/components/ConfirmActionDialog.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { Switch } from '@/components/ui/switch'
import type {
  ApiDocumentOutput,
  ApiEffectiveWorkflow,
  ApiTemplateSummary,
  ApiWorkflow,
} from './api'
import { setDocument, setStep, type Draft } from './draft'
import { workflowErrorKey } from './errors'
import { exceptionStates, stageKind } from './rules'
import { useWorkflowNames } from './useWorkflowNames'
import WorkflowDocuments from './WorkflowDocuments.vue'
import WorkflowFlow from './WorkflowFlow.vue'

/** One process: its steps, what is on for this agency, and the documents it makes. */
const props = defineProps<{
  workflow: ApiWorkflow
  /** The agency's own settings; undefined while loading or after a failure. */
  effective?: ApiEffectiveWorkflow
  /** What is on screen: the settings with any unsaved change. */
  draft?: Draft
  loading?: boolean
  loadError?: unknown
  /** A translation key: why the last save of this workflow failed. */
  saveError?: string
  templates?: ApiTemplateSummary[]
  disabled?: boolean
}>()
const emit = defineEmits<{ retry: []; change: [draft: Draft] }>()

const { t } = useI18n()
const names = useWorkflowNames()
const type = computed(() => props.workflow.workflow_type)

const ICONS: Record<string, typeof Workflow> = {
  prospect_to_renter: UserCheck,
  lease_lifecycle: FileSignature,
  owner_account_payout: HandCoins,
  renter_account_settlement: Wallet,
}

const stages = computed(() => props.workflow.stages ?? [])
// Only once the agency's own settings are known: a guess would read as fact.
const steps = computed(() => {
  const draft = props.draft
  if (!draft) return []
  return stages.value.map((stage) => ({
    id: stage.id,
    name: names.stage(type.value, stage.id),
    kind: stageKind(type.value, stage),
    on: stage.required || !!draft.enabled[stage.id],
  }))
})
const milestones = computed(() => steps.value.filter((step) => step.kind === 'milestone'))
const optional = computed(() => steps.value.filter((step) => step.kind === 'optional'))
const documents = computed(() =>
  steps.value.flatMap((step) => {
    const outputs = props.draft?.documents[step.id]
    return outputs?.length ? [{ stage: step, on: step.on, outputs }] : []
  }),
)
const exceptions = computed(() =>
  props.effective ? exceptionStates(props.effective, stages.value) : [],
)

/** A step about to be switched off, waiting for a yes. */
const leaving = shallowRef<{ id: string; name: string }>()

function toggle(step: { id: string; name: string }, on: boolean) {
  if (!props.draft) return
  if (on) emit('change', setStep(props.draft, step.id, true))
  else leaving.value = step
}
function confirmOff() {
  if (props.draft && leaving.value) emit('change', setStep(props.draft, leaving.value.id, false))
  leaving.value = undefined
}
function changeDocument(stage: string, document: string, change: Partial<ApiDocumentOutput>) {
  if (props.draft) emit('change', setDocument(props.draft, stage, document, change))
}
</script>

<template>
  <section
    class="min-w-0 rounded-xl border bg-card"
    :aria-labelledby="`workflow-${type}`"
    :data-testid="`workflow-${type}`"
  >
    <header class="flex items-start gap-3 border-b p-5">
      <span
        class="flex size-10 shrink-0 items-center justify-center rounded-lg bg-primary/10 text-primary-accent"
        aria-hidden="true"
      >
        <component :is="ICONS[type] ?? Workflow" class="size-5" />
      </span>
      <div class="min-w-0 flex-1">
        <h2 :id="`workflow-${type}`" class="text-base font-semibold">
          {{ names.workflow(type, workflow.name) }}
        </h2>
        <p class="text-sm text-muted-foreground">{{ names.description(type) }}</p>
      </div>
      <Badge v-if="!workflow.is_active" variant="secondary">
        {{ t('settings.workflows.inactive') }}
      </Badge>
    </header>

    <div v-if="loading" class="grid gap-3 p-5" :aria-label="t('common.loading')">
      <Skeleton class="h-8" />
      <Skeleton class="h-24" />
    </div>

    <div v-else-if="!draft" class="p-5">
      <Alert variant="destructive" role="alert" data-testid="workflow-load-error">
        <CircleAlert aria-hidden="true" />
        <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
          {{ t(workflowErrorKey(loadError)) }}
          <Button variant="outline" size="sm" @click="emit('retry')">
            {{ t('common.retry') }}
          </Button>
        </AlertDescription>
      </Alert>
    </div>

    <div v-else class="grid gap-5 p-5">
      <Alert v-if="saveError" variant="destructive" role="alert" data-testid="workflow-save-error">
        <CircleAlert aria-hidden="true" />
        <AlertDescription>{{ t(saveError) }}</AlertDescription>
      </Alert>
      <div class="grid gap-3 rounded-lg bg-muted/40 p-4">
        <h3 class="text-sm font-medium">{{ t('settings.workflows.flow') }}</h3>
        <WorkflowFlow :steps="steps" />
        <div v-if="exceptions.length" class="flex flex-wrap items-center gap-2">
          <span class="text-xs text-muted-foreground">{{
            t('settings.workflows.alsoPossible')
          }}</span>
          <Badge
            v-for="id in exceptions"
            :key="id"
            variant="outline"
            :data-testid="`workflow-exception-${id}`"
          >
            {{ names.stage(type, id) }}
          </Badge>
        </div>
      </div>

      <div class="grid items-start gap-5 lg:grid-cols-2">
        <div class="grid gap-4">
          <div class="grid gap-2">
            <h3 class="text-sm font-medium">{{ t('settings.workflows.optional') }}</h3>
            <ul v-if="optional.length" class="divide-y rounded-lg border">
              <li v-for="step in optional" :key="step.id" :data-testid="`workflow-step-${step.id}`">
                <label class="flex min-h-11 items-center justify-between gap-3 px-3 py-2">
                  <span class="text-sm">{{ step.name }}</span>
                  <Switch
                    :model-value="step.on"
                    :disabled="disabled"
                    :data-testid="`workflow-switch-${step.id}`"
                    @update:model-value="toggle(step, $event)"
                  />
                </label>
              </li>
            </ul>
            <p v-else class="text-sm text-muted-foreground">
              {{ t('settings.workflows.noOptional') }}
            </p>
          </div>
          <div class="grid gap-1">
            <h3 class="text-sm font-medium">{{ t('settings.workflows.always') }}</h3>
            <p class="text-sm text-muted-foreground" data-testid="workflow-milestones">
              {{ milestones.map((step) => step.name).join(', ') }}
            </p>
          </div>
        </div>

        <div class="grid gap-2">
          <h3 class="text-sm font-medium">{{ t('settings.workflows.documents.title') }}</h3>
          <WorkflowDocuments
            v-if="documents.length"
            :type="type"
            :groups="documents"
            :templates="templates"
            :disabled="disabled"
            @change="changeDocument"
          />
          <p v-else class="text-sm text-muted-foreground">
            {{ t('settings.workflows.documents.none') }}
          </p>
        </div>
      </div>

      <p v-if="names.note(type)" class="flex items-start gap-2 text-sm text-muted-foreground">
        <Info class="mt-0.5 size-4 shrink-0" aria-hidden="true" />
        {{ names.note(type) }}
      </p>
    </div>
    <ConfirmActionDialog
      :open="!!leaving"
      :title="t('settings.workflows.turnOff.title', { step: leaving?.name ?? '' })"
      :description="t('settings.workflows.turnOff.description')"
      :confirm-label="t('settings.workflows.turnOff.confirm')"
      destructive
      @confirm="confirmOff"
      @cancel="leaving = undefined"
    />
  </section>
</template>
