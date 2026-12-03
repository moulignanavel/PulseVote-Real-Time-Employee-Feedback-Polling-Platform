import { CheckCircle2, LogOut, Moon, ShieldCheck, Sun } from 'lucide-react'
import { useNavigate } from 'react-router-dom'
import { PageHeader } from '../components/navigation/PageHeader'
import { Badge } from '../components/ui/Badge'
import { Button } from '../components/ui/Button'
import { Card, CardContent, CardHeader } from '../components/ui/Card'
import { useApp } from '../hooks/useApp'
import { useAuth } from '../hooks/useAuth'
import { useToast } from '../hooks/useToast'
import { cn } from '../utils/cn'

export function SettingsPage() {
  const navigate = useNavigate()
  const { theme, setTheme } = useApp()
  const { user, logout } = useAuth()
  const toast = useToast()

  const handleSignOut = async () => {
    await logout()
    toast.success('Signed out', 'Your session has been closed securely.')
    navigate('/login', { replace: true })
  }

  return (
    <div className="space-y-6">
      <PageHeader
        title="Settings"
        description="Manage your PulseVote workspace appearance, profile details, and session security."
      />

      <div className="grid grid-cols-1 gap-6 lg:grid-cols-12">
        <div className="lg:col-span-7">
          <Card>
            <CardHeader
              title="Workspace & Appearance"
              description="Customize your PulseVote interface and view workspace metadata"
            />
            <CardContent className="space-y-5">
              <dl className="grid grid-cols-1 gap-3 sm:grid-cols-2 text-xs">
                <div className="rounded-lg border border-[var(--pv-border-subtle)] p-3">
                  <dt className="text-[var(--pv-text-muted)]">Workspace Name</dt>
                  <dd className="mt-1 font-semibold text-[var(--pv-text-primary)]">
                    {user?.workspaceName || 'PulseVote Workspace'}
                  </dd>
                </div>
                <div className="rounded-lg border border-[var(--pv-border-subtle)] p-3">
                  <dt className="text-[var(--pv-text-muted)]">Signed-In Account</dt>
                  <dd className="mt-1 truncate font-semibold text-[var(--pv-text-primary)]">
                    {user?.email || '—'}
                  </dd>
                </div>
              </dl>

              <div className="pt-1">
                <p className="text-xs font-medium text-[var(--pv-text-primary)]">
                  Interface Theme
                </p>
                <p className="mt-0.5 text-xs text-[var(--pv-text-muted)]">
                  Choose light or dark appearance for your browser session.
                </p>
                <div className="mt-3 grid grid-cols-2 gap-3">
                  {[
                    { id: 'light', label: 'Light Theme', icon: Sun },
                    { id: 'dark', label: 'Dark Mode', icon: Moon },
                  ].map(({ id, label, icon: Icon }) => {
                    const active = theme === id
                    return (
                      <button
                        key={id}
                        type="button"
                        onClick={() => {
                          setTheme(id)
                          toast.info('Theme updated', `Switched to ${label.toLowerCase()}.`)
                        }}
                        className={cn(
                          'flex items-center gap-2.5 rounded-lg border px-3.5 py-2.5 text-xs font-medium transition-all focus-visible:outline-2 focus-visible:outline-indigo-600 cursor-pointer',
                          active
                            ? 'border-indigo-500 bg-[var(--pv-accent-soft)] text-indigo-700 dark:text-indigo-300'
                            : 'border-[var(--pv-border-subtle)] bg-[var(--pv-bg-surface)] text-[var(--pv-text-secondary)] hover:bg-[var(--pv-bg-subtle)]'
                        )}
                      >
                        <Icon className="h-4 w-4" />
                        <span>{label}</span>
                      </button>
                    )
                  })}
                </div>
              </div>
            </CardContent>
          </Card>
        </div>

        <div className="lg:col-span-5">
          <Card>
            <CardHeader
              title="Account & Session Security"
              description="Active authentication status and workspace permissions"
              action={<Badge variant="emerald" dot>Protected</Badge>}
            />
            <CardContent className="space-y-4">
              <div className="flex items-start gap-2.5 rounded-lg border border-emerald-200/80 bg-emerald-50/70 p-3 text-xs text-emerald-900 dark:border-emerald-500/30 dark:bg-emerald-500/10 dark:text-emerald-200">
                <CheckCircle2 className="mt-0.5 h-4 w-4 shrink-0 text-emerald-600 dark:text-emerald-400" />
                <div>
                  <p className="font-semibold">Authenticated workspace session</p>
                  <p className="mt-0.5 text-[11px] opacity-85">
                    Protected with signed HttpOnly session cookies and owner-scoped poll controls.
                  </p>
                </div>
              </div>

              <dl className="grid grid-cols-2 gap-3 text-xs">
                <div className="rounded-lg border border-[var(--pv-border-subtle)] p-3">
                  <dt className="text-[var(--pv-text-muted)]">Role</dt>
                  <dd className="mt-1 font-semibold capitalize text-[var(--pv-text-primary)]">
                    {user?.role || 'admin'}
                  </dd>
                </div>
                <div className="rounded-lg border border-[var(--pv-border-subtle)] p-3">
                  <dt className="text-[var(--pv-text-muted)]">Sign-in Method</dt>
                  <dd className="mt-1 font-semibold text-[var(--pv-text-primary)]">
                    {user?.authProvider || 'local'}
                  </dd>
                </div>
              </dl>

              <div className="flex items-center gap-2 rounded-lg border border-[var(--pv-border-subtle)] bg-[var(--pv-bg-subtle)]/45 p-3 text-xs text-[var(--pv-text-secondary)]">
                <ShieldCheck className="h-4 w-4 shrink-0 text-indigo-600 dark:text-indigo-400" />
                <span>Only signed-in creators can manage or close workspace polls.</span>
              </div>

              <Button variant="secondary" size="sm" onClick={handleSignOut} className="w-full">
                <LogOut className="h-3.5 w-3.5" />
                <span>Sign Out of Workspace</span>
              </Button>
            </CardContent>
          </Card>
        </div>
      </div>
    </div>
  )
}
