/**
 * CSS validation utilities for template styles
 * Provides validation, error reporting, and sanitization
 */

export interface CssValidationError {
  line?: number
  column?: number
  property?: string
  value?: string
  message: string
  severity: 'error' | 'warning' | 'info'
}

export interface CssValidationResult {
  valid: boolean
  errors: CssValidationError[]
  warnings: CssValidationError[]
}

/**
 * Validate CSS string for syntax and security issues
 */
export function validateCss(css: string): CssValidationResult {
  const errors: CssValidationError[] = []
  const warnings: CssValidationError[] = []

  if (!css || !css.trim()) {
    return { valid: true, errors: [], warnings: [] }
  }

  // Check for dangerous CSS patterns
  const dangerousPatterns = [
    {
      pattern: /expression\s*\(/gi,
      message: 'CSS expressions are not allowed (security risk)',
      severity: 'error' as const,
    },
    {
      pattern: /javascript\s*:/gi,
      message: 'JavaScript URLs are not allowed (security risk)',
      severity: 'error' as const,
    },
    {
      pattern: /@import/gi,
      message: '@import rules are not allowed (security risk)',
      severity: 'error' as const,
    },
    {
      pattern: /behavior\s*:/gi,
      message: 'IE behaviors are not allowed',
      severity: 'warning' as const,
    },
    {
      pattern: /-moz-binding/gi,
      message: 'Mozilla bindings are not allowed (security risk)',
      severity: 'error' as const,
    },
  ]

  dangerousPatterns.forEach(({ pattern, message, severity }) => {
    const matches = css.match(pattern)
    if (matches) {
      const error: CssValidationError = {
        message,
        severity,
      }
      if (severity === 'error') {
        errors.push(error)
      } else {
        warnings.push(error)
      }
    }
  })

  // Check for basic CSS syntax (simple validation)
  const openBraces = (css.match(/\{/g) || []).length
  const closeBraces = (css.match(/\}/g) || []).length

  if (openBraces !== closeBraces) {
    errors.push({
      message: `Mismatched braces: ${openBraces} opening, ${closeBraces} closing`,
      severity: 'error',
    })
  }

  // Check for unclosed strings
  const singleQuotes = (css.match(/'/g) || []).length
  const doubleQuotes = (css.match(/"/g) || []).length

  if (singleQuotes % 2 !== 0) {
    warnings.push({
      message: 'Possible unclosed single quote',
      severity: 'warning',
    })
  }

  if (doubleQuotes % 2 !== 0) {
    warnings.push({
      message: 'Possible unclosed double quote',
      severity: 'warning',
    })
  }

  // Validate color values
  const colorPattern = /color:\s*([^;]+)/gi
  let match
  while ((match = colorPattern.exec(css)) !== null) {
    const colorValue = match[1]?.trim()
    if (!colorValue) continue
    if (
      !isValidColor(colorValue) &&
      !colorValue.startsWith('var(') &&
      !colorValue.startsWith('rgb(') &&
      !colorValue.startsWith('rgba(') &&
      !colorValue.startsWith('hsl(') &&
      !colorValue.startsWith('hsla(')
    ) {
      warnings.push({
        message: `Potentially invalid color value: ${colorValue}`,
        severity: 'warning',
        property: 'color',
        value: colorValue,
      })
    }
  }

  return {
    valid: errors.length === 0,
    errors,
    warnings,
  }
}

/**
 * Check if a color value is valid
 */
function isValidColor(color: string): boolean {
  // Hex colors
  if (/^#([0-9A-Fa-f]{3}|[0-9A-Fa-f]{6})$/.test(color)) return true

  // Named colors (basic set)
  const namedColors = [
    'black',
    'white',
    'red',
    'green',
    'blue',
    'yellow',
    'cyan',
    'magenta',
    'transparent',
    'currentColor',
    'inherit',
    'initial',
    'unset',
  ]
  if (namedColors.includes(color.toLowerCase())) return true

  return false
}

/**
 * Sanitize CSS by removing dangerous patterns
 */
export function sanitizeCss(css: string): string {
  if (!css || !css.trim()) return ''

  const sanitized = css
    .replace(/expression\s*\(/gi, '') // Remove IE expressions
    .replace(/javascript\s*:/gi, '') // Remove javascript: URLs
    .replace(/@import[^;]*;?/gi, '') // Remove @import
    .replace(/behavior\s*:[^;]*;?/gi, '') // Remove IE behaviors
    .replace(/-moz-binding[^;]*;?/gi, '') // Remove Mozilla bindings
    .replace(/url\s*\(\s*['"]?javascript:/gi, '') // Remove javascript: in URLs

  return sanitized.trim()
}

/**
 * Format CSS with proper indentation
 */
export function formatCss(css: string): string {
  if (!css || !css.trim()) return ''

  let formatted = css
    .replace(/\s*\{\s*/g, ' {\n  ')
    .replace(/\s*\}\s*/g, '\n}\n')
    .replace(/\s*;\s*/g, ';\n  ')
    .replace(/\n\s*\n+/g, '\n')
    .trim()

  // Clean up extra newlines
  formatted = formatted.replace(/\n{3,}/g, '\n\n')

  return formatted
}

/**
 * Minify CSS by removing unnecessary whitespace
 */
export function minifyCss(css: string): string {
  if (!css || !css.trim()) return ''

  return css
    .replace(/\/\*[\s\S]*?\*\//g, '') // Remove comments
    .replace(/\s+/g, ' ') // Replace multiple spaces with single space
    .replace(/\s*\{\s*/g, '{') // Remove spaces around braces
    .replace(/\s*\}\s*/g, '}')
    .replace(/\s*:\s*/g, ':') // Remove spaces around colons
    .replace(/\s*;\s*/g, ';') // Remove spaces around semicolons
    .replace(/\s*,\s*/g, ',') // Remove spaces around commas
    .trim()
}

/**
 * Extract CSS custom properties (CSS variables)
 */
export function extractCssVariables(css: string): Record<string, string> {
  const variables: Record<string, string> = {}
  const varPattern = /--([\w-]+)\s*:\s*([^;]+);/g
  let match

  while ((match = varPattern.exec(css)) !== null) {
    const [, name, value] = match
    if (name && value) {
      variables[name] = value.trim()
    }
  }

  return variables
}

/**
 * Validate CSS property value
 */
export function validateCssProperty(property: string, value: string): CssValidationError | null {
  // Basic validation for common properties
  const validators: Record<string, (val: string) => boolean> = {
    color: (val) => isValidColor(val) || val.startsWith('rgb') || val.startsWith('var('),
    'font-size': (val) => /^(\d+(\.\d+)?(px|em|rem|%)|small|medium|large)$/i.test(val),
    'font-weight': (val) =>
      /^(normal|bold|bolder|lighter|\d{1,3}|inherit|initial|unset)$/i.test(val),
    'text-align': (val) => /^(left|right|center|justify|inherit|initial|unset)$/i.test(val),
  }

  const validator = validators[property.toLowerCase()]
  if (validator && !validator(value)) {
    return {
      message: `Invalid value for ${property}: ${value}`,
      severity: 'warning',
      property,
      value,
    }
  }

  return null
}
