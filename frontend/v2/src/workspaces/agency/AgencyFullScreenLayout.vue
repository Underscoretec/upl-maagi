<script setup lang="ts">
import { useAgencyContext } from './useAgencyContext'

/**
 * Agency pages that need the whole screen (the document template editor):
 * no sidebar or top bar, but the same agency context as AgencyLayout.
 */
useAgencyContext()
</script>

<template>
  <div class="min-h-dvh bg-workspace">
    <RouterView />
  </div>
</template>
