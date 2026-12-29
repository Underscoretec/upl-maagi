<script setup lang="ts">
import { computed } from 'vue'
import { CircleAlert, LoaderCircle } from '@lucide/vue'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'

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
import { Input } from '@/components/ui/input'
import { toTypedSchema } from '@/lib/zodSchema'
import { templateNameSchema } from '../schemas'

/**
 * A template's name: to rename one, or to name the agency's copy of a
 * platform template. Mounted only while asked.
 */
const props = defineProps<{
  title: string
  description: string
  submitLabel: string
  initialName: string
  pending: boolean
  errorKey: string | null
}>()
const emit = defineEmits<{ submit: [name: string]; cancel: [] }>()

const { t } = useI18n()
const { handleSubmit, submitCount } = useForm({
  validationSchema: toTypedSchema(templateNameSchema),
  initialValues: { name: props.initialName },
})
const validateLive = computed(() => submitCount.value > 0)
const onSubmit = handleSubmit((values) => emit('submit', values.name))

function onOpenChange(open: boolean) {
  if (!open && !props.pending) emit('cancel')
}
</script>

<template>
  <Dialog open @update:open="onOpenChange">
    <DialogContent class="sm:max-w-md" data-testid="template-name-dialog">
      <DialogHeader>
        <DialogTitle>{{ title }}</DialogTitle>
        <DialogDescription>{{ description }}</DialogDescription>
      </DialogHeader>
      <form id="template-name-form" class="grid gap-4" novalidate @submit="onSubmit">
        <Alert v-if="errorKey" variant="destructive" role="alert">
          <CircleAlert />
          <AlertDescription>{{ t(errorKey) }}</AlertDescription>
        </Alert>
        <FormField v-slot="{ componentField }" name="name" :validate-on-model-update="validateLive">
          <FormItem>
            <FormLabel
              >{{ t('templates.fieldsForm.name')
              }}<span class="text-destructive">*</span></FormLabel
            >
            <FormControl>
              <Input
                maxlength="120"
                autocomplete="off"
                data-testid="template-name-input"
                v-bind="componentField"
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
      </form>
      <DialogFooter>
        <Button variant="outline" shape="pill" :disabled="pending" @click="emit('cancel')">
          {{ t('common.cancel') }}
        </Button>
        <Button
          type="submit"
          form="template-name-form"
          shape="pill"
          :disabled="pending"
          data-testid="template-name-submit"
        >
          <LoaderCircle v-if="pending" class="animate-spin" aria-hidden="true" />
          {{ submitLabel }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
