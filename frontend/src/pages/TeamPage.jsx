import { Check, Copy, Mail, ShieldCheck, Users } from 'lucide-react'
import { useState } from 'react'
import { PageHeader } from '../components/navigation/PageHeader'
import { Badge } from '../components/ui/Badge'
import { Button } from '../components/ui/Button'
import { Card, CardContent, CardHeader } from '../components/ui/Card'
import { useAuth } from '../hooks/useAuth'
import { useToast } from '../hooks/useToast'

function getInitials(name) {
  if (!name) return 'PV'
  return name
    .trim()
    .split(/\s+/)
    .slice(0, 2)
    .map((p) => p[0]?.toUpperCase() || '')
    .join('')
}

export function TeamPage() {
  const { user } = useAuth()
  const toast = useToast()
  const [copied, setCopied] = useState(false)

  const handleCopyEmail = async () => {
    if (!user?.email) return
    try {
      await navigator.clipboard.writeText(user.email)
      setCopied(true)
      toast.success('Email copied', `${user.email} copied to clipboard.`)
      window.setTimeout(() => setCopied(false), 2000)
    } catch {
      toast.error('Copy failed', 'Clipboard access is blocked by your browser.')
    }
  }

  return (
    <div className="space-y-6">
      <PageHeader
        title="Workspace Access"
        description="Authenticated organizer profile and participant voting model for this workspace."
      />

      <div className="grid grid-cols-1 gap-6 lg:grid-cols-12">
        <div className="lg:col-span-7">
          <Card>
            <CardHeader
              title="Authenticated Organizer"
              description="Current signed-in administrator for this PulseVote workspace"
              action={<Badge variant="indigo">{user?.role || 'admin'}</Badge>}
            />
            <CardContent className="space-y-5">
              <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
                <div className="flex items-center gap-3.5 min-w-0">
                  <div className="flex h-11 w-11 shrink-0 items-center justify-center overflow-hidden rounded-xl bg-indigo-600 text-sm font-semibold text-white">
                    {user?.avatarUrl ? (
                      <img
                        src={user.avatarUrl}
                        alt={user.fullName}
                        referrerPolicy="no-referrer"
                        className="h-full w-full object-cover"
                      />
                    ) : (
                      getInitials(user?.fullName)
                    )}
                  </div>
                  <div className="min-w-0">
                    <p className="truncate text-sm font-semibold text-[var(--pv-text-primary)]">
                      {user?.fullName || 'Workspace Owner'}
                    </p>
                    <p className="truncate text-xs text-[var(--pv-text-muted)]">
                      {user?.email || 'No email available'}
                    </p>
                  </div>
                </div>

                <Button variant="secondary" size="sm" onClick={handleCopyEmail} disabled={!user?.email}>
                  {copied ? <Check className="h-3.5 w-3.5 text-emerald-600" /> : <Copy className="h-3.5 w-3.5" />}
                  <span>{copied ? 'Copied' : 'Copy Email'}</span>
                </Button>
              </div>

              <dl className="grid grid-cols-1 gap-3 sm:grid-cols-2 text-xs">
                <div className="rounded-lg border border-[var(--pv-border-subtle)] p-3">
                  <dt className="text-[var(--pv-text-muted)]">Workspace</dt>
                  <dd className="mt-1 font-semibold text-[var(--pv-text-primary)]">
                    {user?.workspaceName || 'PulseVote Workspace'}
                  </dd>
                </div>
                <div className="rounded-lg border border-[var(--pv-border-subtle)] p-3">
                  <dt className="text-[var(--pv-text-muted)]">Authentication Provider</dt>
                  <dd className="mt-1 flex items-center gap-2 font-semibold text-[var(--pv-text-primary)]">
                    <Mail className="h-3.5 w-3.5 text-indigo-600 dark:text-indigo-400" />
                    <span>{user?.authProvider || 'local'}</span>
                  </dd>
                </div>
              </dl>
            </CardContent>
          </Card>
        </div>

        <div className="lg:col-span-5">
          <Card className="h-full">
            <CardHeader
              title="Participant Access Model"
              description="How employees participate in polls without Friction"
            />
            <CardContent className="space-y-4 text-xs text-[var(--pv-text-secondary)]">
              <div className="flex items-start gap-2.5 rounded-lg border border-[var(--pv-border-subtle)] bg-[var(--pv-bg-subtle)]/45 p-3.5">
                <Users className="mt-0.5 h-4 w-4 shrink-0 text-indigo-600 dark:text-indigo-400" />
                <div>
                  <p className="font-semibold text-[var(--pv-text-primary)]">No account required for voters</p>
                  <p className="mt-1 text-[var(--pv-text-muted)]">
                    Share any active poll URL or QR code with your team. Participants vote directly without creating an account.
                  </p>
                </div>
              </div>
              <div className="flex items-start gap-2.5 rounded-lg border border-[var(--pv-border-subtle)] bg-[var(--pv-bg-subtle)]/45 p-3.5">
                <ShieldCheck className="mt-0.5 h-4 w-4 shrink-0 text-emerald-600 dark:text-emerald-400" />
                <div>
                  <p className="font-semibold text-[var(--pv-text-primary)]">Owner-scoped poll management</p>
                  <p className="mt-1 text-[var(--pv-text-muted)]">
                    Creating, editing, activating, closing, and deleting polls are protected by JWT session checks tied to the poll creator.
                  </p>
                </div>
              </div>
            </CardContent>
          </Card>
        </div>
      </div>
    </div>
  )
}
