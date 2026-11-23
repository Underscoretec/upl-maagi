/**
 * useCountries — single source of truth for the country list the app
 * shows in dropdowns, pickers, and formatted displays.
 *
 * Consolidates three previously-duplicated `COUNTRY_NAMES` maps
 * (CustomizationsSchemasView.vue, PropertyForm.vue,
 * PropertyBasicsForm.vue) into one composable. Adds dial codes and
 * flag emojis so the PhoneInput's country picker can render a proper
 * flag + `+225` chip.
 *
 * Static bundled list — no API call. Countries listed here are the
 * ones MAAGI supports directly today plus common expat / diaspora
 * destinations for existing tenants (CI, SN, FR). Extending the list
 * is a one-line addition; there's no reason to gate it behind an
 * endpoint until per-tenant country visibility becomes a real
 * requirement.
 */

import { computed, type Ref } from 'vue'
// The project's vue-i18n type params narrow `locale` to a specific string
// literal. We only care about the "fr" vs "en" distinction, so treat it
// as a plain string via a local narrowing helper below.
import { useI18n } from 'vue-i18n'

/** One country entry — ISO 3166-1 alpha-2 as the stable identifier. */
export interface Country {
  /** ISO 3166-1 alpha-2 (e.g. "CI"). Stable across renames/i18n. */
  iso2: string
  /** E.164 dial code with leading + (e.g. "+225"). */
  dialCode: string
  /** Localized display names. */
  name: { en: string; fr: string }
  /** Unicode flag emoji. */
  flag: string
}

/**
 * The country registry. Sorted by iso2 for stability — callers that
 * need a display-sorted list use `sortedCountries`. Adding a country
 * = one entry here.
 *
 * Coverage rationale:
 *  - West Africa (BJ/BF/CI/GH/GN/ML/NE/NG/SL/SN/TG) — primary market
 *    + neighbours where Ivorian / Senegalese agencies routinely have
 *    contacts.
 *  - Europe (BE/CH/DE/ES/FR/GB/IT/NL/PT) — diaspora destinations.
 *  - North Africa (DZ/MA/TN/EG) — francophone / expat corridors.
 *  - Americas (CA/US) — pre-existing entries in the old duplicates.
 *  - Kenya / South Africa (KE/ZA) — anglophone Africa.
 */
export const COUNTRIES: Country[] = [
  { iso2: 'BE', dialCode: '+32',  name: { en: 'Belgium',        fr: 'Belgique' },        flag: '🇧🇪' },
  { iso2: 'BF', dialCode: '+226', name: { en: 'Burkina Faso',   fr: 'Burkina Faso' },     flag: '🇧🇫' },
  { iso2: 'BJ', dialCode: '+229', name: { en: 'Benin',          fr: 'Bénin' },            flag: '🇧🇯' },
  { iso2: 'CA', dialCode: '+1',   name: { en: 'Canada',         fr: 'Canada' },           flag: '🇨🇦' },
  { iso2: 'CH', dialCode: '+41',  name: { en: 'Switzerland',    fr: 'Suisse' },           flag: '🇨🇭' },
  { iso2: 'CI', dialCode: '+225', name: { en: "Côte d'Ivoire",  fr: "Côte d'Ivoire" },   flag: '🇨🇮' },
  { iso2: 'DE', dialCode: '+49',  name: { en: 'Germany',        fr: 'Allemagne' },        flag: '🇩🇪' },
  { iso2: 'DZ', dialCode: '+213', name: { en: 'Algeria',        fr: 'Algérie' },          flag: '🇩🇿' },
  { iso2: 'EG', dialCode: '+20',  name: { en: 'Egypt',          fr: 'Égypte' },           flag: '🇪🇬' },
  { iso2: 'ES', dialCode: '+34',  name: { en: 'Spain',          fr: 'Espagne' },          flag: '🇪🇸' },
  { iso2: 'FR', dialCode: '+33',  name: { en: 'France',         fr: 'France' },           flag: '🇫🇷' },
  { iso2: 'GB', dialCode: '+44',  name: { en: 'United Kingdom', fr: 'Royaume-Uni' },      flag: '🇬🇧' },
  { iso2: 'GH', dialCode: '+233', name: { en: 'Ghana',          fr: 'Ghana' },            flag: '🇬🇭' },
  { iso2: 'GN', dialCode: '+224', name: { en: 'Guinea',         fr: 'Guinée' },           flag: '🇬🇳' },
  { iso2: 'IT', dialCode: '+39',  name: { en: 'Italy',          fr: 'Italie' },           flag: '🇮🇹' },
  { iso2: 'KE', dialCode: '+254', name: { en: 'Kenya',          fr: 'Kenya' },            flag: '🇰🇪' },
  { iso2: 'MA', dialCode: '+212', name: { en: 'Morocco',        fr: 'Maroc' },            flag: '🇲🇦' },
  { iso2: 'ML', dialCode: '+223', name: { en: 'Mali',           fr: 'Mali' },             flag: '🇲🇱' },
  { iso2: 'NE', dialCode: '+227', name: { en: 'Niger',          fr: 'Niger' },            flag: '🇳🇪' },
  { iso2: 'NG', dialCode: '+234', name: { en: 'Nigeria',        fr: 'Nigéria' },          flag: '🇳🇬' },
  { iso2: 'NL', dialCode: '+31',  name: { en: 'Netherlands',    fr: 'Pays-Bas' },         flag: '🇳🇱' },
  { iso2: 'PT', dialCode: '+351', name: { en: 'Portugal',       fr: 'Portugal' },         flag: '🇵🇹' },
  { iso2: 'SL', dialCode: '+232', name: { en: 'Sierra Leone',   fr: 'Sierra Leone' },     flag: '🇸🇱' },
  { iso2: 'SN', dialCode: '+221', name: { en: 'Senegal',        fr: 'Sénégal' },          flag: '🇸🇳' },
  { iso2: 'TG', dialCode: '+228', name: { en: 'Togo',           fr: 'Togo' },             flag: '🇹🇬' },
  { iso2: 'TN', dialCode: '+216', name: { en: 'Tunisia',        fr: 'Tunisie' },          flag: '🇹🇳' },
  { iso2: 'US', dialCode: '+1',   name: { en: 'United States',  fr: 'États-Unis' },       flag: '🇺🇸' },
  { iso2: 'ZA', dialCode: '+27',  name: { en: 'South Africa',   fr: 'Afrique du Sud' },   flag: '🇿🇦' },
]

// Precomputed lookup maps — build once at module load so hot paths
// (rendering the same picker every keystroke) don't rebuild them.
const BY_ISO2 = new Map<string, Country>(COUNTRIES.map((c) => [c.iso2, c]))

// Dial-code → country list (US + CA both share "+1"; +1 alone maps to
// the first entry we defined, which is CA per sort order).
const BY_DIAL_CODE = COUNTRIES.reduce<Map<string, Country[]>>((acc, c) => {
  const list = acc.get(c.dialCode) ?? []
  list.push(c)
  acc.set(c.dialCode, list)
  return acc
}, new Map())

/**
 * The composable. Returns the raw list, lookups, and a locale-sorted
 * variant for display.
 *
 *   const { countries, sortedCountries, getByIso, getByDialCode, displayName } = useCountries()
 */
export function useCountries() {
  const i18n = tryUseI18n()

  /** Locale-aware alphabetical sort — English uses ASCII, French folds
   *  accents. Uses Intl.Collator for stability across browsers. */
  const sortedCountries = computed<Country[]>(() => {
    const locale = activeLocale()
    const collator = new Intl.Collator(locale === 'fr' ? 'fr-FR' : 'en-US', { sensitivity: 'base' })
    return [...COUNTRIES].sort((a, b) => collator.compare(a.name[locale], b.name[locale]))
  })

  /** Return the country entry for an ISO2 code, or undefined. */
  function getByIso(iso2: string): Country | undefined {
    return BY_ISO2.get(iso2.toUpperCase())
  }

  /** Return the first country matching a dial code (e.g. "+225" → CI).
   *  When two countries share a dial code (+1 → US & CA), returns the
   *  first one by ISO2 — callers that need disambiguation (Canadian vs
   *  US operator entering a Canadian number) can look up by ISO2 instead. */
  function getByDialCode(dialCode: string): Country | undefined {
    return BY_DIAL_CODE.get(dialCode)?.[0]
  }

  /** Return every country matching a dial code (useful for +1 = US/CA). */
  function getAllByDialCode(dialCode: string): Country[] {
    return BY_DIAL_CODE.get(dialCode) ?? []
  }

  /** Localized display name. Falls back to English when the requested
   *  locale isn't populated. */
  function displayName(country: Country | undefined, locale?: 'en' | 'fr'): string {
    if (!country) return '—'
    const resolvedLocale = locale ?? activeLocale()
    return country.name[resolvedLocale] ?? country.name.en
  }

  /** Normalize vue-i18n's typed `locale` down to the two we support. */
  function activeLocale(): 'en' | 'fr' {
    const raw = String(i18n?.locale.value ?? 'en')
    return raw === 'fr' ? 'fr' : 'en'
  }

  return {
    countries: COUNTRIES,
    sortedCountries: sortedCountries as Ref<Country[]>,
    getByIso,
    getByDialCode,
    getAllByDialCode,
    displayName,
  }
}

/** vue-i18n's `useI18n` throws when called outside a component setup.
 *  This composable is safe to call from services / utilities where no
 *  i18n scope exists — it just falls back to English in that case. */
function tryUseI18n(): ReturnType<typeof useI18n> | null {
  try {
    return useI18n()
  } catch {
    return null
  }
}
