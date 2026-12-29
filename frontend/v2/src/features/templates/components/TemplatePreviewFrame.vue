<script setup lang="ts">
import { computed, onBeforeUnmount, shallowRef, useTemplateRef, watch } from 'vue'
import { useElementSize } from '@vueuse/core'
import { useI18n } from 'vue-i18n'

import { LIGHT_PAGE, toHex } from '@/lib/brand'

/**
 * A rendered template on an A4 sheet, scaled to the space it has.
 *
 * Security: the document is agency-written HTML, so it is shown in a sandboxed
 * frame with scripts off (no `allow-scripts`): nothing in it can run, reach
 * the app or its session. `allow-same-origin` only lets this component measure
 * the page height; without scripts the frame cannot use it.
 */
const props = withDefaults(
  defineProps<{
    html: string
    /** Page margin in mm, to mark roughly where pages end. 0 hides the marks. */
    margin?: number
    title: string
    /** Show only the top of the first page (thumbnails). */
    clip?: boolean
  }>(),
  { margin: 15, clip: false },
)

const { t } = useI18n()
// Paper stays white in both themes, as the printed document does.
const paper = toHex(LIGHT_PAGE)

/** A4 at 96 dpi. */
const PAGE_WIDTH = 794
const MM = PAGE_WIDTH / 210
const PAGE_HEIGHT = Math.round(297 * MM)

const box = useTemplateRef<HTMLElement>('box')
const frame = useTemplateRef<HTMLIFrameElement>('frame')
const { width } = useElementSize(box)
const scale = computed(() => (width.value ? Math.min(1, width.value / PAGE_WIDTH) : 1))
const contentHeight = shallowRef(PAGE_HEIGHT)

let observer: ResizeObserver | null = null
function measure() {
  const doc = frame.value?.contentDocument
  if (!doc?.documentElement) return
  contentHeight.value = Math.max(PAGE_HEIGHT, doc.documentElement.scrollHeight)
  observer?.disconnect()
  observer = new ResizeObserver(() => {
    contentHeight.value = Math.max(PAGE_HEIGHT, doc.documentElement.scrollHeight)
  })
  observer.observe(doc.documentElement)
  // Images change the height once they arrive.
  for (const image of Array.from(doc.images)) {
    if (!image.complete) image.addEventListener('load', measure, { once: true })
  }
}
onBeforeUnmount(() => observer?.disconnect())
watch(
  () => props.html,
  () => (contentHeight.value = PAGE_HEIGHT),
)

const shownHeight = computed(() => (props.clip ? PAGE_HEIGHT * 0.62 : contentHeight.value))

/** Where page n+1 starts, in the flowing preview (screen has the margin as padding). */
const pageMarks = computed(() => {
  if (!props.margin || props.clip) return []
  const usable = (297 - 2 * props.margin) * MM
  const marks: number[] = []
  for (let at = props.margin * MM + usable; at < contentHeight.value - 8; at += usable) {
    marks.push(Math.round(at))
  }
  return marks
})
</script>

<template>
  <!-- inline-size containment: the 794px page never widens the layout; it scales to fit. -->
  <div ref="box" class="w-full [contain:inline-size]">
    <div
      class="relative mx-auto overflow-hidden rounded-sm shadow-md ring-1 ring-border"
      :style="{
        width: `${PAGE_WIDTH * scale}px`,
        height: `${shownHeight * scale}px`,
        backgroundColor: paper,
      }"
    >
      <div
        class="origin-top-left"
        :style="{
          width: `${PAGE_WIDTH}px`,
          height: `${shownHeight}px`,
          transform: `scale(${scale})`,
        }"
      >
        <iframe
          ref="frame"
          :srcdoc="html"
          sandbox="allow-same-origin"
          referrerpolicy="no-referrer"
          :title="title"
          tabindex="-1"
          class="pointer-events-none block border-0"
          :style="{
            width: `${PAGE_WIDTH}px`,
            height: `${contentHeight}px`,
            backgroundColor: paper,
          }"
          data-testid="template-preview-frame"
          @load="measure"
        />
        <div
          v-for="(mark, index) in pageMarks"
          :key="mark"
          class="pointer-events-none absolute inset-x-0 border-t-2 border-dashed border-info/70"
          :style="{ top: `${mark}px` }"
          aria-hidden="true"
        >
          <span
            class="absolute right-2 -translate-y-full rounded-t-sm bg-tag-info px-2 py-0.5 text-[11px] font-medium text-tag-info-foreground"
          >
            {{ t('templates.preview.pageStarts', { page: index + 2 }) }}
          </span>
        </div>
      </div>
    </div>
  </div>
</template>
