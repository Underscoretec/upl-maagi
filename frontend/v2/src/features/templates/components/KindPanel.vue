<script setup lang="ts">
import { computed, shallowRef } from 'vue'
import { Eye, Info, Pencil, Plus, Star, Trash2 } from '@lucide/vue'
import { useMutation, useQueryClient } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'

import ConfirmActionDialog from '@/components/ConfirmActionDialog.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { useToast } from '@/composables/useToast'
import {
  createTemplate,
  deleteTemplate,
  setDefaultTemplate,
  templateKeys,
  type ApiTemplate,
} from '../api'
import {
  isCustomisable,
  isGenerated,
  isPublished,
  kindKey,
  templateInUse,
  templatesOfKind,
  type DocumentKind,
} from '../catalog'
import { useActiveContent } from '../composables/useTemplates'
import { useDocumentBrand } from '../composables/useDocumentBrand'
import { generateTemplate } from '../design/generate'
import type { Preset } from '../design/spec'
import { specFor } from '../design/specs'
import { templateErrorKey } from '../errors'
import CopyTemplateAction from './CopyTemplateAction.vue'
import NewTemplateDialog from './NewTemplateDialog.vue'
import TemplateThumbnail from './TemplateThumbnail.vue'

/** One kind of document: the template in use, the agency's own, the platform's. */
const props = defineProps<{ kind: DocumentKind; templates: ApiTemplate[] }>()

const { t, locale } = useI18n()
const router = useRouter()
const toast = useToast()
const queryClient = useQueryClient()
const { brand } = useDocumentBrand()

const key = computed(() => kindKey(props.kind))
const kindName = computed(() => t(`templates.kinds.${key.value}.name`))
const spec = computed(() => specFor(props.kind.id))
const customisable = computed(() => isCustomisable(props.kind))
const all = computed(() => templatesOfKind(props.templates, props.kind))
const own = computed(() => all.value.filter((tpl) => !tpl.is_system_template))
const platform = computed(() => all.value.filter((tpl) => tpl.is_system_template))
const inUse = computed(() => templateInUse(props.templates, props.kind))
const inUseContent = useActiveContent(inUse)

const editorLink = (tpl: ApiTemplate) => ({
  name: 'agency.settings.template',
  params: { locale: locale.value, id: tpl.id },
})
const refresh = () => queryClient.invalidateQueries({ queryKey: templateKeys.all })

// ---- New design ----------------------------------------------------------------
const creating = shallowRef(false)
const createError = shallowRef<string | null>(null)
const create = useMutation({
  mutationFn: ({ name, preset }: { name: string; preset: Preset }) => {
    const current = spec.value!
    return createTemplate({
      name,
      document_type: current.type,
      html_template: generateTemplate(current.start(preset), {
        spec: current,
        brand: brand.value ?? undefined,
      }),
      supported_languages: ['en', 'fr'],
    })
  },
  onSettled: refresh,
})
async function submitNew(values: { name: string; preset: Preset }) {
  createError.value = null
  try {
    const created = await create.mutateAsync(values)
    creating.value = false
    void router.push({
      name: 'agency.settings.template',
      params: { locale: locale.value, id: created.template_id },
    })
  } catch (error) {
    createError.value = templateErrorKey(error)
  }
}

// ---- Use for documents, delete ----------------------------------------------------
const makeDefault = useMutation({ mutationFn: setDefaultTemplate, onSettled: refresh })
async function use(tpl: ApiTemplate) {
  try {
    await makeDefault.mutateAsync(tpl.id)
    toast.success(t('templates.editor.inUse', { kind: kindName.value }))
  } catch (error) {
    toast.error(t(templateErrorKey(error)))
  }
}

const removing = shallowRef<ApiTemplate | null>(null)
const remove = useMutation({ mutationFn: deleteTemplate, onSettled: refresh })
async function confirmRemove() {
  const tpl = removing.value
  if (!tpl) return
  try {
    await remove.mutateAsync(tpl.id)
    toast.success(t('templates.tab.deleted', { name: tpl.name }))
  } catch (error) {
    toast.error(t(templateErrorKey(error)))
  } finally {
    removing.value = null
  }
}

function openNew() {
  createError.value = null
  creating.value = true
}
</script>

<template>
  <section class="grid content-start gap-5" :data-testid="`template-panel-${kind.id}`">
    <header class="flex flex-wrap items-start justify-between gap-3">
      <div class="grid max-w-2xl gap-1">
        <h2 class="text-lg font-semibold">{{ kindName }}</h2>
        <p class="text-sm text-muted-foreground">{{ t(`templates.kinds.${key}.description`) }}</p>
      </div>
      <Button v-if="spec && customisable" shape="pill" data-testid="template-new" @click="openNew">
        <Plus aria-hidden="true" />
        {{ t('templates.tab.newDesign') }}
      </Button>
    </header>

    <Alert
      v-if="!isGenerated(kind) || kind.variant || spec?.noteKey"
      data-testid="template-kind-note"
    >
      <Info />
      <AlertDescription class="grid gap-1">
        <p v-if="!isGenerated(kind)">{{ t('templates.notes.notGenerated') }}</p>
        <p v-else-if="kind.variant">{{ t('templates.notes.variant') }}</p>
        <p v-if="spec?.noteKey">{{ t(spec.noteKey) }}</p>
      </AlertDescription>
    </Alert>

    <div
      v-if="inUse"
      class="grid gap-4 rounded-lg border bg-card p-4 sm:grid-cols-[12rem_minmax(0,1fr)]"
      data-testid="template-in-use"
    >
      <TemplateThumbnail
        :html="inUseContent?.html"
        :css="inUseContent?.css"
        :loading="inUseContent?.loading"
        :kind-id="kind.id"
        :title="inUse.name"
      />
      <div class="grid content-start gap-2">
        <p class="text-xs font-semibold tracking-wide text-muted-foreground uppercase">
          {{ t('templates.tab.inUse') }}
        </p>
        <p class="font-medium">{{ inUse.name }}</p>
        <p class="text-sm text-muted-foreground">
          {{
            inUse.is_system_template
              ? t('templates.tab.inUsePlatform')
              : t('templates.tab.inUseOwn')
          }}
        </p>
        <div class="flex flex-wrap gap-2 pt-1">
          <Button as-child variant="outline" size="sm" shape="pill">
            <RouterLink :to="editorLink(inUse)" data-testid="template-in-use-open">
              <component
                :is="inUse.is_system_template || !customisable ? Eye : Pencil"
                aria-hidden="true"
              />
              {{
                inUse.is_system_template || !customisable
                  ? t('templates.tab.view')
                  : t('templates.tab.edit')
              }}
            </RouterLink>
          </Button>
          <CopyTemplateAction
            v-if="inUse.is_system_template && customisable"
            :template="inUse"
            :kind-name="kindName"
            variant="outline"
          />
        </div>
      </div>
    </div>

    <section v-if="customisable" class="grid gap-2">
      <h3 class="text-sm font-semibold">{{ t('templates.tab.yours') }}</h3>
      <p v-if="!own.length" class="text-sm text-muted-foreground">
        {{ spec ? t('templates.tab.noneYetDesign') : t('templates.tab.noneYetCode') }}
      </p>
      <ul class="grid gap-2">
        <li
          v-for="tpl in own"
          :key="tpl.id"
          class="flex flex-wrap items-center justify-between gap-3 rounded-lg border p-3"
          :data-testid="`template-row-${tpl.id}`"
        >
          <span class="grid min-w-0 gap-1">
            <span class="truncate text-sm font-medium">{{ tpl.name }}</span>
            <span class="flex flex-wrap gap-1.5">
              <Badge v-if="tpl.is_default" variant="success">{{
                t('templates.status.inUse')
              }}</Badge>
              <Badge v-if="!isPublished(tpl)" variant="warning">{{
                t('templates.status.neverPublished')
              }}</Badge>
            </span>
          </span>
          <span class="flex flex-wrap gap-2">
            <Button
              v-if="!tpl.is_default && isPublished(tpl)"
              variant="ghost"
              size="sm"
              shape="pill"
              :disabled="makeDefault.isPending.value"
              :data-testid="`template-use-${tpl.id}`"
              @click="use(tpl)"
            >
              <Star aria-hidden="true" />
              {{ t('templates.editor.useForDocuments') }}
            </Button>
            <Button as-child variant="outline" size="sm" shape="pill">
              <RouterLink :to="editorLink(tpl)" :data-testid="`template-edit-${tpl.id}`">
                <Pencil aria-hidden="true" />
                {{ t('templates.tab.edit') }}
              </RouterLink>
            </Button>
            <Button
              variant="ghost"
              size="icon-sm"
              class="text-destructive"
              :aria-label="t('templates.tab.delete', { name: tpl.name })"
              :data-testid="`template-delete-${tpl.id}`"
              @click="removing = tpl"
            >
              <Trash2 aria-hidden="true" />
            </Button>
          </span>
        </li>
      </ul>
    </section>

    <section v-if="platform.length" class="grid gap-2">
      <h3 class="text-sm font-semibold">{{ t('templates.tab.platform') }}</h3>
      <ul class="grid gap-2">
        <li
          v-for="tpl in platform"
          :key="tpl.id"
          class="flex flex-wrap items-center justify-between gap-3 rounded-lg border p-3"
        >
          <span class="grid min-w-0 gap-1">
            <span class="truncate text-sm font-medium">{{ tpl.name }}</span>
            <span v-if="tpl.is_default"
              ><Badge variant="muted">{{ t('templates.status.platformDefault') }}</Badge></span
            >
          </span>
          <span class="flex flex-wrap gap-2">
            <Button as-child variant="ghost" size="sm" shape="pill">
              <RouterLink :to="editorLink(tpl)" :data-testid="`template-view-${tpl.id}`">
                <Eye aria-hidden="true" />
                {{ t('templates.tab.view') }}
              </RouterLink>
            </Button>
            <CopyTemplateAction
              v-if="customisable"
              :template="tpl"
              :kind-name="kindName"
              variant="outline"
            />
          </span>
        </li>
      </ul>
    </section>

    <NewTemplateDialog
      v-if="creating && spec"
      :spec="spec"
      :kind-id="kind.id"
      :kind-name="kindName"
      :pending="create.isPending.value"
      :error-key="createError"
      @submit="submitNew"
      @cancel="creating = false"
    />
    <ConfirmActionDialog
      :open="!!removing"
      :title="t('templates.tab.deleteTitle')"
      :description="
        removing?.is_default
          ? t('templates.tab.deleteInUse', { name: removing.name })
          : t('templates.tab.deleteDescription', { name: removing?.name ?? '' })
      "
      :confirm-label="t('templates.tab.deleteConfirm')"
      destructive
      :pending="remove.isPending.value"
      @confirm="confirmRemove"
      @cancel="removing = null"
    />
  </section>
</template>
