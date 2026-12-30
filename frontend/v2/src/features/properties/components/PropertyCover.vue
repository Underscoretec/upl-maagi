<script setup lang="ts">
import { computed, onUnmounted, ref, shallowRef, useTemplateRef, watch } from 'vue'
import { Building2 } from '@lucide/vue'
import { useIntersectionObserver } from '@vueuse/core'

import { fetchPropertyImage, photoThumbnailSource } from '../api'
import type { ApiPropertyImage } from '../types'

/**
 * The property's cover photo on the list (as the old app showed it), or the
 * building icon when it has none or the photo cannot be shown. The photo
 * needs the session's token, so it is downloaded once the row is on screen
 * and shown from an object URL, released when the row goes away.
 */
const props = defineProps<{ images?: ApiPropertyImage[] | null }>()

const cover = computed(() => {
  const active = (props.images ?? []).filter((image) => image.is_active !== false)
  return active.find((image) => image.is_primary) ?? active[0] ?? null
})

const box = useTemplateRef<HTMLElement>('box')
const seen = ref(false)
const { stop } = useIntersectionObserver(box, ([entry]) => {
  if (entry?.isIntersecting) {
    seen.value = true
    stop()
  }
})

const src = shallowRef('')
let abort: AbortController | null = null

function release() {
  abort?.abort()
  abort = null
  if (src.value.startsWith('blob:')) URL.revokeObjectURL(src.value)
  src.value = ''
}

watch(
  () => (seen.value && cover.value ? photoThumbnailSource(cover.value) : ''),
  async (url) => {
    release()
    if (!url) return
    const controller = new AbortController()
    abort = controller
    const download = fetchPropertyImage(url, controller.signal)
    if (!download) return
    try {
      const objectUrl = URL.createObjectURL(await download)
      if (controller.signal.aborted) URL.revokeObjectURL(objectUrl)
      else src.value = objectUrl
    } catch {
      // Left as the icon.
    }
  },
)

onUnmounted(release)
</script>

<template>
  <span
    ref="box"
    class="flex size-12 shrink-0 items-center justify-center overflow-hidden rounded-lg bg-primary/10 text-primary"
    aria-hidden="true"
    data-testid="property-cover"
  >
    <img v-if="src" :src="src" alt="" width="48" height="48" class="size-full object-cover" />
    <Building2 v-else class="size-5" />
  </span>
</template>
