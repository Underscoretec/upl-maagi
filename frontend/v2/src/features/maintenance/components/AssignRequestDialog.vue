<script setup lang="ts">
import { computed, ref } from 'vue'
import { useQuery } from '@tanstack/vue-query'
import { CircleAlert, LoaderCircle, Plus, Star } from '@lucide/vue'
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
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import { Skeleton } from '@/components/ui/skeleton'
import { Textarea } from '@/components/ui/textarea'
import { useAuthStore } from '@/features/auth/store'
import { formatNumber } from '@/lib/format'
import { toTypedSchema } from '@/lib/zodSchema'
import { useRequestChange } from '../composables/useRequestChange'
import { categoryLabel } from '../display'
import { assignRequest } from '../requests/api'
import {
  assignable,
  contractorKeys,
  contractorName,
  listContractors,
} from '../requests/contractors'
import { assignSchema, type AssignValues } from '../requests/schemas'
import ContractorFields from './ContractorFields.vue'

/** "Assign Contractor": pick one, or register one first. Mounted while open. */
const props = defineProps<{ id: string; title: string }>()
const emit = defineEmits<{ close: [] }>()

const { t, locale } = useI18n()
const auth = useAuthStore()

const contractors = useQuery({
  queryKey: contractorKeys.all,
  queryFn: ({ signal }) => listContractors(signal),
})
const choices = computed(() => (contractors.data.value ?? []).filter(assignable))
const registering = ref(false)

const form = useForm<AssignValues>({
  initialValues: { contractor_id: '', notes: '' },
  validationSchema: toTypedSchema(assignSchema),
  // The chosen contractor and the note stay while another one is registered.
  keepValuesOnUnmount: true,
})

const { send, pending, moved, errorKey } = useRequestChange<AssignValues>({
  id: props.id,
  action: 'assign',
  send: ({ contractor_id, notes }) => assignRequest(props.id, contractor_id, notes, auth.user?.id),
  done: () => t('maintenance.requests.assign.done'),
  onDone: () => emit('close'),
})
const submit = form.handleSubmit(send)

function registered(id: string) {
  registering.value = false
  if (id) form.setFieldValue('contractor_id', id)
}
function close() {
  if (!pending.value) emit('close')
}
</script>

<template>
  <Dialog :open="true" @update:open="(open) => !open && close()">
    <DialogContent class="max-h-[90dvh] overflow-y-auto sm:max-w-xl" data-testid="assign-dialog">
      <DialogHeader>
        <DialogTitle>
          {{ t(`maintenance.requests.${registering ? 'contractor' : 'assign'}.title`) }}
        </DialogTitle>
        <DialogDescription>
          {{ t(`maintenance.requests.${registering ? 'contractor' : 'assign'}.description`) }}
        </DialogDescription>
      </DialogHeader>

      <ContractorFields v-if="registering" @created="registered" @cancel="registering = false" />

      <form v-else class="grid gap-4" novalidate data-testid="assign-form" @submit="submit">
        <p class="text-sm font-medium wrap-anywhere">{{ title }}</p>
        <Alert v-if="errorKey" variant="destructive" role="alert" data-testid="assign-error">
          <CircleAlert />
          <AlertDescription>{{ t(errorKey) }}</AlertDescription>
        </Alert>

        <Alert v-if="contractors.isError.value" variant="destructive" role="alert">
          <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
            {{ t('maintenance.requests.assign.loadError') }}
            <Button type="button" variant="outline" size="sm" @click="contractors.refetch()">
              {{ t('common.retry') }}
            </Button>
          </AlertDescription>
        </Alert>
        <Skeleton v-else-if="contractors.isPending.value" class="h-20 rounded-lg" />
        <FormField v-else v-slot="{ value, handleChange }" name="contractor_id">
          <FormItem>
            <FormLabel>{{ t('maintenance.requests.assign.select') }} *</FormLabel>
            <p v-if="!choices.length" class="text-table" data-testid="assign-none">
              {{ t('maintenance.requests.assign.none') }}
            </p>
            <FormControl v-else>
              <RadioGroup
                :model-value="value"
                class="grid max-h-60 gap-2 overflow-y-auto"
                @update:model-value="handleChange"
              >
                <label
                  v-for="item in choices"
                  :key="item.id"
                  class="flex cursor-pointer items-start gap-3 rounded-lg border p-3 has-data-checked:border-primary has-data-checked:bg-primary/5"
                >
                  <RadioGroupItem
                    :value="item.id"
                    class="mt-0.5"
                    :data-testid="`contractor-${item.id}`"
                  />
                  <span class="grid min-w-0 gap-0.5 text-table wrap-anywhere">
                    <span class="font-medium">{{ contractorName(item) }}</span>
                    <span class="text-xs text-muted-foreground">
                      {{
                        [item.contact, ...item.specialties.map((s) => categoryLabel(s, t))]
                          .filter(Boolean)
                          .join(' · ')
                      }}
                    </span>
                    <span v-if="item.rating" class="flex items-center gap-1 text-xs">
                      <Star class="size-3 text-warning" aria-hidden="true" />
                      {{ formatNumber(item.rating, locale) }}
                    </span>
                  </span>
                </label>
              </RadioGroup>
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>

        <Button
          type="button"
          variant="outline"
          size="sm"
          class="justify-self-start"
          data-testid="assign-register"
          @click="registering = true"
        >
          <Plus aria-hidden="true" />{{ t('maintenance.requests.contractor.title') }}
        </Button>

        <FormField v-slot="{ componentField }" name="notes">
          <FormItem>
            <FormLabel>{{ t('maintenance.requests.assign.notes') }}</FormLabel>
            <FormControl>
              <Textarea
                v-bind="componentField"
                rows="3"
                maxlength="1000"
                data-testid="assign-notes"
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>

        <DialogFooter>
          <Button type="button" variant="outline" :disabled="pending" @click="close">
            {{ t('common.cancel') }}
          </Button>
          <Button type="submit" :disabled="pending || moved" data-testid="assign-submit">
            <LoaderCircle v-if="pending" class="animate-spin" aria-hidden="true" />
            {{ t('maintenance.requests.assign.confirm') }}
          </Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
</template>
