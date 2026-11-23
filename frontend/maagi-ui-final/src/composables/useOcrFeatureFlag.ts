/**
 * useOcrFeatureFlag — decides whether OCR-related UI should be rendered.
 *
 * Source of truth: a single runtime probe of `/api/v1/ocr/cache`.
 *   - If the backend answers 404 `feature_disabled` (or the probe fails), we
 *     treat OCR as unavailable and the UI degrades to a plain file
 *     attachment with no auto-fill copy.
 *   - If the backend answers anything else (400 validation, 404 cache-miss,
 *     200), OCR is live and the UI surfaces the scan-to-fill affordances.
 *
 * The previous build-time `VITE_OCR_ENABLED` env flag was removed — the
 * probe alone is reliable, and forcing every environment to manage an env
 * var added friction for no benefit. The probe response is cached at module
 * scope so we only hit the endpoint once per page load.
 *
 * Usage:
 *   const { isEnabled, isReady } = useOcrFeatureFlag()
 *   // <OCRUploader v-if="isEnabled" ... />
 */
import { ref, computed, onMounted } from 'vue'
import { ocrApi } from '@/services/ocrApi'

// Cached across component mounts so we don't probe repeatedly.
const probeResult = ref<boolean | null>(null)
let probePromise: Promise<void> | null = null

async function runProbe(): Promise<void> {
  if (probePromise) return probePromise
  probePromise = ocrApi
    .probeEnabled()
    .then((ok) => {
      probeResult.value = ok
    })
    .catch(() => {
      // Conservative: any unexpected failure = treat OCR as unavailable.
      probeResult.value = false
    })
  return probePromise
}

/**
 * Forces OCR off for the rest of the session. Called by extract consumers
 * after they see `OcrServiceUnavailableError` so the UI hides OCR affordances
 * immediately instead of letting the next file trigger another doomed call.
 * The flag is module-scoped, so all consumers (cheque modal, receipt
 * uploader, etc.) react in lock-step.
 */
export function markOcrUnavailable() {
  probeResult.value = false
  probePromise = Promise.resolve()
}

export function useOcrFeatureFlag() {
  const ready = ref(probeResult.value !== null)

  onMounted(async () => {
    if (probeResult.value !== null) {
      ready.value = true
      return
    }
    await runProbe()
    ready.value = true
  })

  const isEnabled = computed(() => probeResult.value === true)
  const isReady = computed(() => ready.value)

  return { isEnabled, isReady, markUnavailable: markOcrUnavailable }
}

/** Test-only helper: forces the probe result without touching the network. */
export function __setOcrProbeResult(value: boolean | null) {
  probeResult.value = value
  probePromise = value === null ? null : Promise.resolve()
}
