<script setup lang="ts">
import { ref } from 'vue'
import { ChevronDown } from 'lucide-vue-next'
import type { Component } from 'vue'

interface Props {
  title: string
  defaultOpen?: boolean
  icon?: Component
}

const props = withDefaults(defineProps<Props>(), {
  defaultOpen: false,
})

const isOpen = ref(props.defaultOpen)

const toggle = () => {
  isOpen.value = !isOpen.value
}
</script>

<template>
  <div class="border border-zinc-200/60 rounded-lg overflow-hidden">
    <button
      type="button"
      @click.stop="toggle"
      class="w-full flex items-center justify-between px-6 py-4 bg-card hover:bg-accent/50 transition-colors"
    >
      <div class="flex items-center gap-3">
        <component v-if="icon" :is="icon" class="w-5 h-5 text-muted-foreground" />
        <h3 class="text-lg font-semibold text-foreground">{{ title }}</h3>
      </div>
      <ChevronDown
        :class="[
          'w-5 h-5 text-muted-foreground transition-transform duration-200',
          isOpen ? 'transform rotate-180' : '',
        ]"
      />
    </button>
    <div class="accordion-body" :class="isOpen ? 'accordion-open' : 'accordion-closed'">
      <div class="overflow-hidden">
        <div class="px-6 py-4 border-t border-zinc-200/60 bg-card">
          <slot />
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.accordion-body {
  display: grid;
  transition: grid-template-rows 300ms ease-in-out;
}

.accordion-open {
  grid-template-rows: 1fr;
}

.accordion-closed {
  grid-template-rows: 0fr;
}

.accordion-body > div {
  min-height: 0;
}
</style>

