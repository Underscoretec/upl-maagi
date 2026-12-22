<script setup lang="ts">
import { computed, ref, watch } from 'vue'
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
import { approveProspect, prospectErrorKey, runProspectTransition } from '../api'
import { prospectEnumLabel, prospectName } from '../display'
import { stepNoteSchema } from '../schema'
import type { ApiProspect } from '../types'

/**
 * "Approve Kouassi Yao?", "Keys handed over?"…: a stage move that needs no
 * data, with an optional note kept in the history. Approve goes through
 * PATCH { action: "approve" } (the backend then makes the stage documents);
 * the others, and a custom workflow's own steps, through POST /transition.
 */
const open = defineModel<boolean>('open', { required: true })
const props = defineProps<{ prospect: ApiProspect; action: string | null }>()
const emit = defineEmits<{ done: [prospect: ApiProspect] }>()

const { t, te } = useI18n()
const name = computed(() => prospectName(t, te, props.prospect))
/** Known actions have their own sentence; others use the generic one. */
const known = computed(() => !!props.action && te(`prospects.confirm.${props.action}.title`))
const label = computed(() =>
  props.action ? prospectEnumLabel(t, te, 'actions', props.action) : '',
)

const { handleSubmit, resetForm, isSubmitting } = useForm({
  validationSchema: toTypedSchema(stepNoteSchema),
  initialValues: { note: '' },
})
const errorKey = ref<string | null>(null)

watch(open, (isOpen) => {
  if (!isOpen) return
  errorKey.value = null
  resetForm({ values: { note: '' } })
})

const submit = handleSubmit(async ({ note }) => {
  if (!props.action) return
  errorKey.value = null
  try {
    const updated =
      props.action === 'approve'
        ? await approveProspect(props.prospect.id, note || undefined)
        : await runProspectTransition(props.prospect.id, props.action, note || undefined)
    open.value = false
    emit('done', updated)
  } catch (error) {
    errorKey.value = prospectErrorKey(error)
  }
})

function onOpenChange(value: boolean) {
  if (!value && isSubmitting.value) return
  open.value = value
}
</script>

<template>
  <Dialog :open="open" @update:open="onOpenChange">
    <DialogContent class="sm:max-w-md" data-testid="prospect-step-dialog">
      <DialogHeader>
        <DialogTitle>{{
          known
            ? t(`prospects.confirm.${action}.title`, { name })
            : t('prospects.confirm.generic.title', { step: label, name })
        }}</DialogTitle>
        <DialogDescription>{{
          known
            ? t(`prospects.confirm.${action}.description`, { name })
            : t('prospects.confirm.generic.description', { name })
        }}</DialogDescription>
      </DialogHeader>

      <Alert v-if="errorKey" variant="destructive" role="alert" data-testid="prospect-step-error">
        <CircleAlert />
        <AlertDescription>{{ t(errorKey) }}</AlertDescription>
      </Alert>

      <form id="prospect-step-form" class="grid gap-2" novalidate @submit="submit">
        <FormField v-slot="{ componentField }" name="note">
          <FormItem>
            <FormLabel>{{ t('prospects.step.note') }}</FormLabel>
            <FormControl>
              <Textarea
                rows="3"
                :placeholder="t('prospects.step.notePlaceholder')"
                data-testid="prospect-step-note"
                v-bind="componentField"
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
      </form>

      <DialogFooter>
        <Button
          variant="outline"
          class="rounded-full"
          :disabled="isSubmitting"
          @click="onOpenChange(false)"
        >
          {{ t('common.cancel') }}
        </Button>
        <Button
          type="submit"
          form="prospect-step-form"
          class="rounded-full"
          :disabled="isSubmitting"
          data-testid="prospect-step-confirm"
        >
          <Spinner v-if="isSubmitting" />
          {{ label }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
