<script setup lang="ts">
import { computed, shallowRef, watch } from 'vue'
import { useQuery } from '@tanstack/vue-query'

import { LIGHT_PAGE, toHex } from '@/lib/brand'
import { brandKeys, getBrand } from './api'

/** The agency's mark: its logo, or the first letter of its name while there is none. */
defineProps<{ name: string }>()

// The same query as the workspace colour's: a saved or reset logo shows here too.
const { data, refetch } = useQuery({
  queryKey: brandKeys.current(),
  queryFn: async ({ signal }) => (await getBrand(signal)) ?? null,
})
const src = computed(() => data.value?.logo_url || '')

const broken = shallowRef(false)
watch(src, () => (broken.value = false))

// A signed link lasts an hour: ask for a new one once, not for ever.
let renewed = false
function onError() {
  broken.value = true
  if (renewed) return
  renewed = true
  void refetch()
}

// Logos are drawn for paper: a light ground keeps a dark one visible in dark mode.
const paper = toHex(LIGHT_PAGE)
</script>

<template>
  <span
    v-if="src && !broken"
    class="flex aspect-square size-8 shrink-0 items-center justify-center overflow-hidden rounded-lg border p-0.5"
    :style="{ backgroundColor: paper }"
    aria-hidden="true"
  >
    <img
      :src="src"
      alt=""
      class="max-h-full max-w-full object-contain"
      data-testid="agency-logo"
      @error="onError"
      @load="renewed = false"
    />
  </span>
  <span
    v-else
    class="flex aspect-square size-8 shrink-0 items-center justify-center rounded-lg bg-primary font-semibold text-primary-foreground"
    aria-hidden="true"
    data-testid="agency-initial"
  >
    {{ name.charAt(0).toUpperCase() }}
  </span>
</template>
