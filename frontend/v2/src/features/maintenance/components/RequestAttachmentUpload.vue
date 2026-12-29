<script setup lang="ts">
import { ref } from 'vue'
import { useMutation, useQueryClient } from '@tanstack/vue-query'
import { LoaderCircle, Paperclip } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { useToast } from '@/composables/useToast'
import { fileKeys } from '@/features/files/api'
import { MAX_PHOTO_BYTES, MAX_PHOTOS, PHOTO_TYPES, uploadPhotos } from '../requests/create'

/** "Add Attachment": photos or PDFs, uploaded as soon as they are chosen. */
const props = defineProps<{ requestId: string }>()

const { t } = useI18n()
const toast = useToast()
const queryClient = useQueryClient()
const input = ref<InstanceType<typeof Input> | null>(null)
const refused = ref('')
const TYPES = [...PHOTO_TYPES, 'application/pdf']

const mutation = useMutation({
  mutationFn: (files: File[]) => uploadPhotos(props.requestId, files),
  onSuccess: async () => {
    await queryClient.invalidateQueries({ queryKey: fileKeys.all })
    toast.success(t('maintenance.requests.attachments.done'))
  },
})

function picked(event: Event) {
  const target = event.target as HTMLInputElement
  const files = Array.from(target.files ?? [])
  target.value = ''
  if (!files.length || mutation.isPending.value) return
  mutation.reset()
  // All or none, so nothing is left out without the user knowing.
  if (files.length > MAX_PHOTOS) refused.value = 'count'
  else if (files.some((file) => !TYPES.includes(file.type))) refused.value = 'type'
  else if (files.some((file) => file.size > MAX_PHOTO_BYTES)) refused.value = 'size'
  else {
    refused.value = ''
    mutation.mutate(files)
  }
}
const browse = () => (input.value?.$el as HTMLInputElement | undefined)?.click()
</script>

<template>
  <div class="grid justify-items-start gap-2">
    <Button
      type="button"
      variant="outline"
      size="sm"
      :disabled="mutation.isPending.value"
      @click="browse"
    >
      <LoaderCircle v-if="mutation.isPending.value" class="animate-spin" aria-hidden="true" />
      <Paperclip v-else aria-hidden="true" />
      {{ t('maintenance.requests.attachments.add') }}
    </Button>
    <Input
      ref="input"
      type="file"
      class="hidden"
      multiple
      :accept="TYPES.join(',')"
      :aria-label="t('maintenance.requests.attachments.add')"
      data-testid="attachment-input"
      @change="picked"
    />
    <p
      v-if="refused || mutation.isError.value"
      class="text-sm text-destructive"
      role="alert"
      data-testid="attachment-error"
    >
      {{ t(`maintenance.requests.attachments.${refused || 'failed'}`) }}
    </p>
  </div>
</template>
