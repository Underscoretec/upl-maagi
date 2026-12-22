<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { CircleAlert } from '@lucide/vue'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'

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
import { FormControl, FormDescription, FormField, FormItem, FormLabel } from '@/components/ui/form'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import { Spinner } from '@/components/ui/spinner'
import { toTypedSchema } from '@/lib/zodSchema'
import { prospectErrorKey, startVetting } from '../api'
import { prospectName } from '../display'
import { startVettingSchema } from '../schema'
import { VETTING_TYPES, type ApiProspect } from '../types'

/**
 * "Start vetting": the agency's checks on the applicant, at the depth chosen
 * (basic: identity and employment; standard: plus credit and references;
 * comprehensive: plus background and rental history). With "approve
 * automatically", a pass approves the prospect without another step.
 */
const open = defineModel<boolean>('open', { required: true })
const props = defineProps<{ prospect: ApiProspect }>()
const emit = defineEmits<{ done: [prospect: ApiProspect] }>()

const { t, te } = useI18n()
const name = computed(() => prospectName(t, te, props.prospect))

const initial = () => ({ workflow_type: 'standard' as const, auto_approve: false })
const { handleSubmit, resetForm, isSubmitting } = useForm({
  validationSchema: toTypedSchema(startVettingSchema),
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
    const updated = await startVetting(props.prospect.id, values.workflow_type, values.auto_approve)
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
    <DialogContent class="sm:max-w-lg" data-testid="prospect-vetting-dialog">
      <DialogHeader>
        <DialogTitle>{{ t('prospects.vetting.startTitle', { name }) }}</DialogTitle>
        <DialogDescription>{{ t('prospects.vetting.startDescription') }}</DialogDescription>
      </DialogHeader>

      <Alert
        v-if="errorKey"
        variant="destructive"
        role="alert"
        data-testid="prospect-vetting-error"
      >
        <CircleAlert />
        <AlertDescription>{{ t(errorKey) }}</AlertDescription>
      </Alert>

      <form id="prospect-vetting-form" class="grid gap-4" novalidate @submit="submit">
        <FormField v-slot="{ componentField }" name="workflow_type">
          <FormItem>
            <FormLabel>{{ t('prospects.vetting.depth') }}</FormLabel>
            <FormControl>
              <RadioGroup v-bind="componentField" class="gap-2">
                <label
                  v-for="type in VETTING_TYPES"
                  :key="type"
                  class="flex cursor-pointer items-start gap-3 rounded-lg border p-3 has-data-[state=checked]:border-primary"
                >
                  <RadioGroupItem :value="type" class="mt-0.5" :data-testid="`vetting-${type}`" />
                  <span class="grid gap-0.5">
                    <span class="text-sm font-medium">{{
                      t(`prospects.vetting.types.${type}`)
                    }}</span>
                    <span class="text-xs text-muted-foreground">{{
                      t(`prospects.vetting.typeHints.${type}`)
                    }}</span>
                  </span>
                </label>
              </RadioGroup>
            </FormControl>
          </FormItem>
        </FormField>

        <FormField v-slot="{ value, handleChange }" type="checkbox" name="auto_approve">
          <FormItem class="flex flex-row items-start gap-3">
            <FormControl>
              <Checkbox
                :model-value="value"
                data-testid="vetting-auto-approve"
                @update:model-value="handleChange"
              />
            </FormControl>
            <div class="grid gap-1">
              <FormLabel class="font-normal">{{ t('prospects.vetting.autoApprove') }}</FormLabel>
              <FormDescription>{{ t('prospects.vetting.autoApproveHint') }}</FormDescription>
            </div>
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
          form="prospect-vetting-form"
          class="rounded-full"
          :disabled="isSubmitting"
          data-testid="prospect-vetting-confirm"
        >
          <Spinner v-if="isSubmitting" />
          {{ t('prospects.actions.start_vetting') }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
