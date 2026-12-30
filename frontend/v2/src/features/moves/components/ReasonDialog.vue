<script setup lang="ts">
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
import { Textarea } from '@/components/ui/textarea'
import { toTypedSchema } from '@/lib/zodSchema'
import { REASON_MAX, reasonSchema } from '../configure'

/** Why the checklist is changed: asked before every save and reset. Mounted while open. */
const props = defineProps<{
  title: string
  description: string
  pending: boolean
  /** Why the last try failed; the typed reason stays, to send it again. */
  error?: string
}>()
const emit = defineEmits<{ confirm: [reason: string]; cancel: [] }>()

const { t } = useI18n()
const form = useForm({
  initialValues: { reason: '' },
  validationSchema: toTypedSchema(reasonSchema),
})
const submit = form.handleSubmit((values) => {
  if (!props.pending) emit('confirm', values.reason.trim())
})
</script>

<template>
  <Dialog :open="true" @update:open="(open) => !open && !pending && emit('cancel')">
    <DialogContent class="sm:max-w-md" data-testid="reason-dialog">
      <DialogHeader>
        <DialogTitle>{{ title }}</DialogTitle>
        <DialogDescription>{{ description }}</DialogDescription>
      </DialogHeader>
      <form class="grid gap-4" novalidate data-testid="reason-form" @submit="submit">
        <FormField v-slot="{ componentField }" name="reason">
          <FormItem>
            <FormLabel>{{ t('moves.configure.reason') }}</FormLabel>
            <FormControl>
              <Textarea
                v-bind="componentField"
                rows="3"
                :maxlength="REASON_MAX"
                data-testid="reason-text"
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
        <Alert v-if="error" variant="destructive" role="alert" data-testid="reason-error">
          <CircleAlert />
          <AlertDescription>{{ error }}</AlertDescription>
        </Alert>
        <DialogFooter>
          <Button
            type="button"
            variant="outline"
            shape="pill"
            :disabled="pending"
            @click="emit('cancel')"
          >
            {{ t('common.cancel') }}
          </Button>
          <Button type="submit" shape="pill" :disabled="pending" data-testid="reason-confirm">
            <LoaderCircle v-if="pending" class="animate-spin" aria-hidden="true" />
            {{ t('moves.configure.confirm') }}
          </Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
</template>
