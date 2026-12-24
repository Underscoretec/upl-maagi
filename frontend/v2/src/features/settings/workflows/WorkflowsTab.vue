<script setup lang="ts">
import { computed, inject, shallowRef } from 'vue'
import { CircleAlert, RotateCcw, Workflow } from '@lucide/vue'
import { useQueries, useQuery, useQueryClient } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import ConfirmLeaveDialog from '@/components/ConfirmLeaveDialog.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Empty, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/ui/empty'
import { Skeleton } from '@/components/ui/skeleton'
import { useLeaveGuard } from '@/composables/useLeaveGuard'
import { useToast } from '@/composables/useToast'
import { useAuthStore } from '@/features/auth/store'
import { isApiError } from '@/lib/api'
import { SETTINGS_ACTIONS } from '../actions'
import {
  getEffectiveWorkflow,
  listTemplates,
  listWorkflows,
  saveOverrides,
  workflowKeys,
  type ApiEffectiveWorkflow,
  type ApiWorkflow,
} from './api'
import { applyDraft, overridesBody, sameDraft, savedDraft, type Draft } from './draft'
import { workflowErrorKey, workflowSaveErrorKey } from './errors'
import ReasonDialog from './ReasonDialog.vue'
import LeaseApprovalCard from './LeaseApprovalCard.vue'
import { HIDDEN_WORKFLOWS } from './rules'
import { useWorkflowNames } from './useWorkflowNames'
import WorkflowCard from './WorkflowCard.vue'
import WorkflowLegend from './WorkflowLegend.vue'

/** Settings → Workflows: which steps the agency's processes use, and their documents. */
const { t } = useI18n()
const toast = useToast()
const auth = useAuthStore()
const names = useWorkflowNames()
const queryClient = useQueryClient()
const actions = inject(SETTINGS_ACTIONS, shallowRef(null))

const query = useQuery({
  queryKey: workflowKeys.list(),
  queryFn: async ({ signal }) => (await listWorkflows(signal)) ?? [],
})
const workflows = computed(() =>
  (query.data.value ?? []).filter((item) => !HIDDEN_WORKFLOWS.includes(item.workflow_type)),
)

const effective = useQueries({
  queries: computed(() =>
    workflows.value.map(({ workflow_type: type }) => ({
      queryKey: workflowKeys.effective(type),
      queryFn: ({ signal }: { signal: AbortSignal }) => getEffectiveWorkflow(type, signal),
    })),
  ),
})

// Only for the template names and pickers: the cards work without them.
const templates = useQuery({
  queryKey: workflowKeys.templates(),
  queryFn: async ({ signal }) => (await listTemplates(signal))?.templates ?? [],
})

/** Unsaved changes, by workflow. */
const edits = shallowRef<Record<string, Draft>>({})
const failures = shallowRef<Record<string, string>>({})

const cards = computed(() =>
  workflows.value.map((workflow, index) => {
    const result = effective.value[index]
    const loaded = result?.data as ApiEffectiveWorkflow | undefined
    const saved = loaded && savedDraft(workflow.stages ?? [], loaded)
    const edit = edits.value[workflow.workflow_type]
    return {
      workflow,
      type: workflow.workflow_type,
      result,
      loaded,
      draft: edit ?? saved,
      changed: !!(saved && edit && !sameDraft(saved, edit)),
    }
  }),
)
const changed = computed(() => cards.value.filter((card) => card.changed))
const dirty = computed(() => changed.value.length > 0)

const title = (workflow: ApiWorkflow) => names.workflow(workflow.workflow_type, workflow.name)
const list = (items: ApiWorkflow[]) => items.map(title).join(', ')

function without<T>(record: Record<string, T>, key: string) {
  return Object.fromEntries(Object.entries(record).filter(([name]) => name !== key))
}
function change(type: string, draft: Draft) {
  edits.value = { ...edits.value, [type]: draft }
  failures.value = without(failures.value, type)
}
function discard() {
  edits.value = {}
  failures.value = {}
  summary.value = undefined
}

const action = shallowRef<'save' | 'reset'>()
const pending = shallowRef(false)
const reasonError = shallowRef('')
/** The server refused this person: trying again cannot work. */
const refused = shallowRef(false)
/** After a save or reset that did not fully work. */
const summary = shallowRef<{ done: string; failed: string }>()

function ask(next: 'save' | 'reset') {
  reasonError.value = ''
  action.value = next
}

/** One workflow after the other, so it is known which were saved. */
async function run(reason: string) {
  const kind = action.value
  if (pending.value || !kind) return
  pending.value = true
  reasonError.value = ''
  summary.value = undefined
  const targets = kind === 'save' ? changed.value : cards.value.filter((card) => card.loaded)
  const done: ApiWorkflow[] = []
  const failed: ApiWorkflow[] = []

  for (const [index, card] of targets.entries()) {
    const key = workflowKeys.effective(card.type)
    try {
      await saveOverrides(
        card.type,
        kind === 'save'
          ? overridesBody(card.draft!, reason)
          : // Empty maps drop the agency's own choices: the defaults apply again.
            { enabled_stages: {}, document_output_overrides: {}, reason },
      )
    } catch (error) {
      const message = workflowSaveErrorKey(error)
      // The reason was not accepted: nothing was changed, ask again.
      if (message.endsWith('.reason') && !done.length) {
        reasonError.value = message
        pending.value = false
        return
      }
      failures.value = { ...failures.value, [card.type]: message }
      failed.push(card.workflow)
      const status = isApiError(error) ? error.status : 0
      if (status === 400 || status === 404) void queryClient.invalidateQueries({ queryKey: key })
      if (status === 403) {
        refused.value = true
        failed.push(...targets.slice(index + 1).map((rest) => rest.workflow))
        break
      }
      continue
    }
    done.push(card.workflow)
    failures.value = without(failures.value, card.type)
    await queryClient.cancelQueries({ queryKey: key })
    if (kind === 'save') {
      queryClient.setQueryData<ApiEffectiveWorkflow>(
        key,
        (old) => old && applyDraft(old, card.draft!),
      )
      edits.value = without(edits.value, card.type)
      void queryClient.invalidateQueries({ queryKey: key })
    } else {
      edits.value = without(edits.value, card.type)
      await queryClient.invalidateQueries({ queryKey: key })
    }
  }

  pending.value = false
  action.value = undefined
  if (failed.length) summary.value = { done: list(done), failed: list(failed) }
  else toast.success(t(`settings.workflows.${kind}.done`))
}

const approvalDirty = shallowRef(false)
const guard = useLeaveGuard(
  computed(() => (dirty.value || approvalDirty.value) && !pending.value && auth.isAuthenticated),
  { asksOnUpdate: (to, from) => to.query.tab !== from.query.tab },
)

const dialog = computed(() => {
  const kind = action.value ?? 'save'
  const targets = kind === 'save' ? changed.value : cards.value.filter((card) => card.loaded)
  return {
    title: t(`settings.workflows.${kind}.title`),
    description: t(`settings.workflows.${kind}.description`, {
      names: list(targets.map((card) => card.workflow)),
    }),
    confirm: t(`settings.workflows.${kind}.confirm`),
  }
})
</script>

<template>
  <div
    v-if="query.isPending.value"
    class="grid gap-4"
    role="status"
    :aria-label="t('common.loading')"
    data-testid="workflows-loading"
  >
    <Skeleton class="h-64 rounded-xl" />
    <Skeleton class="h-64 rounded-xl" />
  </div>

  <Alert
    v-else-if="!query.data.value"
    variant="destructive"
    role="alert"
    data-testid="workflows-load-error"
  >
    <CircleAlert aria-hidden="true" />
    <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
      {{ t(workflowErrorKey(query.error.value)) }}
      <Button variant="outline" size="sm" @click="query.refetch()">{{ t('common.retry') }}</Button>
    </AlertDescription>
  </Alert>

  <Empty v-else-if="!workflows.length" class="border py-16" data-testid="workflows-empty">
    <EmptyHeader>
      <EmptyMedia class="size-12 rounded-full bg-muted text-muted-foreground">
        <Workflow class="size-6" aria-hidden="true" />
      </EmptyMedia>
      <EmptyTitle class="text-base">{{ t('settings.workflows.empty.title') }}</EmptyTitle>
      <EmptyDescription>{{ t('settings.workflows.empty.description') }}</EmptyDescription>
    </EmptyHeader>
  </Empty>

  <div v-else class="grid gap-4">
    <Alert v-if="summary" variant="destructive" role="alert" data-testid="workflows-summary">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>
        <p v-if="summary.done">
          {{ t('settings.workflows.summary.done', { names: summary.done }) }}
        </p>
        <p>{{ t('settings.workflows.summary.failed', { names: summary.failed }) }}</p>
      </AlertDescription>
    </Alert>
    <Alert v-if="templates.isError.value" role="status" data-testid="workflows-no-templates">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ t('settings.workflows.documents.noTemplates') }}</AlertDescription>
    </Alert>

    <WorkflowLegend />

    <WorkflowCard
      v-for="card in cards"
      :key="card.type"
      :workflow="card.workflow"
      :effective="card.loaded"
      :draft="card.draft"
      :loading="card.result?.isPending"
      :load-error="card.result?.error"
      :save-error="failures[card.type]"
      :templates="templates.data.value"
      :disabled="pending || refused"
      @retry="card.result?.refetch()"
      @change="change(card.type, $event)"
    />

    <Teleport :to="actions ?? 'body'" :disabled="!actions">
      <Button
        type="button"
        variant="outline"
        shape="pill"
        class="min-h-11 sm:min-h-9"
        :disabled="pending || refused || !cards.some((card) => card.loaded)"
        data-testid="workflows-reset"
        @click="ask('reset')"
      >
        <RotateCcw aria-hidden="true" />{{ t('settings.workflows.reset.button') }}
      </Button>
    </Teleport>

    <!-- Stays in reach on a long page. -->
    <div
      class="sticky bottom-0 z-10 flex flex-wrap items-center justify-end gap-2 border-t bg-workspace py-3"
    >
      <p class="mr-auto text-sm text-muted-foreground" aria-live="polite">
        {{ dirty ? t('settings.workflows.unsaved') : '' }}
      </p>
      <Button
        v-if="dirty"
        type="button"
        variant="outline"
        shape="pill"
        class="min-h-11 sm:min-h-9"
        :disabled="pending"
        data-testid="workflows-discard"
        @click="discard"
      >
        {{ t('settings.workflows.discard') }}
      </Button>
      <Button
        type="button"
        shape="pill"
        class="min-h-11 sm:min-h-9"
        :disabled="!dirty || pending || refused"
        data-testid="workflows-save"
        @click="ask('save')"
      >
        {{ t('settings.workflows.save.button') }}
      </Button>
    </div>
  </div>

  <!-- Below the workflows, as in the old app. -->
  <LeaseApprovalCard class="mt-4" @dirty="approvalDirty = $event" />

  <ReasonDialog
    :open="!!action"
    :title="dialog.title"
    :description="dialog.description"
    :confirm-label="dialog.confirm"
    :pending="pending"
    :error="reasonError"
    @confirm="run"
    @cancel="action = undefined"
  />
  <ConfirmLeaveDialog :open="guard.open.value" @stay="guard.stay" @leave="guard.leave" />
</template>
