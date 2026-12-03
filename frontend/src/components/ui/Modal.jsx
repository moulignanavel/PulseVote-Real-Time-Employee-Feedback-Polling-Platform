import { X } from 'lucide-react'
import { useEffect, useId, useRef } from 'react'
import { cn } from '../../utils/cn'

const SIZE_CLASSES = {
  sm: 'max-w-md',
  md: 'max-w-lg',
  lg: 'max-w-2xl',
}

export function Modal({
  open,
  onClose,
  title,
  description,
  children,
  footer,
  size = 'md',
}) {
  const titleId = useId()
  const dialogRef = useRef(null)

  useEffect(() => {
    if (!open) return undefined

    const previousFocus = document.activeElement
    dialogRef.current?.focus()

    const handleKeyDown = (e) => {
      if (e.key === 'Escape') {
        onClose?.()
      }
    }

    const prevOverflow = document.body.style.overflow
    document.body.style.overflow = 'hidden'
    window.addEventListener('keydown', handleKeyDown)

    return () => {
      document.body.style.overflow = prevOverflow
      window.removeEventListener('keydown', handleKeyDown)
      if (previousFocus && typeof previousFocus.focus === 'function') {
        previousFocus.focus()
      }
    }
  }, [open, onClose])

  if (!open) return null

  return (
    <div
      className="fixed inset-0 z-50 flex items-center justify-center p-4"
      role="dialog"
      aria-modal="true"
      aria-labelledby={titleId}
    >
      <div
        className="fixed inset-0 bg-[var(--pv-bg-overlay)] backdrop-blur-xs transition-opacity"
        onClick={onClose}
        aria-hidden="true"
      />

      <div
        ref={dialogRef}
        tabIndex={-1}
        className={cn(
          'relative z-10 w-full max-h-[calc(100vh-2rem)] overflow-y-auto rounded-xl border border-[var(--pv-border-subtle)] bg-[var(--pv-bg-surface)] shadow-[var(--pv-shadow-lg)] focus:outline-none',
          SIZE_CLASSES[size] || SIZE_CLASSES.md
        )}
      >
        <div className="flex items-start justify-between gap-4 border-b border-[var(--pv-border-subtle)] px-5 py-4">
          <div>
            <h3
              id={titleId}
              className="text-base font-semibold tracking-tight text-[var(--pv-text-primary)]"
            >
              {title}
            </h3>
            {description && (
              <p className="mt-1 text-xs text-[var(--pv-text-muted)]">{description}</p>
            )}
          </div>
          <button
            type="button"
            onClick={onClose}
            aria-label="Close modal"
            className="rounded-lg p-1.5 text-[var(--pv-text-muted)] transition-colors hover:bg-[var(--pv-bg-subtle)] hover:text-[var(--pv-text-primary)] focus-visible:outline-2 focus-visible:outline-indigo-600 cursor-pointer"
          >
            <X className="h-4 w-4" />
          </button>
        </div>

        <div className="px-5 py-4">{children}</div>

        {footer && (
          <div className="flex flex-wrap items-center justify-end gap-2.5 border-t border-[var(--pv-border-subtle)] bg-[var(--pv-bg-subtle)]/40 px-5 py-3.5 rounded-b-xl">
            {footer}
          </div>
        )}
      </div>
    </div>
  )
}
