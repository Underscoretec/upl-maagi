import { design, sectionsFor } from '../presets'
import { both, column, field, type DocSpec } from '../spec'

/*
 * The pro-forma invoice sent to a prospect before the lease (ProformaAssembler,
 * proforma_assembler.go). Its amounts arrive already formatted ("350 000").
 */

const sample = {
  prospect: { name: 'Vikram Desai', email: 'vikram.desai@example.com', phone: '+91 98200 45123' },
  property: { location: 'Abobo Plateau Dokui, Abidjan' },
  lease: {
    rentAmount: '350 000',
    chargesAmount: '25 000',
    type: 'Residential',
    duration: '1 year',
    startDate: '01/01/2027',
    paymentFrequency: 'Monthly',
  },
  signatory: { name: '', title: 'Manager' },
  lineItems: [
    { designation: 'Security deposit', quantity: '2', unitPrice: '350 000', amount: '700 000' },
    { designation: 'Advance rent', quantity: '2', unitPrice: '350 000', amount: '700 000' },
    { designation: 'Agency fees', quantity: '1', unitPrice: '350 000', amount: '350 000' },
    { designation: 'Stamp duty', quantity: '1', unitPrice: '18 000', amount: '18 000' },
  ],
  invoiceNumber: 'PROP-b5d4e1-12-2026',
  invoiceDate: '29/12/2026',
  totalAmount: '1 768 000',
  totalAmountInWords: 'UN MILLION SEPT CENT SOIXANTE-HUIT MILLE FRANCS CFA',
  currency: 'XOF',
  reason: 'Rental of Studio Abobo Plateau',
  notes:
    'If you withdraw, the file fees and agency fees are not refunded.\nThe other amounts are refunded once the property is let again.',
  client: { name: 'Mr Vikram Desai', email: 'vikram.desai@example.com', phone: '+91 98200 45123' },
  project: { address: 'Abobo Plateau Dokui, Abidjan', city: 'Abidjan' },
  propertyName: 'Studio Abobo Plateau',
  moveInDate: '01/01/2027',
}

const sampleFr = {
  ...sample,
  lease: { ...sample.lease, type: 'Habitation', duration: '1 an', paymentFrequency: 'Mensuelle' },
  signatory: { name: '', title: 'Gérant' },
  lineItems: [
    { ...sample.lineItems[0], designation: 'Caution' },
    { ...sample.lineItems[1], designation: 'Avance sur loyer' },
    { ...sample.lineItems[2], designation: "Honoraires d'agence" },
    { ...sample.lineItems[3], designation: 'Droit de timbre' },
  ],
  reason: 'Location Studio Abobo Plateau',
  notes:
    "En cas de désistement, les frais de dossier et les honoraires d'agence ne sont pas remboursés.\nLes autres frais seront remboursés après relocation du bien.",
  client: { ...sample.client, name: 'M. Vikram Desai' },
}

export const proposalSpec: DocSpec = {
  type: 'proposal_invoice',
  group: 'money',
  title: both('Pro-forma invoice', 'Facture pro forma'),
  currencyPath: 'data.currency',
  fields: [
    field('invoiceNumber', 'data.invoiceNumber', both('No.', 'N°'), 'text', 'document'),
    field('invoiceDate', 'data.invoiceDate', both('Date', 'Date'), 'date', 'document'),
    field('reason', 'data.reason', both('Subject', 'Objet'), 'text', 'document'),
    field('clientName', 'data.client.name', both('Client', 'Client'), 'text', 'renter'),
    field('clientEmail', 'data.client.email', both('Email', 'E-mail'), 'text', 'renter'),
    field('clientPhone', 'data.client.phone', both('Phone', 'Téléphone'), 'text', 'renter'),
    field('propertyName', 'data.propertyName', both('Property', 'Bien'), 'text', 'property'),
    field('address', 'data.project.address', both('Address', 'Adresse'), 'text', 'property'),
    field('city', 'data.project.city', both('City', 'Ville'), 'text', 'property'),
    field(
      'rentAmount',
      'data.lease.rentAmount',
      both('Monthly rent', 'Loyer mensuel'),
      'amount',
      'lease',
    ),
    field(
      'chargesAmount',
      'data.lease.chargesAmount',
      both('Charges', 'Charges'),
      'amount',
      'lease',
    ),
    field('leaseType', 'data.lease.type', both('Use', 'Usage'), 'text', 'lease'),
    field('duration', 'data.lease.duration', both('Term', 'Durée'), 'text', 'lease'),
    field('startDate', 'data.lease.startDate', both('Start date', "Date d'effet"), 'date', 'lease'),
    field(
      'paymentFrequency',
      'data.lease.paymentFrequency',
      both('Paid', 'Périodicité'),
      'text',
      'lease',
    ),
    field(
      'totalAmount',
      'data.totalAmount',
      both('Total to pay', 'Total à payer'),
      'amount',
      'amounts',
    ),
    field(
      'totalAmountInWords',
      'data.totalAmountInWords',
      both('Total in words', 'Total en lettres'),
      'text',
      'amounts',
    ),
    field('notes', 'data.notes', both('Notes', 'Notes'), 'multiline', 'other'),
    field(
      'signatoryTitle',
      'data.signatory.title',
      both('Signed by', 'Signataire'),
      'text',
      'other',
    ),
  ],
  tables: [
    {
      key: 'lineItems',
      path: 'data.lineItems',
      label: both('Amounts to pay', 'Sommes à verser'),
      columns: [
        column('designation', 'designation', both('Description', 'Désignation')),
        column('quantity', 'quantity', both('Qty', 'Qté'), 'number', { align: 'center' }),
        column('unitPrice', 'unitPrice', both('Unit price', 'Prix unitaire'), 'amount'),
        column('amount', 'amount', both('Amount', 'Montant'), 'amount'),
      ],
    },
  ],
  lists: [],
  totals: ['totalAmount'],
  inWords: 'totalAmountInWords',
  place: 'city',
  date: 'invoiceDate',
  signer: 'signatoryTitle',
  start(preset) {
    const s = sectionsFor(preset)
    return design('proposal_invoice', preset, [
      s.header(),
      s.title(['invoiceNumber', 'invoiceDate'], 'right'),
      s.details(both('Client', 'Client'), ['clientName', 'clientPhone', 'clientEmail'], 1),
      s.details(
        both('Property', 'Bien'),
        ['reason', 'address', 'rentAmount', 'leaseType', 'duration', 'startDate'],
        1,
      ),
      s.table('lineItems', ['designation', 'quantity', 'unitPrice', 'amount']),
      s.totals(['totalAmount']),
      s.payment(),
      s.text(both('{notes}', '{notes}'), both('', ''), 'small'),
      s.signature('right'),
      s.footer(),
    ])
  },
  sample: { en: sample, fr: sampleFr },
}
