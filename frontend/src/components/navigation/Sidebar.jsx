import {
  Archive,
  BarChart3,
  ChevronsLeft,
  ChevronsRight,
  LayoutDashboard,
  ListChecks,
  PlusSquare,
  Radio,
  Settings,
  X,
} from 'lucide-react'
import { useEffect } from 'react'
import { NavLink } from 'react-router-dom'
import { useApp } from '../../hooks/useApp'
import { useAuth } from '../../hooks/useAuth'
import { cn } from '../../utils/cn'
import { BrandLogo } from './BrandLogo'

const NAV_ITEMS = [
  { to: '/dashboard', label: 'Dashboard', icon: LayoutDashboard, end: true },
  { to: '/polls/create', label: 'Create Poll', icon: PlusSquare, end: true },
  { to: '/polls', label: 'My Polls', icon: ListChecks, end: true },
  { to: '/polls/active', label: 'Active Polls', icon: Radio, end: true },
  { to: '/polls/closed', label: 'Closed Polls', icon: Archive, end: true },
  { to: '/analytics', label: 'Analytics', icon: BarChart3, end: true },
  { to: '/settings', label: 'Settings', icon: Settings, end: true },
]

export function Sidebar() {
  const {
    sidebarOpen,
    setSidebarOpen,
    sidebarCollapsed,
    toggleSidebarCollapsed,
  } = useApp()
  const { user } = useAuth()
  const activeWorkspaceName = user?.workspaceName || 'PulseVote Workspace'

  useEffect(() => {
    if (!sidebarOpen) return undefined
    const handleKey = (e) => {
      if (e.key === 'Escape') setSidebarOpen(false)
    }
    window.addEventListener('keydown', handleKey)
    return () => window.removeEventListener('keydown', handleKey)
  }, [sidebarOpen, setSidebarOpen])

  return (
    <>
      {sidebarOpen && (
        <div
          className="fixed inset-0 z-30 bg-[var(--pv-bg-overlay)] backdrop-blur-xs lg:hidden"
          onClick={() => setSidebarOpen(false)}
          aria-hidden="true"
        />
      )}

      <aside
        aria-label="Primary navigation"
        className={cn(
          'fixed inset-y-0 left-0 z-40 flex flex-col border-r border-[var(--pv-border-subtle)] bg-[var(--pv-bg-surface)] transition-all duration-200 lg:static lg:visible lg:translate-x-0',
          sidebarCollapsed ? 'lg:w-[70px]' : 'lg:w-60',
          'w-64',
          sidebarOpen ? 'visible translate-x-0' : 'invisible -translate-x-full'
        )}
      >
        <div
          className={cn(
            'flex h-15 items-center border-b border-[var(--pv-border-subtle)] px-4',
            sidebarCollapsed ? 'lg:justify-center lg:px-2' : 'justify-between'
          )}
        >
          <NavLink
            to="/dashboard"
            onClick={() => setSidebarOpen(false)}
            className="focus-visible:outline-2 focus-visible:outline-indigo-600 rounded-lg"
          >
            <BrandLogo compact={sidebarCollapsed} />
          </NavLink>

          <button
            type="button"
            onClick={() => setSidebarOpen(false)}
            className="rounded-lg p-1.5 text-[var(--pv-text-muted)] hover:bg-[var(--pv-bg-subtle)] hover:text-[var(--pv-text-primary)] lg:hidden cursor-pointer"
            aria-label="Close navigation menu"
          >
            <X className="h-4 w-4" />
          </button>
        </div>

        <nav className="flex-1 space-y-1 overflow-y-auto px-2.5 py-4">
          {!sidebarCollapsed && (
            <p className="px-2.5 pb-2 text-[11px] font-semibold uppercase tracking-wider text-[var(--pv-text-muted)]">
              Workspace
            </p>
          )}

          {NAV_ITEMS.map(({ to, label, icon: Icon, end }) => (
            <NavLink
              key={to}
              to={to}
              end={end}
              title={sidebarCollapsed ? label : undefined}
              onClick={() => setSidebarOpen(false)}
              className={({ isActive }) =>
                cn(
                  'group flex items-center gap-2.5 rounded-lg px-2.5 py-2 text-sm font-medium transition-colors duration-150',
                  sidebarCollapsed && 'lg:justify-center lg:px-2',
                  isActive
                    ? 'bg-[var(--pv-accent-soft)] text-indigo-700 dark:text-indigo-300'
                    : 'text-[var(--pv-text-secondary)] hover:bg-[var(--pv-bg-subtle)] hover:text-[var(--pv-text-primary)]'
                )
              }
            >
              {({ isActive }) => (
                <>
                  <Icon
                    className={cn(
                      'h-4 w-4 shrink-0 transition-colors',
                      isActive
                        ? 'text-indigo-600 dark:text-indigo-400'
                        : 'text-[var(--pv-text-muted)] group-hover:text-[var(--pv-text-primary)]'
                    )}
                    aria-hidden="true"
                  />
                  <span className={cn('truncate', sidebarCollapsed && 'lg:hidden')}>
                    {label}
                  </span>
                </>
              )}
            </NavLink>
          ))}
        </nav>

        <div className="border-t border-[var(--pv-border-subtle)] p-3 space-y-2.5">
          {!sidebarCollapsed && (
            <div className="rounded-lg border border-[var(--pv-border-subtle)] bg-[var(--pv-bg-subtle)]/65 px-3 py-2.5">
              <div className="flex items-center justify-between gap-2">
                <p className="truncate text-xs font-semibold text-[var(--pv-text-primary)]">
                  {activeWorkspaceName}
                </p>
                <span className="h-2 w-2 shrink-0 rounded-full bg-emerald-500" title="Workspace active" />
              </div>
              <p className="mt-0.5 truncate text-[11px] text-[var(--pv-text-muted)]">
                {user?.role ? `Role: ${user.role}` : 'Workspace Member'}
              </p>
            </div>
          )}

          <button
            type="button"
            onClick={toggleSidebarCollapsed}
            className="hidden w-full items-center justify-center gap-2 rounded-lg border border-[var(--pv-border-subtle)] px-2.5 py-1.5 text-xs font-medium text-[var(--pv-text-secondary)] transition-colors hover:bg-[var(--pv-bg-subtle)] hover:text-[var(--pv-text-primary)] lg:flex cursor-pointer"
            aria-label={sidebarCollapsed ? 'Expand sidebar' : 'Collapse sidebar'}
          >
            {sidebarCollapsed ? (
              <ChevronsRight className="h-4 w-4" />
            ) : (
              <>
                <ChevronsLeft className="h-4 w-4" />
                <span>Collapse</span>
              </>
            )}
          </button>
        </div>
      </aside>
    </>
  )
}
