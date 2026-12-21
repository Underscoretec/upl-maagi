import { AUTO, type CreateExpenseValues } from './schemas'
import { isOwnerShare, type CreateExpensePayload } from './types'

const filled = (value: string) => value || undefined
const major = (value: string) => Number(value.replace(',', '.'))

/** The form's values → what createExpense sends (only what fits the chosen bearer). */
export function toCreateExpensePayload(values: CreateExpenseValues): CreateExpensePayload {
  const share = isOwnerShare(values.bearer_type)
  return {
    bearerType: values.bearer_type,
    bearerId: share ? values.owner_id : undefined,
    category: values.category,
    subcategory: filled(values.subcategory),
    description: values.description,
    reference: filled(values.reference),
    amount: major(values.amount),
    currency: values.currency.toUpperCase(),
    taxAmount: values.tax_amount ? major(values.tax_amount) : undefined,
    incurredDate: values.incurred_date,
    dueDate: filled(values.due_date),
    propertyId: share ? filled(values.property_id) : undefined,
    purpose: values.purpose === AUTO ? undefined : values.purpose,
    fundedBy: share && values.funded_by !== AUTO ? values.funded_by : undefined,
  }
}
