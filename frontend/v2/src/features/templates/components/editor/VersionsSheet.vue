<script setup lang="ts">
import { computed } from 'vue'
import { History } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { formatDateTime } from '@/lib/format'
import type { ApiTemplateVersion } from '../../api'

/**
 * Every saved version, newest first. One can be opened in the editor, then
 * saved as the newest version: nothing is ever overwritten.
 */
const props = defineProps<{
  versions: ApiTemplateVersion[]
  currentId?: string | null
  readOnly: boolean
}>()
const emit = defineEmits<{ restore: [version: ApiTemplateVersion] }>()
const open = defineModel<boolean>('open', { required: true })

const { t, locale } = useI18n()
const rows = computed(() => [...props.versions].sort((a, b) => b.version_number - a.version_number))

function restore(version: ApiTemplateVersion) {
  emit('restore', version)
  open.value = false
}
</script>

<template>
  <Sheet v-model:open="open">
    <SheetContent
      class="w-full gap-0 data-[side=right]:sm:max-w-lg"
      data-testid="template-versions-sheet"
    >
      <SheetHeader class="border-b px-6 py-5">
        <SheetTitle>{{ t('templates.versions.title') }}</SheetTitle>
        <SheetDescription>{{ t('templates.versions.description') }}</SheetDescription>
      </SheetHeader>

      <ol class="grid min-h-0 flex-1 auto-rows-max content-start gap-2 overflow-y-auto px-6 py-5">
        <li
          v-for="version in rows"
          :key="version.id"
          class="flex items-center justify-between gap-3 rounded-lg border p-3"
          :data-testid="`template-version-${version.version_number}`"
        >
          <span class="grid gap-1">
            <span class="flex flex-wrap items-center gap-2 text-sm font-medium">
              {{ t('templates.versions.number', { n: version.version_number }) }}
              <Badge v-if="version.id === currentId" variant="success">
                {{ t('templates.versions.inUse') }}
              </Badge>
              <Badge v-else variant="secondary">
                {{ t(`templates.versions.status.${version.status}`) }}
              </Badge>
            </span>
            <span class="text-xs text-muted-foreground">
              {{ formatDateTime(version.published_at || version.created_at, locale) }}
            </span>
          </span>
          <Button
            v-if="!readOnly"
            variant="outline"
            size="sm"
            shape="pill"
            :data-testid="`template-version-restore-${version.version_number}`"
            @click="restore(version)"
          >
            <History aria-hidden="true" />
            {{ t('templates.versions.open') }}
          </Button>
        </li>
        <li v-if="!rows.length" class="text-sm text-muted-foreground">
          {{ t('templates.versions.none') }}
        </li>
      </ol>

      <SheetFooter class="mt-0 flex-row justify-end gap-2 border-t px-6 py-4">
        <Button variant="outline" shape="pill" @click="open = false">{{
          t('templates.versions.close')
        }}</Button>
      </SheetFooter>
    </SheetContent>
  </Sheet>
</template>
