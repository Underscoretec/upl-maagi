import { TemplateNotPublishedError } from '@/services/documentApi'

export { TemplateNotPublishedError }

export interface HandleDocumentGenerateErrorOptions {
  toast: { error: (msg: string | { key: string; fallback: string }, opts?: { timeout?: number; onClick?: () => void }) => void }
  router: { push: (path: string) => void }
  t: (key: string, fallback: string) => string
  /** Optional template ID to link to template edit page */
  templateId?: string
}

const TEMPLATES_PATH = '/administration/templates'

/**
 * Handles document generation/regeneration errors. If the error is
 * TemplateNotPublishedError, shows a guided message and offers navigation to
 * Templates so the user can publish a version.
 */
export function handleDocumentGenerateError (
  error: unknown,
  options: HandleDocumentGenerateErrorOptions,
): void {
  const { toast, router, t } = options
  const templateId = options.templateId ?? (error instanceof TemplateNotPublishedError ? error.templateId : undefined)
  if (error instanceof TemplateNotPublishedError) {
    const message = t(
      'documents.messages.templateNotPublished',
      'This template has no published version. Go to Administration > Templates, open the template, and publish a version before generating documents.',
    )
    toast.error(message, {
      timeout: 12000,
      onClick: () => {
        if (templateId) {
          router.push(`/documents/templates/${templateId}/edit`)
        } else {
          router.push(TEMPLATES_PATH)
        }
      },
    })
    return
  }
  const message = error instanceof Error ? error.message : String(error)
  toast.error(message, { timeout: 6000 })
}
