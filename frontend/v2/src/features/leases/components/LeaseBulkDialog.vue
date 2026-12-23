<script setup lang="ts">
import { shallowRef } from 'vue'
import { CircleAlert } from '@lucide/vue'
import { useQueryClient } from '@tanstack/vue-query'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import DatePicker from '@/components/DatePicker.vue'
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
import { Spinner } from '@/components/ui/spinner'
import { Textarea } from '@/components/ui/textarea'
import { useToast } from '@/composables/useToast'
import { todayUtc } from '@/features/engagements/display'
import { toTypedSchema } from '@/lib/zodSchema'
import { bulkLeaseStatus, leaseKeys, type BulkLeaseAction } from '../api'
import { bulkErrorKey, bulkSchema, toBulkAction } from '../bulk'
import { addDays } from '../create/schema'
import type { ApiLeaseListItem } from '../types'

/** Confirms a bulk action, asking what it needs. Mounted only while open. */
const props = defineProps<{ status: BulkLeaseAction['status']; leases: ApiLeaseListItem[] }>()
const emit = defineEmits<{ close: []; done: [] }>()

const { t } = useI18n()
const toast = useToast()
const queryClient = useQueryClient()

const key = { active: 'activate', cancelled: 'cancel', terminated: 'terminate' }[props.status]
const tomorrow = addDays(todayUtc(), 1)
const { handleSubmit, isSubmitting } = useForm({
  validationSchema: toTypedSchema(bulkSchema(props.status, todayUtc())),
  initialValues: { reason: '', termination_date: '', notice_days: '30' },
})
const errorKey = shallowRef<string | null>(null)

const submit = handleSubmit(async (values) => {
  errorKey.value = null
  try {
    const { results } = await bulkLeaseStatus(
      props.leases.map((l) => l.id),
      toBulkAction(props.status, values),
    )
    const failed = results.filter((r) => !r.success).map((r) => r.lease_id)
    if (failed.length === 0) {
      toast.success(t('leases.bulk.done', { n: results.length }))
    } else {
      toast.warning(
        t('leases.bulk.partial', {
          ok: results.length - failed.length,
          numbers: props.leases
            .filter((l) => failed.includes(l.id))
            .map((l) => l.lease_number)
            .join(', '),
        }),
      )
    }
    emit('close')
    emit('done')
  } catch (error) {
    errorKey.value = bulkErrorKey(error)
  }
  await queryClient.invalidateQueries({ queryKey: leaseKeys.all })
})

function close() {
  if (!isSubmitting.value) emit('close')
}
</script>

<template>
  <Dialog :open="true" @update:open="close">
    <DialogContent class="sm:max-w-md" data-testid="lease-bulk-dialog">
      <DialogHeader>
        <DialogTitle>{{ t(`leases.bulk.${key}.title`, { n: leases.length }) }}</DialogTitle>
        <DialogDescription>{{ t(`leases.bulk.${key}.description`) }}</DialogDescription>
      </DialogHeader>

      <ul class="max-h-32 overflow-y-auto font-mono text-xs">
        <li v-for="lease in leases" :key="lease.id">{{ lease.lease_number }}</li>
      </ul>

      <Alert v-if="errorKey" variant="destructive" role="alert">
        <CircleAlert />
        <AlertDescription>{{ t(errorKey) }}</AlertDescription>
      </Alert>

      <form id="lease-bulk-form" class="grid gap-4" novalidate @submit="submit">
        <FormField v-if="status !== 'active'" v-slot="{ componentField }" name="reason">
          <FormItem>
            <FormLabel>
              {{ t('leases.bulk.reason') }}<span class="text-destructive">*</span>
            </FormLabel>
            <FormControl>
              <Textarea rows="3" aria-required="true" v-bind="componentField" />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
        <template v-if="status === 'terminated'">
          <FormField v-slot="{ componentField }" name="termination_date">
            <FormItem>
              <FormLabel>
                {{ t('leases.bulk.date') }}<span class="text-destructive">*</span>
              </FormLabel>
              <FormControl><DatePicker :min="tomorrow" v-bind="componentField" /></FormControl>
              <FormMessage />
            </FormItem>
          </FormField>
          <FormField v-slot="{ componentField }" name="notice_days">
            <FormItem>
              <FormLabel>{{ t('leases.bulk.notice') }}</FormLabel>
              <FormControl>
                <Input inputmode="numeric" autocomplete="off" v-bind="componentField" />
              </FormControl>
              <FormMessage />
            </FormItem>
          </FormField>
        </template>
      </form>

      <DialogFooter>
        <Button variant="outline" :disabled="isSubmitting" @click="close">
          {{ t('leases.bulk.close') }}
        </Button>
        <Button
          type="submit"
          form="lease-bulk-form"
          :variant="status === 'active' ? 'default' : 'destructive'"
          :disabled="isSubmitting"
        >
          <Spinner v-if="isSubmitting" />
          {{ t(`leases.bulk.${key}.submit`) }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
