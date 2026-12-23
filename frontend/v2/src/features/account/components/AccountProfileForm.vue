<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { CircleAlert, CircleCheck } from '@lucide/vue'
import { useMutation, useQueryClient } from '@tanstack/vue-query'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { DialogFooter } from '@/components/ui/dialog'
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Spinner } from '@/components/ui/spinner'
import { useAuthStore } from '@/features/auth/store'
import { isApiError } from '@/lib/api'
import { toTypedSchema } from '@/lib/zodSchema'
import { accountKeys, updateProfile } from '../api'
import { profileSchema } from '../schemas'
import type { ApiAccountProfile } from '../types'

/** Name and phone, edited in place. Email is the sign-in: read only. */
const props = defineProps<{ profile: ApiAccountProfile }>()
const emit = defineEmits<{ 'update:dirty': [dirty: boolean] }>()

const { t } = useI18n()
const auth = useAuthStore()
const queryClient = useQueryClient()

const valuesOf = (p: ApiAccountProfile) => ({
  firstName: p.first_name ?? '',
  lastName: p.last_name ?? '',
  phone: p.phone ?? '',
})

const { handleSubmit, submitCount, meta, resetForm } = useForm({
  validationSchema: toTypedSchema(profileSchema(() => Boolean(props.profile.phone))),
  initialValues: valuesOf(props.profile),
})

const dirty = computed(() => meta.value.dirty)
watch(dirty, (value) => emit('update:dirty', value), { immediate: true })

const saved = ref(false)
const errorKey = ref<string | null>(null)

const save = useMutation({
  mutationFn: updateProfile,
  onSuccess: (updated) => {
    queryClient.setQueryData(accountKeys.profile, updated)
    auth.updateUser({
      fullName: [updated.first_name, updated.last_name].filter(Boolean).join(' ') || updated.email,
    })
    resetForm({ values: valuesOf(updated) })
    saved.value = true
  },
  onError: (error) => {
    errorKey.value =
      isApiError(error) && error.code === 'network_error'
        ? 'account.errors.network'
        : 'account.errors.saveFailed'
  },
})

const onSubmit = handleSubmit(({ firstName, lastName, phone }) => {
  saved.value = false
  errorKey.value = null
  save.mutate({
    first_name: firstName,
    last_name: lastName,
    // The backend ignores an empty phone: send one only when there is one.
    ...(phone ? { phone } : {}),
  })
})

function discard() {
  resetForm({ values: valuesOf(props.profile) })
  errorKey.value = null
}

// Editing again hides the last "saved" message.
watch(dirty, (value) => {
  if (value) saved.value = false
})
</script>

<template>
  <form class="grid gap-4" novalidate data-testid="account-profile-form" @submit="onSubmit">
    <Alert v-if="errorKey" variant="destructive" role="alert" data-testid="account-profile-error">
      <CircleAlert />
      <AlertDescription>{{ t(errorKey) }}</AlertDescription>
    </Alert>
    <Alert v-else-if="saved" role="status" data-testid="account-profile-saved">
      <CircleCheck />
      <AlertDescription>{{ t('account.profile.saved') }}</AlertDescription>
    </Alert>

    <div class="grid gap-4 sm:grid-cols-2">
      <FormField
        v-slot="{ componentField }"
        name="firstName"
        :validate-on-model-update="submitCount > 0"
      >
        <FormItem>
          <FormLabel>{{ t('account.profile.firstName') }}</FormLabel>
          <FormControl>
            <Input autocomplete="given-name" v-bind="componentField" />
          </FormControl>
          <FormMessage />
        </FormItem>
      </FormField>
      <FormField
        v-slot="{ componentField }"
        name="lastName"
        :validate-on-model-update="submitCount > 0"
      >
        <FormItem>
          <FormLabel>{{ t('account.profile.lastName') }}</FormLabel>
          <FormControl>
            <Input autocomplete="family-name" v-bind="componentField" />
          </FormControl>
          <FormMessage />
        </FormItem>
      </FormField>
    </div>

    <FormField v-slot="{ componentField }" name="phone" :validate-on-model-update="submitCount > 0">
      <FormItem>
        <FormLabel>{{ t('account.profile.phone') }}</FormLabel>
        <FormControl>
          <Input
            type="tel"
            inputmode="tel"
            autocomplete="tel"
            :placeholder="t('account.profile.phonePlaceholder')"
            v-bind="componentField"
          />
        </FormControl>
        <FormMessage />
      </FormItem>
    </FormField>

    <div class="grid gap-2">
      <Label for="account-email">{{ t('account.profile.email') }}</Label>
      <Input
        id="account-email"
        :model-value="profile.email"
        type="email"
        readonly
        aria-describedby="account-email-hint"
        class="bg-muted/50"
      />
      <p id="account-email-hint" class="text-sm text-muted-foreground">
        {{ t('account.profile.emailHint') }}
      </p>
    </div>

    <DialogFooter>
      <Button
        type="button"
        variant="outline"
        :disabled="!dirty || save.isPending.value"
        data-testid="account-profile-discard"
        @click="discard"
      >
        {{ t('account.profile.discard') }}
      </Button>
      <Button
        type="submit"
        :disabled="!dirty || save.isPending.value"
        data-testid="account-profile-save"
      >
        <Spinner v-if="save.isPending.value" />
        {{ t(save.isPending.value ? 'account.profile.saving' : 'account.profile.save') }}
      </Button>
    </DialogFooter>
  </form>
</template>
