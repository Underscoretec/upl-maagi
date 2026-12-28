import { AUTO, type CreateExpenseValues } from './schemas'
import { isOwnerShare, type CreateExpensePayload } from './types'

const filled = (value: string) => value || undefined
const major = (value: string) => Number(value.replace(',', '.'))

/** The form's values → what createExpense sends (only what fits the chosen bearer). */
export function toCreateExpensePayload(values: CreateExpenseValues): CreateExpensePayload {
  const share = isOwnerShare(values.bearer_type)
  const renter = values.bearer_type === 'renter'
  return {
    bearerType: values.bearer_type,
    bearerId: share ? values.owner_id : renter ? values.renter_id : undefined,
    leaseId: renter ? values.lease_id : undefined,
    category: values.category,
    subcategory: filled(values.subcategory),
    description: values.description,
    reference: filled(values.reference),
    amount: major(values.amount),
    currency: values.currency.toUpperCase(),
    taxAmount: values.tax_amount ? major(values.tax_amount) : undefined,
    incurredDate: values.incurred_date,
    dueDate: filled(values.due_date),
    propertyId: filled(values.property_id),
    unitId: values.property_id ? filled(values.unit_id) : undefined,
    vendorId: filled(values.vendor_id),
    channel: filled(values.channel),
    channelDetail: filled(values.channel_detail),
    paymentReference: filled(values.payment_reference),
    recipientType: filled(values.recipient_type),
    recipientName: values.recipient_type ? filled(values.recipient_name) : undefined,
    purpose: renter || values.purpose === AUTO ? undefined : values.purpose,
    fundedBy: share && values.funded_by !== AUTO ? values.funded_by : undefined,
  }
}
