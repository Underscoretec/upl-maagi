<script setup lang="ts">
import { onBeforeUnmount, ref, watch } from 'vue'
import { useQuery } from '@tanstack/vue-query'
import { ImageOff } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { downloadBlob } from '@/lib/download'
import { conditionKeys, fetchPhoto } from '../condition'

/**
 * A condition photo. It is fetched with the session's token and shown from an
 * object URL, so no token or storage link reaches the page. Press to save it.
 */
const props = defineProps<{ id: string; label: string }>()
const { t } = useI18n()

const query = useQuery({
  queryKey: conditionKeys.photo(props.id),
  queryFn: ({ signal }) => fetchPhoto(props.id, signal),
  staleTime: Infinity,
})
const url = ref('')
const release = () => url.value && URL.revokeObjectURL(url.value)
watch(
  () => query.data.value,
  (blob) => {
    release()
    // Only pictures are shown in the page.
    url.value = blob?.type.startsWith('image/') ? URL.createObjectURL(blob) : ''
  },
  { immediate: true },
)
onBeforeUnmount(release)
const save = () => query.data.value && downloadBlob(query.data.value, 'condition-photo')
</script>

<template>
  <Skeleton v-if="query.isPending.value" class="size-12 rounded-md" />
  <Button
    v-else
    type="button"
    variant="outline"
    class="size-12 overflow-hidden rounded-md p-0"
    :aria-label="t('moves.condition.savePhoto', { item: label })"
    :disabled="!url"
    data-testid="move-photo"
    @click="save"
  >
    <img v-if="url" :src="url" alt="" class="size-full object-cover" width="48" height="48" />
    <ImageOff v-else aria-hidden="true" />
  </Button>
</template>
