import {
  BANK_ACCOUNT_TYPES,
  EMPTY_OWNER,
  type AdvanceFormValues,
  type BankAccountFormInput,
  type BankAccountFormValues,
  type RecoveryPlanFormValues,
  type ExpenseFormValues,
  type OwnerFormInput,
  type OwnerFormValues,
} from './schemas'
import {
  isPersonOwner,
  OWNER_STATUSES,
  OWNER_TYPES,
  type ApiOwner,
  type CreateOwnerAdvancePayload,
  type CreateOwnerBankAccountPayload,
  type CreateRecoveryPlanPayload,
  type CreateOwnerExpensePayload,
  type CreateOwnerPayload,
  type OwnerAddress,
  type OwnerBankAccountMasked,
  type OwnerStatus,
  type OwnerType,
  type UpdateOwnerBankAccountPayload,
  type UpdateOwnerPayload,
} from './types'

const filled = (value: string) => value || undefined

function addressOf(values: OwnerFormValues): OwnerAddress | undefined {
  const { street, city, postal_code, country } = values
  return street || city || postal_code || country
    ? { street, city, postal_code, country }
    : undefined
}

/** Only the names that apply to the owner type. */
function namesOf(values: OwnerFormValues) {
  return isPersonOwner(values.owner_type)
    ? { first_name: values.first_name, last_name: values.last_name }
    : { company_name: values.company_name, manager_name: values.manager_name }
}

/**
 * The POST /owners body for the form's values: only the names that apply to
 * the owner type, the address only when part of it is filled, empty optional
 * fields left out. New owners start active (their verification is separate).
 */
export function toCreateOwnerPayload(values: OwnerFormValues): CreateOwnerPayload {
  const address = addressOf(values)
  return {
    owner_type: values.owner_type,
    status: 'active',
    email: values.email,
    ...namesOf(values),
    ...(isPersonOwner(values.owner_type) ? {} : { manager_name: filled(values.manager_name) }),
    phone: filled(values.phone),
    secondary_phone: filled(values.secondary_phone),
    ...(address ? { address } : {}),
    national_id: filled(values.national_id),
    passport_number: filled(values.passport_number),
    tax_id: filled(values.tax_id),
    send_invitation: values.send_invitation,
  }
}

/** The edit form's starting values for an owner from GET /owners/{id}. */
export function ownerToFormValues(owner: ApiOwner): OwnerFormInput {
  const isOneOf = <T extends string>(list: readonly T[], value: string): value is T =>
    (list as readonly string[]).includes(value)
  return {
    ...EMPTY_OWNER,
    owner_type: isOneOf<OwnerType>(OWNER_TYPES, owner.owner_type) ? owner.owner_type : 'individual',
    status: isOneOf<OwnerStatus>(OWNER_STATUSES, owner.status) ? owner.status : 'active',
    first_name: owner.first_name ?? '',
    last_name: owner.last_name ?? '',
    company_name: owner.company_name ?? '',
    manager_name: owner.manager_name ?? '',
    email: owner.email ?? '',
    phone: owner.phone ?? '',
    secondary_phone: owner.secondary_phone ?? '',
    street: owner.address?.street ?? '',
    city: owner.address?.city ?? '',
    postal_code: owner.address?.postal_code ?? '',
    country: owner.address?.country ?? '',
  }
}

/**
 * The PUT /owners/{id} body: the names for the owner's type, the contact
 * details (an emptied phone is cleared), the address when it has one or had
 * one, and the status only when it changed to one the backend applies.
 */
export function toUpdateOwnerPayload(values: OwnerFormValues, owner: ApiOwner): UpdateOwnerPayload {
  const address = addressOf(values)
  const statusChanged =
    values.status !== owner.status && (values.status === 'active' || values.status === 'inactive')
  return {
    ...namesOf(values),
    email: values.email,
    phone: values.phone,
    secondary_phone: values.secondary_phone,
    ...(address || owner.address
      ? {
          address: address ?? { street: '', city: '', postal_code: '', country: '' },
        }
      : {}),
    ...(statusChanged ? { status: values.status as 'active' | 'inactive' } : {}),
  }
}

/**
 * Business-rule codes the backend sends with a 400 (matched upper-cased: the
 * owner module sends them in capitals, shared validators in lower case).
 * `field` is set when the rule belongs to one input.
 */
const OWNER_RULE_CODES: Record<string, { field?: string; key: string }> = {
  NAME_REQUIRED: { key: 'owners.form.errors.nameRequired' },
  MANAGER_NAME_REQUIRED: { field: 'manager_name', key: 'owners.validation.representativeRequired' },
  EMAIL_REQUIRED: { field: 'email', key: 'owners.validation.emailRequired' },
  INVALID_EMAIL: { field: 'email', key: 'owners.validation.emailInvalid' },
  INVALID_PHONE: { field: 'phone', key: 'owners.validation.phoneInvalid' },
  INVALID_OWNER_TYPE: { key: 'owners.form.errors.invalidType' },
  // A category the agency's country does not offer.
  INVALID_PARTY_CATEGORY: { field: 'owner_type', key: 'owners.form.errors.invalidType' },
  // The tax number does not match the country's format (Côte d'Ivoire: the NCC).
  INVALID_TAX_NUMBER: { field: 'tax_id', key: 'owners.validation.taxIdInvalid' },
  'OWNER.VALIDATION_FAILED': { key: 'owners.form.errors.missingDetails' },
}

/**
 * Where a failed POST or PUT /owners belongs. A known 400 code goes to its
 * field; older business-rule failures came as a 500 whose `details` is the
 * domain error text, matched below as a fallback. Anything else is a message
 * for the whole form. The backend's own text is never shown.
 */
export function ownerErrorTarget(
  status: number,
  code: string,
  details: unknown,
): { field: string; key: string } | { key: string } {
  if (code === 'entitlement.quota_exceeded') return { key: 'owners.form.errors.quota' }
  if (status === 403) return { key: 'owners.form.errors.forbidden' }
  if (code === 'network_error') return { key: 'owners.form.errors.network' }

  const rule = status === 400 ? OWNER_RULE_CODES[code.toUpperCase()] : undefined
  if (rule) return rule.field ? { field: rule.field, key: rule.key } : { key: rule.key }

  const text = typeof details === 'string' ? details.toLowerCase() : ''
  // The server cannot encrypt identity documents (its encryption key is missing).
  if (text.includes('failed to encrypt') || text.includes('encryption key')) {
    return { key: 'owners.form.errors.encryption' }
  }
  if (status === 404 || text.includes('owner not found')) {
    return { key: 'owners.form.errors.notFound' }
  }
  const FIELD_ERRORS: [match: string, field: string, key: string][] = [
    ['already exists', 'email', 'owners.form.errors.duplicate'],
    ['first name is required', 'first_name', 'owners.validation.firstNameRequired'],
    ['last name is required', 'last_name', 'owners.validation.lastNameRequired'],
    ['company name is required', 'company_name', 'owners.validation.entityNameRequired'],
    ['manager name', 'manager_name', 'owners.validation.representativeRequired'],
    ['email is required', 'email', 'owners.validation.emailRequired'],
  ]
  for (const [match, field, key] of FIELD_ERRORS) {
    if (text.includes(match)) return { field, key }
  }
  return { key: 'owners.form.errors.generic' }
}

/** The POST /owners/{id}/bank-accounts body: empty optional fields left out, currency upper-case. */
export function toCreateBankAccountPayload(
  values: BankAccountFormValues,
): CreateOwnerBankAccountPayload {
  return {
    account_holder_name: values.account_holder_name,
    bank_name: values.bank_name,
    account_number: values.account_number,
    account_type: values.account_type,
    iban: filled(values.iban),
    swift: filled(values.swift.toUpperCase()),
    currency: filled(values.currency.toUpperCase()),
    is_primary: values.is_primary,
  }
}

/**
 * The PATCH body of an edited account: only what changed. The numbers are
 * never shown in clear in the form, so a blank number keeps the stored one.
 * `is_primary` is only ever sent as true: the backend cannot unset it (making
 * another account primary does). The account type cannot change (the backend
 * ignores it), so it is never sent.
 */
export function toUpdateBankAccountPayload(
  values: BankAccountFormValues,
  current: OwnerBankAccountMasked,
): UpdateOwnerBankAccountPayload {
  const patch: UpdateOwnerBankAccountPayload = {}
  if (values.account_holder_name !== current.account_name) {
    patch.account_holder_name = values.account_holder_name
  }
  if (values.bank_name !== (current.bank_name ?? '')) patch.bank_name = values.bank_name
  if (values.account_number) patch.account_number = values.account_number
  if (values.iban) patch.iban = values.iban
  if (values.swift) patch.swift = values.swift.toUpperCase()
  const currency = values.currency.toUpperCase()
  if (currency && currency !== current.currency) patch.currency = currency
  if (values.is_primary && !current.is_primary) patch.is_primary = true
  return patch
}

/** The edit form's starting values: what the masked account can show, numbers left blank. */
export function bankAccountFormValues(account: OwnerBankAccountMasked): BankAccountFormInput {
  const type = (BANK_ACCOUNT_TYPES as readonly string[]).includes(account.account_type)
    ? (account.account_type as (typeof BANK_ACCOUNT_TYPES)[number])
    : 'other'
  return {
    account_holder_name: account.account_name ?? '',
    bank_name: account.bank_name ?? '',
    account_number: '',
    account_type: type,
    iban: '',
    swift: '',
    currency: account.currency ?? '',
    is_primary: account.is_primary,
  }
}

export function toCreateExpensePayload(values: ExpenseFormValues): CreateOwnerExpensePayload {
  return {
    category: values.category,
    description: values.description,
    amount: Number(values.amount.replace(',', '.')),
    currency: values.currency.toUpperCase(),
    incurredDate: values.incurred_date,
    reference: filled(values.reference),
  }
}

const major = (value: string) => Number(value.replace(',', '.'))

/** The advance form's values → what createOwnerAdvance sends (only the terms of the chosen mode). */
export function toCreateAdvancePayload(values: AdvanceFormValues): CreateOwnerAdvancePayload {
  return {
    amount: major(values.amount),
    currency: values.currency.toUpperCase(),
    fee: values.fee ? major(values.fee) : undefined,
    recoupmentMode: values.recoupment_mode,
    recoupmentRate:
      values.recoupment_mode === 'percentage' ? Number(values.recoupment_rate) : undefined,
    recoupmentFixed:
      values.recoupment_mode === 'fixed_amount' ? major(values.recoupment_fixed) : undefined,
    reason: values.reason,
    notes: filled(values.notes),
    fundingSource: values.funding_source,
    recoveryStart: values.recovery === 'month' ? filled(values.recovery_start) : undefined,
    agreementNote: filled(values.agreement_note),
  }
}

/** The recovery plan form's values → what createRecoveryPlan sends (amounts still in major units). */
export function toCreateRecoveryPlanPayload(
  values: RecoveryPlanFormValues,
  currency: string,
): CreateRecoveryPlanPayload {
  return {
    agreementRef: filled(values.agreement_ref),
    notes: filled(values.notes),
    currency,
    instalments: values.instalments.map((row) => ({
      dueOn: row.due_on,
      amount: major(row.amount),
    })),
  }
}
