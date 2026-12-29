<!--
  NewTaskModal — create a task from the My Work board.

  Thin form over POST /api/v1/tasks (tasksApi.createTask). Title is the only
  required field; category/priority/assignee default (Medium priority, self
  assignee). The optional due date is normalised to RFC3339. The submit button
  stays disabled until Title is populated. Emits `created` with the new task on
  success and `close` on dismiss.
-->
<template>
  <div class="fixed inset-0 z-50 overflow-y-auto" role="dialog" aria-modal="true" aria-labelledby="new-task-title">
    <div class="flex items-end justify-center min-h-screen px-4 pt-4 pb-20 text-center sm:block sm:p-0">
      <div class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity" aria-hidden="true" @click="$emit('close')" />
      <span class="hidden sm:inline-block sm:align-middle sm:h-screen" aria-hidden="true">&#8203;</span>

      <div class="relative inline-block px-4 pt-5 pb-4 text-left align-bottom bg-white rounded-lg shadow-xl transform transition-all sm:my-8 sm:align-middle sm:max-w-lg sm:w-full sm:p-6">
        <h3 id="new-task-title" class="text-lg font-medium leading-6 text-gray-900">
          {{ t('home.myWork.newTask.title') }}
        </h3>

        <form class="mt-4 space-y-4" @submit.prevent="submit">
          <div>
            <label for="task-title" class="block text-sm font-medium text-gray-700">
              {{ t('home.myWork.newTask.fields.title') }} <span class="text-red-500" aria-hidden="true">*</span>
            </label>
            <input
              id="task-title"
              v-model="form.title"
              type="text"
              required
              maxlength="200"
              class="form-input mt-1 w-full"
              :placeholder="t('home.myWork.newTask.fields.titlePlaceholder')"
            />
          </div>

          <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div>
              <label for="task-category" class="block text-sm font-medium text-gray-700">
                {{ t('home.myWork.newTask.fields.category') }}
              </label>
              <select id="task-category" v-model="form.category" class="form-input mt-1 w-full">
                <option v-for="c in categories" :key="c" :value="c">{{ t(`home.myWork.categories.${c}`) }}</option>
              </select>
            </div>
            <div>
              <label for="task-priority" class="block text-sm font-medium text-gray-700">
                {{ t('home.myWork.newTask.fields.priority') }}
              </label>
              <select id="task-priority" v-model="form.priority" class="form-input mt-1 w-full">
                <option v-for="p in priorities" :key="p" :value="p">{{ t(`home.myWork.priorities.${p}`) }}</option>
              </select>
            </div>
          </div>

          <div>
            <label for="task-assignee" class="block text-sm font-medium text-gray-700">
              {{ t('home.myWork.newTask.fields.assignee') }}
            </label>
            <select id="task-assignee" v-model="form.assigneeUserId" class="form-input mt-1 w-full">
              <option :value="currentUserId">{{ t('home.myWork.newTask.fields.assigneeMe') }}</option>
              <option v-for="m in otherMembers" :key="m.id" :value="m.id">{{ m.name }}</option>
            </select>
          </div>

          <div>
            <label for="task-due" class="block text-sm font-medium text-gray-700">
              {{ t('home.myWork.newTask.fields.dueDate') }}
            </label>
            <input id="task-due" v-model="form.dueDate" type="date" class="form-input mt-1 w-full" />
          </div>

          <div>
            <label for="task-desc" class="block text-sm font-medium text-gray-700">
              {{ t('home.myWork.newTask.fields.description') }}
            </label>
            <textarea id="task-desc" v-model="form.description" rows="3" maxlength="2000" class="form-input mt-1 w-full" />
          </div>

          <p v-if="error" class="text-sm text-red-600">{{ error }}</p>

          <div class="mt-5 sm:mt-4 sm:flex sm:flex-row-reverse gap-3">
            <button
              type="submit"
              class="btn btn-primary w-full sm:w-auto disabled:opacity-50 disabled:cursor-not-allowed"
              :disabled="!canSubmit"
            >
              {{ submitting ? t('home.myWork.newTask.creating') : t('home.myWork.newTask.create') }}
            </button>
            <button type="button" class="btn btn-outline w-full sm:w-auto mt-3 sm:mt-0" :disabled="submitting" @click="$emit('close')">
              {{ t('common.cancel') }}
            </button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { reactive, ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores/auth'
import { useTeamMembers } from '@/composables/useTeamMembers'
import { tasksApi, type Task, type TaskCategory, type TaskPriority } from '@/services/tasksApi'
import { toRFC3339 } from '@/utils/date'

const props = defineProps<{
  /** Pre-selected category (a task added on a tax file is a tax task). */
  category?: TaskCategory
  /** The record the task is about (for example tax_file and its id). */
  relatedEntityType?: string
  relatedEntityId?: string
}>()

const emit = defineEmits<{
  (e: 'created', task: Task): void
  (e: 'close'): void
}>()

const { t } = useI18n()
const authStore = useAuthStore()
const { members, load: loadMembers } = useTeamMembers()

const currentUserId = computed(() => authStore.user?.id ?? '')
const otherMembers = computed(() => members.value.filter((m) => m.id !== currentUserId.value))

const categories: TaskCategory[] = [
  'general',
  'maintenance',
  'owner_decision',
  'collection',
  'move_in_out',
  'dispute',
  'rental',
  'tax'
]

const priorities: TaskPriority[] = ['low', 'medium', 'high', 'critical']

const form = reactive({
  title: '',
  category: (props.category ?? 'general') as TaskCategory,
  priority: 'medium' as TaskPriority,
  assigneeUserId: currentUserId.value,
  dueDate: '',
  description: ''
})

const submitting = ref(false)
const error = ref<string | null>(null)

const canSubmit = computed(() => !submitting.value && form.title.trim().length > 0)

onMounted(() => {
  form.assigneeUserId = currentUserId.value
  loadMembers()
})

const submit = async () => {
  if (!canSubmit.value) return
  submitting.value = true
  error.value = null
  try {
    const task = await tasksApi.createTask({
      title: form.title.trim(),
      category: form.category,
      priority: form.priority,
      assignee_user_id: form.assigneeUserId || undefined,
      description: form.description.trim() || undefined,
      due_at: form.dueDate ? (toRFC3339(form.dueDate) ?? undefined) : undefined,
      related_entity_type: props.relatedEntityType || undefined,
      related_entity_id: props.relatedEntityId || undefined
    })
    emit('created', task)
  } catch (err) {
    console.error('[NewTaskModal] Failed to create task:', err)
    error.value = err instanceof Error ? err.message : String(err)
  } finally {
    submitting.value = false
  }
}
</script>
