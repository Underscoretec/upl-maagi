<script setup lang="ts">
/**
 * ⚠️ CUSTOM LABEL COMPONENT - NOT USING SHADCN/REKA-UI ⚠️
 *
 * This component has been refactored to use native HTML <label>
 * instead of Shadcn's reka-ui Label component.
 *
 * REASON: Fixed reactivity issues with i18n translations where
 * reka-ui components were showing [object Object].
 *
 * USAGE:
 * <Label for="email">{{ t('form.email') }}</Label>
 *
 * Props:
 * - for: string (id of the input element)
 * - class: additional CSS classes
 */
import type { HTMLAttributes } from 'vue'
import { cn } from '@/lib/utils'

interface Props {
  for?: string
  class?: HTMLAttributes['class']
}

const props = defineProps<Props>()
</script>

<template>
  <label
    :for="props.for"
    :class="
      cn(
        'flex items-center gap-2 text-sm leading-none font-medium select-none peer-disabled:cursor-not-allowed peer-disabled:opacity-50',
        props.class,
      )
    "
  >
    <slot />
  </label>
</template>
