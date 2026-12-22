<script setup lang="ts">
import { ref } from 'vue'
import { CircleAlert, MailCheck } from '@lucide/vue'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { Spinner } from '@/components/ui/spinner'
import { toTypedSchema } from '@/lib/zodSchema'
import * as authApi from '../api'
import AuthSection from '../components/AuthSection.vue'
import { authErrorKey } from '../errors'
import { forgotPasswordSchema, isEmail } from '../schemas'

/**
 * Ask for a reset link. POST /auth/forgot-password answers the same whether
 * or not the email has an account (and when its hourly limit is reached), so
 * the page does too: it never tells who has an account.
 */
const { t } = useI18n()

// The login page passes the email it was given in history state, never in the URL.
const passed: unknown = history.state?.email
const initialEmail = typeof passed === 'string' && isEmail(passed) ? passed : ''

const { handleSubmit, submitCount, isSubmitting, values } = useForm({
  validationSchema: toTypedSchema(forgotPasswordSchema),
  initialValues: { email: initialEmail },
})

const sentTo = ref<string | null>(null)
const errorKey = ref<string | null>(null)

const onSubmit = handleSubmit(async ({ email }) => {
  errorKey.value = null
  try {
    await authApi.forgotPassword(email)
    sentTo.value = email
  } catch (error) {
    errorKey.value = authErrorKey(error)
  }
})

function tryAgain() {
  sentTo.value = null
}
</script>

<template>
  <AuthSection
    :title="t('auth.forgot.title')"
    :description="t(sentTo ? 'auth.forgot.sentDescription' : 'auth.forgot.description')"
  >
    <div v-if="sentTo" class="grid gap-4" data-testid="forgot-sent">
      <Alert role="status">
        <MailCheck />
        <AlertDescription>{{ t('auth.forgot.sent', { email: sentTo }) }}</AlertDescription>
      </Alert>
      <p class="text-sm text-muted-foreground">{{ t('auth.forgot.sentHint') }}</p>
      <Button type="button" variant="outline" @click="tryAgain">
        {{ t('auth.forgot.tryAgain') }}
      </Button>
    </div>

    <template v-else>
      <form class="grid gap-4" novalidate @submit="onSubmit">
        <Alert v-if="errorKey" variant="destructive" role="alert" data-testid="forgot-error">
          <CircleAlert />
          <AlertDescription>{{ t(errorKey) }}</AlertDescription>
        </Alert>

        <FormField
          v-slot="{ componentField }"
          name="email"
          :validate-on-model-update="submitCount > 0"
        >
          <FormItem>
            <FormLabel>{{ t('auth.forgot.email') }}</FormLabel>
            <FormControl>
              <Input
                type="email"
                inputmode="email"
                autocomplete="username"
                :placeholder="t('auth.login.identifierPlaceholder')"
                :autofocus="!values.email"
                v-bind="componentField"
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>

        <Button type="submit" class="w-full" :disabled="isSubmitting">
          <Spinner v-if="isSubmitting" />
          {{ t(isSubmitting ? 'auth.forgot.submitting' : 'auth.forgot.submit') }}
        </Button>
      </form>
    </template>

    <template #footer>
      <Button as-child variant="link" size="sm">
        <RouterLink :to="{ name: 'login' }" data-testid="back-to-login">
          {{ t('auth.common.backToLogin') }}
        </RouterLink>
      </Button>
    </template>
  </AuthSection>
</template>
