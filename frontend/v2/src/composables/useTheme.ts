import { useColorMode } from '@vueuse/core'

export type ThemePreference = 'light' | 'dark' | 'auto'

/** Must match the key read by the inline script in index.html (prevents a flash of the wrong theme). */
export const THEME_STORAGE_KEY = 'maagi.theme'

/**
 * Light / dark / follow-the-system theme. Toggles the `dark` class on <html>,
 * which switches the shadcn CSS variables in src/assets/main.css.
 */
export function useTheme() {
  const mode = useColorMode({
    storageKey: THEME_STORAGE_KEY,
    initialValue: 'auto',
    disableTransition: true,
  })

  return {
    /** What the user picked: light, dark or auto (system). Writable. */
    preference: mode.store,
    /** What is actually shown: light or dark. */
    resolved: mode.state,
  }
}
