<!--
  AssignTaskModal — reassign a task to another team member (or self).

  Small picker over GET /api/v1/users (useTeamMembers) → PATCH /tasks/:id
  {action: assign}. Emits `assigned` with the updated task, or `close`.
-->
<template>
  <div class="fixed inset-0 z-50 overflow-y-auto" role="dialog" aria-modal="true" aria-labelledby="assign-task-title">
    <div class="flex items-end justify-center min-h-screen px-4 pt-4 pb-20 text-center sm:block sm:p-0">
      <div class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity" aria-hidden="true" @click="$emit('close')" />
      <span class="hidden sm:inline-block sm:align-middle sm:h-screen" aria-hidden="true">&#8203;</span>

      <div class="relative inline-block px-4 pt-5 pb-4 text-left align-bottom bg-white rounded-lg shadow-xl transform transition-all sm:my-8 sm:align-middle sm:max-w-md sm:w-full sm:p-6">
        <h3 id="assign-task-title" class="text-lg font-medium leading-6 text-gray-900">
          {{ t('home.myWork.assign.title') }}
        </h3>
        <p class="mt-1 text-sm text-gray-500 truncate">{{ taskTitle(task, t) }}</p>

        <div class="mt-4">
          <label for="assign-member" class="block text-sm font-medium text-gray-700">
            {{ t('home.myWork.assign.assignTo') }}
          </label>
          <select id="assign-member" v-model="selectedId" class="form-input mt-1 w-full">
            <option :value="currentUserId">{{ t('home.myWork.newTask.fields.assigneeMe') }}</option>
            <option v-for="m in otherMembers" :key="m.id" :value="m.id">{{ m.name }}</option>
          </select>
        </div>

        <p v-if="error" class="mt-3 text-sm text-red-600">{{ error }}</p>

        <div class="mt-5 sm:mt-4 sm:flex sm:flex-row-reverse gap-3">
          <button
            type="button"
            class="btn btn-primary w-full sm:w-auto disabled:opacity-50 disabled:cursor-not-allowed"
            :disabled="!canSubmit"
            @click="submit"
          >
            {{ submitting ? t('home.myWork.assign.saving') : t('home.myWork.assign.save') }}
          </button>
          <button type="button" class="btn btn-outline w-full sm:w-auto mt-3 sm:mt-0" :disabled="submitting" @click="$emit('close')">
            {{ t('common.cancel') }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores/auth'
import { useTeamMembers } from '@/composables/useTeamMembers'
import { tasksApi, type Task } from '@/services/tasksApi'
import { taskTitle } from '../utils/taskDisplay'

const props = defineProps<{ task: Task }>()
const emit = defineEmits<{
  (e: 'assigned', task: Task): void
  (e: 'close'): void
}>()

const { t } = useI18n()
const authStore = useAuthStore()
const { members, load: loadMembers } = useTeamMembers()

const currentUserId = computed(() => authStore.user?.id ?? '')
const otherMembers = computed(() => members.value.filter((m) => m.id !== currentUserId.value))

const selectedId = ref(props.task.assignee_user_id || currentUserId.value)
const submitting = ref(false)
const error = ref<string | null>(null)

const canSubmit = computed(() => !submitting.value && !!selectedId.value && selectedId.value !== props.task.assignee_user_id)

onMounted(loadMembers)

const submit = async () => {
  if (!canSubmit.value) return
  submitting.value = true
  error.value = null
  try {
    const updated = await tasksApi.assignTask(props.task.id, selectedId.value)
    emit('assigned', updated)
  } catch (err) {
    console.error('[AssignTaskModal] Failed to reassign task:', err)
    error.value = err instanceof Error ? err.message : String(err)
  } finally {
    submitting.value = false
  }
}
</script>
