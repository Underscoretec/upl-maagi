<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { CircleAlert } from '@lucide/vue'
import { useQueries } from '@tanstack/vue-query'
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
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Spinner } from '@/components/ui/spinner'
import { Textarea } from '@/components/ui/textarea'
import { todayUtc } from '@/features/engagements/display'
import { getProperty, propertyKeys } from '@/features/properties/api'
import { toTypedSchema } from '@/lib/zodSchema'
import { convertToRenter, prospectErrorKey } from '../api'
import { prospectName, toDay } from '../display'
import { convertToRenterSchema } from '../schema'
import type { ApiProspect } from '../types'

/**
 * "Make Kouassi Yao a renter": the property they move into (one they were
 * interested in; the lease's comes first) and the move-in day. Their renter
 * profile is created, or the one made with the lease reused, and linked to
 * the prospect's lease.
 */
const open = defineModel<boolean>('open', { required: true })
const props = defineProps<{ prospect: ApiProspect }>()
const emit = defineEmits<{ done: [prospect: ApiProspect] }>()

const { t, te } = useI18n()
const name = computed(() => prospectName(t, te, props.prospect))
const propertyIds = computed(() => props.prospect.interested_properties ?? [])

const properties = useQueries({
  queries: computed(() =>
    propertyIds.value.map((id) => ({
      queryKey: propertyKeys.detail(id),
      queryFn: ({ signal }: { signal: AbortSignal }) => getProperty(id, signal),
      enabled: open.value,
    })),
  ),
})
const options = computed(() =>
  propertyIds.value.map((id, i) => ({
    id,
    title: properties.value[i]?.data?.title || t('prospects.form.untitledProperty'),
  })),
)

const initial = () => ({
  property_id: propertyIds.value[0] ?? '',
  move_in_date: toDay(props.prospect.desired_move_date) || todayUtc(),
  notes: '',
})
const { handleSubmit, resetForm, isSubmitting } = useForm({
  validationSchema: toTypedSchema(convertToRenterSchema),
  initialValues: initial(),
})
const errorKey = ref<string | null>(null)

watch(open, (isOpen) => {
  if (!isOpen) return
  errorKey.value = null
  resetForm({ values: initial() })
})

const submit = handleSubmit(async (values) => {
  errorKey.value = null
  try {
    const updated = await convertToRenter(props.prospect.id, {
      propertyId: values.property_id,
      moveInDate: values.move_in_date,
      leaseId: props.prospect.lease_id,
      notes: values.notes || undefined,
    })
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
    <DialogContent class="sm:max-w-md" data-testid="prospect-convert-dialog">
      <DialogHeader>
        <DialogTitle>{{ t('prospects.convert.title', { name }) }}</DialogTitle>
        <DialogDescription>{{ t('prospects.convert.description') }}</DialogDescription>
      </DialogHeader>

      <Alert
        v-if="!propertyIds.length"
        variant="destructive"
        role="alert"
        data-testid="prospect-convert-no-property"
      >
        <CircleAlert />
        <AlertDescription>{{ t('prospects.convert.noProperty') }}</AlertDescription>
      </Alert>
      <Alert
        v-if="errorKey"
        variant="destructive"
        role="alert"
        data-testid="prospect-convert-error"
      >
        <CircleAlert />
        <AlertDescription>{{ t(errorKey) }}</AlertDescription>
      </Alert>

      <form id="prospect-convert-form" class="grid gap-4" novalidate @submit="submit">
        <FormField v-slot="{ componentField }" name="property_id">
          <FormItem>
            <FormLabel>
              {{ t('prospects.convert.property') }}<span class="text-destructive">*</span>
            </FormLabel>
            <Select v-bind="componentField" :disabled="!propertyIds.length">
              <FormControl>
                <SelectTrigger class="w-full" data-testid="prospect-convert-property">
                  <SelectValue :placeholder="t('prospects.convert.propertyPlaceholder')" />
                </SelectTrigger>
              </FormControl>
              <SelectContent>
                <SelectItem v-for="o in options" :key="o.id" :value="o.id">{{
                  o.title
                }}</SelectItem>
              </SelectContent>
            </Select>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField v-slot="{ componentField }" name="move_in_date">
          <FormItem>
            <FormLabel>
              {{ t('prospects.convert.moveIn') }}<span class="text-destructive">*</span>
            </FormLabel>
            <FormControl>
              <DatePicker data-testid="prospect-convert-move-in" v-bind="componentField" />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField v-slot="{ componentField }" name="notes">
          <FormItem>
            <FormLabel>{{ t('prospects.step.note') }}</FormLabel>
            <FormControl>
              <Textarea rows="2" v-bind="componentField" />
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
          form="prospect-convert-form"
          class="rounded-full"
          :disabled="isSubmitting || !propertyIds.length"
          data-testid="prospect-convert-confirm"
        >
          <Spinner v-if="isSubmitting" />
          {{ t('prospects.actions.convert_to_renter') }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
