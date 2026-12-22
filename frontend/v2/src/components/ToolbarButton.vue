<script setup lang="ts">
import { Button } from '@/components/ui/button'

/**
 * The one button of list toolbars: filter pills, sort, refresh, export, "Add …".
 * The shadcn Button at the compact `toolbar` size (32 px, 13 px text, small icons),
 * so every toolbar row lines up. `active` outlines it in the primary colour while a
 * filter applies. Everything else (data-testid, disabled, aria-*, as-child, clicks)
 * goes to the Button, so it works inside menu and popover triggers.
 */
withDefaults(
  defineProps<{
    variant?: 'outline' | 'default' | 'ghost'
    /** A filter or sort applies: outlined in the primary colour. */
    active?: boolean
  }>(),
  { variant: 'outline', active: false },
)
</script>

<template>
  <Button
    :variant="variant"
    size="toolbar"
    :class="active && 'border-primary text-foreground ring-1 ring-primary'"
    :data-active="active ? '' : undefined"
  >
    <slot />
  </Button>
</template>
