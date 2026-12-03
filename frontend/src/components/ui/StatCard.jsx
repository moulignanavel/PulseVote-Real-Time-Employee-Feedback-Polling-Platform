import { cn } from '../../utils/cn'
import { Card } from './Card'

const ACCENT_MAP = {
  indigo: 'bg-indigo-50 text-indigo-600 ring-indigo-200/60 dark:bg-indigo-500/15 dark:text-indigo-300 dark:ring-indigo-500/30',
  violet: 'bg-violet-50 text-violet-600 ring-violet-200/60 dark:bg-violet-500/15 dark:text-violet-300 dark:ring-violet-500/30',
  emerald: 'bg-emerald-50 text-emerald-600 ring-emerald-200/60 dark:bg-emerald-500/15 dark:text-emerald-300 dark:ring-emerald-500/30',
  slate: 'bg-[var(--pv-bg-subtle)] text-[var(--pv-text-secondary)] ring-[var(--pv-border-subtle)]',
}

export function StatCard({
  title,
  value,
  subtitle,
  icon: Icon,
  delta,
  deltaPositive = true,
  accent = 'indigo',
}) {
  return (
    <Card interactive className="p-5">
      <div className="flex items-start justify-between gap-3">
        <div className="min-w-0">
          <p className="text-xs font-medium text-[var(--pv-text-muted)]">{title}</p>
          <p className="mt-2 text-2xl font-semibold tracking-tight tabular-nums text-[var(--pv-text-primary)]">
            {value}
          </p>
        </div>
        {Icon && (
          <div
            className={cn(
              'flex h-9 w-9 shrink-0 items-center justify-center rounded-lg ring-1 ring-inset',
              ACCENT_MAP[accent] || ACCENT_MAP.indigo
            )}
          >
            <Icon className="h-4 w-4" aria-hidden="true" />
          </div>
        )}
      </div>

      {(subtitle || delta) && (
        <div className="mt-3 flex items-center gap-2 text-xs">
          {delta && (
            <span
              className={cn(
                'font-medium tabular-nums',
                deltaPositive
                  ? 'text-emerald-600 dark:text-emerald-400'
                  : 'text-amber-600 dark:text-amber-400'
              )}
            >
              {delta}
            </span>
          )}
          {subtitle && (
            <span className="truncate text-[var(--pv-text-muted)]">{subtitle}</span>
          )}
        </div>
      )}
    </Card>
  )
}
