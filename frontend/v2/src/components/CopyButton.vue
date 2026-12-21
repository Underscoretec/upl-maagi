<script setup lang="ts">
import { Check, Copy } from '@lucide/vue'
import { useClipboard } from '@vueuse/core'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'

/** An icon-only copy button for a value shown next to it (email, phone…). */
const props = defineProps<{ value: string }>()

const { t } = useI18n()
const { copy, copied } = useClipboard({ legacy: true, copiedDuring: 1500 })
</script>

<template>
  <Tooltip>
    <TooltipTrigger as-child>
      <Button
        variant="outline"
        size="icon-xs"
        class="text-muted-foreground"
        :aria-label="t('common.copy.label', { value: props.value })"
        @click.stop="copy(props.value)"
      >
        <Check v-if="copied" class="size-3.5 text-success" aria-hidden="true" />
        <Copy v-else class="size-3.5" aria-hidden="true" />
        <span class="sr-only" aria-live="polite">{{ copied ? t('common.copy.copied') : '' }}</span>
      </Button>
    </TooltipTrigger>
    <TooltipContent>{{ t('common.copy.label', { value: props.value }) }}</TooltipContent>
  </Tooltip>
</template>
