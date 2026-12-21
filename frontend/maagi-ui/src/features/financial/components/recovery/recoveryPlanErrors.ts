type Translate = (key: string) => string
type Exists = (key: string) => boolean

/** A translated sentence for a recovery plan error code (never the code itself). */
export function recoveryPlanError(t: Translate, te: Exists, code: string): string {
  const key = `paymentCenter.recovery.errors.${code}`
  return code && te(key) ? t(key) : t('paymentCenter.recovery.errors.generic')
}
