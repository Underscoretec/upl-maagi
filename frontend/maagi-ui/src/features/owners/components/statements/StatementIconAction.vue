<!--
  StatementIconAction — an icon-only row action (link or button) with its label
  as tooltip and accessible name, so statement rows stay compact and alike.
-->
<template>
  <router-link
    v-if="to"
    :to="to"
    :title="label"
    :aria-label="label"
    class="inline-flex h-9 w-9 items-center justify-center rounded-md text-gray-500 hover:bg-gray-100 hover:text-primary-700 focus:outline-none focus:ring-2 focus:ring-primary-500"
  >
    <component :is="icon" class="h-5 w-5" aria-hidden="true" />
  </router-link>
  <button
    v-else
    type="button"
    :title="label"
    :aria-label="label"
    :disabled="disabled"
    class="inline-flex h-9 w-9 items-center justify-center rounded-md text-gray-500 hover:bg-gray-100 hover:text-primary-700 focus:outline-none focus:ring-2 focus:ring-primary-500 disabled:cursor-not-allowed disabled:opacity-40"
    @click="$emit('click')"
  >
    <component :is="icon" class="h-5 w-5" aria-hidden="true" />
  </button>
</template>

<script setup lang="ts">
import type { Component } from 'vue'
import type { RouteLocationRaw } from 'vue-router'

defineProps<{ icon: Component; label: string; to?: RouteLocationRaw; disabled?: boolean }>()
defineEmits<{ (e: 'click'): void }>()
</script>
