<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ChevronDown } from '@lucide/vue'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'
import { z } from 'zod'

import { Button } from '@/components/ui/button'
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import { toTypedSchema } from '@/lib/zodSchema'

/**
 * A filter button for a word: "City" opens one field and Apply sends it. The
 * value is the trimmed text, or null when nothing is filtered. Free text is
 * sent as a query value (encoded by the API client), never as markup.
 */
defineOptions({ inheritAttrs: false })

defineProps<{ label: string }>()
const model = defineModel<string | null>({ default: null })

const { t } = useI18n()
const open = ref(false)

const MAX = 100
const { handleSubmit, resetForm } = useForm({
  validationSchema: toTypedSchema(
    z.object({ text: z.string().trim().max(MAX, { error: 'common.filter.text.tooLong' }) }),
  ),
  initialValues: { text: model.value ?? '' },
})

watch(open, (isOpen) => {
  if (isOpen) resetForm({ values: { text: model.value ?? '' } })
})

const apply = handleSubmit((values) => {
  model.value = values.text || null
  open.value = false
})

function clear() {
  model.value = null
  open.value = false
}

const active = computed(() => !!model.value)
</script>

<template>
  <Popover v-model:open="open">
    <PopoverTrigger as-child>
      <Button
        v-bind="$attrs"
        variant="outline"
        size="lg"
        class="max-w-56 rounded-full px-3"
        :class="active && 'border-primary text-foreground ring-1 ring-primary'"
        :aria-label="t('common.filter.summary', { label, value: model ?? t('common.filter.all') })"
      >
        <span class="truncate font-light">{{ model ?? label }}</span>
        <ChevronDown class="text-muted-foreground" />
      </Button>
    </PopoverTrigger>
    <PopoverContent align="start" class="w-64">
      <form class="grid gap-3" novalidate @submit.prevent="apply">
        <FormField v-slot="{ componentField }" name="text">
          <FormItem>
            <FormLabel>{{ label }}</FormLabel>
            <FormControl>
              <Input autocomplete="off" :maxlength="MAX + 20" v-bind="componentField" />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
        <div class="flex justify-between gap-2">
          <Button type="button" variant="ghost" size="sm" :disabled="!active" @click="clear">
            {{ t('common.filter.clear') }}
          </Button>
          <Button type="submit" size="sm" class="rounded-full">
            {{ t('common.filter.apply') }}
          </Button>
        </div>
      </form>
    </PopoverContent>
  </Popover>
</template>
