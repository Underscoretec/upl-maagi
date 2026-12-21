<script setup lang="ts">
import { useResizeObserver } from '@vueuse/core'
import { computed, nextTick, ref, useTemplateRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'

/**
 * The property's description. It folds to a few lines; "Show more" appears
 * only when the folded text actually hides something.
 */
const props = defineProps<{ description?: string }>()

const { t } = useI18n()

const text = computed(() => props.description?.trim() ?? '')
const expanded = ref(false)
/** True when the folded paragraph is cut off. */
const clipped = ref(false)
const paragraph = useTemplateRef<HTMLParagraphElement>('paragraph')

function measure() {
  const el = paragraph.value
  // While expanded nothing is cut off: keep the last answer so "Show less" stays.
  if (!el || expanded.value) return
  clipped.value = el.scrollHeight > el.clientHeight + 1
}

// Measure when the paragraph appears and whenever its width changes.
useResizeObserver(paragraph, measure)
watch(paragraph, measure, { flush: 'post', immediate: true })
watch(text, () => {
  expanded.value = false
  void nextTick(measure)
})
</script>

<template>
  <section
    class="grid gap-3 rounded-xl border bg-background p-4 sm:p-5 dark:border-input dark:bg-input/30"
    aria-labelledby="property-about-title"
    data-testid="property-about"
  >
    <h2 id="property-about-title" class="border-b pb-3 text-[0.8125rem] font-semibold">
      {{ t('properties.detail.about.title') }}
    </h2>
    <p
      v-if="text"
      id="property-about-text"
      ref="paragraph"
      class="text-[0.8125rem] leading-relaxed whitespace-pre-line text-muted-foreground"
      :class="!expanded && 'line-clamp-4'"
    >
      {{ text }}
    </p>
    <p v-else class="text-sm text-muted-foreground">{{ t('properties.detail.about.empty') }}</p>
    <button
      v-if="text && (clipped || expanded)"
      type="button"
      class="w-fit rounded-sm text-sm font-medium text-primary hover:underline focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
      aria-controls="property-about-text"
      :aria-expanded="expanded"
      data-testid="property-about-toggle"
      @click="expanded = !expanded"
    >
      {{ expanded ? t('properties.detail.about.less') : t('properties.detail.about.more') }}
    </button>
  </section>
</template>
