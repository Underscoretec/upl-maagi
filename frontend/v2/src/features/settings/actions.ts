import type { InjectionKey, ShallowRef } from 'vue'

/** The place on the tab row where the open tab puts its own buttons. */
export const SETTINGS_ACTIONS: InjectionKey<Readonly<ShallowRef<HTMLElement | null>>> =
  Symbol('settings-actions')
