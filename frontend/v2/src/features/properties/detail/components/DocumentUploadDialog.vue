<script setup lang="ts">
import { ref, watch } from 'vue'
import { CircleAlert } from '@lucide/vue'
import { useQueryClient } from '@tanstack/vue-query'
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
import {
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { isApiError } from '@/lib/api'
import { toTypedSchema } from '@/lib/zodSchema'
import { propertyKeys } from '../../api'
import { PROPERTY_DOCUMENT_TYPES } from '../../types'
import { uploadPropertyDocument } from '../api'
import {
  DOCUMENT_ACCEPT,
  documentUploadErrorKey,
  documentUploadSchema,
  EMPTY_DOCUMENT_UPLOAD,
} from '../schema'
import { Spinner } from '@/components/ui/spinner'

/** "Upload document": a file, its type and an optional title, sent to POST /properties/{id}/documents. */
const open = defineModel<boolean>('open', { required: true })
const props = defineProps<{ propertyId: string }>()
const emit = defineEmits<{ uploaded: [title: string] }>()

const { t } = useI18n()
const queryClient = useQueryClient()

const { handleSubmit, isSubmitting, resetForm, submitCount } = useForm({
  validationSchema: toTypedSchema(documentUploadSchema),
  initialValues: { ...EMPTY_DOCUMENT_UPLOAD },
})

const errorKey = ref<string | null>(null)

// A fresh form each time it opens.
watch(open, (isOpen) => {
  if (isOpen) {
    errorKey.value = null
    resetForm({ values: { ...EMPTY_DOCUMENT_UPLOAD } })
  }
})

const onSubmit = handleSubmit(async (values) => {
  errorKey.value = null
  const title = values.title || values.file!.name
  try {
    await uploadPropertyDocument(props.propertyId, {
      file: values.file!,
      documentType: values.document_type,
      title,
    })
    await queryClient.invalidateQueries({ queryKey: propertyKeys.detail(props.propertyId) })
    emit('uploaded', title)
    open.value = false
  } catch (error) {
    errorKey.value = isApiError(error)
      ? documentUploadErrorKey(error.status, error.code)
      : 'properties.detail.documents.errors.generic'
  }
})

const pickedFile = (event: Event) => (event.target as HTMLInputElement).files?.[0] ?? null
</script>

<template>
  <Dialog v-model:open="open">
    <DialogContent class="sm:max-w-md" data-testid="document-upload-dialog">
      <DialogHeader>
        <DialogTitle>{{ t('properties.detail.documents.dialog.title') }}</DialogTitle>
        <DialogDescription>{{
          t('properties.detail.documents.dialog.description')
        }}</DialogDescription>
      </DialogHeader>

      <Alert v-if="errorKey" variant="destructive" role="alert">
        <CircleAlert />
        <AlertDescription>{{ t(errorKey) }}</AlertDescription>
      </Alert>

      <form id="document-upload-form" class="grid gap-4" novalidate @submit="onSubmit">
        <FormField v-slot="{ handleChange, handleBlur }" name="file">
          <FormItem>
            <FormLabel>
              {{ t('properties.detail.documents.dialog.file')
              }}<span class="text-destructive">*</span>
            </FormLabel>
            <FormControl>
              <Input
                type="file"
                :accept="DOCUMENT_ACCEPT"
                aria-required="true"
                class="cursor-pointer"
                data-testid="document-file"
                @change="handleChange(pickedFile($event))"
                @blur="handleBlur"
              />
            </FormControl>
            <FormDescription>{{
              t('properties.detail.documents.dialog.fileHint')
            }}</FormDescription>
            <FormMessage />
          </FormItem>
        </FormField>

        <FormField
          v-slot="{ componentField }"
          name="document_type"
          :validate-on-model-update="submitCount > 0"
        >
          <FormItem>
            <FormLabel>
              {{ t('properties.detail.documents.dialog.type')
              }}<span class="text-destructive">*</span>
            </FormLabel>
            <Select v-bind="componentField">
              <FormControl>
                <SelectTrigger class="w-full" data-testid="document-type">
                  <SelectValue
                    :placeholder="t('properties.detail.documents.dialog.typePlaceholder')"
                  />
                </SelectTrigger>
              </FormControl>
              <SelectContent>
                <SelectItem
                  v-for="type in PROPERTY_DOCUMENT_TYPES"
                  :key="type"
                  :value="type"
                  :data-testid="`document-type-${type}`"
                >
                  {{ t(`properties.detail.documents.types.${type}`) }}
                </SelectItem>
              </SelectContent>
            </Select>
            <FormMessage />
          </FormItem>
        </FormField>

        <FormField
          v-slot="{ componentField }"
          name="title"
          :validate-on-model-update="submitCount > 0"
        >
          <FormItem>
            <FormLabel>{{ t('properties.detail.documents.dialog.titleField') }}</FormLabel>
            <FormControl>
              <Input
                autocomplete="off"
                :placeholder="t('properties.detail.documents.dialog.titlePlaceholder')"
                data-testid="document-title"
                v-bind="componentField"
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
      </form>

      <DialogFooter>
        <Button variant="outline" class="rounded-full" @click="open = false">
          {{ t('properties.detail.documents.dialog.cancel') }}
        </Button>
        <Button
          type="submit"
          form="document-upload-form"
          class="rounded-full"
          :disabled="isSubmitting"
          data-testid="document-submit"
        >
          <Spinner v-if="isSubmitting" />
          {{ t('properties.detail.documents.dialog.submit') }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
