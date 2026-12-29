<script setup lang="ts">
/**
 * The tax file's follow-up (property tax redesign P0.5a): the agency's note for the owner, shown with the reasons a
 * payment is late on the register and in the owner's report, and the tasks about the file (tasks tax opens and
 * closes itself, and tasks agents add).
 */
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { DsBadge, DsButton } from '@/shared/components/ds'
import { useToast } from '@/composables/useToast'
import { useRolePermissions } from '@/composables/useRolePermissions'
import { setTaxFileOwnerNote } from '@/services/taxStatementApi'
import { listTasks, type Task } from '@/services/tasksApi'
import { formatCalendarDate } from '@/utils/date'
import NewTaskModal from '@/features/home/components/NewTaskModal.vue'
import { isSourcedTask, taskClosesWhen, taskTitle } from '@/features/home/utils/taskDisplay'
import type { TaxFileDetail } from '../utils/taxFiles'

const props = defineProps<{ file: TaxFileDetail; canManage: boolean }>()
const emit = defineEmits<{ (e: 'changed'): void }>()
const { t } = useI18n()
const toast = useToast()
const { hasPermission } = useRolePermissions()
const canReadTasks = computed(() => hasPermission('tasks', 'read'))
const canWriteTasks = computed(() => hasPermission('tasks', 'write'))

const editing = ref(false)
const draft = ref(props.file.owner_note ?? '')
const saving = ref(false)
watch(
  () => props.file.owner_note,
  (n) => {
    if (!editing.value) draft.value = n ?? ''
  }
)

async function saveNote() {
  saving.value = true
  try {
    await setTaxFileOwnerNote(props.file.id, draft.value.trim())
    editing.value = false
    toast.success(t('tax.ownerNote.saved'))
    emit('changed')
  } catch {
    toast.error(t('tax.files.errors.generic'))
  } finally {
    saving.value = false
  }
}

const tasks = ref<Task[]>([])
const tasksError = ref(false)
const adding = ref(false)

async function loadTasks() {
  if (!canReadTasks.value) return
  tasksError.value = false
  try {
    const res = await listTasks({ related_entity_type: 'tax_file', related_entity_id: props.file.id, status: 'open,in_progress,snoozed', limit: 50 })
    tasks.value = res.tasks ?? []
  } catch {
    tasksError.value = true
  }
}

function onCreated() {
  adding.value = false
  loadTasks()
}

onMounted(loadTasks)
</script>

<template>
  <section class="grid gap-4 lg:grid-cols-2" data-testid="tax-file-follow-up">
    <div class="rounded-lg bg-white p-4 shadow sm:p-6">
      <div class="flex items-start justify-between gap-3">
        <div>
          <h2 class="text-lg font-medium text-ink">{{ t('tax.ownerNote.title') }}</h2>
          <p class="mt-0.5 text-sm text-secondary-600">{{ t('tax.ownerNote.help') }}</p>
        </div>
        <DsButton v-if="canManage && !editing" variant="secondary" size="sm" data-testid="owner-note-edit" @click="editing = true">
          {{ file.owner_note ? t('common.edit') : t('tax.ownerNote.add') }}
        </DsButton>
      </div>
      <template v-if="editing">
        <label for="owner-note" class="sr-only">{{ t('tax.ownerNote.label') }}</label>
        <textarea
          id="owner-note"
          v-model="draft"
          rows="4"
          maxlength="2000"
          class="mt-3 w-full rounded-lg border-line text-sm"
          :placeholder="t('tax.ownerNote.placeholder')"
          data-testid="owner-note-input"
        ></textarea>
        <div class="mt-2 flex justify-end gap-2">
          <DsButton variant="secondary" size="sm" @click="editing = false; draft = file.owner_note ?? ''">{{ t('common.cancel') }}</DsButton>
          <DsButton size="sm" :loading="saving" data-testid="owner-note-save" @click="saveNote">{{ t('common.save') }}</DsButton>
        </div>
      </template>
      <p v-else-if="file.owner_note" class="mt-3 whitespace-pre-line text-sm text-ink" data-testid="owner-note-text">{{ file.owner_note }}</p>
      <p v-else class="mt-3 text-sm text-secondary-500">{{ t('tax.ownerNote.empty') }}</p>
      <p v-if="!editing && file.owner_note_updated_at" class="mt-2 text-xs text-secondary-500">
        {{ t('tax.ownerNote.updatedOn', { date: formatCalendarDate(file.owner_note_updated_at) }) }}
      </p>
    </div>

    <div v-if="canReadTasks" class="rounded-lg bg-white p-4 shadow sm:p-6" data-testid="tax-file-tasks">
      <div class="flex items-start justify-between gap-3">
        <div>
          <h2 class="text-lg font-medium text-ink">{{ t('tax.fileTasks.title') }}</h2>
          <p class="mt-0.5 text-sm text-secondary-600">{{ t('tax.fileTasks.help') }}</p>
        </div>
        <DsButton v-if="canWriteTasks" variant="secondary" size="sm" data-testid="tax-file-add-task" @click="adding = true">
          {{ t('tax.fileTasks.add') }}
        </DsButton>
      </div>
      <p v-if="tasksError" class="mt-3 text-sm text-danger-700" role="alert">{{ t('tax.fileTasks.loadError') }}</p>
      <p v-else-if="tasks.length === 0" class="mt-3 text-sm text-secondary-500">{{ t('tax.fileTasks.empty') }}</p>
      <ul v-else class="mt-3 divide-y divide-line">
        <li v-for="task in tasks" :key="task.id" class="py-2 text-sm" :data-testid="`tax-file-task-${task.id}`">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <span class="font-medium text-ink">{{ taskTitle(task, t) }}</span>
            <DsBadge :tone="task.status === 'in_progress' ? 'info' : 'neutral'">{{ t(`home.myWork.board.columns.${task.status}`) }}</DsBadge>
          </div>
          <p v-if="isSourcedTask(task)" class="text-xs text-secondary-500">{{ taskClosesWhen(task, t) }}</p>
          <p v-if="task.due_at" class="text-xs text-secondary-500">{{ t('tax.fileTasks.due', { date: formatCalendarDate(task.due_at) }) }}</p>
        </li>
      </ul>
    </div>

    <NewTaskModal
      v-if="adding"
      category="tax"
      related-entity-type="tax_file"
      :related-entity-id="file.id"
      @created="onCreated"
      @close="adding = false"
    />
  </section>
</template>
