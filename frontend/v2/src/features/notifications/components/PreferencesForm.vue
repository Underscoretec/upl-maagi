<script setup lang="ts">
import { computed, watch } from 'vue'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import { DialogFooter } from '@/components/ui/dialog'
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { Spinner } from '@/components/ui/spinner'
import { Switch } from '@/components/ui/switch'
import { toTypedSchema } from '@/lib/zodSchema'
import { PREFERENCE_GROUPS } from '../preferences'
import { preferencesSchema } from '../schemas'

/** The switches. Takes its starting values once: a background refetch keeps the edits. */
const props = defineProps<{ values: Record<string, boolean>; pending: boolean }>()
const emit = defineEmits<{
  save: [values: Record<string, boolean>]
  reset: []
  'update:dirty': [dirty: boolean]
}>()

const { t } = useI18n()

const { handleSubmit, meta } = useForm({
  validationSchema: toTypedSchema(preferencesSchema(Object.keys(props.values))),
  initialValues: { ...props.values },
})
watch(
  () => meta.value.dirty,
  (dirty) => emit('update:dirty', dirty),
  { immediate: true },
)

const groups = computed(() =>
  Object.entries(PREFERENCE_GROUPS)
    .map(([id, names]) => ({ id, names: names.filter((name) => name in props.values) }))
    .filter((group) => group.names.length > 0),
)

const onSubmit = handleSubmit((values) => emit('save', values as Record<string, boolean>))
</script>

<template>
  <form class="grid gap-5" data-testid="preferences-form" @submit="onSubmit">
    <fieldset v-for="group in groups" :key="group.id" class="grid" :disabled="pending">
      <legend class="mb-2 text-sm font-semibold">
        {{ t(`notifications.preferences.groups.${group.id}`) }}
      </legend>
      <div class="divide-y rounded-lg border">
        <FormField
          v-for="name in group.names"
          v-slot="{ value, handleChange }"
          :key="name"
          :name="name"
        >
          <FormItem class="flex min-h-12 items-center justify-between gap-3 px-3 py-2">
            <FormLabel class="font-normal">
              {{ t(`notifications.preferences.fields.${name}`) }}
            </FormLabel>
            <FormControl>
              <Switch
                :model-value="value === true"
                :disabled="pending"
                :data-testid="`preference-${name}`"
                @update:model-value="handleChange"
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
      </div>
    </fieldset>
    <DialogFooter class="gap-2 sm:justify-between">
      <Button
        type="button"
        variant="ghost"
        :disabled="pending"
        data-testid="preferences-reset"
        @click="emit('reset')"
      >
        {{ t('notifications.preferences.reset') }}
      </Button>
      <Button type="submit" :disabled="pending || !meta.dirty" data-testid="preferences-save">
        <Spinner v-if="pending" />
        {{ t('notifications.preferences.save') }}
      </Button>
    </DialogFooter>
  </form>
</template>
