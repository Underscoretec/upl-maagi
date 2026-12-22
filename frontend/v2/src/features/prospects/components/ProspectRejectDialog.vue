<script setup lang="ts">
import { watch } from 'vue'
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
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { Spinner } from '@/components/ui/spinner'
import { Textarea } from '@/components/ui/textarea'
import { toTypedSchema } from '@/lib/zodSchema'
import { rejectProspectSchema } from '../schema'

/** "Reject Kouassi Yao?": the reason is required and kept in the prospect's history. */
const props = defineProps<{
  open: boolean
  name: string
  busy?: boolean
  /** i18n key of the last failure; the dialog stays open to try again. */
  errorKey?: string | null
}>()
const emit = defineEmits<{ confirm: [reason: string]; cancel: [] }>()

const { t } = useI18n()

const { handleSubmit, resetForm } = useForm({
  validationSchema: toTypedSchema(rejectProspectSchema),
  initialValues: { reason: '' },
})

watch(
  () => props.open,
  (open) => {
    if (open) resetForm({ values: { reason: '' } })
  },
)

const confirm = handleSubmit((values) => emit('confirm', values.reason))

function onOpenChange(open: boolean) {
  if (!open && !props.busy) emit('cancel')
}
</script>

<template>
  <Dialog :open="open" @update:open="onOpenChange">
    <DialogContent class="sm:max-w-md" data-testid="prospect-reject-dialog">
      <DialogHeader>
        <DialogTitle>{{ t('prospects.reject.title', { name }) }}</DialogTitle>
        <DialogDescription>{{ t('prospects.reject.description') }}</DialogDescription>
      </DialogHeader>

      <Alert v-if="errorKey" variant="destructive" role="alert" data-testid="prospect-reject-error">
        <CircleAlert />
        <AlertDescription>{{ t(errorKey) }}</AlertDescription>
      </Alert>

      <form id="prospect-reject-form" class="grid gap-2" novalidate @submit="confirm">
        <FormField v-slot="{ componentField }" name="reason">
          <FormItem>
            <FormLabel>
              {{ t('prospects.reject.reason') }}<span class="text-destructive">*</span>
            </FormLabel>
            <FormControl>
              <Textarea
                rows="3"
                aria-required="true"
                :placeholder="t('prospects.reject.reasonPlaceholder')"
                data-testid="prospect-reject-reason"
                v-bind="componentField"
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
      </form>

      <DialogFooter>
        <Button variant="outline" class="rounded-full" :disabled="busy" @click="emit('cancel')">
          {{ t('common.cancel') }}
        </Button>
        <Button
          type="submit"
          form="prospect-reject-form"
          variant="destructive"
          class="rounded-full"
          :disabled="busy"
          data-testid="prospect-reject-confirm"
        >
          <Spinner v-if="busy" />
          {{ t('prospects.reject.confirm') }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
