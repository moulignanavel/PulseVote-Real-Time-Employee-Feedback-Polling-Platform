import { ChevronDown } from 'lucide-react'
import { useId } from 'react'
import { cn } from '../../utils/cn'

export function Select({
  label,
  id,
  options = [],
  placeholder,
  error,
  helperText,
  required = false,
  className,
  containerClassName,
  ...props
}) {
  const generatedId = useId()
  const selectId = id || generatedId
  const messageId = `${selectId}-message`

  return (
    <div className={cn('space-y-1.5', containerClassName)}>
      {label && (
        <label
          htmlFor={selectId}
          className="block text-xs font-medium text-[var(--pv-text-primary)]"
        >
          {label}
          {required && <span className="ml-0.5 text-rose-500">*</span>}
        </label>
      )}

      <div className="relative">
        <select
          id={selectId}
          aria-invalid={Boolean(error) || undefined}
          aria-describedby={error || helperText ? messageId : undefined}
          className={cn(
            'block w-full appearance-none rounded-lg border bg-[var(--pv-bg-surface)] py-2 pr-9 pl-3 text-sm text-[var(--pv-text-primary)] transition-colors duration-150',
            'focus:outline-none focus:ring-2 cursor-pointer',
            error
              ? 'border-rose-400 focus:border-rose-500 focus:ring-rose-500/20'
              : 'border-[var(--pv-border-default)] focus:border-indigo-500 focus:ring-indigo-500/20',
            'disabled:cursor-not-allowed disabled:bg-[var(--pv-bg-subtle)] disabled:opacity-65',
            className
          )}
          {...props}
        >
          {placeholder && (
            <option value="" disabled>
              {placeholder}
            </option>
          )}
          {options.map((opt) => (
            <option key={opt.value} value={opt.value} disabled={opt.disabled}>
              {opt.label}
            </option>
          ))}
        </select>

        <ChevronDown
          className="pointer-events-none absolute top-1/2 right-3 h-4 w-4 -translate-y-1/2 text-[var(--pv-text-muted)]"
          aria-hidden="true"
        />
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
