<script setup lang="ts">
import { computed, ref, shallowRef } from 'vue'
import { CircleAlert } from '@lucide/vue'
import { keepPreviousData, useQuery, useQueryClient } from '@tanstack/vue-query'
import { refDebounced } from '@vueuse/core'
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
import { Label } from '@/components/ui/label'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Spinner } from '@/components/ui/spinner'
import { Textarea } from '@/components/ui/textarea'
import { useToast } from '@/composables/useToast'
import { toTypedSchema } from '@/lib/zodSchema'
import { createTransfer, leaseKeys, listActiveRenters } from '../api'
import { renterName } from '../renterName'
import {
  toTransferPayload,
  transferErrorKey,
  transferSchema,
  type TransferValues,
} from '../transfers'
import { DEPOSIT_ACTIONS, TRANSFER_TYPES, type ApiLease } from '../types'

/** Who takes the lease over, and on what terms. Mounted only while open. */
const props = defineProps<{ lease: ApiLease }>()
const emit = defineEmits<{ close: [] }>()

const { t } = useI18n()
const toast = useToast()
const queryClient = useQueryClient()

const search = ref('')
const debounced = refDebounced(search, 300)
const term = computed(() => debounced.value.trim())
const list = useQuery({
  queryKey: computed(() => leaseKeys.renterOptions(term.value)),
  queryFn: ({ signal }) => listActiveRenters(term.value, signal),
  placeholderData: keepPreviousData,
})
const renters = computed(() =>
  (list.data.value?.items ?? []).filter((r) => r.id !== props.lease.renter_id),
)

const { handleSubmit, isSubmitting } = useForm({
  validationSchema: toTypedSchema(transferSchema(props.lease)),
  initialValues: {
    to_renter_id: '',
    transfer_type: 'full_transfer',
    deposit_action: 'transfer',
    new_rent: '',
    fee: '',
    effective_date: '',
    description: '',
  } as TransferValues,
})
const errorKey = shallowRef<string | null>(null)

const submit = handleSubmit(async (v) => {
  errorKey.value = null
  try {
    await createTransfer(props.lease.id, toTransferPayload(v, props.lease.monthly_rent.currency))
    toast.success(t('leases.detail.transfers.created'))
    emit('close')
  } catch (error) {
    errorKey.value = transferErrorKey(error)
  }
  await queryClient.invalidateQueries({ queryKey: leaseKeys.all })
})

function close() {
  if (!isSubmitting.value) emit('close')
}
</script>

<template>
  <Dialog :open="true" @update:open="close">
    <DialogContent class="max-h-[90dvh] overflow-y-auto sm:max-w-lg">
      <DialogHeader>
        <DialogTitle>{{ t('leases.detail.transfers.form.title') }}</DialogTitle>
        <DialogDescription>
          {{ t('leases.detail.transfers.form.description') }}
        </DialogDescription>
      </DialogHeader>
      <Alert v-if="errorKey" variant="destructive" role="alert">
        <CircleAlert />
        <AlertDescription>{{ t(errorKey) }}</AlertDescription>
      </Alert>
      <form id="transfer-form" class="grid gap-4" novalidate @submit="submit">
        <FormField v-slot="{ componentField }" name="to_renter_id">
          <FormItem>
            <FormLabel>{{ t('leases.detail.transfers.form.search') }}</FormLabel>
            <Input
              v-model="search"
              type="search"
              autocomplete="off"
              :aria-label="t('leases.detail.transfers.form.search')"
            />
            <p
              v-if="!list.isPending.value && !renters.length"
              class="text-sm text-muted-foreground"
            >
              {{ t('leases.detail.transfers.form.noRenters') }}
            </p>
            <FormControl v-else>
              <RadioGroup
                v-bind="componentField"
                class="max-h-40 gap-0 overflow-y-auto rounded-lg border"
              >
                <Label
                  v-for="r in renters"
                  :key="r.id"
                  class="flex cursor-pointer items-center gap-3 border-b px-3 py-2 font-normal last:border-b-0 has-data-checked:bg-primary/5"
                >
                  <RadioGroupItem :value="r.id" :data-testid="`transfer-renter-${r.id}`" />
                  <span class="truncate">
                    {{ renterName(r) }}
                    <span class="text-xs text-muted-foreground">{{ r.renter_code }}</span>
                  </span>
                </Label>
              </RadioGroup>
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>

        <div class="grid items-start gap-4 sm:grid-cols-2">
          <FormField v-slot="{ componentField }" name="transfer_type">
            <FormItem>
              <FormLabel>{{ t('leases.detail.transfers.form.type') }}</FormLabel>
              <Select v-bind="componentField">
                <FormControl>
                  <SelectTrigger class="w-full"><SelectValue /></SelectTrigger>
                </FormControl>
                <SelectContent>
                  <SelectItem v-for="type in TRANSFER_TYPES" :key="type" :value="type">
                    {{ t(`leases.detail.transfers.types.${type}`) }}
                  </SelectItem>
                </SelectContent>
              </Select>
            </FormItem>
          </FormField>
          <FormField v-slot="{ componentField }" name="deposit_action">
            <FormItem>
              <FormLabel>{{ t('leases.detail.transfers.form.deposit') }}</FormLabel>
              <Select v-bind="componentField">
                <FormControl>
                  <SelectTrigger class="w-full"><SelectValue /></SelectTrigger>
                </FormControl>
                <SelectContent>
                  <SelectItem v-for="a in DEPOSIT_ACTIONS" :key="a" :value="a">
                    {{ t(`leases.detail.transfers.deposits.${a}`) }}
                  </SelectItem>
                </SelectContent>
              </Select>
            </FormItem>
          </FormField>
          <FormField v-slot="{ componentField }" name="new_rent">
            <FormItem>
              <FormLabel>{{ t('leases.detail.transfers.form.rent') }}</FormLabel>
              <FormControl>
                <Input inputmode="decimal" autocomplete="off" v-bind="componentField" />
              </FormControl>
              <FormMessage />
            </FormItem>
          </FormField>
          <FormField v-slot="{ componentField }" name="fee">
            <FormItem>
              <FormLabel>{{ t('leases.detail.transfers.form.fee') }}</FormLabel>
              <FormControl>
                <Input inputmode="decimal" autocomplete="off" v-bind="componentField" />
              </FormControl>
              <FormMessage />
            </FormItem>
          </FormField>
        </div>

        <FormField v-slot="{ componentField }" name="effective_date">
          <FormItem>
            <FormLabel>{{ t('leases.detail.transfers.form.effective') }}</FormLabel>
            <FormControl><DatePicker v-bind="componentField" /></FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField v-slot="{ componentField }" name="description">
          <FormItem>
            <FormLabel>{{ t('leases.detail.transfers.form.reason') }}</FormLabel>
            <FormControl><Textarea rows="3" v-bind="componentField" /></FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
      </form>
      <DialogFooter>
        <Button variant="outline" :disabled="isSubmitting" @click="close">
          {{ t('leases.detail.transfers.form.cancel') }}
        </Button>
        <Button type="submit" form="transfer-form" :disabled="isSubmitting">
          <Spinner v-if="isSubmitting" />
          {{ t('leases.detail.transfers.form.submit') }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
