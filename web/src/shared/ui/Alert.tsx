import type { ReactNode } from 'react'

import { cn } from '@/shared/lib/cn'

interface AlertProps {
  children: ReactNode
  variant?: 'error' | 'info'
  className?: string
}

const variants = {
  error: 'bg-red-50 text-red-700 ring-red-200',
  info: 'bg-brand-50 text-brand-700 ring-brand-200',
}

export function Alert({ children, variant = 'error', className }: AlertProps) {
  return (
    <div
      role="alert"
      className={cn('rounded-lg px-3 py-2.5 text-sm font-medium ring-1 ring-inset', variants[variant], className)}
    >
      {children}
    </div>
  )
}
