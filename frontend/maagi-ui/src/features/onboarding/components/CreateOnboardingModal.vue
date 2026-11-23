<template>
  <div v-if="show" class="fixed inset-0 z-50 overflow-y-auto">
    <div class="flex items-center justify-center min-h-screen px-4">
      <div class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity" @click="$emit('close')"></div>
      
      <div class="relative bg-white rounded-lg max-w-md w-full p-6">
        <h3 class="text-lg font-medium text-gray-900 mb-4">Create Onboarding Workflow</h3>
        <p class="text-sm text-gray-500 mb-4">Start a new tenant onboarding process</p>
        
        <div class="space-y-4">
          <div>
            <label class="block text-sm font-medium text-gray-700">Tenant Name</label>
            <input type="text" class="mt-1 block w-full rounded-md border-gray-300 shadow-sm" />
          </div>
          
          <div>
            <label class="block text-sm font-medium text-gray-700">Property</label>
            <select class="mt-1 block w-full rounded-md border-gray-300 shadow-sm">
              <option>Select a property</option>
            </select>
          </div>
        </div>
        
        <div class="mt-6 flex justify-end space-x-3">
          <button @click="$emit('close')" class="btn-outline">Cancel</button>
          <button @click="$emit('create')" class="btn-primary">Create</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
defineProps<{
  show: boolean
}>()

defineEmits<{
  close: []
  create: []
}>()
</script>