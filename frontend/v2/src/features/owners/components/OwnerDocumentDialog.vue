<script setup lang="ts">
import { CircleAlert, LoaderCircle } from '@lucide/vue'
import { computed, ref, watch } from 'vue'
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
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import type { UploadOwnerDocumentInput } from '../api'
import { OWNER_DOCUMENT_TYPES, type OwnerDocumentType } from '../types'

/**
 * "Add identity document": a file, its type and an optional title. The size
 * and type are checked again by the API layer before the upload (and by the
 * backend after it); the page sends it and closes this on success.
 */
const open = defineModel<boolean>('open', { required: true })
const props = defineProps<{ pending: boolean; errorKey: string | null }>()
const emit = defineEmits<{ submit: [input: UploadOwnerDocumentInput] }>()

const { t } = useI18n()

const file = ref<File | null>(null)
const documentType = ref<OwnerDocumentType | ''>('')
const title = ref('')
const input = ref<HTMLInputElement | null>(null)

watch(open, (isOpen) => {
  if (!isOpen) return
  file.value = null
  documentType.value = ''
  title.value = ''
  if (input.value) input.value.value = ''
})

const ready = computed(() => file.value !== null && documentType.value !== '')

function onFile(event: Event) {
  file.value = (event.target as HTMLInputElement).files?.[0] ?? null
}

function submit() {
  if (props.pending || !file.value || !documentType.value) return
  emit('submit', { file: file.value, documentType: documentType.value, title: title.value })
}

const onOpenChange = (value: boolean) => {
  if (!props.pending) open.value = value
}
</script>

<template>
  <Dialog :open="open" @update:open="onOpenChange">
    <DialogContent class="sm:max-w-md" data-testid="owner-document-dialog">
      <DialogHeader>
        <DialogTitle>{{ t('owners.documents.add.title') }}</DialogTitle>
        <DialogDescription>{{ t('owners.documents.add.description') }}</DialogDescription>
      </DialogHeader>

      <Alert v-if="errorKey" variant="destructive" role="alert">
        <CircleAlert />
        <AlertDescription>{{ t(errorKey) }}</AlertDescription>
      </Alert>

      <form id="owner-document-form" class="grid gap-4" novalidate @submit.prevent="submit">
        <div class="grid gap-2">
          <Label for="owner-document-type">
            {{ t('owners.documents.fields.type') }}<span class="text-destructive">*</span>
          </Label>
          <Select v-model="documentType">
            <SelectTrigger id="owner-document-type" class="w-full" aria-required="true">
              <SelectValue :placeholder="t('owners.documents.fields.typePlaceholder')" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem v-for="type in OWNER_DOCUMENT_TYPES" :key="type" :value="type">
                {{ t(`owners.documents.types.${type}`) }}
              </SelectItem>
            </SelectContent>
          </Select>
        </div>
        <div class="grid gap-2">
          <Label for="owner-document-title">{{ t('owners.documents.fields.title') }}</Label>
          <Input id="owner-document-title" v-model="title" maxlength="200" autocomplete="off" />
        </div>
        <div class="grid gap-2">
          <Label for="owner-document-file">
            {{ t('owners.documents.fields.file') }}<span class="text-destructive">*</span>
          </Label>
          <Input
            id="owner-document-file"
            ref="input"
            type="file"
            aria-required="true"
            data-testid="owner-document-file"
            @change="onFile"
          />
          <p class="text-xs text-muted-foreground">{{ t('owners.documents.fields.fileHint') }}</p>
        </div>
      </form>

      <DialogFooter>
        <Button variant="outline" shape="pill" :disabled="pending" @click="open = false">
          {{ t('common.cancel') }}
        </Button>
        <Button
          type="submit"
          form="owner-document-form"
          shape="pill"
          :disabled="pending || !ready"
          data-testid="owner-document-submit"
        >
          <LoaderCircle v-if="pending" class="animate-spin" aria-hidden="true" />
          {{ t('owners.documents.add.submit') }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
