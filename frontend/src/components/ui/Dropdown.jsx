import { cloneElement, isValidElement, useEffect, useRef, useState } from 'react'
import { cn } from '../../utils/cn'

export function Dropdown({ trigger, items = [], align = 'right', header, className }) {
  const [open, setOpen] = useState(false)
  const containerRef = useRef(null)
  const menuRef = useRef(null)

  useEffect(() => {
    if (!open) return undefined

    const handleOutsideClick = (e) => {
      if (containerRef.current && !containerRef.current.contains(e.target)) {
        setOpen(false)
      }
    }

    const handleKeyDown = (e) => {
      if (e.key === 'Escape') {
        setOpen(false)
        return
      }
      if (!menuRef.current) return
      const menuButtons = Array.from(
        menuRef.current.querySelectorAll('button[role="menuitem"]:not(:disabled)')
      )
      if (menuButtons.length === 0) return

      const currentIndex = menuButtons.indexOf(document.activeElement)
      if (e.key === 'ArrowDown') {
        e.preventDefault()
        const next = menuButtons[(currentIndex + 1) % menuButtons.length]
        next?.focus()
      } else if (e.key === 'ArrowUp') {
        e.preventDefault()
        const prev = menuButtons[(currentIndex - 1 + menuButtons.length) % menuButtons.length]
        prev?.focus()
      }
    }

    document.addEventListener('mousedown', handleOutsideClick)
    window.addEventListener('keydown', handleKeyDown)
    return () => {
      document.removeEventListener('mousedown', handleOutsideClick)
      window.removeEventListener('keydown', handleKeyDown)
    }
  }, [open])

  const renderedTrigger = isValidElement(trigger)
    ? cloneElement(trigger, {
        onClick: (e) => {
          trigger.props.onClick?.(e)
          setOpen((prev) => !prev)
        },
        'aria-expanded': open,
        'aria-haspopup': 'menu',
      })
    : trigger

  return (
    <div className={cn('relative inline-block text-left', className)} ref={containerRef}>
      {renderedTrigger}

      {open && (
        <div
          ref={menuRef}
          role="menu"
          className={cn(
            'absolute z-40 mt-2 w-56 rounded-xl border border-[var(--pv-border-subtle)] bg-[var(--pv-bg-surface)] p-1.5 shadow-[var(--pv-shadow-md)]',
            align === 'right' ? 'right-0' : 'left-0'
          )}
        >
          {header && (
            <div className="border-b border-[var(--pv-border-subtle)] px-2.5 py-2 mb-1">
              {header}
            </div>
          )}

          {items.map((item, idx) => {
            if (item.divider) {
              return (
                <div
                  key={`div-${idx}`}
                  className="my-1 border-t border-[var(--pv-border-subtle)]"
                />
              )
            }

            const Icon = item.icon
            return (
              <button
                key={item.id || item.label}
                type="button"
                role="menuitem"
                disabled={item.disabled}
                onClick={() => {
                  setOpen(false)
                  item.onClick?.()
                }}
                className={cn(
                  'flex w-full items-center gap-2.5 rounded-lg px-2.5 py-2 text-left text-xs font-medium transition-colors cursor-pointer focus-visible:outline-2 focus-visible:outline-indigo-600',
                  'disabled:cursor-not-allowed disabled:opacity-50',
                  item.danger
                    ? 'text-rose-600 hover:bg-rose-50 dark:text-rose-400 dark:hover:bg-rose-500/10'
                    : 'text-[var(--pv-text-secondary)] hover:bg-[var(--pv-bg-subtle)] hover:text-[var(--pv-text-primary)]'
                )}
              >
                {Icon && <Icon className="h-3.5 w-3.5 shrink-0" />}
                <span className="truncate">{item.label}</span>
              </button>
            )
          })}
        </div>
      )}
    </div>
  )
}
