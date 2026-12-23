<script setup lang="ts">
import { computed, ref, shallowRef, watch } from 'vue'
import { CircleAlert } from '@lucide/vue'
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
import { Spinner } from '@/components/ui/spinner'
import { toTypedSchema } from '@/lib/zodSchema'
import { useSignLease } from '../composables/useLeaseActions'
import { CONTRACT_ACCEPT, contractPreviewKind, signErrorKey, signLeaseSchema } from '../sign'
import type { ApiLease } from '../types'

const open = defineModel<boolean>('open', { required: true })
const props = defineProps<{ lease: ApiLease }>()

const { t } = useI18n()
const sign = useSignLease()
const { handleSubmit, isSubmitting, resetForm, values } = useForm({
  validationSchema: toTypedSchema(signLeaseSchema),
  initialValues: { file: null as File | null },
})
const errorKey = ref<string | null>(null)

// A fresh form each time it opens.
watch(open, (isOpen) => {
  if (!isOpen) return
  errorKey.value = null
  resetForm({ values: { file: null } })
})

const onSubmit = handleSubmit(async ({ file }) => {
  errorKey.value = null
  try {
    await sign.mutateAsync({ leaseId: props.lease.id, file: file! })
    open.value = false
  } catch (error) {
    errorKey.value = signErrorKey(error)
  }
})

/** The chosen file on screen, to check it is the right one before it is sent. */
const kind = computed(() => (values.file ? contractPreviewKind(values.file) : null))
const previewUrl = shallowRef('')
watch(
  () => (open.value && kind.value ? values.file : null),
  (file, _before, onCleanup) => {
    if (!file) return
    const url = URL.createObjectURL(file)
    previewUrl.value = url
    onCleanup(() => {
      URL.revokeObjectURL(url)
      previewUrl.value = ''
    })
  },
  { immediate: true },
)

/** Not while sending: the upload would carry on unseen. */
const setOpen = (value: boolean) => {
  if (!isSubmitting.value) open.value = value
}
const pickedFile = (event: Event) => (event.target as HTMLInputElement).files?.[0] ?? null
</script>

<template>
  <Dialog :open="open" @update:open="setOpen">
    <DialogContent
      class="max-h-[90dvh] overflow-y-auto sm:max-w-lg"
      data-testid="lease-sign-dialog"
    >
      <DialogHeader>
        <DialogTitle>{{
          t('leases.detail.sign.title', { number: lease.lease_number })
        }}</DialogTitle>
        <DialogDescription>{{ t('leases.detail.sign.description') }}</DialogDescription>
      </DialogHeader>

      <Alert v-if="errorKey" variant="destructive" role="alert">
        <CircleAlert />
        <AlertDescription>{{ t(errorKey) }}</AlertDescription>
      </Alert>

      <form id="lease-sign-form" novalidate @submit="onSubmit">
        <FormField v-slot="{ handleChange, handleBlur }" name="file">
          <FormItem>
            <FormLabel>
              {{ t('leases.detail.sign.file') }}<span class="text-destructive">*</span>
            </FormLabel>
            <FormControl>
              <Input
                type="file"
                :accept="CONTRACT_ACCEPT"
                :disabled="isSubmitting"
                aria-required="true"
                class="cursor-pointer"
                data-testid="lease-sign-file"
                @change="handleChange(pickedFile($event))"
                @blur="handleBlur"
              />
            </FormControl>
            <FormDescription>{{ t('leases.detail.sign.fileHint') }}</FormDescription>
            <FormMessage />
          </FormItem>
        </FormField>
      </form>

      <div
        v-if="previewUrl"
        class="grid h-72 min-w-0 place-items-center overflow-hidden rounded-lg border"
        data-testid="lease-sign-preview"
      >
        <iframe
          v-if="kind === 'pdf'"
          :src="previewUrl"
          :title="values.file?.name"
          class="size-full"
        />
        <img
          v-else
          :src="previewUrl"
          :alt="values.file?.name"
          class="max-h-72 max-w-full object-contain"
        />
      </div>

      <DialogFooter>
        <Button variant="outline" :disabled="isSubmitting" @click="setOpen(false)">
          {{ t('leases.detail.sign.cancel') }}
        </Button>
        <Button
          type="submit"
          form="lease-sign-form"
          :disabled="isSubmitting"
          data-testid="lease-sign-submit"
        >
          <Spinner v-if="isSubmitting" />
          {{ t('leases.detail.sign.submit') }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
