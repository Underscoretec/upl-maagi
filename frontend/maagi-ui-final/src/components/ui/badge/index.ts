import type { VariantProps } from 'class-variance-authority'
import { cva } from 'class-variance-authority'

export { default as Badge } from './Badge.vue'

export const badgeVariants = cva(
  'inline-flex items-center justify-center rounded-xl border px-2.5 py-1 text-xs font-medium font-sans w-fit whitespace-nowrap shrink-0 [&>svg]:size-3 gap-1 [&>svg]:pointer-events-none transition-[color,box-shadow] overflow-hidden',
  {
    variants: {
      variant: {
        default: 'border-transparent bg-primary-700 text-white [a&]:hover:bg-primary-700',
        secondary: 'border-transparent bg-zinc-100 text-zinc-900 [a&]:hover:bg-zinc-200',
        destructive: 'border-transparent bg-red-600 text-white [a&]:hover:bg-red-700',
        success: 'border-transparent bg-emerald-100 text-emerald-700 [a&]:hover:bg-emerald-200',
        outline: 'border-zinc-300 text-zinc-700 bg-white [a&]:hover:bg-zinc-50',
      },
    },
    defaultVariants: {
      variant: 'default',
    },
  },
)
export type BadgeVariants = VariantProps<typeof badgeVariants>
