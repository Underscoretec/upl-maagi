/**
 * Handlebars merge fields per document type for the canvas template editor.
 * Keys match the `data` payload sent when generating documents so templates render correctly.
 * Use "Insert merge field" in the canvas to place these; they are exported in the HTML as {{data.xxx}}.
 */

export interface MergeFieldDef {
  /** Display label in the UI */
  label: string
  /** Handlebars expression, e.g. {{data.invoiceNumber}} or {{formatDate data.invoiceDate "DD/MM/YYYY"}} */
  path: string
  /** Optional group for grouping in UI (e.g. "Header", "Amounts") */
  group?: string
}

const invoiceFields: MergeFieldDef[] = [
  { label: 'Invoice number', path: '{{data.invoiceNumber}}', group: 'Header' },
  { label: 'Invoice date', path: '{{data.invoiceDate}}', group: 'Header' },
  { label: 'Due date', path: '{{data.dueDate}}', group: 'Header' },
  { label: 'Status', path: '{{data.status}}', group: 'Header' },
  { label: 'Currency', path: '{{data.currency}}', group: 'Header' },
  { label: 'Notes', path: '{{data.notes}}', group: 'Header' },
  { label: 'Subtotal', path: '{{data.subtotal}}', group: 'Amounts' },
  { label: 'Tax amount', path: '{{data.taxAmount}}', group: 'Amounts' },
  { label: 'Total', path: '{{data.total}}', group: 'Amounts' },
  { label: 'Amount paid', path: '{{data.amountPaid}}', group: 'Amounts' },
  { label: 'Balance due', path: '{{data.balanceDue}}', group: 'Amounts' },
  { label: 'Renter name', path: '{{data.renter.name}}', group: 'Renter' },
  { label: 'Renter email', path: '{{data.renter.email}}', group: 'Renter' },
  { label: 'Renter phone', path: '{{data.renter.phone}}', group: 'Renter' },
  { label: 'Renter address', path: '{{data.renter.address}}', group: 'Renter' },
  { label: 'Owner name', path: '{{data.owner.name}}', group: 'Owner' },
  { label: 'Owner email', path: '{{data.owner.email}}', group: 'Owner' },
  { label: 'Owner phone', path: '{{data.owner.phone}}', group: 'Owner' },
  { label: 'Property title', path: '{{data.property.title}}', group: 'Property' },
  { label: 'Property address', path: '{{data.property.address}}', group: 'Property' },
  { label: 'Property code', path: '{{data.property.property_code}}', group: 'Property' },
  { label: 'Items table (loop)', path: '{{#each data.items}}{{name}} {{quantity}} {{totalAmount}}{{/each}}', group: 'Items' },
  { label: 'Item name', path: '{{name}}', group: 'Items (inside each)' },
  { label: 'Item quantity', path: '{{quantity}}', group: 'Items (inside each)' },
  { label: 'Item unit price', path: '{{unitPrice}}', group: 'Items (inside each)' },
  { label: 'Item total', path: '{{totalAmount}}', group: 'Items (inside each)' },
  { label: 'Format date helper', path: '{{formatDate data.invoiceDate "DD/MM/YYYY"}}', group: 'Helpers' },
  { label: 'Format currency helper', path: '{{formatCurrency data.total data.currency}}', group: 'Helpers' },
]

const receiptFields: MergeFieldDef[] = [
  { label: 'Receipt number', path: '{{data.receiptNumber}}', group: 'Header' },
  { label: 'Payment date', path: '{{data.paymentDate}}', group: 'Header' },
  { label: 'Issue date', path: '{{data.issueDate}}', group: 'Header' },
  { label: 'Payment amount', path: '{{data.paymentAmount}}', group: 'Amounts' },
  { label: 'Payment method', path: '{{data.paymentMethod}}', group: 'Header' },
  { label: 'Currency', path: '{{data.currency}}', group: 'Header' },
  { label: 'Call period', path: '{{data.callPeriod}}', group: 'Period' },
  { label: 'Call amount', path: '{{data.callAmount}}', group: 'Amounts' },
  { label: 'Monthly rent', path: '{{data.monthlyRent}}', group: 'Amounts' },
  { label: 'Charges', path: '{{data.charges}}', group: 'Amounts' },
  { label: 'Amount remaining', path: '{{data.amountRemaining}}', group: 'Amounts' },
  { label: 'Agent name', path: '{{data.agentName}}', group: 'Header' },
  { label: 'Renter name', path: '{{data.renter.name}}', group: 'Renter' },
  { label: 'Renter address', path: '{{data.renter.address}}', group: 'Renter' },
  { label: 'Tenant name', path: '{{data.tenant.name}}', group: 'Tenant' },
  { label: 'Tenant address', path: '{{data.tenant.address}}', group: 'Tenant' },
  { label: 'Property situation', path: '{{data.property.situation}}', group: 'Property' },
  { label: 'Property descriptif', path: '{{data.property.descriptif}}', group: 'Property' },
  { label: 'Period month', path: '{{data.period.month}}', group: 'Period' },
  { label: 'Period year', path: '{{data.period.year}}', group: 'Period' },
  { label: 'Payment table period', path: '{{data.paymentTable.periodLabel}}', group: 'Payment table' },
  { label: 'Payment table rent', path: '{{data.paymentTable.rent}}', group: 'Payment table' },
  { label: 'Payment table charges', path: '{{data.paymentTable.charges}}', group: 'Payment table' },
  { label: 'Payment table total', path: '{{data.paymentTable.total}}', group: 'Payment table' },
  { label: 'Rent monthly', path: '{{data.rent.monthly}}', group: 'Amounts' },
  { label: 'Rent charges', path: '{{data.rent.charges}}', group: 'Amounts' },
  { label: 'Rent total', path: '{{data.rent.total}}', group: 'Amounts' },
  { label: 'Company name', path: '{{data.company.name}}', group: 'Company' },
  { label: 'Format date', path: '{{formatDate data.paymentDate "DD/MM/YYYY"}}', group: 'Helpers' },
  { label: 'Format currency', path: '{{formatCurrency data.paymentAmount data.currency}}', group: 'Helpers' },
]

const leaseFields: MergeFieldDef[] = [
  { label: 'Lease number', path: '{{data.leaseNumber}}', group: 'Header' },
  { label: 'Lease start date', path: '{{data.leaseStartDate}}', group: 'Dates' },
  { label: 'Lease end date', path: '{{data.leaseEndDate}}', group: 'Dates' },
  { label: 'Start date', path: '{{data.startDate}}', group: 'Dates' },
  { label: 'End date', path: '{{data.endDate}}', group: 'Dates' },
  { label: 'Lease duration', path: '{{data.leaseDuration}}', group: 'Header' },
  { label: 'Monthly rent', path: '{{data.monthlyRent}}', group: 'Financial' },
  { label: 'Security deposit', path: '{{data.securityDeposit}}', group: 'Financial' },
  { label: 'Currency', path: '{{data.currency}}', group: 'Financial' },
  { label: 'Rent due day', path: '{{data.rentDueDay}}', group: 'Financial' },
  { label: 'Notice required (days)', path: '{{data.noticeRequired}}', group: 'Header' },
  { label: 'Renter name', path: '{{data.renterName}}', group: 'Tenant' },
  { label: 'Tenant name', path: '{{data.tenant.name}}', group: 'Tenant' },
  { label: 'Tenant email', path: '{{data.tenant.email}}', group: 'Tenant' },
  { label: 'Tenant phone', path: '{{data.tenant.phone}}', group: 'Tenant' },
  { label: 'Property address', path: '{{data.propertyAddress}}', group: 'Property' },
  { label: 'Property title', path: '{{data.propertyTitle}}', group: 'Property' },
  { label: 'Property address (nested)', path: '{{data.property.address}}', group: 'Property' },
  { label: 'Property city', path: '{{data.property.city}}', group: 'Property' },
  { label: 'Property type', path: '{{data.property.type}}', group: 'Property' },
  { label: 'Property bedrooms', path: '{{data.property.bedrooms}}', group: 'Property' },
  { label: 'Property bathrooms', path: '{{data.property.bathrooms}}', group: 'Property' },
  { label: 'Format date', path: '{{formatDate data.startDate "DD MMM YYYY"}}', group: 'Helpers' },
  { label: 'Format currency', path: '{{formatCurrency data.monthlyRent data.currency}}', group: 'Helpers' },
]

const statementFields: MergeFieldDef[] = [
  { label: 'Period', path: '{{data.period}}', group: 'Header' },
  { label: 'Issue date', path: '{{data.issue_date}}', group: 'Header' },
  { label: 'Owner reference', path: '{{data.owner.reference}}', group: 'Owner' },
  { label: 'Owner address city', path: '{{data.owner.address.city}}', group: 'Owner' },
  { label: 'Owner address region', path: '{{data.owner.address.region}}', group: 'Owner' },
  { label: 'Property nature', path: '{{data.property_nature}}', group: 'Header' },
  { label: 'Tenant count', path: '{{data.tenant_count}}', group: 'Header' },
  { label: 'Locations (loop)', path: '{{#each data.locations}}{{name}}{{/each}}', group: 'Locations' },
  { label: 'Location name', path: '{{name}}', group: 'Locations (inside each)' },
  { label: 'Location rows', path: '{{#each rows}}{{name}} {{monthly_rent}}{{/each}}', group: 'Locations (inside each)' },
  { label: 'Location total monthly rent', path: '{{total_monthly_rent}}', group: 'Locations (inside each)' },
  { label: 'Location total arrears', path: '{{total_arrears}}', group: 'Locations (inside each)' },
  { label: 'Location total due', path: '{{total_due}}', group: 'Locations (inside each)' },
  { label: 'Location total recovered', path: '{{total_recovered}}', group: 'Locations (inside each)' },
  { label: 'Location total commission', path: '{{total_commission}}', group: 'Locations (inside each)' },
  { label: 'Location total unpaid', path: '{{total_unpaid}}', group: 'Locations (inside each)' },
  { label: 'Expenses (loop)', path: '{{#each data.expenses}}{{date}} {{description}} {{amount}}{{/each}}', group: 'Expenses' },
  { label: 'Summary total expenses', path: '{{data.summary.total_expenses}}', group: 'Summary' },
  { label: 'Summary previous balance', path: '{{data.summary.previous_balance}}', group: 'Summary' },
  { label: 'Summary total rent collected', path: '{{data.summary.total_rent_collected}}', group: 'Summary' },
  { label: 'Summary amount due to owner', path: '{{data.summary.amount_due_to_owner}}', group: 'Summary' },
  { label: 'Remittance mode', path: '{{data.remittance.mode}}', group: 'Remittance' },
  { label: 'Remittance bank name', path: '{{data.remittance.bank_name}}', group: 'Remittance' },
  { label: 'Remittance references', path: '{{data.remittance.references}}', group: 'Remittance' },
  { label: 'Remittance deposit date', path: '{{data.remittance.deposit_date}}', group: 'Remittance' },
]

const noticeFields: MergeFieldDef[] = [
  { label: 'Lease ID', path: '{{data.leaseId}}', group: 'Header' },
  { label: 'Termination date', path: '{{data.terminationDate}}', group: 'Header' },
  { label: 'Reason', path: '{{data.reason}}', group: 'Header' },
  { label: 'Property ID', path: '{{data.propertyId}}', group: 'Property' },
  { label: 'Renter ID', path: '{{data.renterId}}', group: 'Tenant' },
  { label: 'Tenant name', path: '{{data.tenantName}}', group: 'Tenant' },
  { label: 'Property address', path: '{{data.propertyAddress}}', group: 'Property' },
  { label: 'Notice days', path: '{{data.noticeDays}}', group: 'Header' },
  { label: 'Security deposit info', path: '{{data.securityDepositInfo}}', group: 'Header' },
  { label: 'Next steps (list)', path: '{{#each data.nextSteps}}{{this}}{{/each}}', group: 'Content' },
  { label: 'Format date', path: '{{formatDate data.terminationDate "DD MMM YYYY"}}', group: 'Helpers' },
]

/** All merge fields by document type. Used by canvas template editor to insert placeholders. */
export const templateMergeFieldsByType: Record<string, MergeFieldDef[]> = {
  invoice: invoiceFields,
  receipt: receiptFields,
  lease: leaseFields,
  statement: statementFields,
  notice: noticeFields,
}

/** Get merge fields for a document type; returns empty array if type unknown. */
export function getMergeFieldsForDocumentType(documentType: string): MergeFieldDef[] {
  return templateMergeFieldsByType[documentType] ?? []
}
