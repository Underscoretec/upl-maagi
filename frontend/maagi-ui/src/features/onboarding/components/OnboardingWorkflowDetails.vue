<template>
  <div v-if="show" class="fixed inset-0 z-50 overflow-y-auto">
    <div class="flex items-center justify-center min-h-screen px-4">
      <div class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity" @click="$emit('close')"></div>
      
      <div class="relative bg-white rounded-lg max-w-2xl w-full p-6">
        <h3 class="text-lg font-medium text-gray-900 mb-4">Workflow Details</h3>
        <p class="text-sm text-gray-500">View and manage onboarding workflow details</p>
        
        <div class="mt-6 flex justify-end">
          <button @click="$emit('close')" class="btn-primary">Close</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
defineProps<{
  show: boolean
  workflow?: any
}>()

defineEmits<{
  close: []
}>()
</script>