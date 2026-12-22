<script setup lang="ts">
/**
 * The frame of every page in AuthLayout: a heading, a line under it, the
 * content, and an optional footer (e.g. "Back to sign in"). No card: the
 * layout's right column is the surface.
 */
defineProps<{ title: string; description?: string }>()
</script>

<template>
  <section class="grid gap-6">
    <header class="grid gap-1.5">
      <h1 class="text-2xl font-semibold tracking-tight" data-testid="auth-title">{{ title }}</h1>
      <p v-if="description" class="text-sm text-muted-foreground" data-testid="auth-description">
        {{ description }}
      </p>
      <slot name="description" />
    </header>
    <slot />
    <footer v-if="$slots.footer" class="flex justify-center">
      <slot name="footer" />
    </footer>
  </section>
</template>
