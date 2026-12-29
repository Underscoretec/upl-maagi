<script setup lang="ts">
import { computed } from 'vue'
import { Info } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import type { ApiTemplate } from '../../api'
import { isCustomisable, isGenerated, kindKey, type DocumentKind } from '../../catalog'
import type { DocSpec } from '../../design/spec'
import CopyTemplateAction from '../CopyTemplateAction.vue'

/**
 * What an agency must know before changing this template: a platform
 * template is copied first; some documents keep the platform's template; some
 * are not made by the app yet.
 */
const props = defineProps<{ template: ApiTemplate; kind?: DocumentKind; spec?: DocSpec }>()

const { t } = useI18n()

const notes = computed(() => {
  const kind = props.kind
  if (!kind) return [t('templates.notes.unknownKind')]
  const out: string[] = []
  if (!isGenerated(kind)) out.push(t('templates.notes.notGenerated'))
  else if (kind.variant) out.push(t('templates.notes.variant'))
  else if (props.template.is_system_template) out.push(t('templates.notes.platform'))
  if (props.spec?.noteKey) out.push(t(props.spec.noteKey))
  return out
})
const canCopy = computed(
  () => props.template.is_system_template && !!props.kind && isCustomisable(props.kind),
)
const kindName = computed(() =>
  props.kind ? t(`templates.kinds.${kindKey(props.kind)}.name`) : '',
)
</script>

<template>
  <Alert v-if="notes.length" data-testid="template-notice">
    <Info />
    <AlertDescription class="grid gap-2">
      <p v-for="note in notes" :key="note">{{ note }}</p>
      <CopyTemplateAction
        v-if="canCopy"
        :template="template"
        :kind-name="kindName"
        class="justify-self-start"
      />
    </AlertDescription>
  </Alert>
</template>
