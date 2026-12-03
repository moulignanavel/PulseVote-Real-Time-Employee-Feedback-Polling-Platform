import { useId } from 'react'
import { cn } from '../../utils/cn'

export function Input({
  label,
  id,
  error,
  helperText,
  leftIcon: LeftIcon,
  rightSlot,
  required = false,
  className,
  containerClassName,
  ...props
}) {
  const generatedId = useId()
  const inputId = id || generatedId
  const messageId = `${inputId}-message`

  return (
    <div className={cn('space-y-1.5', containerClassName)}>
      {label && (
        <label
          htmlFor={inputId}
          className="block text-xs font-medium text-[var(--pv-text-primary)]"
        >
          {label}
          {required && <span className="ml-0.5 text-rose-500">*</span>}
        </label>
      )}

      <div className="relative">
        {LeftIcon && (
          <LeftIcon
            className="pointer-events-none absolute top-1/2 left-3 h-4 w-4 -translate-y-1/2 text-[var(--pv-text-muted)]"
            aria-hidden="true"
          />
        )}

        <input
          id={inputId}
          aria-invalid={Boolean(error) || undefined}
          aria-describedby={error || helperText ? messageId : undefined}
          className={cn(
            'block w-full rounded-lg border bg-[var(--pv-bg-surface)] px-3 py-2 text-sm text-[var(--pv-text-primary)] transition-colors duration-150',
            'placeholder:text-[var(--pv-text-muted)]',
            'focus:outline-none focus:ring-2',
            LeftIcon && 'pl-9',
            rightSlot && 'pr-10',
            error
              ? 'border-rose-400 focus:border-rose-500 focus:ring-rose-500/20'
              : 'border-[var(--pv-border-default)] focus:border-indigo-500 focus:ring-indigo-500/20',
            'disabled:cursor-not-allowed disabled:bg-[var(--pv-bg-subtle)] disabled:opacity-65',
            className
          )}
          {...props}
        />

        {rightSlot && (
          <div className="absolute top-1/2 right-2.5 -translate-y-1/2">
            {rightSlot}
          </div>
        )}
      </div>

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
