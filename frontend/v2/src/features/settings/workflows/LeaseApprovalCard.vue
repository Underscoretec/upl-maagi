<script setup lang="ts">
import { computed, shallowRef, watch } from 'vue'
import { CircleAlert } from '@lucide/vue'
import { useQuery, useQueryClient } from '@tanstack/vue-query'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'
import { z } from 'zod'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { FormControl, FormField, FormItem } from '@/components/ui/form'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import { Skeleton } from '@/components/ui/skeleton'
import { useToast } from '@/composables/useToast'
import { isApiError } from '@/lib/api'
import { cn } from '@/lib/utils'
import { toTypedSchema } from '@/lib/zodSchema'
import { getEffectiveConfig, setConfig, workflowKeys } from './api'
import { workflowErrorKey, workflowSaveErrorKey } from './errors'
import ReasonDialog from './ReasonDialog.vue'

/** Whether a lease on unusual terms waits for the agency owner's approval. */
const emit = defineEmits<{ dirty: [dirty: boolean] }>()

const KEY = 'approvals.lease_terms.mode'
const MODES = ['any_change', 'off'] as const
type Mode = (typeof MODES)[number]

const { t } = useI18n()
const toast = useToast()
const queryClient = useQueryClient()

const query = useQuery({
  queryKey: workflowKeys.config(),
  queryFn: async ({ signal }) => (await getEffectiveConfig(signal)) ?? {},
})
/** Undefined for a value this app does not know: shown as not chosen, never replaced by itself. */
const saved = computed<Mode | undefined>(() => {
  const value = query.data.value?.knobs?.find((knob) => knob.key === KEY)?.value
  return MODES.find((mode) => mode === value)
})

const schema = z.object({ mode: z.enum(MODES).optional() })
const { resetForm, values } = useForm({ validationSchema: toTypedSchema(schema) })

const dirty = computed(() => !!values.mode && values.mode !== saved.value)
watch(dirty, (value) => emit('dirty', value))
watch(
  () => query.data.value,
  () => {
    if (!dirty.value) resetForm({ values: { mode: saved.value } })
  },
  { immediate: true },
)

const asking = shallowRef(false)
const pending = shallowRef(false)
const reasonError = shallowRef('')
const failure = shallowRef('')
const refused = shallowRef(false)

function ask() {
  reasonError.value = ''
  asking.value = true
}

async function save(reason: string) {
  const mode = values.mode
  if (pending.value || !mode) return
  pending.value = true
  reasonError.value = ''
  failure.value = ''
  try {
    await setConfig(KEY, mode, reason)
  } catch (error) {
    const message = workflowSaveErrorKey(error)
    if (message.endsWith('.reason')) {
      reasonError.value = message
      return
    }
    failure.value = message
    asking.value = false
    if (isApiError(error) && error.status === 403) refused.value = true
    if (isApiError(error) && error.status === 400) void query.refetch()
    return
  } finally {
    pending.value = false
  }
  asking.value = false
  await queryClient.cancelQueries({ queryKey: workflowKeys.config() })
  queryClient.setQueryData(workflowKeys.config(), { knobs: [{ key: KEY, value: mode }] })
  resetForm({ values: { mode } })
  emit('dirty', false)
  toast.success(t('settings.workflows.approval.done'))
  void query.refetch()
}
</script>

<template>
  <section
    class="rounded-xl border bg-card"
    aria-labelledby="lease-approval"
    data-testid="lease-approval"
  >
    <header class="grid gap-1 border-b p-5">
      <h2 id="lease-approval" class="text-base font-semibold">
        {{ t('settings.workflows.approval.title') }}
      </h2>
      <p class="text-sm text-muted-foreground">
        {{ t('settings.workflows.approval.description') }}
      </p>
    </header>

    <div v-if="query.isPending.value" class="p-5"><Skeleton class="h-32" /></div>

    <div v-else-if="!query.data.value" class="p-5">
      <Alert variant="destructive" role="alert">
        <CircleAlert aria-hidden="true" />
        <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
          {{ t(workflowErrorKey(query.error.value)) }}
          <Button variant="outline" size="sm" data-testid="approval-retry" @click="query.refetch()">
            {{ t('common.retry') }}
          </Button>
        </AlertDescription>
      </Alert>
    </div>

    <template v-else>
      <div class="grid gap-3 p-5">
        <Alert v-if="failure" variant="destructive" role="alert" data-testid="approval-error">
          <CircleAlert aria-hidden="true" />
          <AlertDescription>{{ t(failure) }}</AlertDescription>
        </Alert>
        <p id="lease-approval-question" class="text-sm font-medium">
          {{ t('settings.workflows.approval.question') }}
        </p>
        <p v-if="!saved" class="text-sm text-muted-foreground" data-testid="approval-unset">
          {{ t('settings.workflows.approval.unset') }}
        </p>
        <FormField v-slot="{ componentField }" name="mode">
          <FormItem>
            <FormControl>
              <RadioGroup
                v-bind="componentField"
                class="grid gap-3"
                aria-labelledby="lease-approval-question"
                :disabled="pending || refused"
              >
                <label
                  v-for="mode in MODES"
                  :key="mode"
                  :class="
                    cn(
                      'flex cursor-pointer items-start gap-3 rounded-lg border p-3',
                      values.mode === mode && 'border-primary bg-primary/10',
                    )
                  "
                >
                  <RadioGroupItem :value="mode" class="mt-0.5" :data-testid="`approval-${mode}`" />
                  <span class="grid gap-0.5">
                    <span class="text-sm font-medium">
                      {{ t(`settings.workflows.approval.modes.${mode}.label`) }}
                    </span>
                    <span class="text-sm text-muted-foreground">
                      {{ t(`settings.workflows.approval.modes.${mode}.help`) }}
                    </span>
                  </span>
                </label>
              </RadioGroup>
            </FormControl>
          </FormItem>
        </FormField>
      </div>
      <div class="flex justify-end border-t px-5 py-3">
        <Button
          type="button"
          shape="pill"
          class="min-h-11 sm:min-h-9"
          :disabled="!dirty || pending || refused"
          data-testid="approval-save"
          @click="ask"
        >
          {{ t('settings.workflows.approval.save') }}
        </Button>
      </div>
    </template>

    <ReasonDialog
      :open="asking"
      :title="t('settings.workflows.approval.confirmTitle')"
      :description="t('settings.workflows.approval.confirmText')"
      :confirm-label="t('settings.workflows.save.confirm')"
      :pending="pending"
      :error="reasonError"
      @confirm="save"
      @cancel="asking = false"
    />
  </section>
</template>
