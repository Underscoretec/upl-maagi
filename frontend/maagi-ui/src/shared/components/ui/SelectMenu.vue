<template>
  <div class="relative min-w-0" v-bind="wrapperAttrs">
    <button
      :id="id"
      ref="trigger"
      type="button"
      role="combobox"
      class="flex h-11 w-full items-center justify-between gap-2 rounded-[10px] border bg-white px-3 text-left text-sm font-medium text-gray-900 focus:outline-none focus-visible:border-primary-500 focus-visible:ring-2 focus-visible:ring-primary-500/40 disabled:cursor-not-allowed disabled:bg-gray-50 disabled:text-gray-500"
      :class="invalid ? 'border-red-400' : 'border-[#E2E8F0]'"
      aria-haspopup="listbox"
      :aria-expanded="open"
      :aria-controls="open ? listId : undefined"
      :aria-activedescendant="!searchable && open && activeIndex >= 0 ? optionId(activeIndex) : undefined"
      :aria-invalid="invalid || undefined"
      :aria-label="ariaLabel"
      :aria-labelledby="ariaLabelledby"
      :aria-describedby="ariaDescribedby"
      :disabled="disabled"
      v-bind="triggerAttrs"
      :name="name"
      @click="toggle"
      @keydown="onKeydown"
    >
      <span class="flex min-w-0 items-center gap-2">
        <component :is="selected.icon" v-if="selected?.icon" class="h-4 w-4 flex-none text-gray-500" aria-hidden="true" />
        <span class="truncate" :class="selected ? '' : 'font-normal text-gray-500'" :data-testid="testid ? `${testid}-value` : undefined">
          {{ selected ? selected.label : placeholder }}
        </span>
      </span>
      <ChevronDownIcon class="h-4 w-4 flex-none text-gray-400 transition-transform" :class="{ 'rotate-180': open }" aria-hidden="true" />
    </button>

    <Teleport to="body">
      <div
        v-if="open"
        ref="menu"
        class="fixed z-[70] flex flex-col overflow-hidden rounded-[10px] border border-[#E2E8F0] bg-white shadow-[0_8px_24px_rgba(15,23,42,0.12)]"
        :style="menuStyle"
        :data-placement="geometry?.placement"
        :data-testid="testid ? `${testid}-menu` : undefined"
      >
        <div v-if="searchable" class="border-b border-[#E2E8F0] p-2">
          <input
            ref="searchInput"
            v-model="query"
            type="text"
            role="combobox"
            class="h-9 w-full rounded-lg border border-[#E2E8F0] bg-white px-3 text-sm text-gray-900 placeholder-gray-400 focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
            autocomplete="off"
            aria-autocomplete="list"
            aria-haspopup="listbox"
            aria-expanded="true"
            :aria-controls="listId"
            :aria-activedescendant="activeIndex >= 0 ? optionId(activeIndex) : undefined"
            :aria-label="searchLabel || ariaLabel || placeholder"
            :placeholder="searchPlaceholder"
            :data-testid="testid ? `${testid}-search` : undefined"
            @keydown="onKeydown"
          />
        </div>
        <ul :id="listId" ref="list" role="listbox" class="min-h-0 flex-1 overflow-y-auto py-1" :aria-label="ariaLabel || placeholder">
          <li
            v-for="(opt, i) in filtered"
            :id="optionId(i)"
            :key="opt.value"
            role="option"
            :aria-selected="opt.value === current"
            :aria-disabled="opt.disabled || undefined"
            class="mx-1 flex cursor-pointer items-center justify-between gap-3 rounded-lg px-3"
            :class="[
              opt.description ? 'min-h-[56px] py-2' : 'h-10',
              opt.value === current ? 'bg-[#EFF6FF]' : i === activeIndex ? 'bg-slate-50' : '',
              opt.value === current && i === activeIndex ? 'ring-1 ring-inset ring-blue-200' : '',
              opt.disabled ? 'cursor-not-allowed opacity-50' : '',
            ]"
            :data-testid="testid ? `${testid}-option-${opt.value}` : undefined"
            :data-active="i === activeIndex || undefined"
            @mousemove="!opt.disabled && (activeIndex = i)"
            @click="choose(opt)"
          >
            <span class="flex min-w-0 items-center gap-2">
              <component :is="opt.icon" v-if="opt.icon" class="h-4 w-4 flex-none text-gray-500" aria-hidden="true" />
              <span class="min-w-0">
                <span class="block truncate text-sm text-gray-900" :class="opt.value === current ? 'font-semibold' : 'font-medium'">{{ opt.label }}</span>
                <span v-if="opt.description" class="block truncate text-xs text-gray-500">{{ opt.description }}</span>
              </span>
            </span>
            <CheckIcon v-if="opt.value === current" class="h-5 w-5 flex-none text-blue-600" aria-hidden="true" />
          </li>
          <li v-if="filtered.length === 0" class="px-4 py-3 text-sm text-gray-500" role="presentation" :data-testid="testid ? `${testid}-empty` : undefined">
            {{ emptyText }}
          </li>
        </ul>
      </div>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
/**
 * SelectMenu — the app's dropdown (replaces the native select look in the owner and renter onboarding).
 * White menu, 10 px radius, pale blue selected row with a blue check, 40 px rows (56 px with a description),
 * 360 px at most. Optional search (accent- and case-insensitive, over label, description and aliases).
 * ARIA listbox pattern; arrow keys move, Enter selects, Escape closes, Tab closes, typing jumps when there
 * is no search. Opens below the field and flips above when the space below is short; it is teleported to
 * the body so no card clips it. The trigger takes the data-testid; options are `${testid}-option-${value}`.
 */
import { computed, nextTick, onBeforeUnmount, ref, useAttrs, watch, type Component, type CSSProperties } from 'vue'
import { CheckIcon, ChevronDownIcon } from '@heroicons/vue/20/solid'
import { searchKey } from '@/utils/searchKey'
import { computeMenuPlacement, MENU_MAX_HEIGHT, type MenuPlacement } from './menuPlacement'

export interface SelectMenuOption {
  value: string
  label: string
  description?: string
  disabled?: boolean
  icon?: Component
  /** Extra strings the search matches (abbreviations, former names). */
  aliases?: string[]
}

defineOptions({ inheritAttrs: false })

const props = withDefaults(
  defineProps<{
    modelValue?: string | null
    options: SelectMenuOption[]
    placeholder?: string
    searchable?: boolean
    searchPlaceholder?: string
    searchLabel?: string
    /** Extra search strings per option value, on top of each option's own aliases. */
    searchKeys?: Record<string, string[]>
    emptyText?: string
    disabled?: boolean
    invalid?: boolean
    id?: string
    name?: string
    ariaLabel?: string
    ariaLabelledby?: string
    ariaDescribedby?: string
  }>(),
  {
    modelValue: '',
    placeholder: '',
    searchable: false,
    searchPlaceholder: '',
    searchLabel: '',
    searchKeys: () => ({}),
    emptyText: '',
    disabled: false,
    invalid: false,
    id: undefined,
    name: undefined,
    ariaLabel: undefined,
    ariaLabelledby: undefined,
    ariaDescribedby: undefined,
  },
)
// search: the text typed in the search box, for a parent that fetches matching options from the server.
const emit = defineEmits<{ (e: 'update:modelValue', value: string): void; (e: 'search', query: string): void }>()
const attrs = useAttrs()
// Class and style belong to the wrapper; every other attribute (data-testid, ...) goes on the trigger.
const wrapperAttrs = computed(() => ({ class: attrs.class, style: attrs.style }))
const triggerAttrs = computed(() => Object.fromEntries(Object.entries(attrs).filter(([key]) => key !== 'class' && key !== 'style')))
const testid = computed(() => (attrs['data-testid'] as string | undefined) ?? undefined)

const uid = Math.random().toString(36).slice(2, 8)
const listId = `selectmenu-${uid}-list`
const optionId = (i: number) => `selectmenu-${uid}-opt-${i}`

const trigger = ref<HTMLButtonElement | null>(null)
const menu = ref<HTMLElement | null>(null)
const list = ref<HTMLElement | null>(null)
const searchInput = ref<HTMLInputElement | null>(null)

const open = ref(false)
const query = ref('')
watch(query, (q) => emit('search', q))
const activeIndex = ref(-1)
const geometry = ref<MenuPlacement | null>(null)

const current = computed(() => props.modelValue ?? '')
const selected = computed(() => props.options.find((o) => o.value === current.value) ?? null)

const filtered = computed<SelectMenuOption[]>(() => {
  const q = searchKey(query.value)
  if (!props.searchable || !q) return props.options
  return props.options.filter((o) => {
    const hay = [o.label, o.description ?? '', ...(o.aliases ?? []), ...(props.searchKeys[o.value] ?? [])]
    return hay.some((h) => searchKey(h).includes(q))
  })
})

const menuStyle = computed<CSSProperties>(() => {
  const g = geometry.value
  if (!g) return { visibility: 'hidden', top: '0px', left: '0px' }
  return {
    left: `${g.left}px`,
    width: `${g.width}px`,
    top: g.top !== null ? `${g.top}px` : undefined,
    bottom: g.bottom !== null ? `${g.bottom}px` : undefined,
    maxHeight: `${g.maxHeight}px`,
  }
})

function reposition() {
  if (!open.value || !trigger.value) return
  const r = trigger.value.getBoundingClientRect()
  const content = (menu.value?.scrollHeight ?? 0) || MENU_MAX_HEIGHT
  geometry.value = computeMenuPlacement(
    { top: r.top, bottom: r.bottom, left: r.left, width: r.width },
    window.innerHeight,
    content,
  )
}

const firstEnabled = (from: number, step: 1 | -1): number => {
  const n = filtered.value.length
  for (let k = 0; k < n; k++) {
    const i = (((from + step * k) % n) + n) % n
    if (!filtered.value[i].disabled) return i
  }
  return -1
}

async function openMenu() {
  if (props.disabled || open.value) return
  query.value = ''
  open.value = true
  const sel = filtered.value.findIndex((o) => o.value === current.value && !o.disabled)
  activeIndex.value = sel >= 0 ? sel : firstEnabled(0, 1)
  await nextTick()
  reposition()
  if (props.searchable) searchInput.value?.focus({ preventScroll: true })
  scrollActiveIntoView()
  window.addEventListener('scroll', reposition, true)
  window.addEventListener('resize', reposition)
  document.addEventListener('mousedown', onOutside, true)
}

function closeMenu(refocus = false) {
  if (!open.value) return
  open.value = false
  geometry.value = null
  window.removeEventListener('scroll', reposition, true)
  window.removeEventListener('resize', reposition)
  document.removeEventListener('mousedown', onOutside, true)
  if (refocus) trigger.value?.focus()
}

function onOutside(e: MouseEvent) {
  const target = e.target as Node
  if (trigger.value?.contains(target) || menu.value?.contains(target)) return
  closeMenu()
}

function toggle() {
  if (open.value) closeMenu(true)
  else void openMenu()
}

function choose(opt: SelectMenuOption) {
  if (opt.disabled) return
  emit('update:modelValue', opt.value)
  closeMenu(true)
}

function scrollActiveIntoView() {
  const el = list.value?.querySelector<HTMLElement>(`#${optionId(activeIndex.value)}`)
  if (!el || !list.value) return
  const box = list.value
  if (el.offsetTop < box.scrollTop) box.scrollTop = el.offsetTop - 4
  else if (el.offsetTop + el.offsetHeight > box.scrollTop + box.clientHeight) box.scrollTop = el.offsetTop + el.offsetHeight - box.clientHeight + 4
}

function move(step: 1 | -1) {
  if (!filtered.value.length) return
  const start = activeIndex.value < 0 ? (step === 1 ? 0 : -1) : activeIndex.value + step
  const next = firstEnabled(start, step)
  if (next >= 0) activeIndex.value = next
  void nextTick(scrollActiveIntoView)
}

let typed = ''
let typedTimer: ReturnType<typeof setTimeout> | undefined
function typeAhead(char: string) {
  typed += char
  clearTimeout(typedTimer)
  typedTimer = setTimeout(() => (typed = ''), 600)
  const q = searchKey(typed)
  const from = Math.max(activeIndex.value, 0)
  const n = filtered.value.length
  for (let k = 0; k < n; k++) {
    const i = (from + (typed.length === 1 ? k + 1 : k)) % n
    const o = filtered.value[i]
    if (!o.disabled && searchKey(o.label).startsWith(q)) {
      activeIndex.value = i
      void nextTick(scrollActiveIntoView)
      return
    }
  }
}

function onKeydown(e: KeyboardEvent) {
  if (props.disabled) return
  if (!open.value) {
    if (['ArrowDown', 'ArrowUp', 'Enter', ' '].includes(e.key)) {
      e.preventDefault()
      void openMenu()
    } else if (e.key.length === 1 && !props.searchable && !e.ctrlKey && !e.metaKey && !e.altKey) {
      void openMenu().then(() => typeAhead(e.key))
    }
    return
  }
  switch (e.key) {
    case 'ArrowDown':
      e.preventDefault()
      move(1)
      break
    case 'ArrowUp':
      e.preventDefault()
      move(-1)
      break
    case 'Home':
      if (props.searchable) return
      e.preventDefault()
      activeIndex.value = firstEnabled(0, 1)
      void nextTick(scrollActiveIntoView)
      break
    case 'End':
      if (props.searchable) return
      e.preventDefault()
      activeIndex.value = firstEnabled(filtered.value.length - 1, -1)
      void nextTick(scrollActiveIntoView)
      break
    case 'Enter': {
      e.preventDefault()
      const opt = filtered.value[activeIndex.value]
      if (opt) choose(opt)
      break
    }
    case ' ':
      if (props.searchable) return
      e.preventDefault()
      {
        const opt = filtered.value[activeIndex.value]
        if (opt) choose(opt)
      }
      break
    case 'Escape':
      e.preventDefault()
      e.stopPropagation()
      closeMenu(true)
      break
    case 'Tab':
      closeMenu()
      break
    default:
      if (!props.searchable && e.key.length === 1 && !e.ctrlKey && !e.metaKey && !e.altKey) typeAhead(e.key)
  }
}

// Typing in the search narrows the list: the first match becomes active.
watch(query, async () => {
  activeIndex.value = firstEnabled(0, 1)
  await nextTick()
  reposition()
})

watch(
  () => props.options,
  async () => {
    if (!open.value) return
    await nextTick()
    reposition()
  },
)

onBeforeUnmount(() => {
  clearTimeout(typedTimer)
  closeMenu()
})
</script>
