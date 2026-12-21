<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import { cn } from 'cn'

const props = withDefaults(
  defineProps<{
    class?: HTMLAttributes['class']
    size?: 'default' | 'sm'
  }>(),
  {
    size: 'default',
  },
)
</script>

<template>
  <!--
    MAAGI change: the app's card surface (border, bg-background, dark:bg-input/10) instead of
    ring-1 + bg-card, and no forced text-sm / overflow-hidden, so every card in the app is this one.
  -->
  <div
    data-slot="card"
    :data-size="size"
    :class="
      cn(
        'border bg-background dark:bg-input/10 text-card-foreground gap-4 rounded-xl py-4 has-data-[slot=card-footer]:pb-0 has-[>img:first-child]:pt-0 data-[size=sm]:gap-3 data-[size=sm]:py-3 data-[size=sm]:has-data-[slot=card-footer]:pb-0 *:[img:first-child]:rounded-t-xl *:[img:last-child]:rounded-b-xl group/card flex flex-col',
        props.class,
      )
    "
  >
    <slot />
  </div>
</template>
