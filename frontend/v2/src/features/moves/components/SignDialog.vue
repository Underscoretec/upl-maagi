<script setup lang="ts">
import { computed } from 'vue'
import { useMutation, useQueryClient } from '@tanstack/vue-query'
import { CircleAlert, LoaderCircle } from '@lucide/vue'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'
import { z } from 'zod'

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
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select'
import { useToast } from '@/composables/useToast'
import { toTypedSchema } from '@/lib/zodSchema'
import { moveKeys } from '../api'
import { conditionErrorKey, fileFits, SIGNATURE_TYPES, signReport } from '../condition'
import type { ReportKind, SignerRole } from '../types'
import SignaturePad from './SignaturePad.vue'

/** One party signs the saved report: typed, drawn or a scanned document. Mounted while open. */
const props = defineProps<{ moveId: string; kind: ReportKind; role: SignerRole; name: string }>()
const emit = defineEmits<{ close: [] }>()

const { t } = useI18n()
const toast = useToast()
const queryClient = useQueryClient()

const METHODS = ['typed', 'drawn', 'uploaded_pdf'] as const
const schema = z
  .object({
    method: z.enum(METHODS),
    name: z.string().trim().min(1, 'moves.condition.sign.validation.name').max(200),
    drawing: z.instanceof(File).nullable(),
    upload: z.instanceof(File).nullable(),
  })
  .superRefine((values, context) => {
    if (values.method === 'drawn' && !values.drawing) {
      context.addIssue({
        code: 'custom',
        path: ['drawing'],
        message: 'moves.condition.sign.validation.drawing',
      })
    }
    if (
      values.method === 'uploaded_pdf' &&
      !(values.upload && fileFits(values.upload, SIGNATURE_TYPES))
    ) {
      context.addIssue({
        code: 'custom',
        path: ['upload'],
        message: 'moves.condition.sign.validation.file',
      })
    }
  })
type Values = z.infer<typeof schema>

const form = useForm<Values>({
  initialValues: { method: 'typed', name: props.name, drawing: null, upload: null },
  validationSchema: toTypedSchema(schema),
})

const mutation = useMutation({
  mutationFn: (values: Values) =>
    signReport(props.moveId, {
      kind: props.kind,
      role: props.role,
      method: values.method,
      name: values.name.trim(),
      file:
        (values.method === 'drawn'
          ? values.drawing
          : values.method === 'uploaded_pdf'
            ? values.upload
            : null) ?? undefined,
    }),
  onSuccess: () => {
    void queryClient.invalidateQueries({ queryKey: moveKeys.detail(props.moveId) })
    toast.success(t('moves.condition.sign.done'))
    emit('close')
  },
  onError: () => queryClient.invalidateQueries({ queryKey: moveKeys.detail(props.moveId) }),
})
const submit = form.handleSubmit((values) => {
  if (!mutation.isPending.value) mutation.mutate(values)
})
const close = () => !mutation.isPending.value && emit('close')
const roleName = computed(() => t(`moves.condition.roles.${props.role}`))
</script>

<template>
  <Dialog :open="true" @update:open="(open) => !open && close()">
    <DialogContent class="max-h-[90dvh] overflow-y-auto sm:max-w-md" data-testid="sign-dialog">
      <DialogHeader>
        <DialogTitle>{{ t('moves.condition.sign.title', { role: roleName }) }}</DialogTitle>
        <DialogDescription>{{ t('moves.condition.sign.description') }}</DialogDescription>
      </DialogHeader>

      <form class="grid gap-5" novalidate @submit="submit">
        <Alert
          v-if="mutation.error.value"
          variant="destructive"
          role="alert"
          data-testid="sign-error"
        >
          <CircleAlert />
          <AlertDescription>{{ t(conditionErrorKey(mutation.error.value)) }}</AlertDescription>
        </Alert>

        <FormField v-slot="{ value, handleChange }" name="method">
          <FormItem>
            <FormLabel>{{ t('moves.condition.sign.method') }}</FormLabel>
            <FormControl>
              <NativeSelect class="w-full" :model-value="value" @update:model-value="handleChange">
                <NativeSelectOption v-for="method in METHODS" :key="method" :value="method">
                  {{ t(`moves.condition.sign.methods.${method}`) }}
                </NativeSelectOption>
              </NativeSelect>
            </FormControl>
          </FormItem>
        </FormField>

        <FormField v-slot="{ componentField }" name="name">
          <FormItem>
            <FormLabel>{{ t('moves.condition.sign.name') }}</FormLabel>
            <FormControl>
              <Input
                v-bind="componentField"
                maxlength="200"
                autocomplete="off"
                data-testid="sign-name"
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>

        <FormField v-if="form.values.method === 'drawn'" v-slot="{ handleChange }" name="drawing">
          <FormItem>
            <FormLabel>{{ t('moves.condition.sign.pad') }}</FormLabel>
            <SignaturePad @change="handleChange" />
            <FormMessage />
          </FormItem>
        </FormField>

        <FormField
          v-if="form.values.method === 'uploaded_pdf'"
          v-slot="{ handleChange }"
          name="upload"
        >
          <FormItem>
            <FormLabel>{{ t('moves.condition.sign.file') }}</FormLabel>
            <FormControl>
              <Input
                type="file"
                :accept="SIGNATURE_TYPES.join(',')"
                @change="
                  (event: Event) =>
                    handleChange((event.target as HTMLInputElement).files?.[0] ?? null)
                "
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>

        <DialogFooter>
          <Button
            type="button"
            variant="outline"
            :disabled="mutation.isPending.value"
            @click="close"
          >
            {{ t('common.cancel') }}
          </Button>
          <Button type="submit" :disabled="mutation.isPending.value" data-testid="sign-submit">
            <LoaderCircle v-if="mutation.isPending.value" class="animate-spin" aria-hidden="true" />
            {{ t('moves.condition.sign.confirm') }}
          </Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
</template>
