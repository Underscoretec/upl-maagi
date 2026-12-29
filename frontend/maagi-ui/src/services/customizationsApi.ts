// Customizations framework API service.
//
// Wraps GET /api/v1/settings/financial/effective — the endpoint
// that powers the operator-facing Financial settings page. One call
// returns three sections, each with per-entry / per-field origin
// ("inherited" vs "custom") so the UI renders the right action
// affordances:
//   - "inherited" → "Override" button (creates an L2 entry seeded
//     with the resolved value)
//   - "custom"    → "Reset to default" link when an inherited fallback
//     exists; otherwise "Edit / Remove"
//
// Writes continue through the existing leaseDefaultsApi — nothing
// duplicated here.

import { apiClient, handleApiResponse } from './apiClient'
import type { ApiResponse } from '@/types/api'

// ─── Public TS shape (camelCase) ─────────────────────────────────────────────

export type Origin = 'inherited' | 'custom'

export interface EffectiveFee {
  code: string
  translations: Record<string, string>
  defaultAmount: string
  currency: string
  defaultKind: string
  origin: Origin
}

// SectionEffective generalizes the "merged map + per-field origin map"
// shape. Used by both payment_profile and first_payment sections.
export interface SectionEffective {
  effective: Record<string, unknown>
  fieldOrigins: Record<string, Origin>
}

export interface FinancialEffective {
  feeCatalog: EffectiveFee[]
  paymentProfile: SectionEffective
  firstPayment: SectionEffective
}

// ─── Wire types (snake_case — matches backend) ───────────────────────────────

interface EffectiveFeeWire {
  code: string
  translations: Record<string, string>
  default_amount: string
  currency: string
  default_kind: string
  origin: string
}

interface SectionEffectiveWire {
  effective: Record<string, unknown>
  field_origins: Record<string, string>
}

interface FinancialEffectiveResponse {
  fee_catalog: EffectiveFeeWire[]
  payment_profile: SectionEffectiveWire
  first_payment: SectionEffectiveWire
}

// ─── Mapping ─────────────────────────────────────────────────────────────────

function toOrigin(s: string): Origin {
  return s === 'custom' ? 'custom' : 'inherited'
}

function feeFromWire(w: EffectiveFeeWire): EffectiveFee {
  return {
    code: w.code,
    translations: w.translations ?? {},
    defaultAmount: w.default_amount,
    currency: w.currency,
    defaultKind: w.default_kind,
    origin: toOrigin(w.origin),
  }
}

function sectionFromWire(w?: SectionEffectiveWire): SectionEffective {
  if (!w) return { effective: {}, fieldOrigins: {} }
  const fieldOrigins: Record<string, Origin> = {}
  for (const [k, v] of Object.entries(w.field_origins ?? {})) {
    fieldOrigins[k] = toOrigin(v)
  }
  return {
    effective: w.effective ?? {},
    fieldOrigins,
  }
}

// ─── Service ─────────────────────────────────────────────────────────────────

export class CustomizationsApiError extends Error {
  readonly code: string
  readonly status: number
  constructor(code: string, message: string, status: number) {
    super(message)
    this.code = code
    this.status = status
  }
}

function extractError(err: any, fallbackCode: string): CustomizationsApiError {
  const status = err?.response?.status ?? 0
  const body = err?.response?.data ?? {}
  return new CustomizationsApiError(
    body?.code ?? fallbackCode,
    body?.message ?? err?.message ?? 'Unknown error',
    status,
  )
}

// ─── Action input shapes ─────────────────────────────────────────────────────

// PaymentProfileFieldKey is the closed list of cadence + first-payment
// fields the operator can override/reset from the Customizations UI.
// Matches the backend's clear-path vocabulary (without the leading
// `payment_profile.` prefix the backend uses; the API service prepends).
export type PaymentProfileFieldKey =
  | 'basis'
  | 'frequency'
  | 'due_day'
  | 'due_day_overflow'
  | 'grace_days'
  | 'first_payment.deposit_months'
  | 'first_payment.prepaid_rent_months'
  | 'first_payment.fee_codes'

// FeeInput is the shape used to add or edit a fee catalog entry.
//
// Two mutually-exclusive input styles, matching the backend's
// FeeCatalogEntry wire type:
//
//  1. Full — round-tripping an existing entry: pass `code` +
//     `translations`. Used by Edit and Override-inherited flows.
//  2. Label-only — creating a NEW tenant-defined fee: pass only
//     `label`. The backend generates the code (slug + random suffix)
//     and materializes translations as {tenant_primary_locale: label}.
//     Used by Add.
//
// The service picks the right shape when serializing to the wire.
export interface FeeInput {
  code?: string
  label?: string
  translations?: Record<string, string>
  defaultAmount: string
  currency: string
  defaultKind: string
}

interface FeeInputWire {
  code?: string
  label?: string
  translations?: Record<string, string>
  default_amount: string
  currency: string
  default_kind: string
}

function feeInputToWire(f: FeeInput): FeeInputWire {
  const wire: FeeInputWire = {
    default_amount: f.defaultAmount,
    currency: f.currency,
    default_kind: f.defaultKind,
  }
  // Round-trip: send code + translations. New tenant entry: send label.
  // Never send both — the backend uses "code empty + label set" as the
  // signal to generate a code.
  if (f.code && f.code.length > 0) {
    wire.code = f.code
    if (f.translations && Object.keys(f.translations).length > 0) {
      wire.translations = f.translations
    }
  } else if (f.label && f.label.length > 0) {
    wire.label = f.label
  }
  return wire
}

// ─── UI schema shapes (Phase M1) ─────────────────────────────────────────────
//
// Types mirror the backend's shared/customizations.UISchema{Field,Set}.
// Kept alongside the API service so the whole customizations wire shape
// lives in one file.

export type UISchemaInput =
  | 'text'
  | 'number'
  | 'select'
  | 'date'
  | 'phone'
  | 'readonly_country'
  | 'digital_address'
  | 'email'
  | 'checkbox'

export interface UISchemaValidation {
  pattern?: string
  min?: number
  max?: number
  minLength?: number
  maxLength?: number
  enum?: string[]
}

export interface UISchemaFieldOption {
  value: string
  labelKey?: string
  /** The country pack's label per language ({ fr, en }); shown ahead of labelKey. */
  translations?: Record<string, string>
  /** The longer wording per language, e.g. the full legal designation behind an abbreviation. */
  descriptions?: Record<string, string>
  /** Other names the option is found under when searching ("Société civile immobilière" for SCI). */
  aliases?: string[]
  /** The option group it belongs to (see UISchemaField.optionGroups); a group shows once in the menu. */
  group?: string
  /** What the option is called inside its group's second field (e.g. "Board of directors"). */
  variantTranslations?: Record<string, string>
  /** A shorter label per language for narrow places such as a table column ("Sole proprietor"). */
  shortTranslations?: Record<string, string>
  /** Accepted but not offered on forms (e.g. indivision owners in Côte d'Ivoire). */
  hidden?: boolean
}

/** A group of options shown as one entry, the member being chosen in a second field. */
export interface UISchemaOptionGroup {
  value: string
  labelKey?: string
  translations?: Record<string, string>
  descriptions?: Record<string, string>
  /** i18n key of the second field's label (e.g. "Governance structure"). */
  variantLabelKey?: string
}

export interface UISchemaField {
  key: string
  input: UISchemaInput | string
  required: boolean
  labelKey?: string
  hintKey?: string
  validation?: UISchemaValidation
  value?: unknown
  options?: UISchemaFieldOption[]
  /** Optional cluster marker. Consecutive fields with the same value
   *  render as one titled sub-block on forms. Empty = ungrouped. */
  groupKey?: string
  /** Shown (and required) only while every named field has that value,
   *  e.g. { identification: 'idu' }. */
  appliesWhen?: Record<string, string | boolean>
  optionGroups?: UISchemaOptionGroup[]
}

export interface UISchema {
  name: string
  fields: UISchemaField[]
  /** True when the country pack does NOT declare this schema. Consumers
   *  fall back to their own defaults. */
  empty: boolean
  /** Postal address only: how the printed line is composed, e.g. "{zone} BP {box} {city} {zone}". */
  format?: string
  /** Postal address only: the field whose value picks the format (e.g. "kind"). */
  formatBy?: string
  /** Postal address only: one format per value of `formatBy`. */
  formats?: Record<string, string>
  /** Postal address only: the parties that are asked for it (owner, renter_organization, ...). */
  parties?: string[]
  /** Postal address only: a regex (Go syntax, named groups) that reads a one-line address into fields. */
  parse?: string
  /** Postal address only: field values that go with a successful parse (e.g. kind: po_box). */
  parseValues?: Record<string, string>
}

// Wire shapes (snake_case) — the exact JSON returned by
// GET /api/v1/settings/ui-schemas[/:name].

interface UISchemaValidationWire {
  pattern?: string
  min?: number
  max?: number
  min_length?: number
  max_length?: number
  enum?: string[]
}

interface UISchemaFieldOptionWire {
  value: string
  label_key?: string
  translations?: Record<string, string>
  descriptions?: Record<string, string>
  aliases?: string[]
  group?: string
  variant_translations?: Record<string, string>
  short_translations?: Record<string, string>
  hidden?: boolean
}

interface UISchemaOptionGroupWire {
  value: string
  label_key?: string
  translations?: Record<string, string>
  descriptions?: Record<string, string>
  variant_label_key?: string
}

interface UISchemaFieldWire {
  key: string
  input: string
  required: boolean
  label_key?: string
  hint_key?: string
  validation?: UISchemaValidationWire
  value?: unknown
  options?: UISchemaFieldOptionWire[]
  group_key?: string
  applies_when?: Record<string, string | boolean>
  option_groups?: UISchemaOptionGroupWire[]
}

interface UISchemaWire {
  name: string
  fields: UISchemaFieldWire[]
  empty: boolean
  format?: string
  format_by?: string
  formats?: Record<string, string>
  parties?: string[]
  parse?: string
  parse_values?: Record<string, string>
}

interface UISchemasResponse {
  schemas: Record<string, UISchemaWire>
}

function schemaFromWire(w: UISchemaWire): UISchema {
  return {
    name: w.name,
    empty: w.empty,
    format: w.format,
    formatBy: w.format_by || undefined,
    formats: w.formats ?? undefined,
    parties: w.parties ?? undefined,
    parse: w.parse || undefined,
    parseValues: w.parse_values ?? undefined,
    fields: (w.fields ?? []).map((f) => ({
      key: f.key,
      input: f.input,
      required: f.required,
      labelKey: f.label_key,
      hintKey: f.hint_key,
      validation: f.validation
        ? {
            pattern: f.validation.pattern,
            min: f.validation.min,
            max: f.validation.max,
            minLength: f.validation.min_length,
            maxLength: f.validation.max_length,
            enum: f.validation.enum,
          }
        : undefined,
      value: f.value,
      options: f.options?.map((o) => ({
        value: o.value,
        labelKey: o.label_key,
        translations: o.translations,
        descriptions: o.descriptions,
        aliases: o.aliases ?? undefined,
        group: o.group || undefined,
        variantTranslations: o.variant_translations,
        shortTranslations: o.short_translations,
        hidden: o.hidden,
      })),
      groupKey: f.group_key,
      appliesWhen: f.applies_when,
      optionGroups: f.option_groups?.map((g) => ({
        value: g.value,
        labelKey: g.label_key,
        translations: g.translations,
        descriptions: g.descriptions,
        variantLabelKey: g.variant_label_key,
      })),
    })),
  }
}

class CustomizationsApiService {
  /**
   * Returns the merged Financial-group view for the calling tenant:
   * fee catalog + payment profile + first-payment composition, each
   * with per-entry / per-field origin so the UI can render
   * Inherit/Override/Reset affordances correctly.
   */
  async getFinancialEffective(): Promise<FinancialEffective> {
    try {
      const resp = await apiClient.get<ApiResponse<FinancialEffectiveResponse>>(
        '/settings/financial/effective',
      )
      const data = handleApiResponse(resp)
      return {
        feeCatalog: (data?.fee_catalog ?? []).map(feeFromWire),
        paymentProfile: sectionFromWire(data?.payment_profile),
        firstPayment: sectionFromWire(data?.first_payment),
      }
    } catch (err) {
      throw extractError(err, 'CUSTOMIZATIONS_FINANCIAL_LOAD_FAILED')
    }
  }

  // ─── Cadence + first-payment field actions ────────────────────────────────

  /**
   * Override a single payment-profile or first-payment field. Sends a
   * sparse PATCH so other fields stay untouched. The value type depends
   * on the field — strings for basis/frequency/due_day_overflow,
   * numbers for due_day/grace_days/deposit_months/prepaid_rent_months,
   * string[] for first_payment.fee_codes.
   */
  async overridePaymentProfileField(
    field: PaymentProfileFieldKey,
    value: string | number | string[],
    reason: string,
  ): Promise<void> {
    const payload = buildPaymentProfilePatch(field, value)
    try {
      await apiClient.patch('/settings/lease-defaults', { ...payload, reason })
    } catch (err) {
      throw extractError(err, 'CUSTOMIZATIONS_OVERRIDE_FAILED')
    }
  }

  /**
   * Reset a field's L2 override so the resolver falls back to the
   * country pack (L1) / platform default (L0). Sends the clear path
   * to the PATCH endpoint.
   */
  async resetPaymentProfileField(field: PaymentProfileFieldKey, reason: string): Promise<void> {
    try {
      await apiClient.patch('/settings/lease-defaults', {
        clear: [`payment_profile.${field}`],
        reason,
      })
    } catch (err) {
      throw extractError(err, 'CUSTOMIZATIONS_RESET_FAILED')
    }
  }

  // ─── Fee catalog actions ──────────────────────────────────────────────────
  //
  // The backend's only fee-catalog endpoint is PUT (whole-array replace).
  // Each action computes the new array and replaces atomically. The
  // caller must pass the current catalog (typically `data.feeCatalog`
  // from getFinancialEffective) so the service can derive the new one.

  /**
   * Append a new custom fee, or replace an existing entry when the fee
   * carries a `code`. Three call sites:
   *
   *  - Add: fee has only `label` → appended. Backend assigns a code.
   *  - Edit: fee has `code` matching an existing entry → replaced.
   *  - Override-inherited: fee has `code` matching an inherited entry
   *    (not present in `currentCatalog`) → appended, taking precedence
   *    over the L1 pack entry on the next resolve.
   */
  async upsertFee(currentCatalog: FeeInput[], fee: FeeInput, reason: string): Promise<void> {
    const next: FeeInput[] = []
    let replaced = false
    if (fee.code && fee.code.length > 0) {
      for (const existing of currentCatalog) {
        if (existing.code === fee.code) {
          next.push(fee)
          replaced = true
        } else {
          next.push(existing)
        }
      }
      if (!replaced) next.push(fee)
    } else {
      // Label-only entry — append. Backend generates the code.
      next.push(...currentCatalog, fee)
    }
    await this.replaceFeeCatalog(next, reason)
  }

  /**
   * Remove a custom fee by code. If a country pack carries the same
   * code at L1, the resolver falls back to it on the next request
   * (the row flips back to "inherited"); otherwise the row disappears
   * entirely.
   */
  async removeFee(currentCatalog: FeeInput[], code: string, reason: string): Promise<void> {
    const next = currentCatalog.filter((f) => f.code !== code)
    await this.replaceFeeCatalog(next, reason)
  }

  /**
   * Replace the entire fee catalog. Used internally by upsert/remove;
   * exposed in case a caller needs bulk operations.
   */
  async replaceFeeCatalog(fees: FeeInput[], reason: string): Promise<void> {
    try {
      await apiClient.put('/settings/fee-catalog', {
        fees: fees.map(feeInputToWire),
        reason,
      })
    } catch (err) {
      throw extractError(err, 'CUSTOMIZATIONS_FEE_CATALOG_REPLACE_FAILED')
    }
  }

  // ─── UI schemas (Phase M1) ────────────────────────────────────────────────
  //
  // Reads the country-adaptive form schemas the tenant's country pack
  // declares. See docs/proposals/customizations/02-country-adaptive-forms.md
  // for the design + per-country worked mappings.
  //
  // Both methods return an empty schema (not null) when the pack does
  // not declare the requested schema — consumers fall back to their own
  // defaults on emptiness rather than treating it as an error.

  /**
   * Returns every schema the tenant's country pack declares. Used by
   * the demo /settings/customizations/schemas landing page.
   */
  async getUISchemas(): Promise<Record<string, UISchema>> {
    try {
      const resp = await apiClient.get<ApiResponse<UISchemasResponse>>(
        '/settings/ui-schemas',
      )
      const data = handleApiResponse(resp)
      const out: Record<string, UISchema> = {}
      for (const [name, wire] of Object.entries(data?.schemas ?? {})) {
        out[name] = schemaFromWire(wire)
      }
      return out
    } catch (err) {
      throw extractError(err, 'CUSTOMIZATIONS_UI_SCHEMAS_LOAD_FAILED')
    }
  }

  /**
   * Returns a single schema by name. When the pack doesn't declare it,
   * returns a UISchema with an empty `fields` array + `empty: true` —
   * the consumer decides whether to render its own defaults or nothing.
   */
  async getUISchema(name: string): Promise<UISchema> {
    try {
      const resp = await apiClient.get<ApiResponse<UISchemaWire>>(
        `/settings/ui-schemas/${encodeURIComponent(name)}`,
      )
      const data = handleApiResponse(resp)
      return schemaFromWire(data as UISchemaWire)
    } catch (err) {
      throw extractError(err, 'CUSTOMIZATIONS_UI_SCHEMA_LOAD_FAILED')
    }
  }

  /**
   * Item 4a — country picker.
   *
   * Returns the tenant's default E.164 dial code (e.g. "+225" for a CI
   * tenant) resolved from the country pack, or "" when no pack
   * contributes. Empty is a valid response, NOT an error — the
   * PhoneInput's country picker interprets it as "no default; start at
   * 'International' and require full E.164 from the user".
   */
  /**
   * The agency's phone defaults: dial code, its country (ISO 3166) and the
   * countries listed first in phone pickers (the agency's own leads).
   */
  async getPhoneDefaults(): Promise<PhoneDefaults> {
    try {
      const resp = await apiClient.get<ApiResponse<PhoneDefaults>>('/settings/dial-code')
      return normalizePhoneDefaults(handleApiResponse(resp))
    } catch (err) {
      throw extractError(err, 'CUSTOMIZATIONS_DIAL_CODE_LOAD_FAILED')
    }
  }

  /** The platform's phone defaults, for screens shown before sign-in. */
  async getPublicPhoneDefaults(): Promise<PhoneDefaults> {
    const resp = await apiClient.get<ApiResponse<PhoneDefaults>>('/phone-defaults', {
      skipAuth: true,
      skipAuthRedirect: true,
    } as Record<string, unknown>)
    return normalizePhoneDefaults(handleApiResponse(resp))
  }

  async getDefaultDialCode(): Promise<string> {
    try {
      const resp = await apiClient.get<ApiResponse<{ dial_code: string }>>(
        '/settings/dial-code',
      )
      const data = handleApiResponse(resp)
      return data?.dial_code ?? ''
    } catch (err) {
      throw extractError(err, 'CUSTOMIZATIONS_DIAL_CODE_LOAD_FAILED')
    }
  }
}

// ─── Sparse-patch builder ────────────────────────────────────────────────────
//
// Translates (field, value) into the nested {payment_profile: {...}} shape
// the backend handler expects. Only the supplied field appears in the
// payload so unrelated fields stay untouched.

function buildPaymentProfilePatch(
  field: PaymentProfileFieldKey,
  value: string | number | string[],
): Record<string, unknown> {
  if (field.startsWith('first_payment.')) {
    const inner = field.substring('first_payment.'.length)
    return {
      payment_profile: {
        first_payment: { [inner]: value },
      },
    }
  }
  return {
    payment_profile: { [field]: value },
  }
}

export const customizationsApi = new CustomizationsApiService()

/** Where phone fields start from (see GET /settings/dial-code and /phone-defaults). */
export interface PhoneDefaults {
  dial_code: string
  country?: string
  preferred_countries: string[]
}

function normalizePhoneDefaults(data: Partial<PhoneDefaults> | null | undefined): PhoneDefaults {
  return {
    dial_code: data?.dial_code ?? '',
    country: data?.country || undefined,
    preferred_countries: data?.preferred_countries ?? [],
  }
}
