<script setup lang="ts">
import { watch } from 'vue'
import { CircleAlert, LoaderCircle, Plus } from '@lucide/vue'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select'
import { useAuthStore } from '@/features/auth/store'
import { formatDate, formatNumber } from '@/lib/format'
import { toTypedSchema } from '@/lib/zodSchema'
import { useRecord } from '../composables/useRecord'
import { conditionErrorKey } from '../condition'
import { addKeyCustody, KEY_LABEL_MAX, keySchema, type KeyValues } from '../records'
import { KEY_ACTIONS, type MoveDetail } from '../types'

/** The keys and badges handed over or returned, and a form to add an entry. */
const props = defineProps<{ move: MoveDetail }>()
const emit = defineEmits<{ dirty: [value: boolean] }>()

const { t, te, locale } = useI18n()
const auth = useAuthStore()

/** An action the app does not know is shown as sent. */
const actionLabel = (action: string) =>
  te(`moves.records.actions.${action}`) ? t(`moves.records.actions.${action}`) : action

const form = useForm<KeyValues>({
  initialValues: { label: '', count: '1', action: 'handed_over' },
  validationSchema: toTypedSchema(keySchema),
})
watch(
  () => form.meta.value.dirty,
  (value) => emit('dirty', value),
)

const { add, busy, error } = useRecord<KeyValues>({
  moveId: () => props.move.id,
  send: (values) => addKeyCustody(props.move.id, values),
  // The next key usually goes the same way.
  added: () => form.resetForm({ values: { label: '', count: '1', action: form.values.action } }),
  message: () => t('moves.records.keyAdded'),
})
const submit = form.handleSubmit(add)
</script>

<template>
  <section class="grid gap-3" aria-labelledby="move-keys-title" data-testid="key-section">
    <h3 id="move-keys-title" class="text-sm font-semibold">{{ t('moves.records.keys') }}</h3>

    <ul v-if="move.keys.length" class="divide-y rounded-xl border text-sm">
      <li
        v-for="entry in move.keys"
        :key="entry.id"
        class="flex flex-wrap items-center justify-between gap-x-3 gap-y-1 px-3 py-2"
        data-testid="key-row"
      >
        <span class="min-w-0 wrap-anywhere">
          {{ entry.label || '—' }}
          <span class="font-medium tabular-nums">×{{ formatNumber(entry.count, locale) }}</span>
          <span v-if="entry.occurredAt" class="ml-1 text-xs text-muted-foreground">
            {{ formatDate(entry.occurredAt, locale) }}
          </span>
        </span>
        <Badge
          v-if="entry.action"
          class="ml-auto"
          :variant="entry.action === 'returned' ? 'tag-success' : 'muted'"
        >
          {{ actionLabel(entry.action) }}
        </Badge>
      </li>
    </ul>
    <p v-else class="text-sm text-muted-foreground">{{ t('moves.records.noKeys') }}</p>

    <form
      v-if="auth.can('move:manage')"
      class="grid grid-cols-[5rem_minmax(0,1fr)] items-start gap-3 rounded-xl border p-3 sm:grid-cols-[minmax(0,1fr)_5rem_9rem]"
      novalidate
      data-testid="key-form"
      @submit="submit"
    >
      <FormField v-slot="{ componentField }" name="label">
        <FormItem class="col-span-2 sm:col-span-1">
          <FormLabel>{{ t('moves.records.label') }}</FormLabel>
          <FormControl>
            <Input
              v-bind="componentField"
              autocomplete="off"
              :maxlength="KEY_LABEL_MAX"
              data-testid="key-label"
            />
          </FormControl>
          <FormMessage />
        </FormItem>
      </FormField>
      <FormField v-slot="{ componentField }" name="count">
        <FormItem>
          <FormLabel>{{ t('moves.records.count') }}</FormLabel>
          <FormControl>
            <Input
              v-bind="componentField"
              inputmode="numeric"
              autocomplete="off"
              data-testid="key-count"
            />
          </FormControl>
          <FormMessage />
        </FormItem>
      </FormField>
      <FormField v-slot="{ value, handleChange }" name="action">
        <FormItem>
          <FormLabel>{{ t('moves.records.action') }}</FormLabel>
          <FormControl>
            <NativeSelect
              class="w-full"
              :model-value="value"
              data-testid="key-action"
              @update:model-value="handleChange"
            >
              <NativeSelectOption v-for="action in KEY_ACTIONS" :key="action" :value="action">
                {{ actionLabel(action) }}
              </NativeSelectOption>
            </NativeSelect>
          </FormControl>
          <FormMessage />
        </FormItem>
      </FormField>
      <Alert v-if="error" variant="destructive" role="alert" class="col-span-full">
        <CircleAlert />
        <AlertDescription data-testid="key-error">
          {{ t(conditionErrorKey(error)) }}
        </AlertDescription>
      </Alert>
      <div class="flex flex-wrap items-center gap-3 col-span-full">
        <Button type="submit" shape="pill" size="sm" :disabled="busy" data-testid="key-add">
          <LoaderCircle v-if="busy" class="animate-spin" aria-hidden="true" />
          <Plus v-else aria-hidden="true" />{{ t('moves.records.addKey') }}
        </Button>
        <p class="text-xs text-muted-foreground">{{ t('moves.records.permanent') }}</p>
      </div>
    </form>
  </section>
</template>
