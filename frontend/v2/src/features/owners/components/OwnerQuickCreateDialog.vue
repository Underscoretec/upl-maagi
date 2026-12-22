<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { CircleAlert } from '@lucide/vue'
import { useQueryClient } from '@tanstack/vue-query'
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
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { isApiError } from '@/lib/api'
import { toTypedSchema } from '@/lib/zodSchema'
import { createOwner, ownerKeys } from '../api'
import { ownerErrorTarget, toCreateOwnerPayload } from '../payload'
import { EMPTY_OWNER, ownerFormSchema, type OwnerFormInput } from '../schemas'
import { OWNER_TYPES, type CreatedOwner } from '../types'
import { Spinner } from '@/components/ui/spinner'

/**
 * "Create owner" without leaving the page (new property, step 2): the owner
 * type, its name, email and phone, and the portal invitation. Same rules as the
 * full form, plus a phone number (the design asks for one here).
 */
const open = defineModel<boolean>('open', { required: true })
/** The new owner, with the invitation's outcome (CreatedOwner). */
const emit = defineEmits<{ created: [owner: CreatedOwner] }>()

const { t } = useI18n()
const queryClient = useQueryClient()

const quickOwnerSchema = ownerFormSchema.refine((v) => !!v.phone, {
  path: ['phone'],
  error: 'owners.validation.phoneRequired',
  when: () => true,
})

const { handleSubmit, isSubmitting, values, resetForm, setFieldError, submitCount } = useForm({
  validationSchema: toTypedSchema(quickOwnerSchema),
  initialValues: { ...EMPTY_OWNER, send_invitation: true },
  keepValuesOnUnmount: true,
})

const errorKey = ref<string | null>(null)
const individual = computed(() => values.owner_type === 'individual')
const live = computed(() => submitCount.value > 0)

// A fresh form each time it opens.
watch(open, (isOpen) => {
  if (isOpen) {
    errorKey.value = null
    resetForm({ values: { ...EMPTY_OWNER, send_invitation: true } })
  }
})

const onSubmit = handleSubmit(async (formValues) => {
  errorKey.value = null
  try {
    const owner = await createOwner(toCreateOwnerPayload(formValues))
    await queryClient.invalidateQueries({ queryKey: ownerKeys.all })
    emit('created', owner)
    open.value = false
  } catch (error) {
    const target = isApiError(error)
      ? ownerErrorTarget(error.status, error.code, error.details)
      : { key: 'owners.form.errors.generic' }
    if ('field' in target) setFieldError(target.field as keyof OwnerFormInput, target.key)
    else errorKey.value = target.key
  }
})
</script>

<template>
  <Dialog v-model:open="open">
    <DialogContent class="sm:max-w-lg" data-testid="owner-quick-create">
      <DialogHeader>
        <DialogTitle>{{ t('owners.quickCreate.title') }}</DialogTitle>
        <DialogDescription>{{ t('owners.quickCreate.description') }}</DialogDescription>
      </DialogHeader>

      <Alert v-if="errorKey" variant="destructive" role="alert">
        <CircleAlert />
        <AlertDescription>{{ t(errorKey) }}</AlertDescription>
      </Alert>

      <form
        id="owner-quick-create-form"
        class="grid items-start gap-4 sm:grid-cols-2"
        novalidate
        @submit="onSubmit"
      >
        <FormField v-slot="{ componentField }" name="owner_type">
          <FormItem :class="individual && 'sm:col-span-2'">
            <FormLabel>
              {{ t('owners.form.fields.type') }}<span class="text-destructive">*</span>
            </FormLabel>
            <Select v-bind="componentField">
              <FormControl>
                <SelectTrigger class="w-full" data-testid="quick-owner-type">
                  <SelectValue />
                </SelectTrigger>
              </FormControl>
              <SelectContent>
                <SelectItem v-for="type in OWNER_TYPES" :key="type" :value="type">
                  {{ t(`owners.types.${type}`) }}
                </SelectItem>
              </SelectContent>
            </Select>
            <FormMessage />
          </FormItem>
        </FormField>

        <template v-if="individual">
          <FormField v-slot="{ componentField }" name="first_name" :validate-on-model-update="live">
            <FormItem>
              <FormLabel>
                {{ t('owners.form.fields.firstName') }}<span class="text-destructive">*</span>
              </FormLabel>
              <FormControl>
                <Input autocomplete="off" aria-required="true" v-bind="componentField" />
              </FormControl>
              <FormMessage />
            </FormItem>
          </FormField>
          <FormField v-slot="{ componentField }" name="last_name" :validate-on-model-update="live">
            <FormItem>
              <FormLabel>
                {{ t('owners.form.fields.lastName') }}<span class="text-destructive">*</span>
              </FormLabel>
              <FormControl>
                <Input autocomplete="off" aria-required="true" v-bind="componentField" />
              </FormControl>
              <FormMessage />
            </FormItem>
          </FormField>
        </template>
        <template v-else>
          <FormField
            v-slot="{ componentField }"
            name="company_name"
            :validate-on-model-update="live"
          >
            <FormItem>
              <FormLabel>
                {{ t(`owners.form.entityName.${values.owner_type}`)
                }}<span class="text-destructive">*</span>
              </FormLabel>
              <FormControl>
                <Input
                  autocomplete="off"
                  aria-required="true"
                  :placeholder="t('owners.quickCreate.companyPlaceholder')"
                  v-bind="componentField"
                />
              </FormControl>
              <FormMessage />
            </FormItem>
          </FormField>
          <FormField
            v-if="values.owner_type === 'joint_tenancy'"
            v-slot="{ componentField }"
            name="manager_name"
            :validate-on-model-update="live"
          >
            <FormItem class="sm:col-span-2">
              <FormLabel>
                {{ t('owners.form.fields.representative') }}<span class="text-destructive">*</span>
              </FormLabel>
              <FormControl>
                <Input autocomplete="off" aria-required="true" v-bind="componentField" />
              </FormControl>
              <FormMessage />
            </FormItem>
          </FormField>
        </template>

        <FormField v-slot="{ componentField }" name="email" :validate-on-model-update="live">
          <FormItem>
            <FormLabel>
              {{ t('owners.form.fields.email') }}<span class="text-destructive">*</span>
            </FormLabel>
            <FormControl>
              <Input
                type="email"
                inputmode="email"
                autocomplete="off"
                autocapitalize="off"
                spellcheck="false"
                aria-required="true"
                :placeholder="t('owners.quickCreate.emailPlaceholder')"
                v-bind="componentField"
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField v-slot="{ componentField }" name="phone" :validate-on-model-update="live">
          <FormItem>
            <FormLabel>
              {{ t('owners.quickCreate.phone') }}<span class="text-destructive">*</span>
            </FormLabel>
            <FormControl>
              <Input
                type="tel"
                inputmode="tel"
                autocomplete="off"
                aria-required="true"
                :placeholder="t('owners.form.placeholders.phone')"
                v-bind="componentField"
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>

        <FormField v-slot="{ value, handleChange }" name="send_invitation" type="checkbox">
          <FormItem class="flex items-start gap-3 sm:col-span-2">
            <FormControl>
              <Checkbox
                :model-value="value"
                data-testid="quick-owner-invite"
                @update:model-value="handleChange"
              />
            </FormControl>
            <div class="grid gap-1">
              <FormLabel class="font-normal">{{ t('owners.quickCreate.invite') }}</FormLabel>
              <FormDescription>{{ t('owners.form.hints.invite') }}</FormDescription>
            </div>
          </FormItem>
        </FormField>
      </form>

      <DialogFooter>
        <Button variant="outline" class="rounded-full" @click="open = false">
          {{ t('owners.quickCreate.cancel') }}
        </Button>
        <Button
          type="submit"
          form="owner-quick-create-form"
          class="rounded-full"
          :disabled="isSubmitting"
          data-testid="quick-owner-submit"
        >
          <Spinner v-if="isSubmitting" />
          {{ t('owners.quickCreate.submit') }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
