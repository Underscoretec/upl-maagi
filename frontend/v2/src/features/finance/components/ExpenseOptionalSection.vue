<script setup lang="ts">
import { ChevronDown } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible'

/** Fields most expenses do not need, folded until asked for. */
defineProps<{ title: string; description?: string }>()
const open = defineModel<boolean>('open', { default: false })
const { t } = useI18n()
</script>

<template>
  <Collapsible v-model:open="open" class="rounded-lg border">
    <CollapsibleTrigger as-child>
      <Button
        type="button"
        variant="ghost"
        class="h-auto w-full justify-between gap-3 rounded-lg px-4 py-3 text-left font-normal whitespace-normal"
      >
        <span class="grid gap-0.5">
          <span class="text-table font-medium">
            {{ title }}
            <span class="font-normal text-muted-foreground">
              · {{ t('finance.create.optional') }}
            </span>
          </span>
          <span v-if="description" class="text-xs text-muted-foreground">{{ description }}</span>
        </span>
        <ChevronDown
          class="shrink-0 transition-transform motion-reduce:transition-none"
          :class="open && 'rotate-180'"
          aria-hidden="true"
        />
      </Button>
    </CollapsibleTrigger>
    <CollapsibleContent class="grid gap-4 border-t p-4">
      <slot />
    </CollapsibleContent>
  </Collapsible>
</template>
