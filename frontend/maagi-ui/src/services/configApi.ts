// configApi — the unified, registry-driven configuration API
// (config-endpoints consolidation). One surface, two auth tiers:
//   - Self:  /config/*        (tenant from JWT)
//   - Admin: /admin/config/*  (SystemAdminOnly, cross-tenant via tenantId)
//
// Backs the schema-driven Settings forms (GET /config/schema) and the
// effective/inherited view (GET /config/effective), the generic validated +
// versioned write (PATCH /config, single or batch), and the settings version
// history + rollback.
import { apiClient, handleApiResponse } from './apiClient'
import type { ApiResponse } from '@/types/api'

// ─── Public TS shapes (camelCase) ────────────────────────────────────────────

export type KnobType = 'bool' | 'int' | 'float' | 'string' | 'enum' | 'json'
export type ConfigRole = 'agency_admin' | 'platform_admin'
export type ConfigLevel = 'platform' | 'country' | 'tenant'
export type ConfigOrigin = 'inherited' | 'custom'
export type ChangeKind = 'set' | 'rollback' | 'backfill'

export interface ConfigKnobDef {
  key: string
  type: KnobType
  group: string
  description?: string
  impact?: string
  default?: unknown
  enum?: string[]
  min?: number
  max?: number
  secret?: boolean
  minRole: ConfigRole
}

export interface EffectiveKnob {
  key: string
  type: KnobType
  group: string
  value: unknown
  level: ConfigLevel
  origin: ConfigOrigin
  impact?: string
  secret?: boolean
}

export interface EffectiveConfig {
  tenantId: string
  country?: string
  count: number
  knobs: EffectiveKnob[]
}

export interface SettingsVersion {
  id: string
  tenantId: string
  version: number
  settings?: Record<string, unknown>
  changedBy?: string | null
  reason?: string
  changeKind: ChangeKind
  rolledBackFrom?: number | null
  createdAt: string
}

/** One knob change for a batch write. */
export interface ConfigWriteItem {
  key: string
  value: unknown
}

// ─── Platform-admin control plane (Platform defaults + Country profiles) ───────
// NB: the platform/country layers are the internal L0/L1 of the config ladder —
// never surface those codes in the UI (use "Platform defaults" / "Country profiles").

/** A platform-defaults knob: the effective value + whether it's the Go floor or an admin override. */
export interface PlatformKnob {
  key: string
  type: KnobType
  group: string
  value: unknown
  /** 'inherited' = the Go/registry floor; 'override' = an explicit platform override row. */
  origin: 'inherited' | 'override'
  impact?: string
  secret?: boolean
}

export interface PlatformConfig {
  knobs: PlatformKnob[]
  baselineVersion?: number
  baselineFingerprint?: string
  baselineMatchesRecorded?: boolean
}

/** A country pack summary (the country list). */
export interface CountryPackSummary {
  profileId: string
  name: string
  region: string
  countries: string[]
  isActive: boolean
  /** Which config sections the pack's defaults define (for a quick at-a-glance badge). */
  sets: string[]
}

/** A country's OWN profile row, raw — the editable surface the country editor binds to. */
export interface RawCountryProfile {
  countryCode: string
  region: string
  currency?: string
  legalSystem?: string
  language?: string
  version: number
  /** The raw config sub-trees: defaults / workflows / ui_schemas / tax. */
  config: Record<string, unknown>
}

export type CountrySection = 'defaults' | 'workflows' | 'ui_schemas' | 'tax'

/** One country-profile version-history row (whole-row snapshot). */
export interface CountryConfigVersion {
  version: number
  config?: Record<string, unknown>
  currency?: string
  legalSystem?: string
  language?: string
  countries?: string[]
  changedBy?: string | null
  reason?: string
  changeKind: ChangeKind
  rolledBackFrom?: number | null
  createdAt: string
}

/** One resolved payment-profile rule + the layer that won it (first-invoice simulator). */
export interface PreviewProfileField {
  name: string
  value: unknown
  level: string
}

/** A fee's rule + whether/why it applied + its computed amount (first-invoice simulator). */
export interface PreviewFeeRule {
  code: string
  kind: string
  amount: string
  base?: string
  level: string
  inFeeCodes: boolean
  /** applies_when matches THIS context (lease type/rent/track), regardless of selection. */
  appliesHere: boolean
  /** amount is negotiated per lease (not auto-composed), e.g. key money. */
  operatorInput: boolean
  /** default_quantity (fixed_per_unit, e.g. 15 stamp pages). */
  quantity?: number
  applied: boolean
  reason?: string
  computedMinor?: number
}

/** One composed invoice line (first-invoice simulator). */
export interface PreviewLine {
  code: string
  description: string
  kind: string
  quantity: number
  unitPriceMinor: number
  totalMinor: number
  /** Catalog labels by locale (absent for deposit, advance rent and custom lines). */
  translations?: Record<string, string>
}

/** A one-time custom fee or discount line added to a first-invoice preview. */
export interface FirstInvoiceCustomLine {
  label: string
  amount: number
  discount: boolean
}

/** The first-invoice simulator payload (rules + computed composition). */
export interface FirstInvoicePreview {
  billingRole: string
  scope: string
  leaseType: string
  rulesOnly: boolean
  monthlyRentMinor: number
  currency: string
  depositMonths: number
  prepaidMonths: number
  profileRules: PreviewProfileField[]
  feeRules: PreviewFeeRule[]
  lines: PreviewLine[]
  totalMinor: number
}

export class ConfigApiError extends Error {
  readonly code: string
  readonly status: number
  constructor(code: string, message: string, status: number) {
    super(message)
    this.code = code
    this.status = status
  }
}

// ─── Wire types (snake_case) ─────────────────────────────────────────────────

interface ConfigKnobDefWire {
  key: string
  type: KnobType
  group: string
  description?: string
  impact?: string
  default?: unknown
  enum?: string[]
  min?: number
  max?: number
  secret?: boolean
  min_role: ConfigRole
}

interface EffectiveKnobWire {
  key: string
  type: KnobType
  group: string
  value: unknown
  level: ConfigLevel
  origin: ConfigOrigin
  impact?: string
  secret?: boolean
}

interface EffectiveConfigWire {
  tenant_id: string
  country?: string
  count: number
  knobs?: EffectiveKnobWire[]
}

interface SettingsVersionWire {
  id: string
  tenant_id: string
  version: number
  settings?: Record<string, unknown>
  changed_by?: string | null
  reason?: string
  change_kind: ChangeKind
  rolled_back_from?: number | null
  created_at: string
}

// ─── Mapping ─────────────────────────────────────────────────────────────────

function knobDefFromWire(w: ConfigKnobDefWire): ConfigKnobDef {
  return {
    key: w.key,
    type: w.type,
    group: w.group,
    description: w.description,
    impact: w.impact,
    default: w.default,
    enum: w.enum,
    min: w.min,
    max: w.max,
    secret: w.secret,
    minRole: w.min_role,
  }
}

function effectiveKnobFromWire(w: EffectiveKnobWire): EffectiveKnob {
  return {
    key: w.key,
    type: w.type,
    group: w.group,
    value: w.value,
    level: w.level,
    origin: w.origin,
    impact: w.impact,
    secret: w.secret,
  }
}

function versionFromWire(w: SettingsVersionWire): SettingsVersion {
  return {
    id: w.id,
    tenantId: w.tenant_id,
    version: w.version,
    settings: w.settings,
    changedBy: w.changed_by ?? null,
    reason: w.reason,
    changeKind: w.change_kind,
    rolledBackFrom: w.rolled_back_from ?? null,
    createdAt: w.created_at,
  }
}

function extractError(err: unknown, fallbackCode: string): ConfigApiError {
  const e = err as {
    response?: { status?: number; data?: { code?: string; message?: string } }
    message?: string
  }
  const status = e?.response?.status ?? 0
  const body = e?.response?.data ?? {}
  return new ConfigApiError(
    body?.code ?? fallbackCode,
    body?.message ?? e?.message ?? 'Unknown error',
    status
  )
}

// ─── Service ─────────────────────────────────────────────────────────────────

class ConfigApiService {
  /** GET /config/schema — the typed knob registry (drives schema-generated forms). */
  async getSchema(): Promise<ConfigKnobDef[]> {
    try {
      const resp = await apiClient.get<ApiResponse<{ knobs?: ConfigKnobDefWire[] }>>('/settings/config/schema')
      const data = handleApiResponse(resp)
      return (data?.knobs ?? []).map(knobDefFromWire)
    } catch (err) {
      throw extractError(err, 'CONFIG_SCHEMA_FAILED')
    }
  }

  /** GET /config/effective — every knob resolved for the calling tenant. */
  async getEffective(): Promise<EffectiveConfig> {
    try {
      const resp = await apiClient.get<ApiResponse<EffectiveConfigWire>>('/settings/config/effective')
      return effectiveFromWire(handleApiResponse(resp))
    } catch (err) {
      throw extractError(err, 'CONFIG_EFFECTIVE_FAILED')
    }
  }

  /** GET /admin/config/effective?tenant_id= — cross-tenant (platform admin). */
  async getEffectiveForTenant(tenantId: string): Promise<EffectiveConfig> {
    try {
      const resp = await apiClient.get<ApiResponse<EffectiveConfigWire>>('/admin/config/effective', {
        params: { tenant_id: tenantId },
      })
      return effectiveFromWire(handleApiResponse(resp))
    } catch (err) {
      throw extractError(err, 'CONFIG_ADMIN_EFFECTIVE_FAILED')
    }
  }

  /** PATCH /config — set a single knob (validated + versioned). */
  async setKnob(key: string, value: unknown, reason: string): Promise<void> {
    try {
      await apiClient.patch('/settings/config', { key, value, reason })
    } catch (err) {
      throw extractError(err, 'CONFIG_WRITE_FAILED')
    }
  }

  /**
   * PATCH /config — set several knobs as ONE transaction + ONE version (atomic;
   * any invalid/duplicate key rejects the whole batch). Matches how a Settings
   * section saves all its fields at once.
   */
  async setKnobs(items: ConfigWriteItem[], reason: string): Promise<void> {
    try {
      await apiClient.patch('/settings/config', { items, reason })
    } catch (err) {
      throw extractError(err, 'CONFIG_WRITE_FAILED')
    }
  }

  /** GET /config/history — append-only settings version history, newest first. */
  async getHistory(): Promise<SettingsVersion[]> {
    try {
      const resp = await apiClient.get<ApiResponse<SettingsVersionWire[]>>('/settings/config/history')
      const data = handleApiResponse(resp)
      return (data ?? []).map(versionFromWire)
    } catch (err) {
      throw extractError(err, 'CONFIG_HISTORY_FAILED')
    }
  }

  /** POST /config/rollback — restore a prior version (appends a rollback version). */
  async rollback(toVersion: number, reason: string): Promise<void> {
    try {
      await apiClient.post('/settings/config/rollback', { to_version: toVersion, reason })
    } catch (err) {
      throw extractError(err, 'CONFIG_ROLLBACK_FAILED')
    }
  }

  // ── Platform defaults (admin) ──────────────────────────────────────────────

  /** GET /admin/config/platform — every registry knob at its effective value (floor or override). */
  async getPlatform(): Promise<PlatformConfig> {
    try {
      const resp = await apiClient.get<ApiResponse<PlatformConfigWire>>('/admin/config/platform')
      const w = handleApiResponse(resp)
      return {
        knobs: (w?.knobs ?? []).map(platformKnobFromWire),
        baselineVersion: w?.baseline_version,
        baselineFingerprint: w?.baseline_fingerprint,
        baselineMatchesRecorded: w?.baseline_matches_recorded,
      }
    } catch (err) {
      throw extractError(err, 'CONFIG_PLATFORM_FAILED')
    }
  }

  /** PATCH /admin/config/platform — set a platform override (value validated + versioned). */
  async setPlatformOverride(key: string, value: unknown, reason: string): Promise<void> {
    try {
      await apiClient.patch('/admin/config/platform', { key, value, reason })
    } catch (err) {
      throw extractError(err, 'CONFIG_PLATFORM_WRITE_FAILED')
    }
  }

  /** PATCH /admin/config/platform (value omitted) — clear an override → re-inherit the Go floor. */
  async clearPlatformOverride(key: string, reason: string): Promise<void> {
    try {
      await apiClient.patch('/admin/config/platform', { key, reason })
    } catch (err) {
      throw extractError(err, 'CONFIG_PLATFORM_CLEAR_FAILED')
    }
  }

  // ── Country profiles (admin) ───────────────────────────────────────────────

  /** GET /admin/config/countries — the country-pack list. */
  async listCountries(): Promise<CountryPackSummary[]> {
    try {
      const resp = await apiClient.get<ApiResponse<{ countries?: CountryPackSummaryWire[] }>>(
        '/admin/config/countries'
      )
      const data = handleApiResponse(resp)
      return (data?.countries ?? []).map(countryPackFromWire)
    } catch (err) {
      throw extractError(err, 'CONFIG_COUNTRIES_FAILED')
    }
  }

  /** GET /admin/config/countries/{code}/raw — the country's OWN raw config (the editor bind). */
  async getCountryRaw(code: string): Promise<RawCountryProfile> {
    try {
      const resp = await apiClient.get<ApiResponse<RawCountryProfileWire>>(
        `/admin/config/countries/${encodeURIComponent(code)}/raw`
      )
      return rawCountryFromWire(handleApiResponse(resp))
    } catch (err) {
      throw extractError(err, 'CONFIG_COUNTRY_RAW_FAILED')
    }
  }

  /** PATCH /admin/config/countries/{code} — replace one config section (whole-section JSON). */
  async setCountrySection(
    code: string,
    section: CountrySection,
    value: unknown,
    reason: string
  ): Promise<void> {
    try {
      await apiClient.patch(`/admin/config/countries/${encodeURIComponent(code)}`, {
        section,
        value,
        reason,
      })
    } catch (err) {
      throw extractError(err, 'CONFIG_COUNTRY_WRITE_FAILED')
    }
  }

  /** PATCH /admin/config/countries/{code} (value omitted) — clear a section → re-inherit region→platform. */
  async clearCountrySection(code: string, section: CountrySection, reason: string): Promise<void> {
    try {
      await apiClient.patch(`/admin/config/countries/${encodeURIComponent(code)}`, { section, reason })
    } catch (err) {
      throw extractError(err, 'CONFIG_COUNTRY_CLEAR_FAILED')
    }
  }

  /** GET /admin/config/countries/{code}/history — whole-row version history, newest first. */
  async getCountryHistory(code: string): Promise<CountryConfigVersion[]> {
    try {
      const resp = await apiClient.get<ApiResponse<{ versions?: CountryConfigVersionWire[] }>>(
        `/admin/config/countries/${encodeURIComponent(code)}/history`
      )
      const data = handleApiResponse(resp)
      return (data?.versions ?? []).map(countryVersionFromWire)
    } catch (err) {
      throw extractError(err, 'CONFIG_COUNTRY_HISTORY_FAILED')
    }
  }

  /** POST /admin/config/countries/{code}/rollback — restore a prior version. */
  async rollbackCountry(code: string, toVersion: number, reason: string): Promise<void> {
    try {
      await apiClient.post(`/admin/config/countries/${encodeURIComponent(code)}/rollback`, {
        to_version: toVersion,
        reason,
      })
    } catch (err) {
      throw extractError(err, 'CONFIG_COUNTRY_ROLLBACK_FAILED')
    }
  }

  /**
   * GET /settings/config/first-invoice — simulate THIS tenant's first invoice (resolved
   * L0→L1→L2→L3). Omit `rent` for the rules-only view. Used by the Billing → First-invoice editor.
   */
  async previewFirstInvoice(
    opts: {
      rent?: number
      currency?: string
      leaseType?: string
      compositionChoice?: string
      // UNSAVED-editor overrides for a live preview (sample mode only). When provided, the server
      // composes from these instead of the saved config, so the preview tracks the admin's edits.
      depositMonths?: number
      prepaidMonths?: number
      feeCodes?: string[]
      // Sim knobs: lease term (registration = % of rent × term), per-fee unit quantities (stamp pages),
      // and per-fee fixed amounts (monthly charges-locatives amount).
      termMonths?: number
      feeQuantities?: Record<string, number>
      feeAmounts?: Record<string, number>
      // One-time custom fees / discounts (sent as the JSON `custom_lines` param). Amounts are
      // positive minor units; `discount` marks a credit line.
      customLines?: FirstInvoiceCustomLine[]
      // Lease mode: preview a SAVED draft lease from its own terms (every other param is ignored).
      leaseId?: string
    } = {}
  ): Promise<FirstInvoicePreview> {
    try {
      const params = new URLSearchParams()
      if (opts.leaseId) {
        params.set('lease_id', opts.leaseId)
        const leaseResp = await apiClient.get<ApiResponse<FirstInvoicePreviewWire>>(
          `/settings/config/first-invoice?${params.toString()}`
        )
        return firstInvoicePreviewFromWire(handleApiResponse(leaseResp))
      }
      if (opts.rent != null && opts.rent > 0) params.set('rent', String(opts.rent))
      if (opts.currency) params.set('currency', opts.currency)
      if (opts.leaseType) params.set('lease_type', opts.leaseType)
      if (opts.compositionChoice) params.set('composition_choice', opts.compositionChoice)
      if (opts.customLines && opts.customLines.length > 0) {
        params.set('custom_lines', JSON.stringify(opts.customLines))
      }
      if (opts.depositMonths != null) params.set('deposit_months', String(opts.depositMonths))
      if (opts.prepaidMonths != null) params.set('prepaid_rent_months', String(opts.prepaidMonths))
      // fee_codes is sent whenever provided (an empty array = "no fees", distinct from omitting it).
      if (opts.feeCodes != null) params.set('fee_codes', opts.feeCodes.join(','))
      if (opts.termMonths != null && opts.termMonths > 0) params.set('term_months', String(opts.termMonths))
      const codeNumCsv = (m?: Record<string, number>) =>
        m ? Object.entries(m).filter(([, v]) => v != null).map(([k, v]) => `${k}:${v}`).join(',') : ''
      const q = codeNumCsv(opts.feeQuantities)
      if (q) params.set('fee_qty', q)
      const a = codeNumCsv(opts.feeAmounts)
      if (a) params.set('fee_amount', a)
      const qs = params.toString()
      const resp = await apiClient.get<ApiResponse<FirstInvoicePreviewWire>>(
        `/settings/config/first-invoice${qs ? `?${qs}` : ''}`
      )
      return firstInvoicePreviewFromWire(handleApiResponse(resp))
    } catch (err) {
      throw extractError(err, 'CONFIG_FIRST_INVOICE_FAILED')
    }
  }

  /**
   * GET /settings/config/renewal — simulate THIS tenant's lease RENEWAL composition (recollect deposit +
   * advance rent + renewal fees). Same payload shape as the first-invoice preview (billing_role=renewal).
   * The override params let the preview track unsaved edits before Save.
   */
  async previewRenewal(
    opts: {
      rent?: number
      currency?: string
      leaseType?: string
      compositionChoice?: string
      recollectDeposit?: boolean
      advanceMonths?: number
      feeCodes?: string[]
    } = {}
  ): Promise<FirstInvoicePreview> {
    try {
      const params = new URLSearchParams()
      if (opts.rent != null && opts.rent > 0) params.set('rent', String(opts.rent))
      if (opts.currency) params.set('currency', opts.currency)
      if (opts.leaseType) params.set('lease_type', opts.leaseType)
      if (opts.compositionChoice) params.set('composition_choice', opts.compositionChoice)
      if (opts.recollectDeposit != null) params.set('recollect_deposit', String(opts.recollectDeposit))
      if (opts.advanceMonths != null) params.set('advance_rent_months', String(opts.advanceMonths))
      if (opts.feeCodes != null) params.set('fee_codes', opts.feeCodes.join(','))
      const qs = params.toString()
      const resp = await apiClient.get<ApiResponse<FirstInvoicePreviewWire>>(
        `/settings/config/renewal${qs ? `?${qs}` : ''}`
      )
      return firstInvoicePreviewFromWire(handleApiResponse(resp))
    } catch (err) {
      throw extractError(err, 'CONFIG_RENEWAL_FAILED')
    }
  }

  /**
   * GET /admin/config/countries/{code}/first-invoice — simulate a first invoice from a country's
   * config (platform defaults + the country profile; no tenant). Omit `rent` for the rules-only view.
   */
  async previewCountryFirstInvoice(
    code: string,
    opts: { rent?: number; currency?: string; leaseType?: string; compositionChoice?: string } = {}
  ): Promise<FirstInvoicePreview> {
    try {
      const params = new URLSearchParams()
      if (opts.rent != null && opts.rent > 0) params.set('rent', String(opts.rent))
      if (opts.currency) params.set('currency', opts.currency)
      if (opts.leaseType) params.set('lease_type', opts.leaseType)
      if (opts.compositionChoice) params.set('composition_choice', opts.compositionChoice)
      const qs = params.toString()
      const resp = await apiClient.get<ApiResponse<FirstInvoicePreviewWire>>(
        `/admin/config/countries/${encodeURIComponent(code)}/first-invoice${qs ? `?${qs}` : ''}`
      )
      return firstInvoicePreviewFromWire(handleApiResponse(resp))
    } catch (err) {
      throw extractError(err, 'CONFIG_COUNTRY_FIRST_INVOICE_FAILED')
    }
  }
}

// ─── Admin wire types + mappers ────────────────────────────────────────────────

interface PlatformKnobWire {
  key: string
  type: KnobType
  group: string
  value: unknown
  origin: 'inherited' | 'override'
  impact?: string
  secret?: boolean
}
interface PlatformConfigWire {
  knobs?: PlatformKnobWire[]
  baseline_version?: number
  baseline_fingerprint?: string
  baseline_matches_recorded?: boolean
}
interface CountryPackSummaryWire {
  profile_id: string
  name: string
  region: string
  countries?: string[]
  is_active: boolean
  sets?: string[]
}
interface RawCountryProfileWire {
  country_code: string
  region: string
  currency?: string
  legal_system?: string
  language?: string
  version: number
  config?: Record<string, unknown>
}
interface CountryConfigVersionWire {
  version: number
  config?: Record<string, unknown>
  currency?: string
  legal_system?: string
  language?: string
  countries?: string[]
  changed_by?: string | null
  reason?: string
  change_kind: ChangeKind
  rolled_back_from?: number | null
  created_at: string
}

function platformKnobFromWire(w: PlatformKnobWire): PlatformKnob {
  return {
    key: w.key,
    type: w.type,
    group: w.group,
    value: w.value,
    origin: w.origin,
    impact: w.impact,
    secret: w.secret,
  }
}
function countryPackFromWire(w: CountryPackSummaryWire): CountryPackSummary {
  return {
    profileId: w.profile_id,
    name: w.name,
    region: w.region,
    countries: w.countries ?? [],
    isActive: w.is_active,
    sets: w.sets ?? [],
  }
}
function rawCountryFromWire(w: RawCountryProfileWire): RawCountryProfile {
  return {
    countryCode: w?.country_code ?? '',
    region: w?.region ?? '',
    currency: w?.currency,
    legalSystem: w?.legal_system,
    language: w?.language,
    version: w?.version ?? 0,
    config: w?.config ?? {},
  }
}
function countryVersionFromWire(w: CountryConfigVersionWire): CountryConfigVersion {
  return {
    version: w.version,
    config: w.config,
    currency: w.currency,
    legalSystem: w.legal_system,
    language: w.language,
    countries: w.countries,
    changedBy: w.changed_by ?? null,
    reason: w.reason,
    changeKind: w.change_kind,
    rolledBackFrom: w.rolled_back_from ?? null,
    createdAt: w.created_at,
  }
}

function effectiveFromWire(w: EffectiveConfigWire): EffectiveConfig {
  return {
    tenantId: w?.tenant_id ?? '',
    country: w?.country,
    count: w?.count ?? 0,
    knobs: (w?.knobs ?? []).map(effectiveKnobFromWire),
  }
}

// ─── First-invoice simulator wire types + mapper ───────────────────────────────

interface PreviewProfileFieldWire {
  name: string
  value: unknown
  level: string
}
interface PreviewFeeRuleWire {
  code: string
  kind: string
  amount: string
  base?: string
  level: string
  in_fee_codes?: boolean
  applies_here?: boolean
  operator_input?: boolean
  quantity?: number
  applied?: boolean
  reason?: string
  computed_minor?: number
}
interface PreviewLineWire {
  code: string
  description: string
  kind: string
  quantity?: number
  unit_price_minor?: number
  total_minor?: number
  translations?: Record<string, string>
}
interface FirstInvoicePreviewWire {
  billing_role?: string
  scope?: string
  lease_type?: string
  rules_only?: boolean
  monthly_rent_minor?: number
  currency?: string
  deposit_months?: number
  prepaid_months?: number
  profile_rules?: PreviewProfileFieldWire[]
  fee_rules?: PreviewFeeRuleWire[]
  lines?: PreviewLineWire[]
  total_minor?: number
}

function firstInvoicePreviewFromWire(w: FirstInvoicePreviewWire): FirstInvoicePreview {
  return {
    billingRole: w?.billing_role ?? '',
    scope: w?.scope ?? '',
    leaseType: w?.lease_type ?? '',
    rulesOnly: w?.rules_only ?? false,
    monthlyRentMinor: w?.monthly_rent_minor ?? 0,
    currency: w?.currency ?? '',
    depositMonths: w?.deposit_months ?? 0,
    prepaidMonths: w?.prepaid_months ?? 0,
    profileRules: (w?.profile_rules ?? []).map(p => ({ name: p.name, value: p.value, level: p.level })),
    feeRules: (w?.fee_rules ?? []).map(f => ({
      code: f.code,
      kind: f.kind,
      amount: f.amount,
      base: f.base,
      level: f.level,
      inFeeCodes: f.in_fee_codes ?? false,
      appliesHere: f.applies_here ?? false,
      operatorInput: f.operator_input ?? false,
      quantity: f.quantity,
      applied: f.applied ?? false,
      reason: f.reason,
      computedMinor: f.computed_minor,
    })),
    lines: (w?.lines ?? []).map(l => ({
      code: l.code,
      description: l.description,
      kind: l.kind,
      quantity: l.quantity ?? 0,
      unitPriceMinor: l.unit_price_minor ?? 0,
      totalMinor: l.total_minor ?? 0,
      translations: l.translations,
    })),
    totalMinor: w?.total_minor ?? 0,
  }
}

export const configApi = new ConfigApiService()
