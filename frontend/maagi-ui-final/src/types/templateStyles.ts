/**
 * TypeScript interfaces for template style objects
 * Used by VisualStylePanel to manage template styling
 */

export interface TypographyStyle {
  fontFamily: string
  fontSize: string
  fontWeight: string
  lineHeight: string
  textAlign: 'left' | 'center' | 'right' | 'justify'
  letterSpacing?: string
  wordSpacing?: string
  textTransform?: 'none' | 'uppercase' | 'lowercase' | 'capitalize'
  textDecoration?: 'none' | 'underline' | 'overline' | 'line-through'
}

export interface ColorStyle {
  text: string
  background: string
  link: string
  heading?: string
  border?: string
  accent?: string
}

export interface GradientConfig {
  enabled: boolean
  type: 'linear' | 'radial'
  direction?: string // e.g., 'to right', '45deg', 'circle'
  colors: string[] // Array of color stops
  stops?: number[] // Optional stop positions (0-100)
}

export interface LayoutStyle {
  width: string
  height: string
  display: 'block' | 'flex' | 'grid' | 'inline' | 'inline-block'
  flexDirection?: 'row' | 'column' | 'row-reverse' | 'column-reverse'
  justifyContent?: 'flex-start' | 'flex-end' | 'center' | 'space-between' | 'space-around'
  alignItems?: 'flex-start' | 'flex-end' | 'center' | 'stretch' | 'baseline'
}

export interface SpacingValue {
  top: string
  right: string
  bottom: string
  left: string
}

export interface SpacingStyle {
  margin: SpacingValue
  padding: SpacingValue
}

export interface BorderStyle {
  width: string
  style: 'solid' | 'dashed' | 'dotted' | 'double' | 'none'
  color: string
  radius: string
}

export interface EffectStyle {
  boxShadow: string
  opacity: number
  transform?: string
}

export interface WatermarkConfig {
  enabled: boolean
  text: string
  position: 'center' | 'diagonal' | 'top-right' | 'top-left' | 'bottom-right' | 'bottom-left'
  opacity: number // 0-1
  color: string
  fontSize: string
  rotation: number // degrees for diagonal
}

export interface ElementStyles {
  h1?: Partial<TypographyStyle & { color?: string }>
  h2?: Partial<TypographyStyle & { color?: string }>
  h3?: Partial<TypographyStyle & { color?: string }>
  p?: Partial<TypographyStyle & { color?: string }>
  a?: Partial<{ color?: string; textDecoration?: string }>
}

export interface TableStyles {
  headerBackground?: string
  headerColor?: string
  borderColor?: string
  borderWidth?: string
  borderStyle?: 'solid' | 'dashed' | 'dotted' | 'none'
  alternatingRows?: boolean
  alternatingRowColor?: string
  cellPadding?: string
}

export interface ResponsiveBreakpoint {
  name: string
  maxWidth: string
  styles: Partial<TemplateStyleObject>
}

export interface ResponsiveStyles {
  enabled: boolean
  breakpoints?: ResponsiveBreakpoint[]
}

export interface PresetStyle {
  id: string
  name: string
  description?: string
  styles: Partial<TemplateStyleObject>
  createdAt?: string
  updatedAt?: string
}

export interface TemplateStyleObject {
  typography: TypographyStyle
  colors: ColorStyle
  layout: LayoutStyle
  spacing: SpacingStyle
  borders: BorderStyle
  effects: EffectStyle
  watermark: WatermarkConfig
  elements?: ElementStyles
  table?: TableStyles
  gradient?: GradientConfig
  responsive?: ResponsiveStyles
}

/**
 * Default style object with sensible defaults
 */
export const defaultStyleObject: TemplateStyleObject = {
  typography: {
    fontFamily: 'Arial, Helvetica, sans-serif',
    fontSize: '12px',
    fontWeight: '400',
    lineHeight: '1.4',
    textAlign: 'left',
    letterSpacing: 'normal',
    wordSpacing: 'normal',
    textTransform: 'none',
    textDecoration: 'none',
  },
  colors: {
    text: '#000000',
    background: '#ffffff',
    link: '#0066cc',
    heading: '#000000',
    border: '#e5e7eb',
    accent: '#60A5FA',
  },
  layout: {
    width: '100%',
    height: 'auto',
    display: 'block',
  },
  spacing: {
    margin: { top: '0', right: '0', bottom: '0', left: '0' },
    padding: { top: '0', right: '0', bottom: '0', left: '0' },
  },
  borders: {
    width: '0',
    style: 'none',
    color: '#000000',
    radius: '0',
  },
  effects: {
    boxShadow: 'none',
    opacity: 1,
  },
  watermark: {
    enabled: false,
    text: 'DRAFT',
    position: 'diagonal',
    opacity: 0.3,
    color: '#999999',
    fontSize: '48px',
    rotation: -45,
  },
  elements: {},
  table: {
    headerBackground: '#f3f4f6',
    headerColor: '#000000',
    borderColor: '#e5e7eb',
    borderWidth: '1px',
    borderStyle: 'solid',
    alternatingRows: false,
    alternatingRowColor: '#f9fafb',
    cellPadding: '8px',
  },
  gradient: {
    enabled: false,
    type: 'linear',
    direction: 'to right',
    colors: ['#ffffff', '#f3f4f6'],
    stops: [0, 100],
  },
  responsive: {
    enabled: false,
    breakpoints: [],
  },
}

