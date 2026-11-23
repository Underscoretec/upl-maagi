<script setup lang="ts">
defineProps<{
  required?: boolean
}>()
</script>

<template>
  <span v-if="required" class="text-red-500 ml-1">*</span>
</template>


