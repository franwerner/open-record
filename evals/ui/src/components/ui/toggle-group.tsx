// shadcn/ui ToggleGroup (https://ui.shadcn.com/docs/components/toggle-group), on Radix.
import { ToggleGroup as ToggleGroupPrimitive } from 'radix-ui'
import type * as React from 'react'
import { cn } from '@/lib/utils'

export function ToggleGroup({ className, ...props }: React.ComponentProps<typeof ToggleGroupPrimitive.Root>) {
  return (
    <ToggleGroupPrimitive.Root
      className={cn('inline-flex items-center rounded-md border border-ink/15 bg-white p-0.5', className)}
      {...props}
    />
  )
}

export function ToggleGroupItem({ className, ...props }: React.ComponentProps<typeof ToggleGroupPrimitive.Item>) {
  return (
    <ToggleGroupPrimitive.Item
      className={cn(
        'h-7 rounded px-2.5 text-xs font-medium text-ink/70 transition-colors hover:text-ink',
        'data-[state=on]:bg-ink data-[state=on]:text-paper',
        'focus-visible:ring-2 focus-visible:ring-ink/40 focus-visible:outline-none',
        className,
      )}
      {...props}
    />
  )
}
