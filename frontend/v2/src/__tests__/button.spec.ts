import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'

import { badgeVariants } from '@/components/ui/badge'
import { Button, buttonVariants } from '@/components/ui/button'

const css = (variant: Parameters<typeof buttonVariants>[0]) => buttonVariants(variant)

describe('Button', () => {
  it('keeps the normal radius unless a screen opts into the pill', () => {
    const plain = mount(Button, { slots: { default: 'Save' } })
    expect(plain.attributes('data-shape')).toBe('default')
    const pill = mount(Button, { props: { shape: 'pill' }, slots: { default: 'Save' } })
    expect(pill.attributes('data-shape')).toBe('pill')
  })

  it('takes the pill radius from the --radius-button token for every size', () => {
    // Applied through [data-shape=pill], so it wins over each size's own radius.
    for (const size of ['xs', 'sm', 'default', 'lg', 'icon', 'icon-sm'] as const) {
      expect(css({ size })).toContain('data-[shape=pill]:rounded-(--radius-button)')
    }
  })

  it('has the Figma outline variants, built only from tokens', () => {
    for (const variant of ['outline-primary', 'outline-destructive'] as const) {
      const classes = css({ variant })
      expect(classes).toMatch(/border-(primary-accent|destructive-accent)\b/)
      expect(classes).not.toMatch(/#[0-9a-f]{3,8}|\b(red|teal|green|blue|white|black)-\d{2,3}\b/i)
    }
    expect(css({ variant: 'outline-primary' })).toContain('text-primary-accent')
    expect(css({ variant: 'outline-destructive' })).toContain('text-destructive-accent')
    const solid = css({ variant: 'solid-primary' })
    expect(solid).toContain('bg-primary-accent')
    expect(solid).toContain('text-primary-accent-foreground')
  })
})

describe('Badge tag variants', () => {
  it('use only the tag tokens', () => {
    for (const variant of [
      'tag-violet',
      'tag-info',
      'tag-warning',
      'tag-success',
      'tag-danger',
    ] as const) {
      const classes = badgeVariants({ variant })
      expect(classes).toContain(`bg-${variant}`)
      expect(classes).toContain(`text-${variant}-foreground`)
      expect(classes).not.toMatch(/#[0-9a-f]{3,8}/i)
    }
  })
})
