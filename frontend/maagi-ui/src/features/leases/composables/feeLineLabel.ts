import { useI18n } from 'vue-i18n'

// Server line descriptions are in the document language (e.g. French for CI). On screen, a line is
// labelled in the UI language: the agency's own catalog wording for that locale first, then the app
// glossary for codes outside the catalog (deposit, advance rent), and custom lines keep their text.
const GLOSSARY_KEYS = (code: string) => [
  `leases.createForm.panel.lineNames.${code}`,
  `configuration.firstInvoice.feeNames.${code}`,
]

export function useFeeLineLabel() {
  const { t, te, locale } = useI18n()
  return (code: string, fallback?: string | null, translations?: Record<string, string> | null): string => {
    const own = translations?.[String(locale.value)]?.trim()
    if (own) return own
    for (const key of GLOSSARY_KEYS(code)) if (te(key)) return t(key)
    return fallback || code
  }
}
