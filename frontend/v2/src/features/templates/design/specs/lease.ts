import { design, sectionsFor } from '../presets'
import { both, field, type DocSpec } from '../spec'

/*
 * The lease agreement made when a prospect becomes a renter
 * (LeaseContractAssembler, lease_contract_assembler.go). Every value arrives
 * already written out, amounts included ("350 000"); the backend writes the
 * dates and durations in French.
 */

const sample = {
  agency: {
    name: 'Kouamé & Associés Immobilier SARL',
    legalInfo: 'SARL with a share capital of 10 000 000 FCFA',
    registeredOffice: 'Abidjan-Cocody Riviera 3, Rue des Jardins',
    rccm: 'CI-ABJ-2019-B-12345',
    agrement: '2019-045/MCLAU of 12/03/2019',
    representative: 'Jean-Marc Kouamé',
    representativeTitle: 'Managing Director',
    phone: '+225 27 22 41 00 00',
    email: 'contact@kouame-immo.ci',
  },
  owner: { name: 'Rajesh Kumar Sharma', civility: 'Mr' },
  tenant: {
    isCompany: false,
    civility: 'Mrs',
    name: 'Ananya Iyer',
    idType: 'Passport',
    idNumber: 'Z1234567',
    phone: '+225 07 08 09 10 11',
    email: 'ananya.iyer@example.com',
  },
  property: {
    description: '3-room apartment on the 2nd floor, Résidence Les Flamboyants',
    type: 'Apartment',
    rooms: '3 rooms',
    location: 'Résidence Les Flamboyants Bldg B, Abidjan',
  },
  lease: {
    usage: 'residential',
    contractCode: 'BAIL-2024-0193',
    duration: 'three (3) years',
    startDate: '1 March 2024',
    endDate: '28 February 2027',
    renewalClause: 'renewable by tacit agreement',
    rentAmount: '350 000',
    rentAmountWords: 'three hundred and fifty thousand',
    chargesAmount: '25 000',
    currency: 'CFA francs',
    paymentFrequency: 'monthly',
    specialConditions: '',
  },
  deposit: { amount: '700 000', amountWords: 'seven hundred thousand' },
  fees: { registrationRate: '2.5%', agencyRate: '1.5%', borneBy: 'THE RENTER' },
  execution: {
    place: 'Abidjan',
    copies: '3 (three) original copies',
    date: '29 December 2026',
    mention: 'read and approved',
  },
}

const sampleFr = {
  ...sample,
  agency: {
    ...sample.agency,
    legalInfo: 'SARL au capital de 10 000 000 FCFA',
    agrement: '2019-045/MCLAU du 12/03/2019',
    representativeTitle: 'Gérant',
  },
  owner: { ...sample.owner, civility: 'M.' },
  tenant: { ...sample.tenant, civility: 'Mme', idType: 'Passeport' },
  property: {
    ...sample.property,
    description: 'Appartement de 3 pièces au 2e étage, Résidence Les Flamboyants',
    type: 'Appartement',
    rooms: '3 pièce(s)',
  },
  lease: {
    ...sample.lease,
    usage: 'habitation',
    duration: 'trois (03) années',
    startDate: '1 mars 2024',
    endDate: '28 février 2027',
    renewalClause: 'renouvelable par tacite reconduction',
    rentAmountWords: 'trois cent cinquante mille',
    currency: 'Francs CFA',
    paymentFrequency: 'mensuellement',
  },
  deposit: { amount: '700 000', amountWords: 'sept cent mille' },
  fees: { registrationRate: '2,5%', agencyRate: '1,5%', borneBy: 'PRENEUR' },
  execution: {
    place: 'Abidjan',
    copies: '3 (trois) exemplaires originaux',
    date: '29 décembre 2026',
    mention: 'lu et approuvé',
  },
}

/** An article: its heading and its text, each in English and French. */
const article = (heading: [string, string], text: [string, string]) => ({
  heading: both(heading[0], heading[1]),
  text: both(text[0], text[1]),
})

const ARTICLES = [
  article(
    ['Article 1 – Purpose', 'Article 1 – Objet'],
    [
      'The lessor lets to the renter, who accepts, the property described below: {propertyDescription} ({propertyType}, {rooms}), located at {propertyLocation}, for {usage} use only.',
      "Le bailleur donne en location au preneur, qui accepte, le bien ci-après désigné : {propertyDescription} ({propertyType}, {rooms}), situé {propertyLocation}, à usage exclusif d'{usage}.",
    ],
  ),
  article(
    ['Article 2 – Term', 'Article 2 – Durée'],
    [
      'The lease is made for {duration}, from {startDate} to {endDate}, {renewalClause}.',
      'Le bail est consenti pour une durée de {duration}, du {startDate} au {endDate}, {renewalClause}.',
    ],
  ),
  article(
    ['Article 3 – Rent', 'Article 3 – Loyer'],
    [
      'The rent is {rentAmount} {currency} ({rentAmountWords}), payable {paymentFrequency} in advance, plus charges of {chargesAmount} {currency}.',
      'Le loyer est fixé à {rentAmount} {currency} ({rentAmountWords}), payable {paymentFrequency} et d’avance, charges en sus de {chargesAmount} {currency}.',
    ],
  ),
  article(
    ['Article 4 – Security deposit', 'Article 4 – Dépôt de garantie'],
    [
      'The renter pays a security deposit of {depositAmount} {currency} ({depositWords}). It is returned at the end of the lease, less any amounts owed.',
      'Le preneur verse un dépôt de garantie de {depositAmount} {currency} ({depositWords}), restitué en fin de bail déduction faite des sommes dues.',
    ],
  ),
  article(
    ['Article 5 – Fees', 'Article 5 – Frais'],
    [
      'Registration fees ({registrationRate}) and agency fees ({agencyRate}) are paid by {feesBorneBy}.',
      "Les frais d'enregistrement ({registrationRate}) et les honoraires d'agence ({agencyRate}) sont à la charge du {feesBorneBy}.",
    ],
  ),
  article(
    ['Article 6 – Obligations of the renter', 'Article 6 – Obligations du preneur'],
    [
      'The renter uses the property with care, pays the rent and charges on time, does not sublet without written consent, and returns the property in the condition received, normal wear excepted.',
      "Le preneur use du bien en bon père de famille, paie le loyer et les charges aux termes convenus, ne sous-loue pas sans accord écrit et restitue le bien dans l'état reçu, sauf usure normale.",
    ],
  ),
]

export const leaseSpec: DocSpec = {
  type: 'lease',
  group: 'leases',
  title: both('Lease agreement', 'Contrat de bail'),
  noteKey: 'templates.notes.leaseFrenchValues',
  fields: [
    field(
      'contractCode',
      'data.lease.contractCode',
      both('Lease No.', 'Contrat N°'),
      'text',
      'document',
    ),
    field('agencyName', 'data.agency.name', both('Agency', 'Agence'), 'text', 'agency'),
    field(
      'agencyLegalInfo',
      'data.agency.legalInfo',
      both('Legal form', 'Forme juridique'),
      'text',
      'agency',
    ),
    field(
      'agencyOffice',
      'data.agency.registeredOffice',
      both('Registered office', 'Siège social'),
      'text',
      'agency',
    ),
    field('agencyRccm', 'data.agency.rccm', both('Registration No.', 'RCCM'), 'text', 'agency'),
    field('agencyLicence', 'data.agency.agrement', both('Licence', 'Agrément'), 'text', 'agency'),
    field(
      'agencyRepresentative',
      'data.agency.representative',
      both('Represented by', 'Représentée par'),
      'text',
      'agency',
    ),
    field(
      'agencyRepresentativeTitle',
      'data.agency.representativeTitle',
      both('Capacity', 'Qualité'),
      'text',
      'agency',
    ),
    field('ownerName', 'data.owner.name', both('Lessor', 'Bailleur'), 'text', 'owner'),
    field('ownerCivility', 'data.owner.civility', both('Title', 'Civilité'), 'text', 'owner'),
    field('tenantName', 'data.tenant.name', both('Renter', 'Preneur'), 'text', 'renter'),
    field('tenantCivility', 'data.tenant.civility', both('Title', 'Civilité'), 'text', 'renter'),
    field(
      'tenantIdType',
      'data.tenant.idType',
      both('ID type', "Pièce d'identité"),
      'text',
      'renter',
    ),
    field(
      'tenantIdNumber',
      'data.tenant.idNumber',
      both('ID No.', 'N° de pièce'),
      'text',
      'renter',
    ),
    field('tenantPhone', 'data.tenant.phone', both('Phone', 'Téléphone'), 'text', 'renter'),
    field('tenantEmail', 'data.tenant.email', both('Email', 'E-mail'), 'text', 'renter'),
    field(
      'propertyDescription',
      'data.property.description',
      both('Property', 'Désignation'),
      'text',
      'property',
    ),
    field('propertyType', 'data.property.type', both('Type', 'Type'), 'text', 'property'),
    field('rooms', 'data.property.rooms', both('Rooms', 'Pièces'), 'text', 'property'),
    field(
      'propertyLocation',
      'data.property.location',
      both('Location', 'Situation'),
      'text',
      'property',
    ),
    field('usage', 'data.lease.usage', both('Use', 'Usage'), 'text', 'lease'),
    field('duration', 'data.lease.duration', both('Term', 'Durée'), 'text', 'lease'),
    field('startDate', 'data.lease.startDate', both('Start date', "Date d'effet"), 'text', 'lease'),
    field('endDate', 'data.lease.endDate', both('End date', "Date d'expiration"), 'text', 'lease'),
    field(
      'renewalClause',
      'data.lease.renewalClause',
      both('Renewal', 'Renouvellement'),
      'text',
      'lease',
    ),
    field(
      'rentAmount',
      'data.lease.rentAmount',
      both('Monthly rent', 'Loyer mensuel'),
      'amount',
      'lease',
    ),
    field(
      'rentAmountWords',
      'data.lease.rentAmountWords',
      both('Rent in words', 'Loyer en lettres'),
      'text',
      'lease',
    ),
    field(
      'chargesAmount',
      'data.lease.chargesAmount',
      both('Charges', 'Charges'),
      'amount',
      'lease',
    ),
    field('currency', 'data.lease.currency', both('Currency', 'Monnaie'), 'text', 'lease'),
    field(
      'paymentFrequency',
      'data.lease.paymentFrequency',
      both('Payable', 'Périodicité'),
      'text',
      'lease',
    ),
    field(
      'specialConditions',
      'data.lease.specialConditions',
      both('Special conditions', 'Conditions particulières'),
      'multiline',
      'lease',
    ),
    field(
      'depositAmount',
      'data.deposit.amount',
      both('Security deposit', 'Dépôt de garantie'),
      'amount',
      'amounts',
    ),
    field(
      'depositWords',
      'data.deposit.amountWords',
      both('Deposit in words', 'Dépôt en lettres'),
      'text',
      'amounts',
    ),
    field(
      'registrationRate',
      'data.fees.registrationRate',
      both('Registration fees', "Frais d'enregistrement"),
      'text',
      'amounts',
    ),
    field(
      'agencyRate',
      'data.fees.agencyRate',
      both('Agency fees', "Honoraires d'agence"),
      'text',
      'amounts',
    ),
    field(
      'feesBorneBy',
      'data.fees.borneBy',
      both('Fees paid by', 'Frais à la charge du'),
      'text',
      'amounts',
    ),
    field('place', 'data.execution.place', both('Made in', 'Fait à'), 'text', 'other'),
    field('copies', 'data.execution.copies', both('Copies', 'Exemplaires'), 'text', 'other'),
    field('signedOn', 'data.execution.date', both('Date', 'Date'), 'text', 'other'),
    field(
      'mention',
      'data.execution.mention',
      both('Handwritten mention', 'Mention manuscrite'),
      'text',
      'other',
    ),
  ],
  tables: [],
  lists: [],
  totals: [],
  place: 'place',
  date: 'signedOn',
  start(preset) {
    const s = sectionsFor(preset)
    return design('lease', preset, [
      s.header(),
      s.title(['contractCode'], 'center'),
      s.details(
        both('The lessor', 'Le bailleur'),
        ['ownerName', 'agencyName', 'agencyOffice', 'agencyRccm', 'agencyRepresentative'],
        1,
      ),
      s.details(
        both('The renter', 'Le preneur'),
        ['tenantName', 'tenantIdType', 'tenantIdNumber', 'tenantPhone', 'tenantEmail'],
        1,
      ),
      ...ARTICLES.map((a) => s.text(a.text, a.heading)),
      s.text(
        both(
          'Made in {copies}. Each party writes "{mention}" above its signature.',
          'Fait en {copies}. Chaque partie fait précéder sa signature de la mention « {mention} ».',
        ),
        both('', ''),
        'small',
      ),
      s.signature('two', both('The renter', 'Le preneur'), both('The lessor', 'Le bailleur')),
      s.footer(),
    ])
  },
  sample: { en: sample, fr: sampleFr },
}
