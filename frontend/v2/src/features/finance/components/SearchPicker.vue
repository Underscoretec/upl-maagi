<script setup lang="ts">
import { ref, watch } from 'vue'
import { ChevronDown, Search, X } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import { InputGroup, InputGroupAddon, InputGroupInput } from '@/components/ui/input-group'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import { Skeleton } from '@/components/ui/skeleton'

export interface PickerOption {
  id: string
  label: string
  hint?: string
  disabled?: boolean
}

/**
 * A field that searches the SERVER: it opens a search box over the matches.
 * The parent owns the term, the request and what is chosen. Attributes (id,
 * aria-*, data-testid from FormControl) go to the button that opens it.
 */
defineOptions({ inheritAttrs: false })
defineProps<{
  /** What is chosen; empty shows the placeholder. */
  selected: string
  /** What the field is for, to name the search box and the clear button. */
  label: string
  placeholder?: string
  options: PickerOption[]
  loading?: boolean
  failed?: boolean
}>()
const term = defineModel<string>('term', { required: true })
const open = defineModel<boolean>('open', { default: false })
const emit = defineEmits<{ choose: [id: string]; clear: []; retry: [] }>()

const { t } = useI18n()
const chosen = ref(false)

watch(open, (now) => {
  if (!now) term.value = ''
})

function choose(id: string) {
  chosen.value = true
  emit('choose', id)
  open.value = false
}
</script>

<template>
  <div class="flex items-center gap-1.5">
    <Popover v-model:open="open">
      <PopoverTrigger as-child>
        <Button
          v-bind="$attrs"
          type="button"
          variant="outline"
          class="min-w-0 flex-1 justify-between font-normal"
        >
          <span class="truncate" :class="!selected && 'text-muted-foreground'">
            {{ selected || placeholder || t('finance.create.picker.choose') }}
          </span>
          <ChevronDown class="opacity-50" aria-hidden="true" />
        </Button>
      </PopoverTrigger>
      <PopoverContent align="start" class="w-(--reka-popover-trigger-width) min-w-64 gap-2 p-2">
        <InputGroup>
          <InputGroupAddon><Search aria-hidden="true" /></InputGroupAddon>
          <InputGroupInput
            v-model="term"
            type="search"
            autocomplete="off"
            :aria-label="label"
            :placeholder="t('finance.create.picker.search')"
            data-testid="picker-search"
          />
        </InputGroup>

        <div v-if="failed" class="flex items-center justify-between gap-2 p-1 text-table">
          <span class="text-destructive" role="alert">{{ t('finance.create.picker.error') }}</span>
          <Button type="button" variant="outline" size="sm" @click="emit('retry')">
            {{ t('common.retry') }}
          </Button>
        </div>
        <div
          v-else-if="loading"
          class="grid gap-1.5"
          role="status"
          :aria-label="t('finance.create.picker.loading')"
        >
          <Skeleton v-for="n in 3" :key="n" class="h-8" />
        </div>
        <p v-else-if="options.length === 0" class="p-2 text-table text-muted-foreground">
          {{ t('finance.create.picker.empty') }}
        </p>
        <ul v-else class="max-h-60 overflow-y-auto">
          <li v-for="option in options" :key="option.id">
            <Button
              type="button"
              variant="ghost"
              class="h-auto w-full justify-start py-1.5 text-left font-normal"
              :disabled="option.disabled"
              data-testid="picker-option"
              @click="choose(option.id)"
            >
              <span class="grid min-w-0">
                <span class="truncate">{{ option.label }}</span>
                <span v-if="option.hint" class="truncate text-xs text-muted-foreground">
                  {{ option.hint }}
                </span>
              </span>
            </Button>
          </li>
        </ul>
      </PopoverContent>
    </Popover>
    <Button
      v-if="selected"
      type="button"
      variant="ghost"
      size="icon-sm"
      :aria-label="t('finance.create.picker.clear', { label })"
      @click="emit('clear')"
    >
      <X />
    </Button>
  </div>
</template>
