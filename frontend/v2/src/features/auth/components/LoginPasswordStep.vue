<script setup lang="ts">
import { ref } from 'vue'
import { Eye, EyeOff } from '@lucide/vue'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { toTypedSchema } from '@/lib/zodSchema'
import { passwordSchema } from '../schemas'
import { Spinner } from '@/components/ui/spinner'

defineProps<{ identifier: string; agencyName?: string; busy: boolean }>()
const emit = defineEmits<{ submit: [password: string]; back: [] }>()

const { t } = useI18n()

const { handleSubmit, submitCount } = useForm({
  validationSchema: toTypedSchema(passwordSchema),
  initialValues: { password: '' },
})

const showPassword = ref(false)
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
        <FormLabel>{{ t('auth.login.password') }}</FormLabel>
        <div class="relative">
          <FormControl>
            <Input
              :type="showPassword ? 'text' : 'password'"
              autocomplete="current-password"
              autofocus
              class="pr-10"
              v-bind="componentField"
            />
          </FormControl>
          <Button
            type="button"
            variant="ghost"
            size="icon"
            class="absolute inset-y-0 right-0 h-full text-muted-foreground"
            :aria-label="t(showPassword ? 'auth.login.hidePassword' : 'auth.login.showPassword')"
            :aria-pressed="showPassword"
            @click="showPassword = !showPassword"
          >
            <EyeOff v-if="showPassword" />
            <Eye v-else />
          </Button>
        </div>
        <FormMessage />
      </FormItem>
    </FormField>

    <Button type="submit" class="w-full" :disabled="busy">
      <Spinner v-if="busy" />
      {{ t(busy ? 'auth.login.submitting' : 'auth.login.submit') }}
    </Button>
  </form>
</template>
