import { design, sectionsFor } from '../presets'
import { both, column, field, type DocSpec } from '../spec'

/*
 * The rent receipt. Data: LeaseReceiptAssembler.buildTemplateData
 * (lease_receipt_assembler.go). The receipt number is not in the data: the
 * documents module gives it at generation, as the root key document_number.
 */

const sample = {
  receiptDate: '2026-11-27',
  paymentMethod: 'Mobile Money',
  isChequePayment: false,
  chequeBank: '',
  chequeNumber: '',
  currency: 'XOF',
  customer: { name: 'Ananya Iyer', civility: 'Mrs', representative_civility: '' },
  amountPaid: 375000,
  amountPaidDisplay: '375 000 FCFA',
  items: [
    {
      description: 'Rent December 2026',
      period: 'December 2026',
      details: 'Résidence Les Flamboyants Bldg B, Abidjan',
      amount: 350000,
    },
    { description: 'Charges (water, security)', period: 'December 2026', amount: 25000 },
  ],
  tenantName: 'Ananya Iyer',
  billingPeriod: 'December 2026',
  billingAmount: 375000,
  totalAmountWords: 'trois cent soixante-quinze mille',
  agentName: 'Awa Traoré',
  printedDate: '27/11/2026 15:30:12',
  propertyLocation: 'Résidence Les Flamboyants Bldg B, Abidjan',
  propertyDescription: 'Apartment - 2 bedrooms, 1 bathroom',
  monthlyRent: 350000,
  charges: 25000,
  totalAmount: 375000,
  remainingBalance: 0,
  hasRemainingBalance: false,
  amountDue: 375000,
  overpaymentAmount: 0,
  hasOverpayment: false,
}

const sampleFr = {
  ...sample,
  paymentMethod: 'Mobile Money',
  customer: { ...sample.customer, civility: 'Mme' },
  items: [
    { ...sample.items[0], description: 'Loyer Décembre 2026', period: 'Décembre 2026' },
    { ...sample.items[1], description: 'Charges (eau, gardiennage)', period: 'Décembre 2026' },
  ],
  billingPeriod: 'Décembre 2026',
  propertyDescription: 'Appartement - 2 chambres, 1 salle de bain',
}

export const receiptSpec: DocSpec = {
  type: 'receipt',
  group: 'money',
  title: both('Rent receipt', 'Quittance de loyer'),
  currencyPath: 'data.currency',
  fields: [
    field(
      'receiptNumber',
      'document_number',
      both('Receipt No.', 'Quittance N°'),
      'text',
      'document',
    ),
    field('receiptDate', 'data.receiptDate', both('Date', 'Date'), 'date', 'document'),
    field('billingPeriod', 'data.billingPeriod', both('Period', 'Période'), 'text', 'document'),
    field('printedDate', 'data.printedDate', both('Printed on', 'Imprimé le'), 'text', 'document'),
    field('customerName', 'data.customer.name', both('Received from', 'Reçu de'), 'text', 'renter'),
    field(
      'customerCivility',
      'data.customer.civility',
      both('Title', 'Civilité'),
      'text',
      'renter',
    ),
    field(
      'propertyLocation',
      'data.propertyLocation',
      both('Property', 'Bien'),
      'text',
      'property',
    ),
    field(
      'propertyDescription',
      'data.propertyDescription',
      both('Description', 'Description'),
      'text',
      'property',
    ),
    field(
      'monthlyRent',
      'data.monthlyRent',
      both('Monthly rent', 'Loyer mensuel'),
      'money',
      'lease',
    ),
    field('charges', 'data.charges', both('Charges', 'Charges'), 'money', 'lease'),
    field(
      'paymentMethod',
      'data.paymentMethod',
      both('Paid by', 'Mode de paiement'),
      'text',
      'payment',
    ),
    field(
      'chequeBank',
      'data.chequeBank',
      both('Cheque bank', 'Banque du chèque'),
      'text',
      'payment',
    ),
    field('chequeNumber', 'data.chequeNumber', both('Cheque No.', 'Chèque N°'), 'text', 'payment'),
    field('agentName', 'data.agentName', both('Received by', 'Encaissé par'), 'text', 'payment'),
    field('totalAmount', 'data.totalAmount', both('Amount due', 'Montant dû'), 'money', 'amounts'),
    field(
      'amountPaid',
      'data.amountPaid',
      both('Amount paid', 'Montant réglé'),
      'money',
      'amounts',
    ),
    field(
      'remainingBalance',
      'data.remainingBalance',
      both('Still to pay', 'Reste à payer'),
      'money',
      'amounts',
    ),
    field(
      'overpaymentAmount',
      'data.overpaymentAmount',
      both('Overpaid', 'Trop-perçu'),
      'money',
      'amounts',
    ),
    field(
      'totalAmountWords',
      'data.totalAmountWords',
      both('Amount paid in words', 'Montant en lettres'),
      'text',
      'amounts',
    ),
  ],
  tables: [
    {
      key: 'items',
      path: 'data.items',
      label: both('Paid for', 'Objet du paiement'),
      columns: [
        column('description', 'description', both('Description', 'Désignation')),
        column('period', 'period', both('Period', 'Période')),
        column('details', 'details', both('Details', 'Détails')),
        column('amount', 'amount', both('Amount', 'Montant'), 'money'),
      ],
    },
  ],
  lists: [],
  totals: ['totalAmount', 'remainingBalance', 'overpaymentAmount', 'amountPaid'],
  inWords: 'totalAmountWords',
  date: 'receiptDate',
  signer: 'agentName',
  start(preset) {
    const s = sectionsFor(preset)
    return design('receipt', preset, [
      s.header(),
      s.title(['receiptNumber', 'receiptDate', 'billingPeriod'], 'right'),
      s.details(
        both('', ''),
        ['customerName', 'propertyLocation', 'paymentMethod', 'chequeBank', 'chequeNumber'],
        1,
      ),
      s.table('items', ['description', 'period', 'amount']),
      s.totals(['totalAmount', 'remainingBalance', 'overpaymentAmount', 'amountPaid']),
      s.text(
        both(
          'Received with thanks. This receipt does not cancel earlier unpaid amounts.',
          'Pour acquit. Cette quittance ne libère pas des sommes antérieures restant dues.',
        ),
        both('', ''),
        'note',
      ),
      s.signature('right'),
      s.footer(),
    ])
  },
  sample: { en: sample, fr: sampleFr },
  meta: { document_number: 'REC-LOC-0193-11-2026-0001', generated_at: '2026-11-27T15:30:12Z' },
}
