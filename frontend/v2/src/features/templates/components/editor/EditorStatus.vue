<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

import { Badge } from '@/components/ui/badge'
import type { ApiTemplate } from '../../api'

/** Where the template stands: in use, published, or changes not published yet. */
const props = defineProps<{
  template: ApiTemplate
  latestId?: string
  dirty: boolean
}>()

const { t } = useI18n()

const badges = computed(() => {
  const out: { key: string; variant: 'success' | 'info' | 'warning' | 'muted' }[] = []
  const tpl = props.template
  if (tpl.is_system_template) out.push({ key: 'platform', variant: 'muted' })
  else if (tpl.is_default) out.push({ key: 'inUse', variant: 'success' })
  if (!tpl.is_system_template) {
    if (!tpl.current_version_id) out.push({ key: 'neverPublished', variant: 'warning' })
    else if (props.latestId && props.latestId !== tpl.current_version_id)
      out.push({ key: 'draftWaiting', variant: 'info' })
    else out.push({ key: 'published', variant: 'muted' })
  }
  if (props.dirty) out.push({ key: 'unsaved', variant: 'warning' })
  return out
})
</script>

<template>
  <span class="flex flex-wrap items-center gap-1.5" data-testid="template-status">
    <Badge v-for="badge in badges" :key="badge.key" :variant="badge.variant">
      {{ t(`templates.status.${badge.key}`) }}
    </Badge>
  </span>
</template>
