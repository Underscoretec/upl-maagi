/**
 * Build the data payload that matches the proforma template's Handlebars
 * shape ({{data.correspondent.*}}, {{data.prospect.*}}, {{data.property.*}},
 * {{data.lease.*}}, {{data.lineItems}}, {{data.totalAmount}}, etc.).
 *
 * The backend's ProformaAssembler emits a different (flat) shape that doesn't
 * line up with the template, so we assemble the data here and let the frontend
 * payload take precedence on the merge step. Used by both the manual generate
 * page and the post-transition auto-fill on prospect detail.
 */
import { prospectApi } from '@/services/prospectApi'
import { propertyApi } from '@/services/propertyApi'
import { getCurrentTenant } from '@/services/tenantApi'

export interface ProformaTemplateData {
  invoiceNumber: string
  invoiceDate: string
  reason: string
  correspondent: { name: string; phone: string }
  agency: { name: string; city: string; legalInfo: string; tagline: string; website: string }
  prospect: { name: string; phone: string; email: string; civility: string }
  property: { location: string; type: string; rooms: string }
  lease: {
    type: string
    duration: string
    startDate: string
    rentAmount: number
    chargesAmount: number
    paymentFrequency: string
  }
  lineItems: { designation: string; quantity: number; unitPrice: number; amount: number }[]
  totalAmount: number
  totalAmountInWords: string
  currency: string
  notes: string
  signatory: { name: string; title: string; stampUrl: string }
}

/** Translator function shape — matches i18next-vue's t(). */
export type Translator = (key: string, options?: { defaultValue?: string } | string) => string

interface CurrentUserHint {
  firstName?: string
  lastName?: string
  primaryRole?: { name?: string }
}

export async function buildProformaData(
  prospectId: string,
  t: Translator,
  currentUser?: CurrentUserHint | null,
): Promise<ProformaTemplateData> {
  const prospect = await prospectApi.getProspectById(prospectId)
  const propertyId = prospect.interested_properties?.[0]
  const tenant = await getCurrentTenant().catch(() => null)
  const property = propertyId
    ? await propertyApi.getPropertyById(propertyId).catch(() => null)
    : null

  const signatoryName = currentUser
    ? `${currentUser.firstName || ''} ${currentUser.lastName || ''}`.trim()
    : ''
  const signatoryTitle = currentUser?.primaryRole?.name || ''

  // Rent estimate: prefer the budget midpoint, fall back to min or max.
  const minAmt = prospect.budget_range?.min?.amount ?? 0
  const maxAmt = prospect.budget_range?.max?.amount ?? 0
  const rentAmount = minAmt && maxAmt ? Math.round((minAmt + maxAmt) / 2) : (minAmt || maxAmt || 0)
  const currency = prospect.budget_range?.currency
    || (tenant as { localization?: { currency?: string }; settings?: { currency?: string } } | null)?.localization?.currency
    || (tenant as { settings?: { currency?: string } } | null)?.settings?.currency
    || 'XOF'

  // Charges = 10% of rent as a sensible default; agency can override later.
  const chargesAmount = Math.round(rentAmount * 0.1)
  const totalAmount = rentAmount + chargesAmount

  const propertyAddress = property?.address
  const locationParts = [propertyAddress?.street, propertyAddress?.city, propertyAddress?.country].filter(Boolean)

  const prospectName = `${prospect.first_name || ''} ${prospect.last_name || ''}`.trim() || prospect.email || ''

  const today = new Date()
  const invoiceDate = today.toLocaleDateString('fr-FR', { day: '2-digit', month: 'long', year: 'numeric' })
  const startDate = prospect.desired_move_date
    ? new Date(prospect.desired_move_date).toLocaleDateString('fr-FR', { day: '2-digit', month: 'long', year: 'numeric' })
    : ''

  const tenantCompany = (tenant as { company_info?: { legal_name?: string; address?: { city?: string }; phone?: string; website?: string; tax_id?: string; registration_num?: string } } | null)?.company_info
  const agencyName = tenantCompany?.legal_name || (tenant as { name?: string } | null)?.name || ''
  const agencyCity = tenantCompany?.address?.city || ''
  const agencyPhone = tenantCompany?.phone || ''
  const agencyWebsite = tenantCompany?.website || ''
  const legalInfo = tenantCompany
    ? [tenantCompany.tax_id, tenantCompany.registration_num].filter(Boolean).join(' · ')
    : ''

  return {
    invoiceNumber: '',
    invoiceDate,
    reason: t('documents.generateProforma.reason', { defaultValue: 'Proposition de location' }),
    correspondent: {
      name: signatoryName || agencyName,
      phone: agencyPhone,
    },
    agency: {
      name: agencyName,
      city: agencyCity,
      legalInfo,
      tagline: '',
      website: agencyWebsite,
    },
    prospect: {
      name: prospectName,
      phone: prospect.phone_number || prospect.phone || '',
      email: prospect.email || '',
      civility: '',
    },
    property: {
      location: locationParts.join(', '),
      type: property?.property_type || '',
      rooms: property?.characteristics?.bedrooms ? `${property.characteristics.bedrooms}` : '',
    },
    lease: {
      type: t('documents.generateProforma.leaseType', { defaultValue: 'Bail d\'habitation' }),
      duration: t('documents.generateProforma.leaseDuration', { defaultValue: '12 mois' }),
      startDate,
      rentAmount,
      chargesAmount,
      paymentFrequency: t('documents.generateProforma.paymentFrequencyMonthly', { defaultValue: 'Mensuel' }),
    },
    lineItems: rentAmount > 0
      ? [
          {
            designation: t('documents.generateProforma.itemRent', { defaultValue: 'Loyer mensuel' }),
            quantity: 1,
            unitPrice: rentAmount,
            amount: rentAmount,
          },
          {
            designation: t('documents.generateProforma.itemCharges', { defaultValue: 'Charges locatives' }),
            quantity: 1,
            unitPrice: chargesAmount,
            amount: chargesAmount,
          },
        ]
      : [],
    totalAmount,
    totalAmountInWords: '',
    currency,
    notes: prospect.notes || '',
    signatory: {
      name: signatoryName,
      title: signatoryTitle,
      stampUrl: '',
    },
  }
}
