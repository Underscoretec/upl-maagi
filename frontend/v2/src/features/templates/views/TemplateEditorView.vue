<script setup lang="ts">
import { computed, shallowRef } from 'vue'
import { ArrowLeft, CircleAlert } from '@lucide/vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'

import ConfirmActionDialog from '@/components/ConfirmActionDialog.vue'
import ConfirmLeaveDialog from '@/components/ConfirmLeaveDialog.vue'
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { useLeaveGuard } from '@/composables/useLeaveGuard'
import { useToast } from '@/composables/useToast'
import { kindKey } from '../catalog'
import CodeWorkspace from '../components/editor/CodeWorkspace.vue'
import DesignWorkspace from '../components/editor/DesignWorkspace.vue'
import EditorNotice from '../components/editor/EditorNotice.vue'
import EditorTopBar from '../components/editor/EditorTopBar.vue'
import PreviewPane from '../components/editor/PreviewPane.vue'
import ProblemList from '../components/editor/ProblemList.vue'
import VersionsSheet from '../components/editor/VersionsSheet.vue'
import TemplateNameDialog from '../components/TemplateNameDialog.vue'
import { useTemplateEditor } from '../composables/useTemplateEditor'
import type { Language, TemplateDesign } from '../design/model'
import { templateErrorKey } from '../errors'

/**
 * Settings → Documents → one template, on the whole screen (AgencyFullScreenLayout):
 * design or code on the left, the live preview on the right, versions in a sheet.
 */
const { t, locale } = useI18n()
const route = useRoute()
const toast = useToast()

const id = computed(() => String(route.params.id ?? ''))
const editor = useTemplateEditor(id)
const { template, versions, kind, spec, readOnly, mode, form, html, css, dirty, output, problems } =
  editor

const language = shallowRef<Language>(locale.value.startsWith('fr') ? 'fr' : 'en')
const leave = useLeaveGuard(dirty)

const backTo = computed(() => ({
  name: 'agency.settings',
  params: { locale: locale.value },
  query: { tab: 'documents', ...(kind.value ? { type: kind.value.id } : {}) },
}))
const kindName = computed(() =>
  kind.value ? t(`templates.kinds.${kindKey(kind.value)}.name`) : '',
)
const busy = computed(
  () =>
    editor.save.isPending.value ||
    editor.publish.isPending.value ||
    editor.makeDefault.isPending.value,
)
const canUse = computed(
  () =>
    !readOnly.value && editor.published.value && !template.data.value?.is_default && !dirty.value,
)

/** Design options must be valid before anything is saved. */
async function ready(): Promise<boolean> {
  if (mode.value !== 'design') return true
  const result = await form.validate()
  if (!result.valid) toast.error(t('templates.editor.invalidDesign'))
  return result.valid
}

async function saveDraft() {
  if (!(await ready())) return
  try {
    await editor.save.mutateAsync()
    toast.success(t('templates.editor.saved'))
  } catch (error) {
    toast.error(t(templateErrorKey(error)))
  }
}

const confirmPublish = shallowRef(false)
async function askPublish() {
  if (problems.value.length) {
    toast.error(t('templates.problems.blocked'))
    return
  }
  if (await ready()) confirmPublish.value = true
}
async function publish() {
  try {
    await editor.publish.mutateAsync()
    confirmPublish.value = false
    const works = await editor.serverCheck(language.value)
    if (works) toast.success(t('templates.editor.published'))
    else toast.warning(t('templates.editor.publishedServerFailed'))
  } catch (error) {
    confirmPublish.value = false
    toast.error(t(templateErrorKey(error)))
  }
}

async function useForDocuments() {
  try {
    await editor.makeDefault.mutateAsync()
    toast.success(t('templates.editor.inUse', { kind: kindName.value }))
  } catch (error) {
    toast.error(t(templateErrorKey(error)))
  }
}

const renaming = shallowRef(false)
const renameError = shallowRef<string | null>(null)
async function rename(name: string) {
  renameError.value = null
  try {
    await editor.rename.mutateAsync(name)
    renaming.value = false
    toast.success(t('templates.editor.renamed'))
  } catch (error) {
    renameError.value = templateErrorKey(error)
  }
}

const showVersions = shallowRef(false)

function openRename() {
  renameError.value = null
  renaming.value = true
}
</script>

<template>
  <div class="flex min-h-dvh flex-col lg:h-dvh" data-testid="template-editor">
    <template v-if="template.data.value && editor.loaded.value">
      <EditorTopBar
        :template="template.data.value"
        :kind-name="kindName"
        :back-to="backTo"
        :latest-id="editor.latest.value?.id"
        :dirty="dirty"
        :read-only="readOnly"
        :can-use="canUse"
        :busy="busy"
        :saving="editor.save.isPending.value"
        @rename="openRename"
        @versions="showVersions = true"
        @use="useForDocuments"
        @save="saveDraft"
        @publish="askPublish"
      />

      <div
        class="grid flex-1 lg:min-h-0 lg:grid-cols-[minmax(22rem,30rem)_minmax(0,1fr)]"
        data-testid="template-editor-body"
      >
        <aside
          class="grid min-w-0 content-start gap-4 border-b p-4 lg:overflow-y-auto lg:border-r lg:border-b-0"
          :aria-label="t('templates.editor.panels')"
        >
          <EditorNotice :template="template.data.value" :kind="kind" :spec="spec" />
          <DesignWorkspace
            v-if="mode === 'design' && spec"
            :spec="spec"
            :html="output.html"
            :brand-colours="editor.colours.value"
            :read-only="readOnly"
            @to-code="editor.toCode()"
          />
          <CodeWorkspace
            v-else
            v-model:html="html"
            v-model:css="css"
            :spec="spec"
            :read-only="readOnly"
          />
          <ProblemList v-if="!readOnly" :problems="problems" />
        </aside>
        <section
          class="min-w-0 bg-muted/60 p-4 sm:p-6 lg:overflow-y-auto dark:bg-background"
          :aria-label="t('templates.preview.label')"
        >
          <div class="mx-auto max-w-[60rem]">
            <PreviewPane
              v-model:language="language"
              :html="output.html"
              :css="output.css"
              :sample="editor.preview.value.sample"
              :meta="editor.preview.value.meta"
              :branding="editor.branding.value"
              :agency="editor.agency.value"
              :margin="mode === 'design' ? (form.values as TemplateDesign).theme?.margin : 0"
              :title="template.data.value.name"
            />
          </div>
        </section>
      </div>
    </template>

    <div v-else class="grid content-start gap-5 p-4">
      <Button as-child variant="ghost" size="sm" class="justify-self-start">
        <RouterLink :to="backTo" data-testid="template-editor-back">
          <ArrowLeft aria-hidden="true" />
          {{ t('templates.editor.back') }}
        </RouterLink>
      </Button>
      <Alert v-if="template.isError.value" variant="destructive" role="alert">
        <CircleAlert />
        <AlertTitle>{{ t('templates.editor.loadFailed') }}</AlertTitle>
        <AlertDescription>{{ t(templateErrorKey(template.error.value)) }}</AlertDescription>
      </Alert>
      <template v-else>
        <Skeleton class="h-10 w-80" />
        <div class="grid gap-4 lg:grid-cols-[30rem_1fr]">
          <Skeleton class="h-[32rem]" />
          <Skeleton class="h-[32rem]" />
        </div>
      </template>
    </div>

    <VersionsSheet
      v-model:open="showVersions"
      :versions="versions.data.value ?? []"
      :current-id="template.data.value?.current_version_id"
      :read-only="readOnly"
      @restore="editor.restore"
    />
    <ConfirmActionDialog
      :open="confirmPublish"
      :title="t('templates.editor.publishTitle')"
      :description="
        template.data.value?.is_default
          ? t('templates.editor.publishInUse', { kind: kindName })
          : t('templates.editor.publishNotInUse', { kind: kindName })
      "
      :confirm-label="t('templates.editor.publish')"
      :pending="editor.publish.isPending.value"
      @confirm="publish"
      @cancel="confirmPublish = false"
    />
    <TemplateNameDialog
      v-if="renaming && template.data.value"
      :title="t('templates.editor.renameTitle')"
      :description="t('templates.editor.renameDescription')"
      :submit-label="t('templates.editor.rename')"
      :initial-name="template.data.value.name"
      :pending="editor.rename.isPending.value"
      :error-key="renameError"
      @submit="rename"
      @cancel="renaming = false"
    />
    <ConfirmLeaveDialog :open="leave.open.value" @stay="leave.stay" @leave="leave.leave" />
  </div>
</template>
