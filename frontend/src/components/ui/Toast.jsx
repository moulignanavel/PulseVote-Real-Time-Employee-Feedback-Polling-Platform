import { AlertTriangle, CheckCircle2, Info, X, XCircle } from 'lucide-react'
import { useCallback, useMemo, useState } from 'react'
import { ToastContext } from '../../context/toastContextInstance'
import { cn } from '../../utils/cn'

const VARIANT_CONFIG = {
  success: {
    icon: CheckCircle2,
    classes: 'border-emerald-200 bg-[var(--pv-bg-surface)] text-[var(--pv-text-primary)] dark:border-emerald-500/30',
    iconColor: 'text-emerald-600 dark:text-emerald-400',
  },
  info: {
    icon: Info,
    classes: 'border-indigo-200 bg-[var(--pv-bg-surface)] text-[var(--pv-text-primary)] dark:border-indigo-500/30',
    iconColor: 'text-indigo-600 dark:text-indigo-400',
  },
  warning: {
    icon: AlertTriangle,
    classes: 'border-amber-200 bg-[var(--pv-bg-surface)] text-[var(--pv-text-primary)] dark:border-amber-500/30',
    iconColor: 'text-amber-600 dark:text-amber-400',
  },
  error: {
    icon: XCircle,
    classes: 'border-rose-200 bg-[var(--pv-bg-surface)] text-[var(--pv-text-primary)] dark:border-rose-500/30',
    iconColor: 'text-rose-600 dark:text-rose-400',
  },
}

export function ToastProvider({ children }) {
  const [toasts, setToasts] = useState([])

  const dismiss = useCallback((id) => {
    setToasts((prev) => prev.filter((item) => item.id !== id))
  }, [])

  const push = useCallback(
    ({ title, description, variant = 'info', duration = 3800 }) => {
      const id = `${Date.now()}-${Math.random().toString(36).slice(2, 7)}`
      setToasts((prev) => [...prev.slice(-3), { id, title, description, variant }])

      if (duration > 0) {
        window.setTimeout(() => dismiss(id), duration)
      }
      return id
    },
    [dismiss]
  )

  const toastApi = useMemo(
    () => ({
      show: push,
      success: (title, description) => push({ title, description, variant: 'success' }),
      info: (title, description) => push({ title, description, variant: 'info' }),
      warning: (title, description) => push({ title, description, variant: 'warning' }),
      error: (title, description) => push({ title, description, variant: 'error' }),
    }),
    [push]
  )

  return (
    <ToastContext.Provider value={toastApi}>
      {children}

      <div
        aria-live="polite"
        aria-label="Notifications"
        className="pointer-events-none fixed right-4 bottom-4 left-4 z-50 flex max-w-sm flex-col gap-2.5 sm:left-auto"
      >
        {toasts.map((item) => {
          const config = VARIANT_CONFIG[item.variant] || VARIANT_CONFIG.info
          const Icon = config.icon
          return (
            <div
              key={item.id}
              role="status"
              className={cn(
                'pointer-events-auto flex items-start gap-3 rounded-xl border p-3.5 shadow-[var(--pv-shadow-md)] transition-all duration-200',
                config.classes
              )}
            >
              <Icon className={cn('mt-0.5 h-4 w-4 shrink-0', config.iconColor)} />
              <div className="min-w-0 flex-1">
                <p className="text-xs font-semibold text-[var(--pv-text-primary)]">
                  {item.title}
                </p>
                {item.description && (
                  <p className="mt-0.5 text-xs text-[var(--pv-text-muted)]">
                    {item.description}
                  </p>
                )}
              </div>
              <button
                type="button"
                onClick={() => dismiss(item.id)}
                aria-label="Dismiss notification"
                className="rounded-md p-1 text-[var(--pv-text-muted)] hover:bg-[var(--pv-bg-subtle)] hover:text-[var(--pv-text-primary)] cursor-pointer"
              >
                <X className="h-3.5 w-3.5" />
              </button>
            </div>
          )
        })}
      </div>
    </ToastContext.Provider>
  )
}
