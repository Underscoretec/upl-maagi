import type { Language } from '../model'

/*
 * Preview data for the documents edited as code only: the data their backend
 * builder sends, or, where nothing in the backend builds them yet, the data
 * their platform template reads.
 */

type Sample = Record<Language, Record<string, unknown>>
const same = (data: Record<string, unknown>): Sample => ({ en: data, fr: data })

const payout = (language: Language) => ({
  agency: { name: 'Kouamé & Associés Immobilier' },
  owner: { addressedAs: language === 'fr' ? 'M. Sharma' : 'Mr Sharma' },
  payout: {
    amount: '2 200 000 F CFA',
    advance: '300 000 F CFA',
    method: language === 'fr' ? 'virement bancaire' : 'bank transfer',
    reference: 'VIR-2026-1229-007',
    paidOn: language === 'fr' ? '29 décembre 2026' : '29 December 2026',
  },
})

const withholding = (language: Language) => ({
  agency: { name: 'Kouamé & Associés Immobilier' },
  renter: { addressedAs: language === 'fr' ? 'M. Mehta' : 'Mr Mehta' },
  owner: { name: 'Rajesh Kumar Sharma' },
  property: { name: 'Résidence Les Palmiers' },
  request: {
    dueDate: '15/01/2027',
    amount: '90 000 F CFA',
    months: [
      { period: language === 'fr' ? 'octobre 2026' : 'October 2026', amount: '30 000 F CFA' },
      { period: language === 'fr' ? 'novembre 2026' : 'November 2026', amount: '30 000 F CFA' },
      { period: language === 'fr' ? 'décembre 2026' : 'December 2026', amount: '30 000 F CFA' },
    ],
    missing:
      language === 'fr'
        ? ['Attestation de retenue', 'Quittance du centre des impôts']
        : ['Withholding certificate', 'Payment receipt from the tax office'],
    declarationForm: '',
  },
})

const messages = (make: (language: Language) => Record<string, unknown>): Sample => ({
  en: make('en'),
  fr: make('fr'),
})

export const CODE_SAMPLES: Record<string, Sample> = {
  invoice: same({
    invoiceNumber: 'FAC-2026-0187',
    invoiceDate: '2026-12-20',
    dueDate: '2027-01-05',
    status: 'sent',
    currency: 'XOF',
    customer: {
      name: 'Mr Vikram Desai',
      email: 'vikram.desai@example.com',
      phone: '+91 98200 45123',
    },
    items: [
      {
        name: 'Management fee',
        description: '8% of rents collected',
        quantity: 1,
        unitPrice: 250000,
        taxAmount: 45000,
        totalAmount: 295000,
      },
    ],
    subtotal: 300000,
    taxAmount: 54000,
    total: 354000,
    notes: 'Thank you for your trust.',
  }),
  contract: same({
    currency: 'XOF',
    contractNumber: 'CTR-2026-0005',
    effectiveDate: '2027-01-01',
    expirationDate: '2027-12-31',
    client: {
      name: 'Mr Rajesh Kumar Sharma',
      email: 'rajesh.sharma@example.com',
      phone: '+91 98450 11223',
    },
    services: [
      {
        name: 'Rental management',
        description: 'Rent collection, renter follow-up, monthly owner statement',
        frequency: 'Monthly',
        amount: 150000,
      },
    ],
    totalAmount: 1800000,
    paymentTerms: 'within 15 days of invoice',
    governingLaw: "Côte d'Ivoire",
  }),
  letter: same({
    letterDate: '2026-12-29',
    subject: 'Annual rent review',
    recipient: {
      name: 'Mr Rajesh Kumar Sharma',
      address: 'Avenue Chardy, Plateau',
      city: 'Abidjan',
    },
    salutation: 'Dear Mr Sharma,',
    body: '<p>Please find enclosed the 2027 rent review for your properties.</p>',
    closing: 'Yours sincerely,',
    signer: { name: 'Fatou Diallo', title: 'Agency Manager' },
  }),
  'letter:renewal_offer': same({
    letterDate: '2026-12-29T09:30:00Z',
    subject: 'Offer to renew your lease',
    body: '<p>Your lease ends on February 28, 2027. We are pleased to offer you a renewal until February 29, 2028.</p><p>Proposed monthly rent: 250000 XOF.</p>',
    recipient: {
      name: 'Mrs Ananya Iyer',
      address: 'Résidence Les Palmiers - Apt B4',
      addressedAs: 'Mrs Iyer',
    },
  }),
  work_order: same({
    currency: 'XOF',
    workOrderNumber: 'WO-PLB-2026-0042',
    status: 'scheduled',
    priority: 'high',
    createdDate: '2026-12-20',
    scheduledDate: '2026-12-30',
    assignedTo: 'Konan Plumbing SARL',
    category: 'Plumbing',
    property: { address: 'Rue des Jardins, Lot 112', unit: 'Apt B4', city: 'Abidjan' },
    requestedBy: { name: 'Mrs Ananya Iyer', phone: '+225 07 08 12 34 56' },
    title: 'Kitchen sink leak',
    description: 'Water leaking under the kitchen sink.',
    tasks: [{ title: 'Replace the sink trap', notes: 'PVC 40 mm' }],
    materials: [
      { name: 'PVC trap 40 mm', quantity: 1, partNumber: 'PVC-40-T', estimatedCost: 6500 },
    ],
  }),
  inspection: same({
    inspectionNumber: 'INS-2026-0018',
    inspectionType: 'Routine',
    inspectionDate: '2026-12-15',
    inspector: 'Yao Brou',
    status: 'completed',
    property: {
      address: 'Boulevard Latrille, Résidence Les Palmiers',
      unit: 'Villa 7',
      city: 'Abidjan',
      tenant: 'Mr Arjun Mehta',
    },
    areas: [{ name: 'Living room', items: [{ name: 'Walls', condition: 'Good' }] }],
    summary: {
      overview: 'The villa is well kept overall.',
      excellentCount: 0,
      goodCount: 1,
      fairCount: 0,
    },
  }),
  report: same({
    reportTitle: 'Property Tax Collection Report - 2026',
    reportSubtitle: 'Annual Tax Collection Summary',
    reportPeriod: 'Fiscal Year 2026',
    reportDate: '2026-12-29T10:15:00Z',
    executiveSummary: '<p>Overall collection rate: <strong>84.0%</strong></p>',
    keyMetrics: [
      { label: 'Total Assessed', value: '18600000 XOF' },
      { label: 'Collection Rate', value: '84.0%' },
    ],
    sections: [
      {
        title: 'Quarterly Breakdown',
        content: 'Tax collection by quarter.',
        table: {
          headers: ['Quarter', 'Assessed', 'Collected'],
          rows: [['Q1', '4650000 XOF', '4650000 XOF']],
        },
      },
    ],
    conclusions: ['Collection rate stands at 84.0% of assessed amounts'],
  }),
  'payout_notice:email': messages(payout),
  'payout_notice:sms': messages(payout),
  'payout_notice:whatsapp': messages(payout),
  'withholding_proof_request:email': messages(withholding),
  'withholding_proof_request:sms': messages(withholding),
  'withholding_proof_request:whatsapp': messages(withholding),
}
