<script setup lang="ts">
import { computed, ref } from 'vue'
import { ArrowLeft, CircleAlert } from '@lucide/vue'
import { useQueryClient } from '@tanstack/vue-query'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'

import ConfirmLeaveDialog from '@/components/ConfirmLeaveDialog.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { useLeaveGuard } from '@/composables/useLeaveGuard'
import { isApiError } from '@/lib/api'
import { toTypedSchema } from '@/lib/zodSchema'
import { createOwner, ownerKeys } from '../api'
import OwnerFormFields from '../components/OwnerFormFields.vue'
import { ownerNotice } from '../created'
import { invitationOutcome } from '../types'
import { ownerErrorTarget, toCreateOwnerPayload } from '../payload'
import { EMPTY_OWNER, ownerFormSchema, type OwnerFormInput } from '../schemas'
import { Spinner } from '@/components/ui/spinner'

/** Portfolio → Owners → New owner: POST /owners, then back to the list. */
const { t } = useI18n()
const router = useRouter()
const queryClient = useQueryClient()

const { handleSubmit, isSubmitting, meta, setFieldError } = useForm({
  validationSchema: toTypedSchema(ownerFormSchema),
  initialValues: EMPTY_OWNER,
  // Switching the owner type hides the other type's name fields: keep what was typed in them.
  keepValuesOnUnmount: true,
})

const guard = useLeaveGuard(computed(() => meta.value.dirty && !isSubmitting.value))
const errorKey = ref<string | null>(null)

const onSubmit = handleSubmit(async (formValues) => {
  errorKey.value = null
  try {
    const owner = await createOwner(toCreateOwnerPayload(formValues))
    guard.release()
    ownerNotice.value = { action: 'created', owner, invitation: invitationOutcome(owner) }
    await queryClient.invalidateQueries({ queryKey: ownerKeys.all })
    await router.push({ name: 'agency.owners' })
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
  <div class="mx-auto grid w-full max-w-3xl gap-5 py-2">
    <header class="grid gap-3">
      <Button variant="ghost" size="sm" class="-ml-2 w-fit text-muted-foreground" as-child>
        <RouterLink :to="{ name: 'agency.owners' }">
          <ArrowLeft />
          {{ t('agency.nav.pages.owners') }}
        </RouterLink>
      </Button>
      <div class="grid gap-1">
        <h1 class="text-2xl font-semibold tracking-tight">{{ t('owners.create.title') }}</h1>
        <p class="text-sm text-muted-foreground">{{ t('owners.create.description') }}</p>
      </div>
    </header>

    <Alert v-if="errorKey" variant="destructive" role="alert" data-testid="owner-form-error">
      <CircleAlert />
      <AlertDescription>{{ t(errorKey) }}</AlertDescription>
    </Alert>

    <form class="grid gap-5" novalidate data-testid="owner-form" @submit="onSubmit">
      <OwnerFormFields mode="create" />

      <div class="flex flex-wrap items-center justify-end gap-2">
        <Button variant="outline" as-child>
          <RouterLink :to="{ name: 'agency.owners' }">{{ t('owners.create.cancel') }}</RouterLink>
        </Button>
        <Button type="submit" :disabled="isSubmitting" data-testid="owner-form-submit">
          <Spinner v-if="isSubmitting" />
          {{ t(isSubmitting ? 'owners.create.submitting' : 'owners.create.submit') }}
        </Button>
      </div>
    </form>

    <ConfirmLeaveDialog :open="guard.open.value" @stay="guard.stay" @leave="guard.leave" />
  </div>
</template>
