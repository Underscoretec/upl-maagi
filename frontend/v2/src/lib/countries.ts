/**
 * Countries the phone picker offers (same list as the old app's
 * useCountries): West Africa first market and neighbours, diaspora Europe,
 * North Africa, the Americas, Kenya and South Africa.
 */
export interface Country {
  /** ISO 3166-1 alpha-2, e.g. "CI". */
  iso2: string
  /** E.164 dial code, e.g. "+225". */
  dialCode: string
  name: { en: string; fr: string }
  flag: string
}

export const COUNTRIES: readonly Country[] = [
  { iso2: 'BE', dialCode: '+32', name: { en: 'Belgium', fr: 'Belgique' }, flag: '🇧🇪' },
  { iso2: 'BF', dialCode: '+226', name: { en: 'Burkina Faso', fr: 'Burkina Faso' }, flag: '🇧🇫' },
  { iso2: 'BJ', dialCode: '+229', name: { en: 'Benin', fr: 'Bénin' }, flag: '🇧🇯' },
  { iso2: 'CA', dialCode: '+1', name: { en: 'Canada', fr: 'Canada' }, flag: '🇨🇦' },
  { iso2: 'CH', dialCode: '+41', name: { en: 'Switzerland', fr: 'Suisse' }, flag: '🇨🇭' },
  { iso2: 'CI', dialCode: '+225', name: { en: "Côte d'Ivoire", fr: "Côte d'Ivoire" }, flag: '🇨🇮' },
  { iso2: 'DE', dialCode: '+49', name: { en: 'Germany', fr: 'Allemagne' }, flag: '🇩🇪' },
  { iso2: 'DZ', dialCode: '+213', name: { en: 'Algeria', fr: 'Algérie' }, flag: '🇩🇿' },
  { iso2: 'EG', dialCode: '+20', name: { en: 'Egypt', fr: 'Égypte' }, flag: '🇪🇬' },
  { iso2: 'ES', dialCode: '+34', name: { en: 'Spain', fr: 'Espagne' }, flag: '🇪🇸' },
  { iso2: 'FR', dialCode: '+33', name: { en: 'France', fr: 'France' }, flag: '🇫🇷' },
  { iso2: 'GB', dialCode: '+44', name: { en: 'United Kingdom', fr: 'Royaume-Uni' }, flag: '🇬🇧' },
  { iso2: 'GH', dialCode: '+233', name: { en: 'Ghana', fr: 'Ghana' }, flag: '🇬🇭' },
  { iso2: 'GN', dialCode: '+224', name: { en: 'Guinea', fr: 'Guinée' }, flag: '🇬🇳' },
  { iso2: 'IT', dialCode: '+39', name: { en: 'Italy', fr: 'Italie' }, flag: '🇮🇹' },
  { iso2: 'KE', dialCode: '+254', name: { en: 'Kenya', fr: 'Kenya' }, flag: '🇰🇪' },
  { iso2: 'MA', dialCode: '+212', name: { en: 'Morocco', fr: 'Maroc' }, flag: '🇲🇦' },
  { iso2: 'ML', dialCode: '+223', name: { en: 'Mali', fr: 'Mali' }, flag: '🇲🇱' },
  { iso2: 'NE', dialCode: '+227', name: { en: 'Niger', fr: 'Niger' }, flag: '🇳🇪' },
  { iso2: 'NG', dialCode: '+234', name: { en: 'Nigeria', fr: 'Nigéria' }, flag: '🇳🇬' },
  { iso2: 'NL', dialCode: '+31', name: { en: 'Netherlands', fr: 'Pays-Bas' }, flag: '🇳🇱' },
  { iso2: 'PT', dialCode: '+351', name: { en: 'Portugal', fr: 'Portugal' }, flag: '🇵🇹' },
  { iso2: 'SL', dialCode: '+232', name: { en: 'Sierra Leone', fr: 'Sierra Leone' }, flag: '🇸🇱' },
  { iso2: 'SN', dialCode: '+221', name: { en: 'Senegal', fr: 'Sénégal' }, flag: '🇸🇳' },
  { iso2: 'TG', dialCode: '+228', name: { en: 'Togo', fr: 'Togo' }, flag: '🇹🇬' },
  { iso2: 'TN', dialCode: '+216', name: { en: 'Tunisia', fr: 'Tunisie' }, flag: '🇹🇳' },
  { iso2: 'US', dialCode: '+1', name: { en: 'United States', fr: 'États-Unis' }, flag: '🇺🇸' },
  { iso2: 'ZA', dialCode: '+27', name: { en: 'South Africa', fr: 'Afrique du Sud' }, flag: '🇿🇦' },
]

const BY_ISO2 = new Map(COUNTRIES.map((c) => [c.iso2, c]))

export function countryByIso(iso2?: string): Country | undefined {
  return iso2 ? BY_ISO2.get(iso2.toUpperCase()) : undefined
}

/** The first country with this dial code (+1 → Canada, as in the old app). */
export function countryByDialCode(dialCode?: string): Country | undefined {
  return dialCode ? COUNTRIES.find((c) => c.dialCode === dialCode) : undefined
}

export function countryName(c: Country, locale: string): string {
  return locale.startsWith('fr') ? c.name.fr : c.name.en
}

/** The list sorted by name in the reader's language. */
export function sortedCountries(locale: string): Country[] {
  const lang = locale.startsWith('fr') ? 'fr' : 'en'
  const collator = new Intl.Collator(lang, { sensitivity: 'base' })
  return [...COUNTRIES].sort((a, b) => collator.compare(a.name[lang], b.name[lang]))
}
