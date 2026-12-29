import { computed, shallowRef, watch, type Ref } from 'vue'
import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import { useForm } from 'vee-validate'

import { toTypedSchema } from '@/lib/zodSchema'
import {
  createVersion,
  getTemplate,
  listVersions,
  previewOnServer,
  publishVersion,
  setDefaultTemplate,
  templateKeys,
  updateTemplate,
  type ApiTemplateVersion,
} from '../api'
import { isCustomisable, isPublished, kindOf, latestVersion } from '../catalog'
import { readDesign, stripDesign } from '../design/embed'
import { generateTemplate } from '../design/generate'
import { designSchema, type Language, type TemplateDesign } from '../design/model'
import { PRESET_THEMES } from '../design/presets'
import { sampleFor, specFor } from '../design/specs'
import { templateProblems, type TemplateProblem } from '../render/safety'
import { useDocumentBrand } from './useDocumentBrand'

export type EditorMode = 'design' | 'code'

/**
 * One template in the editor: what is saved, what is being changed (a design
 * in the section designer, or HTML and CSS by hand) and the actions on it.
 *
 * Saving makes a new draft version; publishing makes the latest version the
 * one documents are made from; "use for documents" makes the template the
 * agency's default for its kind. The backend keeps every version.
 */
export function useTemplateEditor(id: Ref<string>) {
  const queryClient = useQueryClient()
  const { brand, branding, agency, colours } = useDocumentBrand()

  const template = useQuery({
    queryKey: computed(() => templateKeys.detail(id.value)),
    queryFn: ({ signal }) => getTemplate(id.value, signal),
  })
  const versions = useQuery({
    queryKey: computed(() => templateKeys.versions(id.value)),
    queryFn: ({ signal }) => listVersions(id.value, signal),
    retry: false,
  })

  const kind = computed(() => (template.data.value ? kindOf(template.data.value) : undefined))
  const spec = computed(() => specFor(kind.value?.id))
  const readOnly = computed(
    () =>
      !template.data.value ||
      template.data.value.is_system_template ||
      !kind.value ||
      !isCustomisable(kind.value),
  )
  const latest = computed(() => latestVersion(versions.data.value ?? []))
  const preview = computed(() => sampleFor(kind.value?.id))

  // ---- What is being edited -------------------------------------------------
  const mode = shallowRef<EditorMode>('code')
  // keepValuesOnUnmount: the panels come and go (tabs, the open section); a field
  // leaving the screen must not take its value out of the design.
  const form = useForm({ validationSchema: toTypedSchema(designSchema), keepValuesOnUnmount: true })
  const html = shallowRef('')
  const css = shallowRef('')
  /** The saved state, to tell unsaved changes. */
  const saved = shallowRef({ mode: 'code' as EditorMode, design: '', html: '', css: '' })
  const loaded = shallowRef(false)

  /** Opens content in the editor: as a design when it is one, else as code. */
  function open(content: { html: string; css?: string }, asSaved: boolean) {
    const design = spec.value ? readDesign(content.html) : null
    if (design && spec.value && design.documentType === spec.value.type) {
      mode.value = 'design'
      form.resetForm({ values: design })
      html.value = ''
      css.value = ''
    } else {
      mode.value = 'code'
      html.value = content.html
      css.value = content.css ?? ''
      form.resetForm({ values: emptyDesign() })
    }
    if (asSaved) saved.value = snapshot()
  }

  function emptyDesign(): TemplateDesign {
    return (
      spec.value?.start('modern') ?? {
        version: 1,
        documentType: template.data.value?.document_type ?? 'letter',
        theme: structuredClone(PRESET_THEMES.modern),
        sections: [],
      }
    )
  }

  function snapshot() {
    return {
      mode: mode.value,
      design: mode.value === 'design' ? JSON.stringify(form.values) : '',
      html: html.value,
      css: css.value,
    }
  }

  // Open the newest version once the template and its versions are known.
  watch(
    () => [template.data.value, versions.data.value, versions.isError.value] as const,
    ([current, list, failed]) => {
      if (loaded.value || !current || (!list && !failed)) return
      const base = latestVersion(list ?? [])
      open(
        base
          ? { html: base.html_template, css: base.css_content }
          : { html: current.html_template, css: current.css_content },
        true,
      )
      loaded.value = true
    },
    { immediate: true },
  )

  const dirty = computed(() => {
    if (!loaded.value || readOnly.value) return false
    const now = snapshot()
    const before = saved.value
    return (
      now.mode !== before.mode ||
      now.design !== before.design ||
      now.html !== before.html ||
      now.css !== before.css
    )
  })

  /** The template as it would be saved now. */
  const output = computed(() => {
    if (mode.value === 'design' && spec.value && form.values.sections) {
      return {
        html: generateTemplate(form.values as TemplateDesign, {
          spec: spec.value,
          brand: brand.value ?? undefined,
        }),
        css: '',
      }
    }
    return { html: html.value, css: css.value }
  })
  const problems = computed<TemplateProblem[]>(() =>
    templateProblems(output.value.html, output.value.css),
  )

  /** From the designer to hand-written code: the design is not kept. */
  function toCode() {
    const current = output.value
    html.value = stripDesign(current.html)
    css.value = current.css
    mode.value = 'code'
  }

  /** An earlier version back in the editor, to save as a new version. */
  function restore(version: ApiTemplateVersion) {
    open({ html: version.html_template, css: version.css_content }, false)
  }

  // ---- Actions ----------------------------------------------------------------
  function refresh() {
    void queryClient.invalidateQueries({ queryKey: templateKeys.all })
  }

  async function saveDraft(): Promise<string> {
    const body = { html_template: output.value.html, css_content: output.value.css || undefined }
    const created = await createVersion(id.value, body)
    saved.value = snapshot()
    return created.version_id
  }

  const save = useMutation({
    mutationFn: saveDraft,
    onSettled: refresh,
  })

  /** Saves what changed, then publishes the newest version. */
  const publish = useMutation({
    mutationFn: async () => {
      const versionId = dirty.value || !latest.value ? await saveDraft() : latest.value.id
      await publishVersion(id.value, versionId)
      return versionId
    },
    onSettled: refresh,
  })

  /** After publishing: can the server make a document from it? */
  async function serverCheck(language: Language): Promise<boolean> {
    try {
      await previewOnServer(id.value, preview.value.sample[language], language)
      return true
    } catch {
      return false
    }
  }

  const makeDefault = useMutation({
    mutationFn: () => setDefaultTemplate(id.value),
    onSettled: refresh,
  })

  const rename = useMutation({
    mutationFn: (name: string) => updateTemplate(id.value, { name }),
    onSettled: refresh,
  })

  const published = computed(() => !!template.data.value && isPublished(template.data.value))

  return {
    template,
    versions,
    kind,
    spec,
    readOnly,
    latest,
    published,
    preview,
    brand,
    branding,
    agency,
    colours,
    mode,
    form,
    html,
    css,
    loaded,
    dirty,
    output,
    problems,
    toCode,
    restore,
    save,
    publish,
    serverCheck,
    makeDefault,
    rename,
  }
}
