<script setup lang="ts">
import { computed, shallowRef } from 'vue'
import { CircleAlert, Download } from '@lucide/vue'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'
import { z } from 'zod'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { FormControl, FormField, FormItem, FormLabel } from '@/components/ui/form'
import { Spinner } from '@/components/ui/spinner'
import { useToast } from '@/composables/useToast'
import { useAuthStore } from '@/features/auth/store'
import { downloadBlob } from '@/lib/download'
import { toTypedSchema } from '@/lib/zodSchema'
import { exportLeasesCsv, leaseExportErrorKey } from '../export'

/** What goes in the CSV file. Mounted only while open. */
const props = defineProps<{ status: string | null }>()
const emit = defineEmits<{ close: [] }>()

const { t } = useI18n()
const toast = useToast()
const auth = useAuthStore()

const fields = computed(() => [
  ...(props.status ? [] : (['activeOnly'] as const)),
  'includeRenter' as const,
  'includeProperty' as const,
  'includeOwner' as const,
  ...(auth.can('tenant:bulk_import') ? (['includeLegacyIds'] as const) : []),
])
const { handleSubmit, isSubmitting } = useForm({
  validationSchema: toTypedSchema(
    z.object({
      activeOnly: z.boolean(),
      includeRenter: z.boolean(),
      includeProperty: z.boolean(),
      includeOwner: z.boolean(),
      includeLegacyIds: z.boolean(),
    }),
  ),
  initialValues: {
    activeOnly: true,
    includeRenter: true,
    includeProperty: true,
    includeOwner: false,
    includeLegacyIds: false,
  },
})
const errorKey = shallowRef<string | null>(null)

const submit = handleSubmit(async (values) => {
  errorKey.value = null
  try {
    const result = await exportLeasesCsv({ ...values, status: props.status ?? undefined })
    if (!result.rows) {
      errorKey.value = 'leases.export.errors.empty'
      return
    }
    downloadBlob(result.file, `leases-${new Date().toISOString().slice(0, 10)}.csv`)
    if (result.truncated) toast.warning(t('leases.export.truncated'))
    else toast.success(t('leases.export.success'))
    emit('close')
  } catch (error) {
    errorKey.value = leaseExportErrorKey(error)
  }
})

function close() {
  if (!isSubmitting.value) emit('close')
}
</script>

<template>
  <Dialog :open="true" @update:open="close">
    <DialogContent class="sm:max-w-md">
      <DialogHeader>
        <DialogTitle>{{ t('leases.export.title') }}</DialogTitle>
        <DialogDescription>
          {{
            status
              ? t('leases.export.statusOnly', { status: t(`leases.statuses.${status}`) })
              : t('leases.export.description')
          }}
        </DialogDescription>
      </DialogHeader>
      <Alert v-if="errorKey" variant="destructive" role="alert">
        <CircleAlert />
        <AlertDescription>{{ t(errorKey) }}</AlertDescription>
      </Alert>
      <form id="lease-export-form" class="grid gap-3" @submit="submit">
        <FormField v-for="name in fields" :key="name" v-slot="{ value, handleChange }" :name="name">
          <FormItem class="flex items-center gap-3">
            <FormControl>
              <Checkbox
                :model-value="value"
                :data-testid="`export-${name}`"
                @update:model-value="handleChange"
              />
            </FormControl>
            <FormLabel class="font-normal">{{ t(`leases.export.fields.${name}`) }}</FormLabel>
          </FormItem>
        </FormField>
      </form>
      <DialogFooter>
        <Button variant="outline" :disabled="isSubmitting" @click="close">
          {{ t('leases.export.cancel') }}
        </Button>
        <Button type="submit" form="lease-export-form" :disabled="isSubmitting">
          <Spinner v-if="isSubmitting" />
          <Download v-else />
          {{ t('leases.export.button') }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
