<script setup lang="ts">
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { toTypedSchema } from '@/lib/zodSchema'
import { identifierSchema } from '../schemas'
import { Spinner } from '@/components/ui/spinner'

const props = defineProps<{ initialIdentifier: string; busy: boolean }>()
const emit = defineEmits<{ submit: [identifier: string] }>()

const { t } = useI18n()

const { handleSubmit, submitCount } = useForm({
  validationSchema: toTypedSchema(identifierSchema),
  initialValues: { identifier: props.initialIdentifier },
})

const onSubmit = handleSubmit(({ identifier }) => emit('submit', identifier))
</script>

<template>
  <form class="grid gap-4" novalidate @submit="onSubmit">
    <FormField
      v-slot="{ componentField }"
      name="identifier"
      :validate-on-model-update="submitCount > 0"
    >
      <FormItem>
        <FormLabel>{{ t('auth.login.identifier') }}</FormLabel>
        <FormControl>
          <Input
            type="text"
            inputmode="email"
            autocomplete="username"
            autocapitalize="off"
            spellcheck="false"
            :placeholder="t('auth.login.identifierPlaceholder')"
            v-bind="componentField"
          />
        </FormControl>
        <FormMessage />
      </FormItem>
    </FormField>

    <Button type="submit" class="w-full" :disabled="busy">
      <Spinner v-if="busy" />
      {{ t(busy ? 'auth.login.checking' : 'auth.login.continue') }}
    </Button>
  </form>
</template>
