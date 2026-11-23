<script setup lang="ts">
interface Props {
  title: string
  description?: string
  count?: number
  size?: 'sm' | 'md' | 'lg'
}

withDefaults(defineProps<Props>(), {
  size: 'lg',
})

defineSlots<{
  actions?: () => any
  breadcrumb?: () => any
}>()
</script>

<template>
  <div class="mb-6">
    <!-- Breadcrumb slot -->
    <div v-if="$slots.breadcrumb" class="mb-4">
      <slot name="breadcrumb" />
    </div>

    <!-- Header -->
    <div class="flex flex-col sm:flex-row items-start sm:items-center justify-between gap-4">
      <div class="flex-1">
        <h1
          :class="[
            'font-semibold tracking-tight text-zinc-900',
            size === 'sm' && 'text-lg sm:text-xl',
            size === 'md' && 'text-xl sm:text-2xl',
            size === 'lg' && 'text-2xl sm:text-2xl',
          ]"
        >
          {{ title }}
          <span v-if="count !== undefined" class="text-muted-foreground font-normal">
            ({{ count }})
          </span>
        </h1>
        <p v-if="description" class="text-sm text-zinc-500 mt-1">
          {{ description }}
        </p>
      </div>
      <div v-if="$slots.actions" class="flex items-center gap-3">
        <slot name="actions" />
      </div>
    </div>
  </div>
</template>

