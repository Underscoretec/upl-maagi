// Re-export the standardized Button component
export { default as Button } from '../Button.vue'

// Export button variants - create a simple type for Vue usage
export const buttonVariants = {
  variant: {
    default: 'bg-primary text-white hover:bg-primary/90',
    destructive: 'bg-destructive text-white hover:bg-destructive/90',
    outline: 'border bg-background shadow-xs hover:bg-accent hover:text-accent-foreground',
    secondary: 'bg-secondary text-secondary-foreground hover:bg-secondary/80',
    ghost: 'hover:bg-accent hover:text-accent-foreground',
    link: 'text-primary underline-offset-4 hover:underline',
  },
  size: {
    default: 'h-9 px-4 py-2',
    sm: 'h-8 rounded-md gap-1.5 px-3',
    lg: 'h-10 rounded-md px-6',
    icon: 'size-9',
    'icon-sm': 'size-8',
    'icon-lg': 'size-10',
  },
} as const

export type ButtonVariants = {
  variant?: keyof typeof buttonVariants.variant
  size?: keyof typeof buttonVariants.size
}
