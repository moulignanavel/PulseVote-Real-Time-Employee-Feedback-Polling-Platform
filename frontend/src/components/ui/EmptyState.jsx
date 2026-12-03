import { Inbox } from 'lucide-react'
import { cn } from '../../utils/cn'

export function EmptyState({
  icon: Icon = Inbox,
  title,
  description,
  action,
  secondaryAction,
  className,
}) {
  return (
    <div
      className={cn(
        'flex flex-col items-center justify-center rounded-xl border border-dashed border-[var(--pv-border-default)] bg-[var(--pv-bg-subtle)]/35 px-6 py-12 text-center',
        className
      )}
    >
      <div className="flex h-11 w-11 items-center justify-center rounded-xl border border-[var(--pv-border-subtle)] bg-[var(--pv-bg-surface)] text-indigo-600 shadow-[var(--pv-shadow-xs)] dark:text-indigo-400">
        <Icon className="h-5 w-5" />
      </div>
      <h3 className="mt-4 text-sm font-semibold text-[var(--pv-text-primary)]">
        {title}
      </h3>
      {description && (
        <p className="mt-1 max-w-sm text-xs leading-relaxed text-[var(--pv-text-muted)]">
          {description}
        </p>
      )}
      {(action || secondaryAction) && (
        <div className="mt-5 flex flex-wrap items-center justify-center gap-2.5">
          {action}
          {secondaryAction}
        </div>
      )}
    </div>
  )
}
