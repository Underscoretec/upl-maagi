<script setup lang="ts">
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import PasswordInput from '@/components/PasswordInput.vue'
import { Button } from '@/components/ui/button'
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { Spinner } from '@/components/ui/spinner'
import { toTypedSchema } from '@/lib/zodSchema'
import { passwordSchema } from '../schemas'

defineProps<{ identifier: string; agencyName?: string; busy: boolean }>()
const emit = defineEmits<{ submit: [password: string]; back: [] }>()

const { t } = useI18n()

const { handleSubmit, submitCount } = useForm({
  validationSchema: toTypedSchema(passwordSchema),
  initialValues: { password: '' },
})

const onSubmit = handleSubmit(({ password }) => emit('submit', password))
</script>

<template>
  <form class="grid gap-4" novalidate @submit="onSubmit">
    <!-- Who is signing in, with a way back to step 1. Hidden username helps password managers. -->
    <div class="flex items-center justify-between gap-2 rounded-md border bg-muted/50 px-3 py-2">
      <span class="min-w-0">
        <span class="block truncate text-sm" data-testid="signing-in-as">{{ identifier }}</span>
        <span v-if="agencyName" class="block truncate text-xs text-muted-foreground">
          {{ agencyName }}
        </span>
      </span>
      <Button type="button" variant="link" size="sm" class="h-auto p-0" @click="emit('back')">
        {{ t('auth.login.change') }}
      </Button>
    </div>
    <input type="text" name="username" autocomplete="username" :value="identifier" hidden />

    <FormField
      v-slot="{ componentField }"
      name="password"
      :validate-on-model-update="submitCount > 0"
    >
      <FormItem>
        <div class="flex items-center justify-between gap-2">
          <FormLabel>{{ t('auth.login.password') }}</FormLabel>
          <!-- The email rides in history state, not the URL (no PII in links or logs). -->
          <Button as-child variant="link" size="sm" class="h-auto p-0 text-xs">
            <RouterLink
              :to="{ name: 'forgot-password', state: { email: identifier } }"
              data-testid="forgot-password"
            >
              {{ t('auth.login.forgotPassword') }}
            </RouterLink>
          </Button>
        </div>
        <FormControl>
          <PasswordInput autocomplete="current-password" autofocus v-bind="componentField" />
        </FormControl>
        <FormMessage />
      </FormItem>
    </FormField>

    <Button type="submit" class="w-full" :disabled="busy">
      <Spinner v-if="busy" />
      {{ t(busy ? 'auth.login.submitting' : 'auth.login.submit') }}
    </Button>
  </form>
</template>
