<script setup lang="ts">
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'

/** A titled block of a long form: "Contact", "Address (optional)"… (a shadcn Card). */
defineProps<{ title: string; description?: string }>()
</script>

<template>
  <Card class="py-4 sm:py-6">
    <CardHeader class="px-4 sm:px-6">
      <CardTitle
        ><h2 class="text-base font-medium">{{ title }}</h2></CardTitle
      >
      <CardDescription v-if="description">{{ description }}</CardDescription>
    </CardHeader>
    <CardContent class="grid gap-4 px-4 sm:px-6">
      <slot />
    </CardContent>
  </Card>
</template>
