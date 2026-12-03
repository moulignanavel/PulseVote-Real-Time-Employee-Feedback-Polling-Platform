import { useId } from 'react'
import { cn } from '../../utils/cn'

export function Textarea({
  label,
  id,
  error,
  helperText,
  required = false,
  rows = 3,
  maxLength,
  value,
  className,
  containerClassName,
  ...props
}) {
  const generatedId = useId()
  const textareaId = id || generatedId
  const messageId = `${textareaId}-message`
  const currentLength = typeof value === 'string' ? value.length : 0

  return (
    <div className={cn('space-y-1.5', containerClassName)}>
      <div className="flex items-center justify-between gap-2">
        {label && (
          <label
            htmlFor={textareaId}
            className="block text-xs font-medium text-[var(--pv-text-primary)]"
          >
            {label}
            {required && <span className="ml-0.5 text-rose-500">*</span>}
          </label>
        )}
        {maxLength && (
          <span className="text-[11px] tabular-nums text-[var(--pv-text-muted)]">
            {currentLength}/{maxLength}
          </span>
        )}
      </div>

      <textarea
        id={textareaId}
        rows={rows}
        maxLength={maxLength}
        value={value}
        aria-invalid={Boolean(error) || undefined}
        aria-describedby={error || helperText ? messageId : undefined}
        className={cn(
          'block w-full rounded-lg border bg-[var(--pv-bg-surface)] px-3 py-2 text-sm text-[var(--pv-text-primary)] transition-colors duration-150',
          'placeholder:text-[var(--pv-text-muted)] focus:outline-none focus:ring-2',
          error
            ? 'border-rose-400 focus:border-rose-500 focus:ring-rose-500/20'
            : 'border-[var(--pv-border-default)] focus:border-indigo-500 focus:ring-indigo-500/20',
          'disabled:cursor-not-allowed disabled:bg-[var(--pv-bg-subtle)] disabled:opacity-65',
          className
        )}
        {...props}
      />

      {(error || helperText) && (
        <p
          id={messageId}
          className={cn(
            'text-xs',
            error ? 'text-rose-600 dark:text-rose-400' : 'text-[var(--pv-text-muted)]'
          )}
        >
          {error || helperText}
        </p>
      )}
    </div>
  )
}
