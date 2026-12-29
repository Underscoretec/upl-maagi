<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useMutation, useQueryClient } from '@tanstack/vue-query'
import { CircleAlert, LoaderCircle } from '@lucide/vue'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import ConfirmLeaveDialog from '@/components/ConfirmLeaveDialog.vue'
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
import { Textarea } from '@/components/ui/textarea'
import { useLeaveGuard } from '@/composables/useLeaveGuard'
import { useToast } from '@/composables/useToast'
import { ensureAgencyFigures, useAgencyCurrency } from '@/features/agency/useAgencyCurrency'
import { useAuthStore } from '@/features/auth/store'
import { toMinor } from '@/features/leases/create/schema'
import { isApiError } from '@/lib/api'
import { currencySymbol } from '@/lib/format'
import { toTypedSchema } from '@/lib/zodSchema'
import { maintenanceKeys } from '../api'
import { approveRequest, getRequestStatus, setRequestPriority } from '../requests/api'
import { approveErrorKey } from '../requests/errors'
import { approveSchema, type ApproveValues } from '../requests/schemas'
import { REQUEST_PRIORITIES, type RequestRow } from '../requests/types'

/**
 * "Approve Request": optional note, estimated cost and priority change.
 * Mounted while open.
 */
const props = defineProps<{ request: Pick<RequestRow, 'id' | 'title' | 'priority'> }>()
const emit = defineEmits<{ close: [] }>()

const { t, te, locale } = useI18n()
const toast = useToast()
const queryClient = useQueryClient()
const auth = useAuthStore()
const { currency } = useAgencyCurrency()

const form = useForm<ApproveValues>({
  initialValues: { notes: '', estimated_cost: '', priority: '' },
  validationSchema: computed(() => toTypedSchema(approveSchema(currency.value))),
})

/** Why a refused approval cannot be repeated: the request has moved on. */
const movedTo = ref('')

const mutation = useMutation({
  mutationFn: async (values: ApproveValues) => {
    const { id } = props.request
    // The agency's own currency, not the fallback shown while it loads.
    const cost = values.estimated_cost ? (await ensureAgencyFigures()).currency : ''
    try {
      await approveRequest(id, {
        action: 'approve',
        approved_by: auth.user?.id,
        notes: values.notes || undefined,
        estimated_cost: cost
          ? { amount: toMinor(values.estimated_cost, cost), currency: cost }
          : undefined,
      })
    } catch (error) {
      // Refused: someone else may have moved the request on.
      if (isApiError(error) && (error.status === 400 || error.status === 409)) {
        const status = await getRequestStatus(id).catch(() => '')
        if (status && status !== 'assessing') movedTo.value = status
      }
      throw error
    }
    if (!values.priority || values.priority === props.request.priority) return true
    // The approval is done: a failure here must not read as a failed approval.
    return setRequestPriority(id, values.priority).then(
      () => true,
      () => false,
    )
  },
  onSuccess: (prioritySaved) => {
    void queryClient.invalidateQueries({ queryKey: maintenanceKeys.all })
    if (prioritySaved) toast.success(t('maintenance.requests.approve.done'))
    else toast.warning(t('maintenance.requests.approve.priorityFailed'))
    guard.release()
    emit('close')
  },
  // The list behind shows what the server holds now.
  onError: () => queryClient.invalidateQueries({ queryKey: maintenanceKeys.all }),
})

const errorText = computed(() => {
  if (movedTo.value) {
    const key = `maintenance.requests.statuses.${movedTo.value}`
    return t('maintenance.requests.approve.errors.changed', {
      status: te(key) ? t(key) : movedTo.value,
    })
  }
  return mutation.error.value ? t(approveErrorKey(mutation.error.value)) : ''
})

const submit = form.handleSubmit((values) => {
  if (!mutation.isPending.value && !movedTo.value) mutation.mutate(values)
})

const dirty = ref(false)
watch(
  () => form.meta.value.dirty,
  (value) => {
    dirty.value = value
  },
)
const guard = useLeaveGuard(dirty)
const closing = ref(false)
function requestClose() {
  // While saving, the dialog stays until the server answers.
  if (mutation.isPending.value) return
  if (dirty.value && !movedTo.value) closing.value = true
  else emit('close')
}
function discard() {
  if (guard.open.value) guard.leave()
  else emit('close')
}
function stay() {
  closing.value = false
  guard.stay()
}
</script>

<template>
  <Dialog :open="true" @update:open="(open) => !open && requestClose()">
    <DialogContent class="max-h-[90dvh] overflow-y-auto sm:max-w-lg" data-testid="approve-dialog">
      <DialogHeader>
        <DialogTitle>{{ t('maintenance.requests.approve.title') }}</DialogTitle>
        <DialogDescription>{{ t('maintenance.requests.approve.description') }}</DialogDescription>
      </DialogHeader>
      <p class="text-sm font-medium wrap-anywhere" data-testid="approve-request-title">
        {{ request.title }}
      </p>

      <form class="grid gap-5" novalidate data-testid="approve-form" @submit="submit">
        <Alert v-if="errorText" variant="destructive" role="alert" data-testid="approve-error">
          <CircleAlert />
          <AlertDescription>{{ errorText }}</AlertDescription>
        </Alert>

        <FormField v-slot="{ componentField }" name="notes">
          <FormItem>
            <FormLabel>{{ t('maintenance.requests.approve.notes') }}</FormLabel>
            <FormControl>
              <Textarea
                v-bind="componentField"
                rows="3"
                maxlength="1000"
                data-testid="approve-notes"
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>

        <FormField v-slot="{ componentField }" name="estimated_cost">
          <FormItem>
            <FormLabel>
              {{
                t('maintenance.requests.approve.estimatedCost', {
                  currency: currencySymbol(currency, locale),
                })
              }}
            </FormLabel>
            <FormControl>
              <Input
                v-bind="componentField"
                inputmode="decimal"
                autocomplete="off"
                data-testid="approve-cost"
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>

        <FormField v-slot="{ value, handleChange }" name="priority">
          <FormItem>
            <FormLabel>{{ t('maintenance.requests.approve.priorityOverride') }}</FormLabel>
            <FormControl>
              <NativeSelect
                class="w-full"
                :model-value="value"
                data-testid="approve-priority"
                @update:model-value="handleChange"
              >
                <NativeSelectOption value="">
                  {{ t('maintenance.requests.approve.noChange') }}
                </NativeSelectOption>
                <NativeSelectOption
                  v-for="priority in REQUEST_PRIORITIES"
                  :key="priority"
                  :value="priority"
                >
                  {{ t(`maintenance.requests.priorities.${priority}`) }}
                </NativeSelectOption>
              </NativeSelect>
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>

        <DialogFooter>
          <Button
            type="button"
            variant="outline"
            :disabled="mutation.isPending.value"
            data-testid="approve-cancel"
            @click="requestClose"
          >
            {{ t('common.cancel') }}
          </Button>
          <Button
            type="submit"
            :disabled="mutation.isPending.value || !!movedTo"
            data-testid="approve-submit"
          >
            <LoaderCircle v-if="mutation.isPending.value" class="animate-spin" aria-hidden="true" />
            {{ t('maintenance.requests.approve.confirm') }}
          </Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
  <ConfirmLeaveDialog :open="closing || guard.open.value" @stay="stay" @leave="discard" />
</template>
