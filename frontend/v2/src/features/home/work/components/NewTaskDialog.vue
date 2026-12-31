<script setup lang="ts">
import { computed } from 'vue'
import { useMutation, useQueryClient } from '@tanstack/vue-query'
import { CircleAlert, LoaderCircle, X } from '@lucide/vue'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import ConfirmLeaveDialog from '@/components/ConfirmLeaveDialog.vue'
import DatePicker from '@/components/DatePicker.vue'
import FormFieldControl from '@/components/FormFieldControl.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { Textarea } from '@/components/ui/textarea'
import { keepOpenOnToast, useToast } from '@/composables/useToast'
import { toTypedSchema } from '@/lib/zodSchema'
import { createTask, workKeys } from '../api'
import { actionErrorKey } from '../display'
import { emptyTaskForm, taskSchema, toNewTask, type TaskFormValues } from '../schemas'
import { PRIORITIES, TASK_CATEGORIES } from '../types'
import { useDiscardGuard } from '../useDiscardGuard'
import { useStaff } from '../useStaff'

/** Mounted while open. */
const emit = defineEmits<{ close: [] }>()

const { t } = useI18n()
const toast = useToast()
const client = useQueryClient()
const staff = useStaff(() => t('myWork.form.me'))

const form = useForm<TaskFormValues>({
  initialValues: emptyTaskForm(staff.myId),
  validationSchema: toTypedSchema(taskSchema),
})

const categories = computed(() =>
  TASK_CATEGORIES.map((value) => ({ value, label: t(`myWork.categories.${value}`) })),
)
const priorities = computed(() =>
  PRIORITIES.map((value) => ({ value, label: t(`myWork.priorities.${value}`) })),
)

const save = useMutation({
  mutationFn: (v: TaskFormValues) => createTask(toNewTask(v)),
  onSuccess: async () => {
    await client.invalidateQueries({ queryKey: workKeys.all })
    toast.success(t('myWork.done.create'))
    guard.release()
    emit('close')
  },
})
const errorKey = computed(() => (save.error.value ? actionErrorKey(save.error.value) : ''))

const submit = form.handleSubmit((v) => {
  if (!save.isPending.value) save.mutate(v)
})

const guard = useDiscardGuard(
  computed(() => form.meta.value.dirty),
  () => emit('close'),
  computed(() => save.isPending.value),
)
</script>

<template>
  <Dialog :open="true" @update:open="(open) => !open && guard.requestClose()">
    <DialogContent
      class="max-h-[90dvh] overflow-y-auto sm:max-w-lg"
      data-testid="task-dialog"
      @interact-outside="keepOpenOnToast"
    >
      <DialogHeader>
        <DialogTitle>{{ t('myWork.form.title') }}</DialogTitle>
        <DialogDescription>{{ t('myWork.form.subtitle') }}</DialogDescription>
      </DialogHeader>
      <form class="grid gap-4" novalidate @submit="submit">
        <Alert v-if="errorKey" variant="destructive" role="alert" data-testid="task-error">
          <CircleAlert />
          <AlertDescription>{{ t(errorKey) }}</AlertDescription>
        </Alert>
        <FormFieldControl
          name="title"
          :label="t('myWork.form.name')"
          :placeholder="t('myWork.form.namePlaceholder')"
          required
        />
        <div class="grid items-start gap-4 sm:grid-cols-2">
          <FormFieldControl
            name="category"
            :label="t('myWork.form.category')"
            :options="categories"
            required
          />
          <FormFieldControl
            name="priority"
            :label="t('myWork.form.priority')"
            :options="priorities"
            required
          />
          <FormFieldControl
            name="assignee"
            :label="t('myWork.form.assignee')"
            :options="staff.options.value"
            :description="staff.failed.value ? t('myWork.form.staffError') : undefined"
            required
          />
          <FormField v-slot="{ value, handleChange }" name="due">
            <FormItem class="content-start">
              <FormLabel>{{ t('myWork.form.due') }}</FormLabel>
              <div class="flex items-center gap-1">
                <FormControl>
                  <DatePicker
                    class="min-w-0 flex-1"
                    data-testid="field-due"
                    :model-value="value"
                    @update:model-value="handleChange"
                  />
                </FormControl>
                <Button
                  v-if="value"
                  type="button"
                  variant="ghost"
                  size="icon-sm"
                  :aria-label="t('myWork.form.clearDue')"
                  data-testid="task-due-clear"
                  @click="handleChange('')"
                >
                  <X aria-hidden="true" />
                </Button>
              </div>
              <FormMessage />
            </FormItem>
          </FormField>
        </div>
        <p v-if="staff.incomplete.value" class="text-xs text-muted-foreground">
          {{ t('myWork.form.staffPartial') }}
        </p>
        <FormField v-slot="{ componentField }" name="description">
          <FormItem>
            <FormLabel>{{ t('myWork.form.description') }}</FormLabel>
            <FormControl>
              <Textarea v-bind="componentField" rows="3" data-testid="field-description" />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
        <DialogFooter>
          <Button type="button" variant="outline" shape="pill" @click="guard.requestClose">
            {{ t('common.cancel') }}
          </Button>
          <Button
            type="submit"
            shape="pill"
            :disabled="save.isPending.value"
            data-testid="task-save"
          >
            <LoaderCircle v-if="save.isPending.value" class="animate-spin" aria-hidden="true" />
            {{ t('myWork.form.create') }}
          </Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
  <ConfirmLeaveDialog :open="guard.asking()" @stay="guard.stay" @leave="guard.discard" />
</template>
