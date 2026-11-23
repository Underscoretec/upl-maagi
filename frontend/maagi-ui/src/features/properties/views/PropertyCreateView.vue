<template>
  <div class="p-6">
    <PropertyCreationWizard :owner-id="ownerId" />
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import PropertyCreationWizard from '../components/PropertyCreationWizard.vue'

const route = useRoute()

// Get ownerId from route params if provided
const ownerId = computed(() => {
  const id = route.params.ownerId
  return typeof id === 'string' ? id : undefined
})
</script>
