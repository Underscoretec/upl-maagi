<script setup lang="ts">
import { FileText } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Switch } from '@/components/ui/switch'
import type { ApiDocumentOutput, ApiTemplateSummary } from './api'
import { useWorkflowNames } from './useWorkflowNames'

/** The documents each step produces: on or off, which template, sent or not. */
const props = defineProps<{
  type: string
  groups: { stage: { id: string }; on: boolean; outputs: ApiDocumentOutput[] }[]
  /** Undefined while loading or when the list could not be loaded. */
  templates?: ApiTemplateSummary[]
  disabled?: boolean
}>()
const emit = defineEmits<{
  change: [stage: string, documentType: string, change: Partial<ApiDocumentOutput>]
}>()

const { t } = useI18n()
const names = useWorkflowNames()

/** The select has no empty value: this one stands for "chosen automatically". */
const AUTOMATIC = 'automatic'
// An invoice and a proforma share templates.
const RELATED: Record<string, string[]> = {
  proposal_invoice: ['proposal_invoice', 'invoice'],
  invoice: ['invoice', 'proposal_invoice'],
}

function options(output: ApiDocumentOutput) {
  const types = RELATED[output.document_type] ?? [output.document_type]
  const list = (props.templates ?? []).filter(
    (template) => template.is_active !== false && types.includes(template.document_type ?? ''),
  )
  const chosen = output.template_id
  // A template that is no longer listed stays visible, so it is not lost unseen.
  if (chosen && !list.some((template) => template.id === chosen)) {
    const known = props.templates?.find((template) => template.id === chosen)
    return [
      { id: chosen, name: known?.name ?? t('settings.workflows.documents.unknownTemplate') },
      ...list,
    ]
  }
  return list
}
</script>

<template>
  <ul class="grid gap-3">
    <li v-for="group in groups" :key="group.stage.id" class="grid gap-2">
      <p class="text-xs font-medium text-muted-foreground">
        {{ t('settings.workflows.documents.when', { step: names.stage(type, group.stage.id) }) }}
        <span v-if="!group.on">({{ t('settings.workflows.documents.stepOff') }})</span>
      </p>
      <div
        v-for="output in group.outputs"
        :key="output.document_type"
        class="grid gap-3 rounded-lg border p-3"
        :data-testid="`workflow-document-${group.stage.id}-${output.document_type}`"
      >
        <label class="flex min-h-6 items-center gap-3">
          <FileText class="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
          <span class="min-w-0 flex-1 text-sm font-medium">
            {{ names.document(output.document_type) }}
          </span>
          <Switch
            :model-value="output.enabled"
            :disabled="disabled || !group.on"
            :data-testid="`document-enabled-${group.stage.id}-${output.document_type}`"
            @update:model-value="
              emit('change', group.stage.id, output.document_type, { enabled: $event })
            "
          />
        </label>

        <div v-if="output.enabled" class="grid gap-3 border-t pt-3">
          <Select
            :model-value="output.template_id ?? AUTOMATIC"
            :disabled="disabled || !group.on || !templates"
            @update:model-value="
              emit('change', group.stage.id, output.document_type, {
                template_id: $event === AUTOMATIC ? undefined : String($event),
              })
            "
          >
            <SelectTrigger
              class="w-full"
              :aria-label="
                t('settings.workflows.documents.templateFor', {
                  name: names.document(output.document_type),
                })
              "
              :data-testid="`document-template-${group.stage.id}-${output.document_type}`"
            >
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem :value="AUTOMATIC">
                {{ t('settings.workflows.documents.automatic') }}
              </SelectItem>
              <SelectItem
                v-for="template in options(output)"
                :key="template.id"
                :value="template.id"
              >
                {{ template.name }}
              </SelectItem>
            </SelectContent>
          </Select>
          <label class="flex min-h-6 items-center justify-between gap-3 text-sm">
            {{ t('settings.workflows.documents.autoSend') }}
            <Switch
              :model-value="!!output.auto_send"
              :disabled="disabled || !group.on"
              :data-testid="`document-send-${group.stage.id}-${output.document_type}`"
              @update:model-value="
                emit('change', group.stage.id, output.document_type, { auto_send: $event })
              "
            />
          </label>
        </div>
      </div>
    </li>
  </ul>
</template>
