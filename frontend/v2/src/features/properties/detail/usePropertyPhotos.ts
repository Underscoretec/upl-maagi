import { computed, onUnmounted, shallowRef, watch, type Ref } from 'vue'

import { fetchPropertyImage, photoThumbnailSource } from '../api'
import type { ApiProperty } from '../types'

export interface ShownPhoto {
  id: string
  /** An object URL once downloaded; '' while loading or when the download failed. */
  url: string
  /** The full-size image (the thumbnail is shown in grids when the API has one). */
  fullUrl: string
  isPrimary: boolean
}

/**
 * The property's active photos, cover first, as URLs an <img> can show. Their
 * API URLs need the session's token, so each is downloaded (thumbnail and full
 * size) and shown from an object URL, released when the page goes away.
 */
export function usePropertyPhotos(property: Ref<ApiProperty | undefined>) {
  const urls = shallowRef<Record<string, { thumb: string; full: string }>>({})
  const created: string[] = []
  let abort = new AbortController()

  const images = computed(() =>
    [...(property.value?.images ?? [])]
      .filter((image) => image.is_active !== false)
      .sort(
        (a, b) =>
          Number(b.is_primary) - Number(a.is_primary) || (a.sort_order ?? 0) - (b.sort_order ?? 0),
      ),
  )

  async function load(url: string): Promise<string> {
    const download = fetchPropertyImage(url, abort.signal)
    if (!download) return url
    try {
      const objectUrl = URL.createObjectURL(await download)
      created.push(objectUrl)
      return objectUrl
    } catch {
      return ''
    }
  }

  watch(
    () => images.value.map((image) => image.id).join(),
    () => {
      for (const image of images.value) {
        if (urls.value[image.id]) continue
        urls.value = { ...urls.value, [image.id]: { thumb: '', full: '' } }
        const thumbSource = photoThumbnailSource(image)
        void Promise.all([
          load(thumbSource),
          thumbSource === image.image_url ? null : load(image.image_url),
        ]).then(([thumb, full]) => {
          urls.value = { ...urls.value, [image.id]: { thumb, full: full ?? thumb } }
        })
      }
    },
    { immediate: true },
  )

  onUnmounted(() => {
    abort.abort()
    abort = new AbortController()
    for (const url of created) if (url.startsWith('blob:')) URL.revokeObjectURL(url)
  })

  const photos = computed<ShownPhoto[]>(() =>
    images.value.map((image) => ({
      id: image.id,
      url: urls.value[image.id]?.thumb ?? '',
      fullUrl: urls.value[image.id]?.full ?? '',
      isPrimary: image.is_primary,
    })),
  )

  return { photos }
}
