<template>
  <div v-if="show" class="fixed inset-0 z-50 overflow-y-auto">
    <div class="flex items-center justify-center min-h-screen px-4">
      <div class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity" @click="$emit('close')"></div>
      
      <div class="relative bg-white rounded-lg max-w-md w-full p-6">
        <h3 class="text-lg font-medium text-gray-900 mb-4">Notification Preferences</h3>
        
        <div class="space-y-4">
          <div>
            <label class="flex items-center">
              <input type="checkbox" class="rounded border-gray-300 text-primary-600" />
              <span class="ml-2 text-sm text-gray-700">Email notifications</span>
            </label>
          </div>
          
          <div>
            <label class="flex items-center">
              <input type="checkbox" class="rounded border-gray-300 text-primary-600" />
              <span class="ml-2 text-sm text-gray-700">In-app notifications</span>
            </label>
          </div>
          
          <div>
            <label class="flex items-center">
              <input type="checkbox" class="rounded border-gray-300 text-primary-600" />
              <span class="ml-2 text-sm text-gray-700">Push notifications</span>
            </label>
          </div>
        </div>
        
        <div class="mt-6 flex justify-end space-x-3">
          <button @click="$emit('close')" class="btn-outline">Cancel</button>
          <button @click="$emit('save')" class="btn-primary">Save</button>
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
  save: []
}>()
</script>