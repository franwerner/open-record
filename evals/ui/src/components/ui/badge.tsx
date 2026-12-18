// shadcn/ui Badge (https://ui.shadcn.com/docs/components/badge), with the status variants of the evals.
import { cva, type VariantProps } from 'class-variance-authority'
import type * as React from 'react'
import { cn } from '@/lib/utils'

const badgeVariants = cva('inline-flex items-center gap-1.5 rounded px-1.5 py-0.5 text-xs font-medium', {
  variants: {
    variant: {
      passing: 'bg-pass/10 text-pass',
      unstable: 'bg-warn/12 text-warn',
      failing: 'bg-seal/10 text-seal',
      never: 'bg-ink/5 text-ink/50',
      outline: 'border border-ink/15 text-ink/70',
    },
  },
  defaultVariants: { variant: 'outline' },
})

export function Badge({
  className,
  variant,
  ...props
}: React.ComponentProps<'span'> & VariantProps<typeof badgeVariants>) {
  return <span className={cn(badgeVariants({ variant }), className)} {...props} />
}
