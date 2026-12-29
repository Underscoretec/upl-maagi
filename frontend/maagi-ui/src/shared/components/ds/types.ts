import type { Component } from 'vue'

export type DsButtonVariant = 'primary' | 'secondary' | 'ghost' | 'danger'
export type DsSize = 'sm' | 'md'

export type DsStatusTone = 'neutral' | 'info' | 'success' | 'warning' | 'danger'
export const DS_CATEGORY_TONES = ['blue', 'violet', 'teal', 'amber', 'rose', 'emerald', 'orange', 'slate'] as const
export type DsCategoryTone = (typeof DS_CATEGORY_TONES)[number]
export type DsBadgeTone = DsStatusTone | DsCategoryTone

export interface DsTabItem {
  value: string
  label: string
  count?: number
  /** Optional leading icon component (rendered aria-hidden, 16 px). */
  icon?: Component
  disabled?: boolean
}

/** Injected by DsField so a DsInput (or any control) can pick up id / aria wiring. */
export interface DsFieldContext {
  id: string
  describedBy: string | undefined
  invalid: boolean
}
export const DS_FIELD_KEY = Symbol('ds-field') as symbol
