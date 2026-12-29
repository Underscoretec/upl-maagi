import type { ApiTemplate, ApiTemplateVersion } from './api'
import type { DocGroup } from './design/spec'

/*
 * The kinds of document the backend makes from templates
 * (internal/modules/documents/domain/types.go and the platform templates in
 * configs/reference/document_templates.json). A kind is a document type and,
 * for a few, the variant the backend asks for by name.
 */

export interface DocumentKind {
  /** Stable id for URLs: the type, or type:variant. */
  id: string
  type: string
  variant?: string
  group: DocGroup
  kind: 'page' | 'message'
}

/*
 * Kinds nothing in the backend generates yet (no assembler and no caller,
 * checked in internal/modules/*): shown so the agency knows them, not editable.
 */
const NOT_GENERATED = new Set(['invoice', 'contract', 'letter', 'work_order', 'inspection'])

/** Whether the app makes this kind of document. */
export const isGenerated = (kind: DocumentKind) => !NOT_GENERATED.has(kind.id)

/**
 * Whether an agency's own template is used for this kind. The backend asks
 * for a variant by name, and a copy or a new template never carries one
 * (TemplateService.CloneTemplate / CreateTemplate), so variants stay the
 * platform's.
 */
export const isCustomisable = (kind: DocumentKind) => isGenerated(kind) && !kind.variant

/** The i18n key part of a kind: templates.kinds.<key>. */
export const kindKey = (kind: DocumentKind) => kind.id.replace(':', '_')

export const DOCUMENT_KINDS: readonly DocumentKind[] = [
  { id: 'rent_notice', type: 'rent_notice', group: 'money', kind: 'page' },
  { id: 'receipt', type: 'receipt', group: 'money', kind: 'page' },
  { id: 'statement', type: 'statement', group: 'money', kind: 'page' },
  {
    id: 'renter_account_statement',
    type: 'renter_account_statement',
    group: 'money',
    kind: 'page',
  },
  { id: 'invoice', type: 'invoice', group: 'money', kind: 'page' },
  { id: 'proposal_invoice', type: 'proposal_invoice', group: 'money', kind: 'page' },
  { id: 'lease', type: 'lease', group: 'leases', kind: 'page' },
  { id: 'contract', type: 'contract', group: 'leases', kind: 'page' },
  {
    id: 'letter:renewal_offer',
    type: 'letter',
    variant: 'renewal_offer',
    group: 'leases',
    kind: 'page',
  },
  { id: 'notice', type: 'notice', group: 'letters', kind: 'page' },
  { id: 'letter', type: 'letter', group: 'letters', kind: 'page' },
  { id: 'work_order', type: 'work_order', group: 'operations', kind: 'page' },
  { id: 'inspection', type: 'inspection', group: 'operations', kind: 'page' },
  { id: 'move_condition_report', type: 'move_condition_report', group: 'operations', kind: 'page' },
  { id: 'move_out_settlement', type: 'move_out_settlement', group: 'operations', kind: 'page' },
  { id: 'report', type: 'report', group: 'operations', kind: 'page' },
  {
    id: 'payout_notice:email',
    type: 'payout_notice',
    variant: 'email',
    group: 'messages',
    kind: 'message',
  },
  {
    id: 'payout_notice:sms',
    type: 'payout_notice',
    variant: 'sms',
    group: 'messages',
    kind: 'message',
  },
  {
    id: 'payout_notice:whatsapp',
    type: 'payout_notice',
    variant: 'whatsapp',
    group: 'messages',
    kind: 'message',
  },
  {
    id: 'withholding_proof_request:email',
    type: 'withholding_proof_request',
    variant: 'email',
    group: 'messages',
    kind: 'message',
  },
  {
    id: 'withholding_proof_request:sms',
    type: 'withholding_proof_request',
    variant: 'sms',
    group: 'messages',
    kind: 'message',
  },
  {
    id: 'withholding_proof_request:whatsapp',
    type: 'withholding_proof_request',
    variant: 'whatsapp',
    group: 'messages',
    kind: 'message',
  },
]

export const GROUP_ORDER: readonly DocGroup[] = [
  'money',
  'leases',
  'letters',
  'operations',
  'messages',
]

export const kindById = (id: string | undefined) => DOCUMENT_KINDS.find((kind) => kind.id === id)

const variantOf = (template: ApiTemplate) =>
  template.variant && template.variant !== 'default' ? template.variant : undefined

/** The kind a template belongs to. */
export function kindOf(template: ApiTemplate): DocumentKind | undefined {
  const variant = variantOf(template)
  return DOCUMENT_KINDS.find(
    (kind) => kind.type === template.document_type && kind.variant === variant,
  )
}

/** The templates of one kind: the agency's own first, then the platform's. */
export function templatesOfKind(templates: ApiTemplate[], kind: DocumentKind): ApiTemplate[] {
  return templates
    .filter((template) => template.is_active && kindOf(template)?.id === kind.id)
    .sort(
      (a, b) =>
        Number(a.is_system_template) - Number(b.is_system_template) ||
        Number(b.is_default) - Number(a.is_default) ||
        a.name.localeCompare(b.name),
    )
}

/**
 * The template the backend uses for a kind when nothing asks for a specific one
 * (DocumentGenerationService.getTemplate → GetDefault): the agency's default,
 * else the platform's. For a variant, the backend looks it up by name, and an
 * agency's copy never carries the variant, so the platform's is used.
 */
export function templateInUse(
  templates: ApiTemplate[],
  kind: DocumentKind,
): ApiTemplate | undefined {
  const own = templatesOfKind(templates, kind)
  if (!kind.variant) {
    const agencyDefault = own.find((t) => !t.is_system_template && t.is_default)
    if (agencyDefault) return agencyDefault
  }
  return (
    own.find((t) => t.is_system_template && t.is_default) ?? own.find((t) => t.is_system_template)
  )
}

/**
 * The version documents are made from: the template's current version, else
 * its latest published one (document_generation_render.go), else the latest.
 */
export function activeVersion(
  template: ApiTemplate,
  versions: ApiTemplateVersion[],
): ApiTemplateVersion | undefined {
  const current = versions.find((v) => v.id === template.current_version_id)
  if (current) return current
  const byNumber = [...versions].sort((a, b) => b.version_number - a.version_number)
  return byNumber.find((v) => v.status === 'published') ?? byNumber[0]
}

/** The newest version: what the editor opens. */
export function latestVersion(versions: ApiTemplateVersion[]): ApiTemplateVersion | undefined {
  return [...versions].sort((a, b) => b.version_number - a.version_number)[0]
}

/** Whether the template has a published version, so documents can use it. */
export const isPublished = (template: ApiTemplate) => !!template.current_version_id
