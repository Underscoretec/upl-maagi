<script setup lang="ts">
import { computed } from 'vue'
import { CircleAlert } from '@lucide/vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'

import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { DOCUMENT_KINDS, kindById } from '../catalog'
import { useTemplateList } from '../composables/useTemplates'
import { templateErrorKey } from '../errors'
import KindList from './KindList.vue'
import KindPanel from './KindPanel.vue'

/**
 * Settings → Documents: every kind of document the app makes, the template
 * each one uses, and the agency's own designs. The chosen kind is in the URL
 * (`&type=`), so it survives a reload and coming back from the editor.
 */
const { t } = useI18n()
const route = useRoute()
const router = useRouter()

const list = useTemplateList()
const templates = computed(() => list.data.value ?? [])

const selected = computed({
  get: () => kindById(String(route.query.type ?? ''))?.id ?? DOCUMENT_KINDS[0]!.id,
  set: (id: string) => void router.replace({ query: { ...route.query, type: id } }),
})
const kind = computed(() => kindById(selected.value)!)
</script>

<template>
  <div class="grid gap-5" data-testid="documents-tab">
    <p class="max-w-3xl text-sm text-muted-foreground">{{ t('templates.tab.intro') }}</p>

    <Alert v-if="list.isError.value" variant="destructive" role="alert">
      <CircleAlert />
      <AlertTitle>{{ t('templates.tab.loadFailed') }}</AlertTitle>
      <AlertDescription class="grid gap-2">
        <p>{{ t(templateErrorKey(list.error.value)) }}</p>
        <Button
          variant="outline"
          size="sm"
          shape="pill"
          class="justify-self-start"
          @click="list.refetch()"
        >
          {{ t('templates.tab.retry') }}
        </Button>
      </AlertDescription>
    </Alert>

    <div v-else class="grid items-start gap-6 lg:grid-cols-[16rem_minmax(0,1fr)]">
      <KindList
        :templates="templates"
        :selected="selected"
        class="lg:sticky lg:top-4"
        @select="selected = $event"
      />
      <div v-if="list.isPending.value" class="grid gap-4">
        <Skeleton class="h-8 w-64" />
        <Skeleton class="h-48 w-full" />
        <Skeleton class="h-24 w-full" />
      </div>
      <KindPanel v-else :key="kind.id" :kind="kind" :templates="templates" />
    </div>
  </div>
</template>
