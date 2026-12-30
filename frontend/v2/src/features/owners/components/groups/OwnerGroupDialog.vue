<script setup lang="ts">
import { computed, ref } from 'vue'
import { CircleAlert } from '@lucide/vue'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'
import { z } from 'zod'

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
import { Spinner } from '@/components/ui/spinner'
import { Textarea } from '@/components/ui/textarea'
import { toTypedSchema } from '@/lib/zodSchema'
import { createOwnerGroup, updateOwnerGroup } from '../../api'
import { OWNER_GROUP_TYPES, type OwnerGroup } from '../../types'

/** Create a group, or rename one (its type cannot change). Mounted only while open. */
const props = defineProps<{ group: OwnerGroup | null }>()
const emit = defineEmits<{ close: []; saved: [group: OwnerGroup] }>()
const { t } = useI18n()
const g = (key: string, params?: Record<string, unknown>) => t(`owners.groups.${key}`, params ?? {})

const schema = z.object({
  name: z
    .string()
    .trim()
    .min(1, { error: 'owners.groups.errors.nameRequired' })
    .max(100, { error: 'owners.validation.tooLong' }),
  description: z.string().trim().max(500, { error: 'owners.validation.tooLong' }),
  group_type: z.enum(OWNER_GROUP_TYPES),
})
const { handleSubmit, isSubmitting } = useForm({
  validationSchema: toTypedSchema(schema),
  initialValues: {
    name: props.group?.name ?? '',
    description: props.group?.description ?? '',
    group_type: (OWNER_GROUP_TYPES as readonly string[]).includes(props.group?.group_type ?? '')
      ? (props.group!.group_type as (typeof OWNER_GROUP_TYPES)[number])
      : 'manual',
  },
})
const typeOptions = computed(() =>
  OWNER_GROUP_TYPES.map((value) => ({ value, label: g(`types.${value}`) })),
)
const failed = ref(false)
const submit = handleSubmit(async (values) => {
  failed.value = false
  try {
    const saved = props.group
      ? await updateOwnerGroup(props.group.id, { name: values.name, description: values.description })
      : await createOwnerGroup(values)
    emit('saved', saved)
  } catch {
    failed.value = true
  }
})
</script>

<template>
  <Dialog :open="true" @update:open="!isSubmitting && emit('close')">
    <DialogContent class="sm:max-w-lg" data-testid="group-dialog">
      <DialogHeader>
        <DialogTitle>{{ g(group ? 'edit' : 'create') }}</DialogTitle>
        <DialogDescription>{{ g('dialogHint') }}</DialogDescription>
      </DialogHeader>
      <form id="group-form" class="grid gap-4" novalidate @submit="submit">
        <Alert v-if="failed" variant="destructive" role="alert">
          <CircleAlert />
          <AlertDescription>{{ g('errors.saveFailed') }}</AlertDescription>
        </Alert>
        <FormFieldControl name="name" :label="g('name')" required />
        <FormField v-slot="{ componentField }" name="description">
          <FormItem>
            <FormLabel>{{ g('description') }}</FormLabel>
            <FormControl><Textarea v-bind="componentField" rows="3" /></FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormFieldControl v-if="!group" name="group_type" :label="g('type')" :options="typeOptions" />
      </form>
      <DialogFooter>
        <Button type="button" variant="outline" :disabled="isSubmitting" @click="emit('close')">
          {{ t('common.cancel') }}
        </Button>
        <Button type="submit" form="group-form" :disabled="isSubmitting" data-testid="group-save">
          <Spinner v-if="isSubmitting" />
          {{ g(group ? 'save' : 'create') }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
