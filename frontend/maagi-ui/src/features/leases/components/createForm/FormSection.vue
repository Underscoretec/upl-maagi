<template>
  <section
    class="overflow-hidden rounded-lg border border-slate-200 bg-white"
    :data-testid="testid"
    :aria-labelledby="headingId"
  >
    <header class="flex items-center gap-2.5 border-b border-slate-200 bg-[#f3f6fc] px-4 py-2">
      <span class="text-blue-600"><FormIcon :name="icon" size="h-5 w-5" /></span>
      <h2 :id="headingId" class="text-[15px] font-bold text-slate-900">{{ title }}</h2>
      <span v-if="subtitle" class="truncate text-[12px] text-slate-500">{{ subtitle }}</span>
      <span v-if="badge" class="rounded-full bg-green-50 px-1.5 py-px text-[9.5px] font-bold text-green-700">
        {{ badge }}
      </span>
    </header>
    <div class="px-4 py-3"><slot /></div>
  </section>
</template>

<script setup lang="ts">
import { useId } from 'vue'
import FormIcon, { type FormIconName } from './FormIcon.vue'

defineProps<{ title: string; icon: FormIconName; testid?: string; badge?: string; subtitle?: string }>()
const headingId = `fs-${useId()}`
</script>
