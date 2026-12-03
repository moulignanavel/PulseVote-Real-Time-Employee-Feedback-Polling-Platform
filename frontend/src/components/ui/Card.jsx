import { cn } from '../../utils/cn'

export function Card({ children, className, interactive = false }) {
  return (
    <div
      className={cn(
        'rounded-xl border border-[var(--pv-border-subtle)] bg-[var(--pv-bg-surface)] shadow-[var(--pv-shadow-xs)]',
        interactive && 'transition-shadow duration-150 hover:shadow-[var(--pv-shadow-sm)]',
        className
      )}
    >
      {children}
    </div>
  )
}

export function CardHeader({ title, description, action, className }) {
  return (
    <div
      className={cn(
        'flex flex-col gap-2 border-b border-[var(--pv-border-subtle)] px-5 py-4 sm:flex-row sm:items-center sm:justify-between',
        className
      )}
    >
      <div className="min-w-0">
        <h2 className="text-sm font-semibold tracking-tight text-[var(--pv-text-primary)]">
          {title}
        </h2>
        {description && (
          <p className="mt-0.5 text-xs text-[var(--pv-text-muted)]">{description}</p>
        )}
      </div>
      {action && <div className="shrink-0">{action}</div>}
    </div>
  )
}

export function CardContent({ children, className }) {
  return <div className={cn('p-5', className)}>{children}</div>
}

export function CardFooter({ children, className }) {
  return (
    <div
      className={cn(
        'flex items-center justify-between gap-3 border-t border-[var(--pv-border-subtle)] bg-[var(--pv-bg-subtle)]/40 px-5 py-3.5 rounded-b-xl',
        className
      )}
    >
      {children}
    </div>
  )
}
