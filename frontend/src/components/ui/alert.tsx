import type { ReactNode } from 'react'
import { Check, CircleAlert, Info } from 'lucide-react'
import { cn } from '@/lib/utils'

const icons = { error: CircleAlert, info: Info, success: Check }

export function Alert({
  action,
  children,
  className,
  id,
  variant = 'info',
}: {
  action?: ReactNode
  children: ReactNode
  className?: string
  id?: string
  variant?: keyof typeof icons
}) {
  const Icon = icons[variant]
  return (
    <div className={cn(children && 'alert glass', className)} data-variant={variant}>
      <span className="alert-message" id={id} role={variant === 'error' ? 'alert' : 'status'}>
        {children && (
          <>
            <Icon size={18} aria-hidden />
            <span>{children}</span>
          </>
        )}
      </span>
      {action}
    </div>
  )
}
