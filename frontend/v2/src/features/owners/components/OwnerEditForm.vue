<script setup lang="ts">
import { computed, ref } from 'vue'
import { CircleAlert } from '@lucide/vue'
import { useQueryClient } from '@tanstack/vue-query'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'

import ConfirmLeaveDialog from '@/components/ConfirmLeaveDialog.vue'
import CopyChip from '@/components/CopyChip.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { useLeaveGuard } from '@/composables/useLeaveGuard'
import { isApiError } from '@/lib/api'
import { toTypedSchema } from '@/lib/zodSchema'
import { ownerKeys, updateOwner } from '../api'
import { ownerNotice } from '../created'
import { ownerDisplayName } from '../display'
import { ownerErrorTarget, ownerToFormValues, toUpdateOwnerPayload } from '../payload'
import { ownerFormSchema, type OwnerFormInput } from '../schemas'
import type { ApiOwner } from '../types'
import OwnerFormFields from './OwnerFormFields.vue'
import { Spinner } from '@/components/ui/spinner'

/** The edit form for one loaded owner: PUT /owners/{id}, then back to the list. */
const props = defineProps<{ owner: ApiOwner }>()

const { t } = useI18n()
const router = useRouter()
const queryClient = useQueryClient()

const { handleSubmit, isSubmitting, meta, setFieldError } = useForm({
  validationSchema: toTypedSchema(ownerFormSchema),
  initialValues: ownerToFormValues(props.owner),
})

const guard = useLeaveGuard(computed(() => meta.value.dirty && !isSubmitting.value))
const errorKey = ref<string | null>(null)
const name = computed(() => ownerDisplayName(props.owner))

async function backToList() {
  await router.push({ name: 'agency.owners' })
}

const onSubmit = handleSubmit(async (formValues) => {
  errorKey.value = null
  // Nothing changed: no request, just go back.
  if (!meta.value.dirty) return backToList()
  try {
    const owner = await updateOwner(props.owner.id, toUpdateOwnerPayload(formValues, props.owner))
    guard.release()
    ownerNotice.value = { action: 'updated', owner }
    queryClient.setQueryData(ownerKeys.detail(owner.id), owner)
    await queryClient.invalidateQueries({ queryKey: ownerKeys.all })
    await backToList()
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
  <header class="grid gap-1">
    <div class="flex flex-wrap items-center gap-2">
      <h1 class="text-2xl font-semibold tracking-tight">{{ t('owners.edit.title') }}</h1>
      <CopyChip v-if="owner.owner_code" :value="owner.owner_code" />
    </div>
    <p class="text-sm text-muted-foreground">{{ t('owners.edit.description', { name }) }}</p>
  </header>

  <Alert v-if="errorKey" variant="destructive" role="alert" data-testid="owner-form-error">
    <CircleAlert />
    <AlertDescription>{{ t(errorKey) }}</AlertDescription>
  </Alert>

  <form class="grid gap-5" novalidate data-testid="owner-form" @submit="onSubmit">
    <OwnerFormFields mode="edit" />

    <div class="flex flex-wrap items-center justify-end gap-2">
      <Button variant="outline" as-child>
        <RouterLink :to="{ name: 'agency.owners' }">{{ t('owners.edit.cancel') }}</RouterLink>
      </Button>
      <Button type="submit" :disabled="isSubmitting" data-testid="owner-form-submit">
        <Spinner v-if="isSubmitting" />
        {{ t(isSubmitting ? 'owners.edit.submitting' : 'owners.edit.submit') }}
      </Button>
    </div>
  </form>

  <ConfirmLeaveDialog :open="guard.open.value" @stay="guard.stay" @leave="guard.leave" />
</template>
