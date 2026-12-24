/** Ready-made colours. They are data saved with the brand, not theme tokens. */
export const PRESET_COLORS = [
  '#1a73e8',
  '#1e3a8a',
  '#0f766e',
  '#2f6b5e',
  '#15803d',
  '#a16207',
  '#c2410c',
  '#b42727',
  '#be185d',
  '#7c3aed',
  '#334155',
  '#171717',
]

/** Sets of three colours that go well together. */
export const BRAND_THEMES = [
  { key: 'ocean', primary_color: '#1a73e8', secondary_color: '#1e3a8a', accent_color: '#0891b2' },
  { key: 'forest', primary_color: '#2f6b5e', secondary_color: '#1f2937', accent_color: '#a16207' },
  { key: 'brick', primary_color: '#b42727', secondary_color: '#212121', accent_color: '#c2410c' },
  { key: 'plum', primary_color: '#7c3aed', secondary_color: '#312e81', accent_color: '#be185d' },
  { key: 'slate', primary_color: '#334155', secondary_color: '#0f172a', accent_color: '#0f766e' },
  { key: 'sunset', primary_color: '#c2410c', secondary_color: '#431407', accent_color: '#d97706' },
] as const
