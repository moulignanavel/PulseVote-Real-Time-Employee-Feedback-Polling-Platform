import { ChevronRight } from 'lucide-react'
import { Link, useLocation } from 'react-router-dom'

const STATIC_CRUMBS = {
  '/dashboard': [{ label: 'Dashboard', to: '/dashboard' }],
  '/polls': [{ label: 'My Polls', to: '/polls' }],
  '/polls/active': [
    { label: 'My Polls', to: '/polls' },
    { label: 'Active Polls', to: '/polls/active' },
  ],
  '/polls/closed': [
    { label: 'My Polls', to: '/polls' },
    { label: 'Closed Polls', to: '/polls/closed' },
  ],
  '/polls/create': [
    { label: 'My Polls', to: '/polls' },
    { label: 'Create Poll', to: '/polls/create' },
  ],
  '/analytics': [{ label: 'Analytics', to: '/analytics' }],
  '/team': [{ label: 'Workspace Access', to: '/team' }],
  '/settings': [{ label: 'Settings', to: '/settings' }],
}

function resolveBreadcrumbs(pathname) {
  if (STATIC_CRUMBS[pathname]) {
    return STATIC_CRUMBS[pathname]
  }
  if (/^\/polls\/[^/]+\/edit$/.test(pathname)) {
    return [
      { label: 'My Polls', to: '/polls' },
      { label: 'Edit Poll', to: pathname },
    ]
  }
  if (/^\/polls\/[^/]+\/results$/.test(pathname)) {
    return [
      { label: 'My Polls', to: '/polls' },
      { label: 'Live Results', to: pathname },
    ]
  }
  if (/^\/polls\/[^/]+$/.test(pathname)) {
    return [
      { label: 'My Polls', to: '/polls' },
      { label: 'Poll Details', to: pathname },
    ]
  }
  return [{ label: 'Page', to: pathname }]
}

export function Breadcrumbs() {
  const { pathname } = useLocation()
  const crumbs = resolveBreadcrumbs(pathname)

  return (
    <nav aria-label="Breadcrumb" className="flex items-center gap-1.5 text-xs">
      <Link
        to="/dashboard"
        className="font-medium text-[var(--pv-text-muted)] transition-colors hover:text-[var(--pv-text-primary)]"
      >
        Workspace
      </Link>

      {crumbs.map((crumb, index) => {
        const isLast = index === crumbs.length - 1
        return (
          <span key={crumb.to} className="flex items-center gap-1.5">
            <ChevronRight
              className="h-3.5 w-3.5 text-[var(--pv-text-muted)]/70"
              aria-hidden="true"
            />
            {isLast ? (
              <span className="font-semibold text-[var(--pv-text-primary)] truncate max-w-[160px] sm:max-w-none">
                {crumb.label}
              </span>
            ) : (
              <Link
                to={crumb.to}
                className="font-medium text-[var(--pv-text-muted)] transition-colors hover:text-[var(--pv-text-primary)]"
              >
                {crumb.label}
              </Link>
            )}
          </span>
        )
      })}
    </nav>
  )
}
