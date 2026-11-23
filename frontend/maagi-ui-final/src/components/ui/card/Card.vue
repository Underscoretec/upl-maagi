<script setup lang="ts">
import type { HTMLAttributes } from "vue"
import { cn } from "@/lib/utils"

const props = defineProps<{
  class?: HTMLAttributes["class"]
}>()
</script>

<template>
  <div
    data-slot="card"
    :class="
      cn(
        'bg-white text-zinc-900 flex flex-col gap-6 rounded-3xl border border-zinc-100 p-6 shadow-sm',
        props.class,
      )
    "
  >
    <slot />
  </div>
</template>
