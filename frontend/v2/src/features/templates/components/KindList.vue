<script setup lang="ts">
import { computed } from 'vue'
import { Mail, FileText } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'
import type { ApiTemplate } from '../api'
import { DOCUMENT_KINDS, GROUP_ORDER, isGenerated, kindKey, templateInUse } from '../catalog'

/** The kinds of document, by group, with whose template each one uses. */
const props = defineProps<{ templates: ApiTemplate[]; selected: string }>()
const emit = defineEmits<{ select: [kindId: string] }>()

const { t } = useI18n()

const groups = computed(() =>
  GROUP_ORDER.map((group) => ({
    group,
    kinds: DOCUMENT_KINDS.filter((kind) => kind.group === group).map((kind) => {
      const inUse = templateInUse(props.templates, kind)
      const status = !isGenerated(kind)
        ? 'notGenerated'
        : inUse && !inUse.is_system_template
          ? 'own'
          : 'platform'
      return { kind, status }
    }),
  })),
)
</script>

<template>
  <nav
    class="grid content-start gap-4"
    :aria-label="t('templates.tab.kinds')"
    data-testid="template-kinds"
  >
    <section v-for="g in groups" :key="g.group" class="grid gap-1">
      <h2 class="px-2 text-xs font-semibold tracking-wide text-muted-foreground uppercase">
        {{ t(`templates.groups.${g.group}`) }}
      </h2>
      <Button
        v-for="{ kind, status } in g.kinds"
        :key="kind.id"
        variant="ghost"
        :class="
          cn(
            'h-auto justify-start gap-2.5 px-2 py-2 text-left',
            selected === kind.id && 'bg-accent text-accent-foreground',
          )
        "
        :aria-current="selected === kind.id ? 'true' : undefined"
        :data-testid="`template-kind-${kind.id}`"
        @click="emit('select', kind.id)"
      >
        <component
          :is="kind.kind === 'message' ? Mail : FileText"
          class="size-4 shrink-0 text-muted-foreground"
          aria-hidden="true"
        />
        <span class="grid min-w-0">
          <span class="truncate text-sm font-medium">{{
            t(`templates.kinds.${kindKey(kind)}.name`)
          }}</span>
          <span
            :class="
              cn(
                'truncate text-xs font-normal',
                status === 'own' ? 'text-success' : 'text-muted-foreground',
              )
            "
          >
            {{ t(`templates.tab.kindStatus.${status}`) }}
          </span>
        </span>
      </Button>
    </section>
  </nav>
</template>
