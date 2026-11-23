import { computed } from 'vue'
import { useTranslation } from 'i18next-vue'
import {
  formatDate,
  formatDateLong,
  formatDateTime,
  formatNumber,
  formatCurrencyCustom,
  formatPercent,
  formatRelativeTime,
  getCurrencySymbol,
  getCurrencyCode,
} from '../i18n/formatters'

/**
 * Composable for locale-aware formatting
 *
 * @example
 * const { date, currency, number } = useFormatting()
 *
 * {{ date(new Date()) }}           // "10/27/2025" or "27/10/2025"
 * {{ currency(1234.56) }}          // "$1,234.56" or "1 234,56 Fr"
 * {{ number(1234567.89) }}          // "1,234,567.89" or "1 234 567,89"
 */
export function useFormatting() {
  const { i18next } = useTranslation()
  const locale = computed(() => i18next.language)

  const date = (d: Date | string) => formatDate(d, locale.value)
  const dateLong = (d: Date | string) => formatDateLong(d, locale.value)
  const dateTime = (d: Date | string) => formatDateTime(d, locale.value)
  const timeShort = (d: Date | string) => {
    const dateObj = typeof d === 'string' ? new Date(d) : d
    return new Intl.DateTimeFormat(locale.value, {
      hour: '2-digit',
      minute: '2-digit',
    }).format(dateObj)
  }
  const number = (n: number) => formatNumber(n, locale.value)
  const currency = (n: number) => formatCurrencyCustom(n, locale.value)
  const percent = (n: number) => formatPercent(n, locale.value)
  const relativeTime = (d: Date) => formatRelativeTime(d, locale.value)

  const currencySymbol = computed(() => getCurrencySymbol(locale.value))
  const currencyCode = computed(() => getCurrencyCode(locale.value))

  return {
    // Locale from i18next
    locale,

    // Date formatting
    date,
    dateLong,
    dateTime,
    timeShort,
    relativeTime,

    // Number formatting
    number,
    currency,
    percent,

    // Currency info
    currencySymbol,
    currencyCode,

    // Helper to get current locale's name
    localeName: computed(() => {
      return locale.value === 'fr' ? 'Français' : 'English'
    }),
  }
}
