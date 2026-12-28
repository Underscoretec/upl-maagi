<script setup lang="ts">
import { computed, nextTick, ref, useTemplateRef, watch } from 'vue'
import { CircleAlert } from '@lucide/vue'
import { useQueryClient } from '@tanstack/vue-query'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import CurrencyText from '@/components/CurrencyText.vue'
import ConfirmLeaveDialog from '@/components/ConfirmLeaveDialog.vue'
import DatePicker from '@/components/DatePicker.vue'
import PhoneInput from '@/components/PhoneInput.vue'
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
import {
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import {
  InputGroup,
  InputGroupAddon,
  InputGroupInput,
  InputGroupText,
} from '@/components/ui/input-group'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Separator } from '@/components/ui/separator'
import { Spinner } from '@/components/ui/spinner'
import { Textarea } from '@/components/ui/textarea'
import { todayUtc } from '@/features/engagements/display'
import { toTypedSchema } from '@/lib/zodSchema'
import { isSectionReleased } from '@/workspaces/agency/navigation'
import { createProspect, prospectErrorKey, prospectKeys, updateProspect } from '../api'
import { toDay } from '../display'
import {
  emptyProspectForm,
  prospectFormSchema,
  prospectToFormValues,
  toCreateProspectPayload,
  toUpdateProspectPayload,
} from '../schema'
import { ENGAGEMENT_TYPES, PROSPECT_SOURCES, SALUTATIONS, type ApiProspect } from '../types'

/**
 * New prospect / Edit prospect, in a dialog over the list or the prospect's
 * page: who they are, how to reach them, what they want and where they came
 * from. Closing with unsaved changes asks first; it can't be closed while
 * saving. On success the parent is told which prospect was saved.
 */
const open = defineModel<boolean>('open', { required: true })
const props = defineProps<{
  /** The agency's currency, for the budget (null until known). */
  currency: string | null
  /** Editing: the saved prospect. */
  prospect?: ApiProspect | null
}>()
const emit = defineEmits<{ saved: [prospect: ApiProspect] }>()

const { t } = useI18n()
const queryClient = useQueryClient()
const today = todayUtc()

const editing = computed(() => !!props.prospect)
/** A saved budget keeps its own currency. */
const currency = computed(() => props.prospect?.budget_range?.currency || props.currency || null)
const savedMoveDate = computed(() => toDay(props.prospect?.desired_move_date))
/** The picker starts at today; a saved date already passed stays selectable. */
const minMoveDate = computed(() =>
  savedMoveDate.value && savedMoveDate.value < today ? savedMoveDate.value : today,
)
/** Rental always; sales and tax once those parts of the app are released. */
const engagementTypes = ENGAGEMENT_TYPES.filter(
  (type) => type === 'rental' || isSectionReleased(type),
)

const schema = computed(() =>
  toTypedSchema(
    prospectFormSchema(currency.value ?? 'XOF', {
      today,
      savedMoveDate: savedMoveDate.value || undefined,
    }),
  ),
)
const { handleSubmit, meta, isSubmitting, resetForm } = useForm({
  validationSchema: schema,
  initialValues: emptyProspectForm(),
  // The fields unmount when the dialog closes; opening it resets them.
  keepValuesOnUnmount: true,
})

const errorKey = ref<string | null>(null)
const confirmDiscard = ref(false)
/** The failure, scrolled into view in the dialog's own scroll area. */
const errorAlert = useTemplateRef<{ $el: HTMLElement }>('errorAlert')

watch(
  open,
  (isOpen) => {
    if (!isOpen) return
    errorKey.value = null
    resetForm({
      values: props.prospect ? prospectToFormValues(props.prospect) : emptyProspectForm(),
    })
  },
  { immediate: true },
)

const submit = handleSubmit(async (values) => {
  if (!currency.value) return
  errorKey.value = null
  let saved: ApiProspect
  try {
    saved = props.prospect
      ? await updateProspect(
          props.prospect.id,
          toUpdateProspectPayload(values, currency.value, props.prospect),
        )
      : await createProspect(toCreateProspectPayload(values, currency.value))
  } catch (error) {
    errorKey.value = prospectErrorKey(error)
    await nextTick()
    errorAlert.value?.$el?.scrollIntoView?.({ block: 'nearest', behavior: 'smooth' })
    return
  }
  queryClient.setQueryData(prospectKeys.detail(saved.id), saved)
  await queryClient.invalidateQueries({ queryKey: prospectKeys.lists() })
  open.value = false
  emit('saved', saved)
})

function onOpenChange(value: boolean) {
  if (value || isSubmitting.value) return
  if (meta.value.dirty) confirmDiscard.value = true
  else open.value = false
}

function discard() {
  confirmDiscard.value = false
  open.value = false
}
</script>

<template>
  <Dialog :open="open" @update:open="onOpenChange">
    <DialogContent
      class="max-h-[90dvh] overflow-y-auto sm:max-w-2xl"
      data-testid="prospect-form-dialog"
    >
      <DialogHeader>
        <DialogTitle>{{
          t(editing ? 'prospects.form.editTitle' : 'prospects.form.newTitle')
        }}</DialogTitle>
        <DialogDescription>{{
          t(editing ? 'prospects.form.editDescription' : 'prospects.form.newDescription')
        }}</DialogDescription>
      </DialogHeader>

      <Alert
        v-if="errorKey"
        ref="errorAlert"
        variant="destructive"
        role="alert"
        data-testid="prospect-form-error"
      >
        <CircleAlert />
        <AlertDescription>{{ t(errorKey) }}</AlertDescription>
      </Alert>
      <Alert
        v-if="!currency"
        variant="destructive"
        role="alert"
        data-testid="prospect-form-no-currency"
      >
        <CircleAlert />
        <AlertDescription>{{ t('prospects.errors.noCurrency') }}</AlertDescription>
      </Alert>

      <form
        id="prospect-form"
        class="grid gap-4"
        novalidate
        data-testid="prospect-form"
        @submit="submit"
      >
        <div class="grid items-start gap-3 sm:grid-cols-[8rem_minmax(0,1fr)_minmax(0,1fr)]">
          <FormField v-slot="{ componentField }" name="salutation">
            <FormItem>
              <FormLabel>{{ t('prospects.form.salutation') }}</FormLabel>
              <Select v-bind="componentField">
                <FormControl>
                  <SelectTrigger class="w-full" data-testid="prospect-form-salutation">
                    <SelectValue />
                  </SelectTrigger>
                </FormControl>
                <SelectContent>
                  <SelectItem value="none">{{ t('prospects.form.noSalutation') }}</SelectItem>
                  <SelectItem v-for="s in SALUTATIONS" :key="s" :value="s">
                    {{ t(`prospects.salutations.${s}`) }}
                  </SelectItem>
                </SelectContent>
              </Select>
            </FormItem>
          </FormField>
          <FormField v-slot="{ componentField }" name="first_name">
            <FormItem>
              <FormLabel>
                {{ t('prospects.form.firstName') }}<span class="text-destructive">*</span>
              </FormLabel>
              <FormControl>
                <Input autocomplete="off" aria-required="true" v-bind="componentField" />
              </FormControl>
              <FormMessage />
            </FormItem>
          </FormField>
          <FormField v-slot="{ componentField }" name="last_name">
            <FormItem>
              <FormLabel>
                {{ t('prospects.form.lastName') }}<span class="text-destructive">*</span>
              </FormLabel>
              <FormControl>
                <Input autocomplete="off" aria-required="true" v-bind="componentField" />
              </FormControl>
              <FormMessage />
            </FormItem>
          </FormField>
        </div>

        <div class="grid items-start gap-3 sm:grid-cols-2">
          <FormField v-slot="{ componentField }" name="email">
            <FormItem>
              <FormLabel>
                {{ t('prospects.form.email') }}<span class="text-destructive">*</span>
              </FormLabel>
              <FormControl>
                <Input
                  type="email"
                  autocomplete="off"
                  aria-required="true"
                  :disabled="editing"
                  v-bind="componentField"
                />
              </FormControl>
              <FormDescription v-if="editing">{{
                t('prospects.form.emailLocked')
              }}</FormDescription>
              <FormMessage />
            </FormItem>
          </FormField>
          <FormField v-slot="{ componentField }" name="phone_number">
            <FormItem>
              <FormLabel>
                {{ t('prospects.form.phone') }}<span class="text-destructive">*</span>
              </FormLabel>
              <FormControl>
                <PhoneInput aria-required="true" v-bind="componentField" />
              </FormControl>
              <FormMessage />
            </FormItem>
          </FormField>
        </div>

        <div class="grid items-start gap-3 sm:grid-cols-2">
          <!-- The old app asks the source only when adding: it doesn't change. -->
          <FormField v-if="!editing" v-slot="{ componentField }" name="source">
            <FormItem>
              <FormLabel>
                {{ t('prospects.form.source') }}<span class="text-destructive">*</span>
              </FormLabel>
              <Select v-bind="componentField">
                <FormControl>
                  <SelectTrigger class="w-full" data-testid="prospect-form-source">
                    <SelectValue />
                  </SelectTrigger>
                </FormControl>
                <SelectContent>
                  <SelectItem v-for="s in PROSPECT_SOURCES" :key="s" :value="s">
                    {{ t(`prospects.sources.${s}`) }}
                  </SelectItem>
                </SelectContent>
              </Select>
            </FormItem>
          </FormField>
          <FormField
            v-if="engagementTypes.length > 1"
            v-slot="{ componentField }"
            name="engagement_type"
          >
            <FormItem>
              <FormLabel>{{ t('prospects.form.engagementType') }}</FormLabel>
              <Select v-bind="componentField">
                <FormControl>
                  <SelectTrigger class="w-full" data-testid="prospect-form-engagement">
                    <SelectValue />
                  </SelectTrigger>
                </FormControl>
                <SelectContent>
                  <SelectItem v-for="e in engagementTypes" :key="e" :value="e">
                    {{ t(`prospects.engagementTypes.${e}`) }}
                  </SelectItem>
                </SelectContent>
              </Select>
            </FormItem>
          </FormField>
        </div>

        <Separator />

        <div class="grid items-start gap-3 sm:grid-cols-3">
          <FormField v-slot="{ componentField }" name="desired_move_date">
            <FormItem>
              <FormLabel>{{ t('prospects.form.moveIn') }}</FormLabel>
              <FormControl>
                <DatePicker
                  :min="minMoveDate"
                  data-testid="prospect-form-move-in"
                  v-bind="componentField"
                />
              </FormControl>
              <FormMessage />
            </FormItem>
          </FormField>
          <FormField v-slot="{ componentField }" name="budget_min">
            <FormItem>
              <FormLabel>{{ t('prospects.form.budgetMin') }}</FormLabel>
              <InputGroup>
                <FormControl>
                  <InputGroupInput inputmode="decimal" autocomplete="off" v-bind="componentField" />
                </FormControl>
                <InputGroupAddon align="inline-end">
                  <InputGroupText><CurrencyText :currency="currency ?? ''" /></InputGroupText>
                </InputGroupAddon>
              </InputGroup>
              <FormMessage />
            </FormItem>
          </FormField>
          <FormField v-slot="{ componentField }" name="budget_max">
            <FormItem>
              <FormLabel>{{ t('prospects.form.budgetMax') }}</FormLabel>
              <InputGroup>
                <FormControl>
                  <InputGroupInput inputmode="decimal" autocomplete="off" v-bind="componentField" />
                </FormControl>
                <InputGroupAddon align="inline-end">
                  <InputGroupText><CurrencyText :currency="currency ?? ''" /></InputGroupText>
                </InputGroupAddon>
              </InputGroup>
              <FormMessage />
            </FormItem>
          </FormField>
        </div>

        <FormField v-slot="{ componentField }" name="notes">
          <FormItem>
            <FormLabel>{{ t('prospects.form.notes') }}</FormLabel>
            <FormControl>
              <Textarea
                rows="3"
                :placeholder="t('prospects.form.notesPlaceholder')"
                data-testid="prospect-form-notes"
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
          form="prospect-form"
          class="rounded-full"
          :disabled="isSubmitting || !currency"
          data-testid="prospect-form-submit"
        >
          <Spinner v-if="isSubmitting" />
          {{ t(editing ? 'prospects.form.save' : 'prospects.form.create') }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>

  <ConfirmLeaveDialog :open="confirmDiscard" @stay="confirmDiscard = false" @leave="discard" />
</template>
