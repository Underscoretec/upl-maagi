<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'

/**
 * The property's description (the API has one text, so the design's "About"
 * and "Description" cards are one). Long texts fold, with "Read more".
 */
const props = defineProps<{
  description?: string
  /** The property type's label, for the title ("About The Villa"). */
  typeLabel: string
}>()

const { t } = useI18n()

/** Above this many characters the text folds to a few lines. */
const FOLD_AT = 320

const text = computed(() => props.description?.trim() ?? '')
const long = computed(() => text.value.length > FOLD_AT)
const expanded = ref(false)
</script>

<template>
  <section
    class="grid gap-3 rounded-xl border bg-background p-4 sm:p-5 dark:border-input dark:bg-input/30"
    aria-labelledby="property-about-title"
    data-testid="property-about"
  >
    <h2 id="property-about-title" class="border-b pb-3 text-[0.8125rem] font-semibold">
      {{ t('properties.detail.about.title', { type: typeLabel }) }}
    </h2>
    <p
      v-if="text"
      id="property-about-text"
      class="text-[0.8125rem] leading-relaxed whitespace-pre-line text-muted-foreground"
      :class="long && !expanded && 'line-clamp-4'"
    >
      {{ text }}
    </p>
    <p v-else class="text-sm text-muted-foreground">{{ t('properties.detail.about.empty') }}</p>
    <button
      v-if="long"
      type="button"
      class="w-fit rounded-sm text-sm font-medium text-primary hover:underline focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
      aria-controls="property-about-text"
      :aria-expanded="expanded"
      @click="expanded = !expanded"
    >
      {{ expanded ? t('properties.detail.about.less') : t('properties.detail.about.more') }}
    </button>
  </section>
</template>
