<script setup lang="ts">
import { computed, ref } from 'vue'
import { CircleAlert, CircleCheck, LinkIcon } from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'

import PasswordInput from '@/components/PasswordInput.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import {
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Skeleton } from '@/components/ui/skeleton'
import { Spinner } from '@/components/ui/spinner'
import { isApiError } from '@/lib/api'
import { toTypedSchema } from '@/lib/zodSchema'
import * as authApi from '../api'
import AuthSection from '../components/AuthSection.vue'
import { authErrorKey } from '../errors'
import { PASSWORD_MIN_LENGTH, resetPasswordSchema } from '../schemas'

/**
 * The page behind the reset email's link (/reset-password?token=). The token
 * is checked first (GET /auth/reset-password/validate, always 200 with
 * `valid`), so a dead link says so before the person types anything.
 */
const { t } = useI18n()
const route = useRoute()

const token = computed(() => (typeof route.query.token === 'string' ? route.query.token : ''))

const status = useQuery({
  queryKey: computed(() => ['auth', 'reset-token', token.value]),
  queryFn: ({ signal }) => authApi.validateResetToken(token.value, signal),
  enabled: computed(() => token.value !== ''),
  // The token is a secret and single-use: keep nothing.
  staleTime: 0,
  gcTime: 0,
})

/** The link was used or expired while the form was open (the reset answered 400). */
const usedUp = ref(false)
const done = ref(false)
const errorKey = ref<string | null>(null)

type View = 'loading' | 'error' | 'invalid' | 'form' | 'done'
const view = computed<View>(() => {
  if (done.value) return 'done'
  if (!token.value || usedUp.value) return 'invalid'
  if (status.isPending.value) return 'loading'
  if (status.isError.value) return 'error'
  return status.data.value?.valid ? 'form' : 'invalid'
})

const { handleSubmit, submitCount, isSubmitting } = useForm({
  validationSchema: toTypedSchema(resetPasswordSchema),
  initialValues: { password: '', confirmPassword: '' },
})

const onSubmit = handleSubmit(async ({ password }) => {
  errorKey.value = null
  try {
    await authApi.resetPassword(token.value, password)
    done.value = true
  } catch (error) {
    // 400: the token is invalid, expired or already used (password_reset_handler.go).
    if (isApiError(error) && error.status === 400) usedUp.value = true
    else errorKey.value = authErrorKey(error)
  }
})
</script>

<template>
  <AuthSection
    :title="t(view === 'done' ? 'auth.reset.doneTitle' : 'auth.reset.title')"
    :description="
      view === 'form'
        ? t('auth.reset.description', { email: status.data.value?.masked_email ?? '' })
        : undefined
    "
  >
    <div v-if="view === 'loading'" class="grid gap-3" aria-busy="true">
      <span class="sr-only" role="status">{{ t('auth.common.checkingLink') }}</span>
      <Skeleton class="h-4 w-3/4" />
      <Skeleton class="h-8 w-full" />
      <Skeleton class="h-8 w-full" />
    </div>

    <div v-else-if="view === 'error'" class="grid gap-4" data-testid="reset-load-error">
      <Alert variant="destructive" role="alert">
        <CircleAlert />
        <AlertDescription>{{ t(authErrorKey(status.error.value)) }}</AlertDescription>
      </Alert>
      <Button type="button" variant="outline" @click="status.refetch()">
        {{ t('auth.common.retry') }}
      </Button>
    </div>

    <div v-else-if="view === 'invalid'" class="grid gap-4" data-testid="reset-invalid">
      <Alert>
        <LinkIcon />
        <AlertDescription>{{ t('auth.reset.invalid') }}</AlertDescription>
      </Alert>
      <Button as-child>
        <RouterLink :to="{ name: 'forgot-password' }">{{ t('auth.reset.requestNew') }}</RouterLink>
      </Button>
      <Button as-child variant="link" size="sm">
        <RouterLink :to="{ name: 'login' }">{{ t('auth.common.backToLogin') }}</RouterLink>
      </Button>
    </div>

    <div v-else-if="view === 'done'" class="grid gap-4" data-testid="reset-done">
      <Alert role="status">
        <CircleCheck />
        <AlertDescription>{{ t('auth.reset.done') }}</AlertDescription>
      </Alert>
      <Button as-child>
        <RouterLink :to="{ name: 'login' }" data-testid="reset-sign-in">
          {{ t('auth.common.signIn') }}
        </RouterLink>
      </Button>
    </div>

    <div v-else>
      <form class="grid gap-4" novalidate @submit="onSubmit">
        <Alert v-if="errorKey" variant="destructive" role="alert" data-testid="reset-error">
          <CircleAlert />
          <AlertDescription>{{ t(errorKey) }}</AlertDescription>
        </Alert>

        <FormField
          v-slot="{ componentField }"
          name="password"
          :validate-on-model-update="submitCount > 0"
        >
          <FormItem>
            <FormLabel>{{ t('auth.common.newPassword') }}</FormLabel>
            <FormControl>
              <PasswordInput autocomplete="new-password" autofocus v-bind="componentField" />
            </FormControl>
            <FormDescription>
              {{ t('auth.common.passwordHint', { min: PASSWORD_MIN_LENGTH }) }}
            </FormDescription>
            <FormMessage />
          </FormItem>
        </FormField>

        <FormField
          v-slot="{ componentField }"
          name="confirmPassword"
          :validate-on-model-update="submitCount > 0"
        >
          <FormItem>
            <FormLabel>{{ t('auth.common.confirmPassword') }}</FormLabel>
            <FormControl>
              <PasswordInput autocomplete="new-password" v-bind="componentField" />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>

        <Button type="submit" class="w-full" :disabled="isSubmitting">
          <Spinner v-if="isSubmitting" />
          {{ t(isSubmitting ? 'auth.reset.submitting' : 'auth.reset.submit') }}
        </Button>
      </form>
    </div>
  </AuthSection>
</template>
