import { useI18n } from 'vue-i18n'

/** "keys_handed_over" → "Keys handed over", for an id the app has no words for. */
export const readable = (id: string) => id.replace(/_/g, ' ').replace(/^./, (c) => c.toUpperCase())

export function useWorkflowNames() {
  const { t, te } = useI18n()
  const named = (key: string, fallback: string) => (te(key) ? t(key) : fallback)
  return {
    workflow: (type: string, fallback?: string) =>
      named(`settings.workflows.names.${type}`, fallback || readable(type)),
    description: (type: string) => named(`settings.workflows.descriptions.${type}`, ''),
    note: (type: string) => named(`settings.workflows.notes.${type}`, ''),
    stage: (type: string, id: string) =>
      named(`settings.workflows.stages.${type}.${id}`, readable(id)),
    document: (type: string) => named(`settings.workflows.documentTypes.${type}`, readable(type)),
  }
}
