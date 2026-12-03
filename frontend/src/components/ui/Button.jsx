import { Loader2 } from 'lucide-react'
import { cn } from '../../utils/cn'

const VARIANT_CLASSES = {
  primary:
    'bg-indigo-600 text-white shadow-xs hover:bg-indigo-700 active:bg-indigo-800 focus-visible:outline-indigo-600 dark:bg-indigo-500 dark:hover:bg-indigo-400',
  secondary:
    'bg-[var(--pv-bg-surface)] text-[var(--pv-text-primary)] ring-1 ring-inset ring-[var(--pv-border-default)] shadow-xs hover:bg-[var(--pv-bg-subtle)] focus-visible:outline-indigo-600',
  outline:
    'border border-indigo-200 bg-indigo-50/50 text-indigo-700 hover:bg-indigo-100/70 focus-visible:outline-indigo-600 dark:border-indigo-500/30 dark:bg-indigo-500/10 dark:text-indigo-300 dark:hover:bg-indigo-500/20',
  ghost:
    'text-[var(--pv-text-secondary)] hover:bg-[var(--pv-bg-subtle)] hover:text-[var(--pv-text-primary)] focus-visible:outline-indigo-600',
  danger:
    'bg-rose-600 text-white shadow-xs hover:bg-rose-700 active:bg-rose-800 focus-visible:outline-rose-600',
}

const SIZE_CLASSES = {
  sm: 'h-8 px-2.5 text-xs rounded-md gap-1.5',
  md: 'h-9 px-3.5 text-sm rounded-lg gap-2',
  lg: 'h-10 px-4 text-sm rounded-lg gap-2',
}

export function Button({
  children,
  variant = 'primary',
  size = 'md',
  loading = false,
  disabled = false,
  className,
  type = 'button',
  ...props
}) {
  const isDisabled = disabled || loading

  return (
    <button
      type={type}
      disabled={isDisabled}
      aria-busy={loading || undefined}
      className={cn(
        'inline-flex shrink-0 items-center justify-center font-medium transition-all duration-150 cursor-pointer select-none',
        'focus-visible:outline-2 focus-visible:outline-offset-2',
        'disabled:cursor-not-allowed disabled:opacity-55',
        VARIANT_CLASSES[variant] || VARIANT_CLASSES.primary,
        SIZE_CLASSES[size] || SIZE_CLASSES.md,
        className
      )}
      {...props}
    >
      {loading && <Loader2 className="h-3.5 w-3.5 animate-spin" aria-hidden="true" />}
      {children}
    </button>
  )
}
