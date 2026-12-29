<script setup lang="ts">
import { ArrowLeft, History, LoaderCircle, Pencil, Save, Send, Star } from '@lucide/vue'
import { useI18n } from 'vue-i18n'
import type { RouteLocationRaw } from 'vue-router'

import ThemeToggle from '@/components/ThemeToggle.vue'
import { Button } from '@/components/ui/button'
import { Separator } from '@/components/ui/separator'
import type { ApiTemplate } from '../../api'
import EditorStatus from './EditorStatus.vue'

/** The full-screen editor's bar: back, the template's name and status, the actions. */
defineProps<{
  template: ApiTemplate
  kindName: string
  backTo: RouteLocationRaw
  latestId?: string
  dirty: boolean
  readOnly: boolean
  canUse: boolean
  busy: boolean
  saving: boolean
}>()
const emit = defineEmits<{
  rename: []
  versions: []
  use: []
  save: []
  publish: []
}>()

const { t } = useI18n()
</script>

<template>
  <header
    class="sticky top-0 z-20 flex flex-wrap items-center gap-x-4 gap-y-2 border-b bg-workspace/95 px-4 py-2.5 backdrop-blur supports-[backdrop-filter]:bg-workspace/80"
  >
    <div class="flex min-w-0 flex-1 items-center gap-3">
      <Button
        as-child
        variant="ghost"
        size="sm"
        class="shrink-0"
        :aria-label="t('templates.editor.back')"
      >
        <RouterLink :to="backTo" data-testid="template-editor-back">
          <ArrowLeft aria-hidden="true" />
          <span class="hidden sm:inline">{{ t('templates.editor.back') }}</span>
        </RouterLink>
      </Button>
      <Separator orientation="vertical" class="h-8! max-sm:hidden" />
      <div class="grid min-w-0 gap-0.5">
        <p class="truncate text-xs text-muted-foreground">{{ kindName }}</p>
        <div class="flex min-w-0 items-center gap-1">
          <h1 class="truncate text-lg leading-tight font-semibold tracking-tight">
            {{ template.name }}
          </h1>
          <Button
            v-if="!readOnly"
            variant="ghost"
            size="icon-xs"
            :aria-label="t('templates.editor.rename')"
            data-testid="template-rename"
            @click="emit('rename')"
          >
            <Pencil aria-hidden="true" />
          </Button>
        </div>
      </div>
      <EditorStatus
        class="max-lg:hidden"
        :template="template"
        :latest-id="latestId"
        :dirty="dirty"
      />
    </div>

    <div class="flex flex-wrap items-center gap-2">
      <Button
        variant="outline"
        shape="pill"
        data-testid="template-versions"
        @click="emit('versions')"
      >
        <History aria-hidden="true" />
        {{ t('templates.editor.versions') }}
      </Button>
      <template v-if="!readOnly">
        <Button
          v-if="canUse"
          variant="outline"
          shape="pill"
          :disabled="busy"
          data-testid="template-use"
          @click="emit('use')"
        >
          <Star aria-hidden="true" />
          {{ t('templates.editor.useForDocuments') }}
        </Button>
        <Button
          variant="outline"
          shape="pill"
          :disabled="busy || !dirty"
          data-testid="template-save"
          @click="emit('save')"
        >
          <LoaderCircle v-if="saving" class="animate-spin" aria-hidden="true" />
          <Save v-else aria-hidden="true" />
          {{ t('templates.editor.saveDraft') }}
        </Button>
        <Button
          shape="pill"
          :disabled="busy"
          data-testid="template-publish"
          @click="emit('publish')"
        >
          <Send aria-hidden="true" />
          {{ t('templates.editor.publish') }}
        </Button>
      </template>
      <ThemeToggle />
    </div>

    <EditorStatus
      class="w-full lg:hidden"
      :template="template"
      :latest-id="latestId"
      :dirty="dirty"
    />
  </header>
</template>
