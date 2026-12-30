<script setup lang="ts">
import { computed, ref, shallowRef, useId, watch } from 'vue'
import { Search, X } from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
import { useTimeoutFn } from '@vueuse/core'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import {
  InputGroup,
  InputGroupAddon,
  InputGroupButton,
  InputGroupInput,
} from '@/components/ui/input-group'
import { Popover, PopoverAnchor, PopoverContent } from '@/components/ui/popover'
import { Skeleton } from '@/components/ui/skeleton'
import { listOwners, ownerDisplayName, ownerKeys } from '@/features/owners'
import { SEARCH_MAX, SEARCH_MIN, searchText } from '../composables/useAgencyAdvances'

/**
 * The table's search box. What is typed is sent as the list's search, and the
 * owners that match are suggested (name, company, email or code); picking one
 * filters on that owner. Nothing is asked before the typing.
 */
const owner = defineModel<string | null>({ required: true })
const search = defineModel<string>('search', { required: true })
const props = defineProps<{ name: string }>()

const { t } = useI18n()
const listId = useId()

const shown = () => (owner.value ? props.name || t('advances.filters.unknownOwner') : search.value)

const text = ref(shown())
/** The text the owners are asked for, a moment after the typing stops. */
const asked = shallowRef('')
const open = ref(false)
const active = ref(-1)
/** What this box last put in the URL: anything else came from outside. */
let applied = { owner: owner.value, search: search.value }

const typed = computed(() => text.value.trim())
const tooShort = computed(() => typed.value.length < SEARCH_MIN)

const owners = useQuery({
  queryKey: computed(() => [...ownerKeys.all, 'advance-filter', asked.value]),
  queryFn: async ({ signal }) => (await listOwners({ page: 1, search: asked.value }, signal)).items,
  enabled: computed(() => open.value && !!asked.value),
})
/** Also while the typing has not been asked yet: old matches must not be picked. */
const loading = computed(
  () => searchText(text.value) !== asked.value || (!owners.data.value && !owners.isError.value),
)
const options = computed(() =>
  loading.value || owners.isError.value || tooShort.value
    ? []
    : (owners.data.value ?? []).map((o) => ({
        id: o.id,
        label: ownerDisplayName(o) || t('advances.filters.unknownOwner'),
        hint: [o.owner_code, o.email].filter(Boolean).join(' · '),
      })),
)
watch(options, () => (active.value = -1))

function apply() {
  asked.value = searchText(text.value)
  applied = { owner: null, search: asked.value }
  if (owner.value || search.value !== asked.value) search.value = asked.value
}
const later = useTimeoutFn(apply, 300, { immediate: false })

function onInput(value: string | number) {
  text.value = String(value)
  open.value = !!typed.value
  later.start()
}

function pick(id: string) {
  const option = options.value.find((o) => o.id === id)
  later.stop()
  open.value = false
  text.value = option?.label ?? ''
  applied = { owner: id, search: '' }
  owner.value = id
}

function clear() {
  later.stop()
  open.value = false
  text.value = ''
  apply()
}

// Back, a shared link, "Clear all", or the picked owner's name arriving.
watch(
  () => [owner.value, search.value, props.name] as const,
  ([id, words]) => {
    if (id === applied.owner && words === applied.search && !id) return
    // The box's own change has not reached the URL yet, or typing goes on.
    if (later.isPending.value) return
    applied = { owner: id, search: words }
    text.value = shown()
    open.value = false
  },
)

function move(step: 1 | -1) {
  if (!open.value) {
    // A link's search: suggest for it only once asked to.
    if (owner.value || tooShort.value) return
    asked.value = searchText(text.value)
    open.value = true
    return
  }
  const count = options.value.length
  if (count) active.value = (Math.max(active.value, step === 1 ? -1 : 0) + step + count) % count
}

function onKeydown(event: KeyboardEvent) {
  if (event.isComposing) return
  if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
    event.preventDefault()
    move(event.key === 'ArrowDown' ? 1 : -1)
  } else if (event.key === 'Enter') {
    event.preventDefault()
    const option = open.value ? options.value[active.value] : undefined
    if (option) return pick(option.id)
    // Search now, without waiting.
    if (later.isPending.value) {
      later.stop()
      apply()
    }
    open.value = false
  } else if (event.key === 'Escape') {
    event.preventDefault()
    if (open.value) open.value = false
    else clear()
  } else if (event.key === 'Tab') open.value = false
}

const select = (event: FocusEvent) => (event.target as HTMLInputElement).select()
/** A click in the box itself is not "outside" the suggestions. */
const box = ref<HTMLElement | null>(null)
function keepOnBox(event: Event) {
  if (box.value?.contains(event.target as Node)) event.preventDefault()
}
</script>

<template>
  <Popover v-model:open="open">
    <PopoverAnchor as-child>
      <div ref="box">
        <InputGroup class="h-8 rounded-full" :class="(owner || search) && 'border-primary'">
          <InputGroupAddon><Search aria-hidden="true" /></InputGroupAddon>
          <InputGroupInput
            :model-value="text"
            type="text"
            role="combobox"
            autocomplete="off"
            :maxlength="SEARCH_MAX"
            class="text-[0.8125rem]"
            :aria-label="t('advances.filters.owner')"
            :aria-expanded="open"
            :aria-controls="listId"
            aria-autocomplete="list"
            :aria-activedescendant="open && active >= 0 ? `${listId}-${active}` : undefined"
            :placeholder="t('advances.filters.ownerPlaceholder')"
            data-testid="advances-owner-filter"
            @update:model-value="onInput"
            @keydown="onKeydown"
            @focus="select"
          />
          <InputGroupAddon v-if="text" align="inline-end">
            <InputGroupButton
              size="icon-xs"
              :aria-label="t('finance.create.picker.clear', { label: t('advances.filters.owner') })"
              data-testid="advances-owner-clear"
              @click="clear"
            >
              <X />
            </InputGroupButton>
          </InputGroupAddon>
        </InputGroup>
      </div>
    </PopoverAnchor>
    <!-- mousedown.prevent: the focus stays in the box while a suggestion is clicked. -->
    <PopoverContent
      align="start"
      class="w-(--reka-popover-trigger-width) min-w-64 gap-1 p-2"
      @open-auto-focus.prevent
      @close-auto-focus.prevent
      @interact-outside="keepOnBox"
      @mousedown.prevent
    >
      <p v-if="tooShort" class="p-2 text-table text-muted-foreground" role="status">
        {{ t('advances.filters.typeMore', { count: SEARCH_MIN }) }}
      </p>
      <div
        v-else-if="owners.isError.value && !loading"
        class="flex items-center justify-between gap-2 p-1 text-table"
      >
        <span class="text-destructive" role="alert">{{ t('finance.create.picker.error') }}</span>
        <Button type="button" variant="outline" size="sm" @click="owners.refetch()">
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
      <p
        v-else-if="options.length === 0"
        class="p-2 text-table text-muted-foreground"
        role="status"
      >
        {{ t('finance.create.picker.empty') }}
      </p>
      <ul v-else :id="listId" role="listbox" class="max-h-60 overflow-y-auto">
        <li v-for="(option, index) in options" :key="option.id" role="presentation">
          <Button
            :id="`${listId}-${index}`"
            type="button"
            variant="ghost"
            role="option"
            tabindex="-1"
            :aria-selected="index === active"
            class="h-auto w-full justify-start py-1.5 text-left font-normal aria-selected:bg-muted"
            data-testid="picker-option"
            @click="pick(option.id)"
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
</template>
