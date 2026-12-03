import {
  Bell,
  ChevronDown,
  LogOut,
  Menu,
  Moon,
  Search,
  Settings,
  Sun,
  Users,
  Vote,
} from 'lucide-react'
import { useEffect, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { useApp } from '../../hooks/useApp'
import { useAuth } from '../../hooks/useAuth'
import { useToast } from '../../hooks/useToast'
import { getPollStats } from '../../services/pollService'
import { formatTimestamp } from '../../utils/formatters'
import { Badge } from '../ui/Badge'
import { Dropdown } from '../ui/Dropdown'
import { BrandLogo } from './BrandLogo'
import { Breadcrumbs } from './Breadcrumbs'

function getInitials(name) {
  if (!name) return 'PV'
  return name
    .trim()
    .split(/\s+/)
    .slice(0, 2)
    .map((part) => part[0]?.toUpperCase() || '')
    .join('')
}

export function Topbar() {
  const navigate = useNavigate()
  const { toggleSidebar, sidebarCollapsed, theme, toggleTheme } = useApp()
  const { user, logout } = useAuth()
  const toast = useToast()

  const [searchTerm, setSearchTerm] = useState('')
  const [recentActivity, setRecentActivity] = useState([])

  useEffect(() => {
    let active = true
    getPollStats()
      .then((stats) => {
        if (!active) return
        setRecentActivity(stats?.recentActivity || [])
      })
      .catch(() => {
        // Keep empty notification state silently when backend is unreachable.
      })

    return () => {
      active = false
    }
  }, [])

  const displayName = user?.fullName || 'Workspace User'
  const displayEmail = user?.email || ''
  const displayInitials = getInitials(displayName)

  const handleLogout = async () => {
    await logout()
    toast.success('Signed out', 'Your session has been closed securely.')
    navigate('/login', { replace: true })
  }

  const handleSearchSubmit = (e) => {
    e.preventDefault()
    const q = searchTerm.trim()
    if (!q) {
      navigate('/polls')
      return
    }
    navigate(`/polls?q=${encodeURIComponent(q)}`)
  }

  const notificationItems =
    recentActivity.length > 0
      ? recentActivity.slice(0, 5).map((item) => ({
          id: item.voteId,
          label: `${item.pollTitle} · ${formatTimestamp(item.submittedAt)}`,
          icon: Vote,
          onClick: () => navigate(`/polls/${item.pollId}`),
        }))
      : [
          {
            id: 'empty-notifications',
            label: 'No recent voting activity yet',
            disabled: true,
          },
        ]

  const profileMenuItems = [
    {
      id: 'workspace-access',
      label: 'Workspace Access',
      icon: Users,
      onClick: () => navigate('/team'),
    },
    {
      id: 'settings',
      label: 'Workspace Settings',
      icon: Settings,
      onClick: () => navigate('/settings'),
    },
    { divider: true },
    {
      id: 'logout',
      label: 'Sign out',
      icon: LogOut,
      danger: true,
      onClick: handleLogout,
    },
  ]

  return (
    <header className="sticky top-0 z-20 flex h-15 items-center justify-between gap-3 border-b border-[var(--pv-border-subtle)] bg-[var(--pv-bg-surface)]/92 px-4 backdrop-blur-md sm:px-6">
      <div className="flex min-w-0 items-center gap-2.5 sm:gap-3">
        <button
          type="button"
          onClick={toggleSidebar}
          className="rounded-lg p-2 text-[var(--pv-text-secondary)] hover:bg-[var(--pv-bg-subtle)] hover:text-[var(--pv-text-primary)] lg:hidden focus-visible:outline-2 focus-visible:outline-indigo-600 cursor-pointer"
          aria-label="Open navigation menu"
        >
          <Menu className="h-4.5 w-4.5" />
        </button>

        <Link
          to="/dashboard"
          aria-label="PulseVote Dashboard"
          className={sidebarCollapsed ? 'flex items-center shrink-0' : 'flex items-center shrink-0 lg:hidden'}
        >
          <BrandLogo compact />
        </Link>

        <div className="min-w-0 truncate">
          <Breadcrumbs />
        </div>
      </div>

      <div className="flex shrink-0 items-center gap-2">
        <form onSubmit={handleSearchSubmit} className="hidden md:flex items-center">
          <div className="relative">
            <Search
              className="pointer-events-none absolute top-1/2 left-2.5 h-3.5 w-3.5 -translate-y-1/2 text-[var(--pv-text-muted)]"
              aria-hidden="true"
            />
            <input
              type="search"
              value={searchTerm}
              onChange={(e) => setSearchTerm(e.target.value)}
              placeholder="Search polls..."
              aria-label="Global poll search"
              className="h-8 w-44 rounded-lg border border-[var(--pv-border-subtle)] bg-[var(--pv-bg-subtle)]/55 pr-2.5 pl-8 text-xs text-[var(--pv-text-primary)] placeholder:text-[var(--pv-text-muted)] focus:border-indigo-500 focus:bg-[var(--pv-bg-surface)] focus:outline-none focus:ring-2 focus:ring-indigo-500/20 lg:w-56"
            />
          </div>
        </form>

        <Dropdown
          align="right"
          header={
            <div className="flex items-center justify-between gap-2">
              <p className="text-xs font-semibold text-[var(--pv-text-primary)]">
                Recent Voting Activity
              </p>
              <Badge variant="indigo">{recentActivity.length}</Badge>
            </div>
          }
          items={notificationItems}
          trigger={
            <button
              type="button"
              aria-label={`Notifications (${recentActivity.length} recent votes)`}
              className="relative flex h-8 w-8 items-center justify-center rounded-lg border border-[var(--pv-border-subtle)] bg-[var(--pv-bg-surface)] text-[var(--pv-text-secondary)] transition-colors hover:bg-[var(--pv-bg-subtle)] hover:text-[var(--pv-text-primary)] focus-visible:outline-2 focus-visible:outline-indigo-600 cursor-pointer"
            >
              <Bell className="h-4 w-4" />
              {recentActivity.length > 0 && (
                <span className="absolute top-1.5 right-1.5 h-1.5 w-1.5 rounded-full bg-indigo-600 dark:bg-indigo-400" />
              )}
            </button>
          }
        />

        <button
          type="button"
          onClick={toggleTheme}
          aria-label={theme === 'dark' ? 'Switch to light theme' : 'Switch to dark theme'}
          title={theme === 'dark' ? 'Switch to light mode' : 'Switch to dark mode'}
          className="flex h-8 w-8 items-center justify-center rounded-lg border border-[var(--pv-border-subtle)] bg-[var(--pv-bg-surface)] text-[var(--pv-text-secondary)] transition-colors hover:bg-[var(--pv-bg-subtle)] hover:text-[var(--pv-text-primary)] focus-visible:outline-2 focus-visible:outline-indigo-600 cursor-pointer"
        >
          {theme === 'dark' ? <Sun className="h-4 w-4" /> : <Moon className="h-4 w-4" />}
        </button>

        <Dropdown
          align="right"
          header={
            <div>
              <p className="text-xs font-semibold text-[var(--pv-text-primary)]">
                {displayName}
              </p>
              <p className="text-[11px] text-[var(--pv-text-muted)]">
                {displayEmail}
              </p>
            </div>
          }
          items={profileMenuItems}
          trigger={
            <button
              type="button"
              aria-label={`Open account menu for ${displayName}`}
              className="flex items-center gap-2 rounded-lg border border-[var(--pv-border-subtle)] bg-[var(--pv-bg-surface)] py-1 pr-2 pl-1.5 text-left transition-colors hover:bg-[var(--pv-bg-subtle)] focus-visible:outline-2 focus-visible:outline-indigo-600 cursor-pointer"
            >
              <span className="flex h-6 w-6 items-center justify-center overflow-hidden rounded-md bg-indigo-600 text-[11px] font-semibold text-white">
                {user?.avatarUrl ? (
                  <img
                    src={user.avatarUrl}
                    alt={displayName}
                    referrerPolicy="no-referrer"
                    className="h-full w-full object-cover"
                  />
                ) : (
                  displayInitials
                )}
              </span>
              <span className="hidden lg:block text-xs font-medium text-[var(--pv-text-primary)]">
                {displayName}
              </span>
              <ChevronDown className="h-3.5 w-3.5 text-[var(--pv-text-muted)]" />
            </button>
          }
        />

        <button
          type="button"
          onClick={handleLogout}
          aria-label="Sign out"
          title="Sign out"
          className="hidden sm:flex h-8 items-center gap-1.5 rounded-lg border border-[var(--pv-border-subtle)] bg-[var(--pv-bg-surface)] px-2.5 text-xs font-medium text-[var(--pv-text-secondary)] transition-colors hover:bg-rose-50 hover:text-rose-700 hover:border-rose-200 dark:hover:bg-rose-500/10 dark:hover:text-rose-300 focus-visible:outline-2 focus-visible:outline-indigo-600 cursor-pointer"
        >
          <LogOut className="h-3.5 w-3.5" />
          <span className="hidden md:inline">Logout</span>
        </button>
      </div>
    </header>
  )
}
