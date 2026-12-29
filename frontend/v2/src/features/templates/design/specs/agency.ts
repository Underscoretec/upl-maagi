/*
 * The agency block every document gets (agency_details.go TemplateData), for
 * the preview. The real one comes from the agency's legal details and
 * collection accounts at generation; the name follows the brand.
 */
export function sampleAgency(companyName?: string | null): Record<string, unknown> {
  const name = companyName?.trim() || 'Kouamé & Associés Immobilier'
  const bank = {
    kind: 'bank_transfer',
    label: 'Main account',
    is_primary: true,
    bank_name: 'BICICI',
    account_name: name.toUpperCase(),
    bank_code: 'CI006',
    branch_code: '01234',
    account_number: '000123456789',
    rib_key: '12',
    rib: 'CI006 01234 000123456789 12',
    iban: 'CI93 CI006 01234 000123456789 12',
    swift_code: 'BICICIAB',
  }
  const mobile = {
    kind: 'mobile_money',
    label: 'Orange Money',
    is_primary: false,
    provider: 'orange',
    phone: '+225 07 00 00 00 01',
  }
  return {
    name,
    legal_name: name,
    address: 'Cocody Riviera 3, Rue des Jardins, Abidjan',
    city: 'Abidjan',
    phone: '+225 27 22 41 00 00',
    email: 'contact@example.com',
    website: 'www.example.com',
    legal: {
      legal_form_label: 'SARL',
      rccm: 'CI-ABJ-2019-B-12345',
      ncc: '1912345A',
      registration_number: 'CI-ABJ-2019-B-12345',
      summary: 'SARL with a share capital of 10,000,000 FCFA',
      licence: '2019-045/MCLAU of 12/03/2019',
      line: 'SARL with a share capital of 10,000,000 FCFA · RCCM CI-ABJ-2019-B-12345 · NCC 1912345A · Licence 2019-045/MCLAU of 12/03/2019',
    },
    collection: { accounts: [bank, mobile], bank, mobile_money: [mobile] },
  }
}
