import { design, sectionsFor } from '../presets'
import { both, column, field, type DocSpec } from '../spec'

/*
 * The termination notice (rental DocumentService.GenerateTerminationNotice),
 * the move-out condition report (MoveInspectionReportAssembler) and the
 * move-out settlement (MoveSettlementAssembler).
 */

const terminationSample = {
  title: 'Termination Notice - 3f9a2c1d',
  tenantName: 'Mr Arjun Mehta',
  propertyAddress: 'Résidence Les Palmiers - Villa 7',
  terminationDate: '2027-02-28T00:00:00Z',
  reason: 'End of lease requested by the owner (sale of the property)',
  noticeDays: 90,
  securityDepositInfo: 'Your security deposit will be processed according to the lease terms.',
}

const terminationSampleFr = {
  ...terminationSample,
  title: 'Avis de résiliation - 3f9a2c1d',
  tenantName: 'M. Arjun Mehta',
  reason: 'Fin de bail demandée par le propriétaire (vente du bien)',
  securityDepositInfo: 'Votre dépôt de garantie sera traité conformément aux conditions du bail.',
}

export const terminationSpec: DocSpec = {
  type: 'notice',
  group: 'letters',
  title: both('Termination notice', 'Avis de résiliation'),
  fields: [
    field('noticeTitle', 'data.title', both('Notice', 'Avis'), 'text', 'document'),
    field('issuedOn', 'generated_at', both('Date', 'Date'), 'date', 'document'),
    field('tenantName', 'data.tenantName', both('Renter', 'Locataire'), 'text', 'renter'),
    field('propertyAddress', 'data.propertyAddress', both('Property', 'Bien'), 'text', 'property'),
    field(
      'terminationDate',
      'data.terminationDate',
      both('Lease ends on', 'Fin du bail le'),
      'date',
      'lease',
    ),
    field(
      'noticeDays',
      'data.noticeDays',
      both('Notice period (days)', 'Préavis (jours)'),
      'number',
      'lease',
    ),
    field('reason', 'data.reason', both('Reason', 'Motif'), 'multiline', 'lease'),
    field(
      'depositInfo',
      'data.securityDepositInfo',
      both('Security deposit', 'Dépôt de garantie'),
      'multiline',
      'lease',
    ),
  ],
  tables: [],
  lists: [],
  totals: [],
  date: 'issuedOn',
  start(preset) {
    const s = sectionsFor(preset)
    return design('notice', preset, [
      s.header(),
      s.title(['issuedOn'], 'left'),
      s.details(
        both('', ''),
        ['tenantName', 'propertyAddress', 'terminationDate', 'noticeDays'],
        1,
      ),
      s.text(
        both(
          'Dear {tenantName},\n\nWe hereby give you notice that the lease of {propertyAddress} ends on {terminationDate}.\n\nReason: {reason}',
          'Madame, Monsieur {tenantName},\n\nNous vous notifions par la présente que le bail du bien {propertyAddress} prend fin le {terminationDate}.\n\nMotif : {reason}',
        ),
      ),
      s.text(both('{depositInfo}', '{depositInfo}'), both('', ''), 'callout'),
      s.text(
        both(
          'Please contact the agency to arrange the move-out inspection and the return of the keys.',
          "Merci de contacter l'agence pour convenir de l'état des lieux de sortie et de la remise des clés.",
        ),
      ),
      s.signature('right'),
      s.footer(),
    ])
  },
  sample: { en: terminationSample, fr: terminationSampleFr },
  meta: { generated_at: '2026-12-29T09:30:00Z', document_type: 'notice' },
}

const moveReportSample = {
  generatedAt: '29/12/2026',
  renterName: 'Mrs Ananya Iyer',
  propertyTitle: 'Résidence Les Flamboyants – Apt 12',
  moveInDate: '01/03/2024',
  moveOutDate: '28/12/2026',
  changedCount: 2,
  commentGeneral: 'Apartment returned clean; the living-room wall needs repainting.',
  rows: [
    {
      area: 'Living room',
      item: 'Walls',
      entry: 'Good',
      exit: 'Damaged',
      changed: true,
      notes: 'Large stain behind the sofa',
    },
    { area: 'Kitchen', item: 'Sink', entry: 'Good', exit: 'Good', changed: false, notes: '' },
    {
      area: 'Bedroom 1',
      item: 'Door',
      entry: 'Good',
      exit: 'Fair',
      changed: true,
      notes: 'Handle loose',
    },
  ],
  meters: [
    { utility: 'Electricity (CIE)', entry: '10234', exit: '14871', delta: '4637' },
    { utility: 'Water (SODECI)', entry: '512', exit: '689', delta: '177' },
  ],
  keys: [{ keyLine: 'Front door × 2 — returned' }, { keyLine: 'Mailbox × 1 — returned' }],
  renterSignature: { name: 'Ananya Iyer', signed_at: '28/12/2026' },
  agencySignature: { name: 'Awa Traoré', signed_at: '28/12/2026' },
}

const moveReportSampleFr = {
  ...moveReportSample,
  renterName: 'Mme Ananya Iyer',
  commentGeneral: 'Appartement rendu propre ; le mur du salon est à repeindre.',
  rows: [
    {
      ...moveReportSample.rows[0],
      area: 'Salon',
      item: 'Murs',
      entry: 'Bon',
      exit: 'Abîmé',
      notes: 'Grande tache derrière le canapé',
    },
    { ...moveReportSample.rows[1], area: 'Cuisine', item: 'Évier', entry: 'Bon', exit: 'Bon' },
    {
      ...moveReportSample.rows[2],
      area: 'Chambre 1',
      item: 'Porte',
      entry: 'Bon',
      exit: 'Moyen',
      notes: 'Poignée desserrée',
    },
  ],
  meters: [
    { ...moveReportSample.meters[0], utility: 'Électricité (CIE)' },
    { ...moveReportSample.meters[1], utility: 'Eau (SODECI)' },
  ],
  keys: [
    { keyLine: 'Porte d’entrée × 2 — rendues' },
    { keyLine: 'Boîte aux lettres × 1 — rendue' },
  ],
}

export const moveReportSpec: DocSpec = {
  type: 'move_condition_report',
  group: 'operations',
  title: both('Move-out condition report', 'État des lieux de sortie'),
  fields: [
    field('generatedAt', 'data.generatedAt', both('Date', 'Date'), 'date', 'document'),
    field('renterName', 'data.renterName', both('Renter', 'Locataire'), 'text', 'renter'),
    field('propertyTitle', 'data.propertyTitle', both('Property', 'Bien'), 'text', 'property'),
    field('moveInDate', 'data.moveInDate', both('Move-in', 'Entrée'), 'date', 'lease'),
    field('moveOutDate', 'data.moveOutDate', both('Move-out', 'Sortie'), 'date', 'lease'),
    field(
      'changedCount',
      'data.changedCount',
      both('Items changed', 'Éléments modifiés'),
      'number',
      'other',
    ),
    field(
      'comment',
      'data.commentGeneral',
      both('General comment', 'Commentaire général'),
      'multiline',
      'other',
    ),
    field(
      'renterSigned',
      'data.renterSignature.name',
      both('Signed by the renter', 'Signé par le locataire'),
      'text',
      'renter',
    ),
    field(
      'renterSignedAt',
      'data.renterSignature.signed_at',
      both('Renter signed on', 'Signé par le locataire le'),
      'date',
      'renter',
    ),
    field(
      'agencySigned',
      'data.agencySignature.name',
      both('Signed for the agency', "Signé pour l'agence"),
      'text',
      'agency',
    ),
    field(
      'agencySignedAt',
      'data.agencySignature.signed_at',
      both('Agency signed on', "Signé par l'agence le"),
      'date',
      'agency',
    ),
  ],
  tables: [
    {
      key: 'rows',
      path: 'data.rows',
      label: both('Rooms and items', 'Pièces et éléments'),
      columns: [
        column('area', 'area', both('Room', 'Pièce')),
        column('item', 'item', both('Item', 'Élément')),
        column('entry', 'entry', both('Move-in', 'Entrée')),
        column('exit', 'exit', both('Move-out', 'Sortie')),
        column('notes', 'notes', both('Notes', 'Observations')),
      ],
    },
    {
      key: 'meters',
      path: 'data.meters',
      label: both('Meters', 'Compteurs'),
      columns: [
        column('utility', 'utility', both('Meter', 'Compteur')),
        column('entry', 'entry', both('Move-in', 'Entrée'), 'text', { align: 'right' }),
        column('exit', 'exit', both('Move-out', 'Sortie'), 'text', { align: 'right' }),
        column('delta', 'delta', both('Used', 'Consommation'), 'text', { align: 'right' }),
      ],
    },
    {
      key: 'keys',
      path: 'data.keys',
      label: both('Keys', 'Clés'),
      columns: [column('keyLine', 'keyLine', both('Key', 'Clé'))],
    },
  ],
  lists: [],
  totals: [],
  date: 'generatedAt',
  start(preset) {
    const s = sectionsFor(preset)
    return design('move_condition_report', preset, [
      s.header(),
      s.title(['generatedAt'], 'left'),
      s.details(both('', ''), ['renterName', 'propertyTitle', 'moveInDate', 'moveOutDate'], 2),
      s.table(
        'rows',
        ['area', 'item', 'entry', 'exit', 'notes'],
        both('Rooms and items', 'Pièces et éléments'),
      ),
      s.table('meters', ['utility', 'entry', 'exit', 'delta'], both('Meters', 'Compteurs')),
      s.table('keys', ['keyLine'], both('Keys', 'Clés')),
      s.text(
        both('{comment}', '{comment}'),
        both('General comment', 'Commentaire général'),
        'callout',
      ),
      s.details(
        both('', ''),
        ['renterSigned', 'renterSignedAt', 'agencySigned', 'agencySignedAt'],
        2,
      ),
      s.signature('two', both('The renter', 'Le locataire'), both('The agency', "L'agence")),
      s.footer(),
    ])
  },
  sample: { en: moveReportSample, fr: moveReportSampleFr },
}

const settlementSample = {
  generatedAt: '29/12/2026',
  renterName: 'Mrs Ananya Iyer',
  propertyTitle: 'Résidence Les Flamboyants – Apt 12',
  moveInDate: '01/03/2024',
  moveOutDate: '28/12/2026',
  depositLabel: 'Security deposit',
  deposit: '700 000 FCFA',
  lines: [
    { section: 'Unpaid rent', label: 'December 2026 (prorated)', amount: '-326 000 FCFA' },
    {
      section: 'Restoration works',
      label: 'Repainting the living-room wall',
      amount: '-85 000 FCFA',
    },
    { section: 'Utility bills', label: 'Final CIE bill', amount: '-42 500 FCFA' },
  ],
  resourcesTotal: '700 000 FCFA',
  expensesTotal: '453 500 FCFA',
  solde: '246 500 FCFA',
  isRefund: true,
  isOwed: false,
  amountInWordsFR: 'DEUX CENT QUARANTE-SIX MILLE CINQ CENTS FRANCS CFA',
}

const settlementSampleFr = {
  ...settlementSample,
  renterName: 'Mme Ananya Iyer',
  depositLabel: 'Dépôt de garantie',
  lines: [
    { section: 'Loyers impayés', label: 'Décembre 2026 (prorata)', amount: '-326 000 FCFA' },
    {
      section: 'Travaux de remise en état',
      label: 'Peinture du mur du salon',
      amount: '-85 000 FCFA',
    },
    { section: 'Factures', label: 'Dernière facture CIE', amount: '-42 500 FCFA' },
  ],
}

export const settlementSpec: DocSpec = {
  type: 'move_out_settlement',
  group: 'operations',
  title: both('Move-out settlement', 'Solde de tout compte'),
  fields: [
    field('generatedAt', 'data.generatedAt', both('Date', 'Date'), 'date', 'document'),
    field('renterName', 'data.renterName', both('Renter', 'Locataire'), 'text', 'renter'),
    field('propertyTitle', 'data.propertyTitle', both('Property', 'Bien'), 'text', 'property'),
    field('moveInDate', 'data.moveInDate', both('Move-in', 'Entrée'), 'date', 'lease'),
    field('moveOutDate', 'data.moveOutDate', both('Move-out', 'Sortie'), 'date', 'lease'),
    field(
      'deposit',
      'data.deposit',
      both('Security deposit', 'Dépôt de garantie'),
      'amount',
      'amounts',
    ),
    field(
      'resourcesTotal',
      'data.resourcesTotal',
      both('Total held', 'Total des ressources'),
      'amount',
      'amounts',
    ),
    field(
      'expensesTotal',
      'data.expensesTotal',
      both('Total deducted', 'Total des retenues'),
      'amount',
      'amounts',
    ),
    field('solde', 'data.solde', both('Balance', 'Solde'), 'amount', 'amounts'),
    field(
      'amountInWords',
      'data.amountInWordsFR',
      both('Balance in words', 'Solde en lettres'),
      'text',
      'amounts',
    ),
  ],
  tables: [
    {
      key: 'lines',
      path: 'data.lines',
      label: both('Deductions', 'Retenues'),
      columns: [
        column('section', 'section', both('Heading', 'Rubrique')),
        column('label', 'label', both('Description', 'Libellé')),
        column('amount', 'amount', both('Amount', 'Montant'), 'amount'),
      ],
    },
  ],
  lists: [],
  totals: ['resourcesTotal', 'expensesTotal', 'solde'],
  inWords: 'amountInWords',
  date: 'generatedAt',
  start(preset) {
    const s = sectionsFor(preset)
    return design('move_out_settlement', preset, [
      s.header(),
      s.title(['generatedAt'], 'left'),
      s.details(
        both('', ''),
        ['renterName', 'propertyTitle', 'moveInDate', 'moveOutDate', 'deposit'],
        2,
      ),
      s.table('lines', ['section', 'label', 'amount']),
      s.totals(['resourcesTotal', 'expensesTotal', 'solde']),
      s.signature('two', both('The renter', 'Le locataire'), both('The agency', "L'agence")),
      s.footer(),
    ])
  },
  sample: { en: settlementSample, fr: settlementSampleFr },
}
