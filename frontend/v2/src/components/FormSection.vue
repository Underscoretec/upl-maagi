<script setup lang="ts">
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'

/** A titled block of a long form: "Contact", "Address (optional)"… (a shadcn Card). */
defineProps<{
  title: string
  description?: string
  /** Smaller text and less height, for a form that should fit the screen. */
  compact?: boolean
}>()
</script>

<template>
  <Card :class="compact ? 'gap-3 short:gap-2 short:py-3' : 'py-4 sm:py-6'">
    <CardHeader class="px-4 sm:px-6">
      <CardTitle
        ><h2 :class="compact ? 'text-sm font-medium' : 'text-base font-medium'">
          {{ title }}
        </h2></CardTitle
      >
      <CardDescription v-if="description" :class="compact && 'text-xs'">
        {{ description }}
      </CardDescription>
    </CardHeader>
    <CardContent class="grid gap-4 px-4 sm:px-6" :class="compact && 'short:gap-2'">
      <slot />
    </CardContent>
  </Card>
</template>
