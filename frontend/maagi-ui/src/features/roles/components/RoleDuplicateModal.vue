<template>
  <div class="fixed inset-0 z-50 overflow-y-auto">
    <div class="flex items-end justify-center min-h-screen pt-4 px-4 pb-20 text-center sm:block sm:p-0">
      <!-- Background overlay -->
      <div
        class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity"
        @click="handleCancel"
      ></div>

      <!-- Center the modal -->
      <span class="hidden sm:inline-block sm:align-middle sm:h-screen" aria-hidden="true">&#8203;</span>

      <!-- Modal panel -->
      <div class="relative inline-block align-bottom bg-white rounded-lg px-4 pt-5 pb-4 text-left overflow-hidden shadow-xl transform transition-all sm:my-8 sm:align-middle sm:max-w-lg sm:w-full sm:p-6">
        <div>
          <!-- Icon -->
          <div class="mx-auto flex items-center justify-center h-12 w-12 rounded-full bg-primary-100">
            <DocumentDuplicateIcon class="h-6 w-6 text-primary-600" />
          </div>

          <!-- Content -->
          <div class="mt-3 text-center sm:mt-5">
            <h3 class="text-lg font-medium text-gray-900" id="modal-title">
              Duplicate Role
            </h3>

            <div class="mt-2">
              <p class="text-sm text-gray-500">
                Create a copy of "{{ role?.name }}" with a new name.
              </p>

              <!-- Role Info -->
              <div v-if="role" class="mt-4 p-3 bg-gray-50 rounded-md">
                <div class="flex items-center justify-center">
                  <div
                    class="h-10 w-10 rounded-lg flex items-center justify-center text-white font-bold flex-shrink-0"
                    :style="{ backgroundColor: role.color }"
                  >
                    {{ role.name.charAt(0).toUpperCase() }}
                  </div>
                  <div class="ml-3 text-left">
                    <p class="text-sm font-medium text-gray-900">{{ role.name }}</p>
                    <p class="text-sm text-gray-500">
                      {{ role.permissions.length }} {{ role.permissions.length === 1 ? 'permission' : 'permissions' }}
                    </p>
                  </div>
                </div>
              </div>

              <!-- Input Field -->
              <div class="mt-4">
                <label for="role-name" class="block text-sm font-medium text-gray-700 text-left">
                  New Role Name
                </label>
                <input
                  id="role-name"
                  v-model="newRoleName"
                  ref="nameInput"
                  type="text"
                  class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
                  placeholder="Enter role name"
                  @keyup.enter="handleConfirm"
                  @keyup.esc="handleCancel"
                />
                <p v-if="errorMessage" class="mt-2 text-sm text-red-600">
                  {{ errorMessage }}
                </p>
              </div>
            </div>
          </div>
        </div>

        <!-- Actions -->
        <div class="mt-5 sm:mt-6 sm:grid sm:grid-cols-2 sm:gap-3 sm:grid-flow-row-dense">
          <button
            type="button"
            @click="handleConfirm"
            :disabled="!newRoleName.trim() || isDuplicating"
            class="w-full inline-flex justify-center rounded-md border border-transparent shadow-sm px-4 py-2 bg-primary-600 text-base font-medium text-white hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 sm:col-start-2 sm:text-sm disabled:opacity-50 disabled:cursor-not-allowed"
          >
            <span v-if="!isDuplicating">Duplicate Role</span>
            <span v-else class="flex items-center">
              <svg class="animate-spin -ml-1 mr-3 h-5 w-5 text-white" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
              </svg>
              Duplicating...
            </span>
          </button>

          <button
            type="button"
            @click="handleCancel"
            :disabled="isDuplicating"
            class="mt-3 w-full inline-flex justify-center rounded-md border border-gray-300 shadow-sm px-4 py-2 bg-white text-base font-medium text-gray-700 hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 sm:mt-0 sm:col-start-1 sm:text-sm disabled:opacity-50 disabled:cursor-not-allowed"
          >
            Cancel
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, nextTick } from 'vue'
import { DocumentDuplicateIcon } from '@heroicons/vue/24/outline'
import type { Role } from '@/types/user'

interface Props {
  role: Role | null
  isDuplicating?: boolean
}

interface Emits {
  (e: 'confirm', name: string): void
  (e: 'cancel'): void
}

const props = defineProps<Props>()
const emit = defineEmits<Emits>()

const newRoleName = ref('')
const errorMessage = ref('')
const nameInput = ref<HTMLInputElement>()

// Initialize with suggested name
onMounted(() => {
  if (props.role) {
    newRoleName.value = `${props.role.name} (Copy)`
  }

  // Focus input after modal is rendered
  nextTick(() => {
    nameInput.value?.focus()
    nameInput.value?.select()
  })
})

const handleConfirm = () => {
  const trimmedName = newRoleName.value.trim()

  if (!trimmedName) {
    errorMessage.value = 'Role name is required'
    return
  }

  if (trimmedName.length < 3) {
    errorMessage.value = 'Role name must be at least 3 characters'
    return
  }

  errorMessage.value = ''
  emit('confirm', trimmedName)
}

const handleCancel = () => {
  emit('cancel')
}
</script>
