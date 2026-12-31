<script setup lang="ts">
import { computed } from 'vue'
import type { RouteLocationRaw } from 'vue-router'

import { useCanOpen } from '../composables/useCanOpen'

/** A labelled figure; a link only when there is a page the person may open. */
const props = defineProps<{ to?: RouteLocationRaw }>()

const canOpen = useCanOpen()
const link = computed(() => (props.to && canOpen(props.to) ? props.to : undefined))
</script>

<template>
  <component
    :is="link ? 'RouterLink' : 'div'"
    v-bind="link ? { to: link } : {}"
    class="flex min-w-0 items-center gap-2 rounded-md px-1 py-1 text-sm outline-none"
    :class="link && 'hover:bg-muted/50 focus-visible:ring-3 focus-visible:ring-ring/50'"
  >
    <slot />
  </component>
</template>
