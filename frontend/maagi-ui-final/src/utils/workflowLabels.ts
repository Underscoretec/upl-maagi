/**
 * Workflow engine stage labels are i18n key paths from the API (e.g. prospects.status.visiting).
 * @see docs/architecture/workflow-engine-architecture.md
 */

export function humanizeStageId(stageId: string): string {
  if (!stageId) return ''
  return stageId
    .split(/[_\s]+/)
    .filter(Boolean)
    .map((w) => w.charAt(0).toUpperCase() + w.slice(1).toLowerCase())
    .join(' ')
}

export type WorkflowLabelTranslate = (key: string, options?: { defaultValue?: string }) => string

export function resolveWorkflowStageLabel(
  t: WorkflowLabelTranslate,
  labelKey: string,
  stageId: string,
): string {
  const fallback = humanizeStageId(stageId)
  if (!labelKey || labelKey === stageId) {
    return fallback
  }
  try {
    const out = t(labelKey, { defaultValue: fallback })
    return typeof out === 'string' && out ? out : fallback
  } catch {
    return fallback
  }
}
