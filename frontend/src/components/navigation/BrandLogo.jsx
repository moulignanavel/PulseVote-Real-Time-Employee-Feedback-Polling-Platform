import { cn } from '../../utils/cn'

/**
 * Custom PulseVote geometric pulse-check SVG brand mark.
 */
export function BrandLogo({ showText = true, compact = false, className }) {
  return (
    <div className={cn('inline-flex items-center gap-2.5 select-none', className)}>
      <div className="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-indigo-600 text-white shadow-xs">
        <svg
          viewBox="0 0 24 24"
          fill="none"
          className="h-4.5 w-4.5"
          aria-hidden="true"
        >
          <path
            d="M3.5 13h3.2l2.3-5.5 3.6 9 2.4-5.5H20.5"
            stroke="currentColor"
            strokeWidth="2.2"
            strokeLinecap="round"
            strokeLinejoin="round"
          />
        </svg>
      </div>

      {showText && !compact && (
        <div className="min-w-0 leading-tight">
          <span className="block text-sm font-semibold tracking-tight text-[var(--pv-text-primary)]">
            PulseVote
          </span>
          <span className="block text-[11px] font-medium text-[var(--pv-text-muted)]">
            Employee Pulse
          </span>
        </div>
      )}
    </div>
  )
}
