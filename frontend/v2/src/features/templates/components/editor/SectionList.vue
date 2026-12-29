<script setup lang="ts">
import { computed, nextTick, shallowRef, useTemplateRef, watch } from 'vue'
import {
  ArrowDown,
  ArrowUp,
  ChevronDown,
  Eye,
  EyeOff,
  GripVertical,
  Plus,
  Trash2,
} from '@lucide/vue'
import { useFieldArray } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { cn } from '@/lib/utils'
import type { Section } from '../../design/model'
import type { DocSpec } from '../../design/spec'
import {
  addableSections,
  newSection,
  sectionSubtitle,
  type AddableSection,
} from '../../design/sections'

/**
 * The document's sections in order: open one to edit it (its options show
 * under it, from the `panel` slot), hide it, move it (drag, or the arrow
 * buttons from the keyboard), add or remove one.
 */
const props = defineProps<{ spec: DocSpec; selected: number }>()
const emit = defineEmits<{ select: [index: number] }>()
defineSlots<{ panel(props: { section: Section; index: number }): unknown }>()

const { t, locale } = useI18n()
const { fields, move, remove, insert, update } = useFieldArray<Section>('sections')

const items = computed(() =>
  fields.value.map((field, index) => ({ key: field.key, index, section: field.value })),
)

function toggle(index: number) {
  const section = fields.value[index]?.value
  if (section) update(index, { ...section, visible: !section.visible })
}

function moveTo(from: number, to: number) {
  if (to < 0 || to >= fields.value.length || from === to) return
  move(from, to)
  emit('select', to)
}

function removeAt(index: number) {
  remove(index)
  if (props.selected === index) emit('select', -1)
  else if (props.selected > index) emit('select', props.selected - 1)
}

function openOrClose(index: number) {
  emit('select', props.selected === index ? -1 : index)
}

// The section just opened (or added) comes into view with its options.
const list = useTemplateRef<HTMLOListElement>('list')
watch(
  () => props.selected,
  async (index) => {
    if (index < 0) return
    await nextTick()
    const item = list.value?.children[index] as HTMLElement | undefined
    item?.scrollIntoView?.({ block: 'start', behavior: 'smooth' })
  },
)

function add(option: AddableSection) {
  // Before the footer and signature, where new content belongs.
  const tail = fields.value.findIndex(
    (f) => f.value.kind === 'signature' || f.value.kind === 'footer',
  )
  const at = tail === -1 ? fields.value.length : tail
  insert(at, newSection(props.spec, option.kind, option.key))
  added = at
  emit('select', at)
}

/** After adding, focus goes to the new section (not back to the menu button). */
let added: number | null = null
function onMenuClosed(event: Event) {
  if (added === null) return
  event.preventDefault()
  const item = list.value?.children[added] as HTMLElement | undefined
  added = null
  item?.querySelector<HTMLElement>('button[aria-expanded]')?.focus({ preventScroll: true })
  item?.scrollIntoView?.({ block: 'start', behavior: 'smooth' })
}

const addable = computed(() =>
  addableSections(
    props.spec,
    fields.value.map((f) => f.value),
  ),
)
const pickText = (text: { en: string; fr: string }) =>
  locale.value.startsWith('fr') ? text.fr || text.en : text.en || text.fr

// Drag and drop; the arrow buttons do the same from the keyboard.
const dragging = shallowRef<number | null>(null)
const over = shallowRef<number | null>(null)
function endDrag() {
  dragging.value = null
  over.value = null
}
function onDrop(index: number) {
  if (dragging.value !== null) moveTo(dragging.value, index)
  dragging.value = null
  over.value = null
}
</script>

<template>
  <div class="grid gap-2">
    <ol ref="list" class="grid gap-1.5" :aria-label="t('templates.editor.sections')">
      <li
        v-for="item in items"
        :key="item.key"
        :class="
          cn(
            'scroll-mt-3 rounded-md border bg-card transition-colors',
            item.index === selected && 'border-primary ring-2 ring-primary/20',
            over === item.index && dragging !== item.index && 'border-dashed border-primary',
          )
        "
        :data-testid="`template-section-${item.section.kind}`"
        @dragover.prevent="over = item.index"
        @dragleave="over = null"
        @drop.prevent="onDrop(item.index)"
      >
        <div
          :class="
            cn(
              'group flex items-center gap-1 py-1 pr-1 pl-0.5',
              !item.section.visible && 'opacity-60',
            )
          "
          draggable="true"
          @dragstart="dragging = item.index"
          @dragend="endDrag"
        >
          <GripVertical
            class="size-4 shrink-0 cursor-grab text-muted-foreground"
            aria-hidden="true"
          />
          <Button
            type="button"
            variant="ghost"
            class="h-auto min-w-0 flex-1 justify-start gap-2 px-1.5 py-1 text-left"
            :aria-expanded="item.index === selected"
            :data-testid="`template-section-open-${item.index}`"
            @click="openOrClose(item.index)"
          >
            <span class="grid min-w-0 flex-1">
              <span class="truncate text-sm font-medium">
                {{ t(`templates.sections.${item.section.kind}`) }}
              </span>
              <span
                v-if="sectionSubtitle(spec, item.section, locale)"
                class="truncate text-xs font-normal text-muted-foreground"
              >
                {{ sectionSubtitle(spec, item.section, locale) }}
              </span>
            </span>
            <ChevronDown
              :class="
                cn(
                  'size-4 shrink-0 text-muted-foreground transition-transform',
                  item.index === selected && 'rotate-180',
                )
              "
              aria-hidden="true"
            />
          </Button>
          <div
            class="flex shrink-0 items-center opacity-70 group-hover:opacity-100 focus-within:opacity-100"
          >
            <Button
              type="button"
              variant="ghost"
              size="icon-xs"
              :disabled="item.index === 0"
              :aria-label="t('templates.editor.moveUp')"
              @click="moveTo(item.index, item.index - 1)"
            >
              <ArrowUp aria-hidden="true" />
            </Button>
            <Button
              type="button"
              variant="ghost"
              size="icon-xs"
              :disabled="item.index === items.length - 1"
              :aria-label="t('templates.editor.moveDown')"
              @click="moveTo(item.index, item.index + 1)"
            >
              <ArrowDown aria-hidden="true" />
            </Button>
            <Button
              type="button"
              variant="ghost"
              size="icon-xs"
              :aria-label="
                item.section.visible ? t('templates.editor.hide') : t('templates.editor.show')
              "
              :aria-pressed="!item.section.visible"
              :data-testid="`template-section-visibility-${item.index}`"
              @click="toggle(item.index)"
            >
              <Eye v-if="item.section.visible" aria-hidden="true" />
              <EyeOff v-else aria-hidden="true" />
            </Button>
            <Button
              type="button"
              variant="ghost"
              size="icon-xs"
              class="text-destructive"
              :aria-label="t('templates.editor.remove')"
              :data-testid="`template-section-remove-${item.index}`"
              @click="removeAt(item.index)"
            >
              <Trash2 aria-hidden="true" />
            </Button>
          </div>
        </div>
        <div v-if="item.index === selected" class="border-t px-3 pt-3 pb-4">
          <slot name="panel" :section="item.section" :index="item.index" />
        </div>
      </li>
    </ol>

    <DropdownMenu>
      <DropdownMenuTrigger as-child>
        <Button
          type="button"
          variant="outline"
          shape="pill"
          class="justify-self-start"
          data-testid="template-add-section"
        >
          <Plus aria-hidden="true" />
          {{ t('templates.editor.addSection') }}
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="start" class="w-64" @close-auto-focus="onMenuClosed">
        <DropdownMenuItem
          v-for="option in addable"
          :key="`${option.kind}:${option.key ?? ''}`"
          :data-testid="`template-add-${option.kind}${option.key ? `-${option.key}` : ''}`"
          @select="add(option)"
        >
          <span class="grid">
            <span>
              {{ t(`templates.sections.${option.kind}`) }}
              <template v-if="option.label">: {{ pickText(option.label) }}</template>
            </span>
            <span class="text-xs text-muted-foreground">
              {{ t(`templates.sectionHints.${option.kind}`) }}
            </span>
          </span>
        </DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  </div>
</template>
