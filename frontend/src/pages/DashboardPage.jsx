import {
  Activity,
  Archive,
  BarChart2,
  Eye,
  MoreHorizontal,
  Plus,
  Radio,
  RefreshCw,
  Share2,
  StopCircle,
  Users,
  Vote,
} from 'lucide-react'
import { useCallback, useEffect, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { PageHeader } from '../components/navigation/PageHeader'
import { LiveResultsChart } from '../components/polls/LiveResultsChart'
import { SharePollModal } from '../components/polls/SharePollModal'
import { Badge } from '../components/ui/Badge'
import { Button } from '../components/ui/Button'
import { Card, CardContent, CardHeader } from '../components/ui/Card'
import { ConfirmDialog } from '../components/ui/ConfirmDialog'
import { Dropdown } from '../components/ui/Dropdown'
import { EmptyState } from '../components/ui/EmptyState'
import { StatCardSkeleton, TableRowSkeleton } from '../components/ui/Skeleton'
import { StatCard } from '../components/ui/StatCard'
import { useAuth } from '../hooks/useAuth'
import { usePollWebSocket } from '../hooks/usePollWebSocket'
import { useToast } from '../hooks/useToast'
import { extractApiError } from '../services/authService'
import {
  POLL_STATUS_META,
  POLL_TYPE_LABELS,
  closePoll,
  getPollStats,
  listPolls,
} from '../services/pollService'
import { formatTimestamp } from '../utils/formatters'

export function DashboardPage() {
  const navigate = useNavigate()
  const { user } = useAuth()
  const toast = useToast()
  const firstName = (user?.fullName || 'Workspace').split(' ')[0]

  const [polls, setPolls] = useState([])
  const [stats, setStats] = useState({
    totalPolls: 0,
    activePolls: 0,
    draftPolls: 0,
    closedPolls: 0,
    totalVotes: 0,
    recentActivity: [],
  })
  const [loading, setLoading] = useState(true)
  const [loadError, setLoadError] = useState('')
  const [reloadNonce, setReloadNonce] = useState(0)
  const [sharePoll, setSharePoll] = useState(null)
  const [pollToClose, setPollToClose] = useState(null)
  const [closing, setClosing] = useState(false)
  const [featuredResults, setFeaturedResults] = useState(null)

  const refreshDashboard = useCallback(() => {
    setLoading(true)
    setLoadError('')
    setReloadNonce((n) => n + 1)
  }, [])

  useEffect(() => {
    let active = true

    Promise.all([listPolls({ status: 'all', page: 1, limit: 10 }), getPollStats()])
      .then(([result, workspaceStats]) => {
        if (!active) return
        setPolls(result?.polls || [])
        if (workspaceStats) {
          setStats(workspaceStats)
        }
        setLoadError('')
      })
      .catch((err) => {
        if (!active) return
        const msg = extractApiError(err, 'Unable to load workspace polls.')
        setLoadError(msg)
        toast.error('Failed to load workspace polls', msg)
      })
      .finally(() => {
        if (active) setLoading(false)
      })

    return () => {
      active = false
    }
  }, [reloadNonce, toast])

  const featuredPoll = polls.find((p) => p.status === 'active') || polls[0] || null

  const handleFeaturedSnapshot = useCallback((snapshot) => {
    setFeaturedResults(snapshot)
    setPolls((prev) =>
      prev.map((item) =>
        item.shareId === snapshot.shareId
          ? { ...item, totalVotes: snapshot.totalVotes, status: snapshot.status }
          : item
      )
    )
    getPollStats()
      .then((freshStats) => {
        if (freshStats) setStats(freshStats)
      })
      .catch(() => {})
  }, [])

  const isFeaturedLive = Boolean(
    featuredPoll && featuredPoll.status === 'active' && !featuredPoll.isExpired
  )

  const { connectionStatus } = usePollWebSocket(
    featuredPoll?.shareId,
    isFeaturedLive,
    handleFeaturedSnapshot
  )

  const handleClosePoll = async () => {
    if (!pollToClose) return
    setClosing(true)
    try {
      await closePoll(pollToClose.id)
      toast.success('Poll closed', `"${pollToClose.title}" is now closed.`)
      setPollToClose(null)
      refreshDashboard()
    } catch (err) {
      toast.error('Close failed', extractApiError(err))
    } finally {
      setClosing(false)
    }
  }

  const featuredFallback = featuredPoll
    ? {
        shareId: featuredPoll.shareId,
        totalVotes: featuredPoll.totalVotes || 0,
        options: (featuredPoll.options || []).map((opt) => ({
          id: opt.id,
          text: opt.text,
          votes: opt.votes || 0,
          percentage:
            featuredPoll.totalVotes > 0
              ? Math.round(((opt.votes || 0) / featuredPoll.totalVotes) * 1000) / 10
              : 0,
        })),
      }
    : null

  return (
    <div className="space-y-6">
      <PageHeader
        title={`Welcome back, ${firstName}`}
        description="Monitor live employee engagement, real-time vote counts, and active workspace polls."
        badge={<Badge variant="emerald" dot>Live Workspace</Badge>}
        actions={
          <>
            <Button
              variant="secondary"
              size="md"
              onClick={refreshDashboard}
              loading={loading}
            >
              <RefreshCw className="h-4 w-4" />
              <span>Refresh</span>
            </Button>
            <Link to="/polls/create">
              <Button variant="primary" size="md">
                <Plus className="h-4 w-4" />
                <span>Create Poll</span>
              </Button>
            </Link>
          </>
        }
      />

      {/* Real KPI Metrics Row */}
      <section aria-label="Workspace metrics">
        {loading ? (
          <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4">
            <StatCardSkeleton />
            <StatCardSkeleton />
            <StatCardSkeleton />
            <StatCardSkeleton />
          </div>
        ) : (
          <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4">
            <StatCard
              title="Total Polls"
              value={String(stats.totalPolls)}
              subtitle={`${stats.draftPolls} draft ${stats.draftPolls === 1 ? 'poll' : 'polls'}`}
              icon={BarChart2}
              accent="indigo"
            />
            <StatCard
              title="Active Polls"
              value={String(stats.activePolls)}
              subtitle="accepting live responses"
              icon={Radio}
              accent="emerald"
            />
            <StatCard
              title="Closed Polls"
              value={String(stats.closedPolls)}
              subtitle="completed & locked"
              icon={Archive}
              accent="slate"
            />
            <StatCard
              title="Total Votes"
              value={(stats.totalVotes || 0).toLocaleString()}
              subtitle="verified participant responses"
              icon={Vote}
              accent="violet"
            />
          </div>
        )}
      </section>

      {/* Featured Live Poll & Recent Polls */}
      <div className="grid grid-cols-1 gap-6 lg:grid-cols-12">
        <div className="lg:col-span-5">
          {loading ? (
            <Card>
              <CardContent className="space-y-4">
                <StatCardSkeleton />
              </CardContent>
            </Card>
          ) : featuredPoll ? (
            <LiveResultsChart
              results={
                featuredResults?.shareId === featuredPoll.shareId
                  ? featuredResults
                  : featuredFallback
              }
              connectionStatus={
                isFeaturedLive ? connectionStatus : 'disconnected'
              }
              title={`Spotlight: ${featuredPoll.title}`}
            />
          ) : (
            <Card className="h-full">
              <CardHeader
                title="Live Spotlight"
                description="Real-time WebSocket results appear here once you create a poll"
              />
              <CardContent>
                <EmptyState
                  icon={Radio}
                  title="No active polls yet"
                  description="Create and publish a poll to watch votes arrive here in real time."
                  action={
                    <Link to="/polls/create">
                      <Button variant="primary" size="sm">
                        <Plus className="h-4 w-4" />
                        <span>Create Poll</span>
                      </Button>
                    </Link>
                  }
                />
              </CardContent>
            </Card>
          )}
        </div>

        <div className="lg:col-span-7">
          <Card className="h-full">
            <CardHeader
              title="Recent Polls"
              description="Your latest polls with real-time share and management controls"
              action={
                <Link to="/polls">
                  <Button variant="secondary" size="sm">
                    View all polls
                  </Button>
                </Link>
              }
            />

            {loading ? (
              <div className="divide-y divide-[var(--pv-border-subtle)]">
                <TableRowSkeleton />
                <TableRowSkeleton />
                <TableRowSkeleton />
              </div>
            ) : loadError ? (
              <div className="p-6">
                <EmptyState
                  icon={Activity}
                  title="Unable to load polls"
                  description={loadError}
                  action={
                    <Button variant="secondary" size="sm" onClick={refreshDashboard}>
                      <RefreshCw className="h-3.5 w-3.5" />
                      <span>Retry</span>
                    </Button>
                  }
                />
              </div>
            ) : polls.length === 0 ? (
              <div className="p-6">
                <EmptyState
                  icon={Vote}
                  title="No polls created yet"
                  description="Launch your first employee poll or feedback survey to share via link or QR code."
                  action={
                    <Link to="/polls/create">
                      <Button variant="primary" size="sm">
                        Create your first poll
                      </Button>
                    </Link>
                  }
                />
              </div>
            ) : (
              <div className="divide-y divide-[var(--pv-border-subtle)]">
                {polls.slice(0, 5).map((poll) => {
                  const statusMeta = POLL_STATUS_META[poll.status] || POLL_STATUS_META.closed
                  const typeLabel = POLL_TYPE_LABELS[poll.pollType] || poll.pollType

                  return (
                    <div
                      key={poll.id}
                      className="flex flex-col gap-3 px-5 py-4 transition-colors hover:bg-[var(--pv-bg-subtle)]/40 sm:flex-row sm:items-center sm:justify-between"
                    >
                      <div className="min-w-0 flex-1">
                        <div className="flex flex-wrap items-center gap-2">
                          <Link
                            to={`/polls/${poll.id}`}
                            className="truncate text-sm font-semibold text-[var(--pv-text-primary)] hover:text-indigo-600 dark:hover:text-indigo-400"
                          >
                            {poll.title}
                          </Link>
                          <Badge variant={statusMeta.variant} dot={statusMeta.dot}>
                            {statusMeta.label}
                          </Badge>
                          <Badge variant="outline">{typeLabel}</Badge>
                        </div>

                        <div className="mt-1 flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-[var(--pv-text-muted)]">
                          <span className="inline-flex items-center gap-1">
                            <Users className="h-3 w-3" />
                            {poll.department}
                          </span>
                          <span>·</span>
                          <span className="tabular-nums">{poll.totalVotes || 0} votes</span>
                          <span>·</span>
                          <span>{new Date(poll.createdAt).toLocaleDateString()}</span>
                        </div>
                      </div>

                      <div className="flex items-center justify-end gap-2">
                        {poll.status !== 'draft' && (
                          <Button
                            variant="secondary"
                            size="sm"
                            onClick={() => setSharePoll(poll)}
                          >
                            <Share2 className="h-3.5 w-3.5" />
                            <span>Share</span>
                          </Button>
                        )}

                        <Dropdown
                          items={[
                            {
                              id: 'details',
                              label: 'View Details & Live Results',
                              icon: Eye,
                              onClick: () => navigate(`/polls/${poll.id}`),
                            },
                            {
                              id: 'share',
                              label: 'Share & QR Code',
                              icon: Share2,
                              disabled: poll.status === 'draft',
                              onClick: () => setSharePoll(poll),
                            },
                            { divider: true },
                            {
                              id: 'close',
                              label: 'Close Poll',
                              icon: StopCircle,
                              danger: true,
                              disabled: poll.status === 'closed',
                              onClick: () => setPollToClose(poll),
                            },
                          ]}
                          trigger={
                            <button
                              type="button"
                              aria-label={`Actions for ${poll.title}`}
                              className="rounded-lg p-1.5 text-[var(--pv-text-muted)] transition-colors hover:bg-[var(--pv-bg-subtle)] hover:text-[var(--pv-text-primary)] cursor-pointer"
                            >
                              <MoreHorizontal className="h-4 w-4" />
                            </button>
                          }
                        />
                      </div>
                    </div>
                  )
                })}
              </div>
            )}
          </Card>
        </div>
      </div>

      {/* Real Latest Voting Activity */}
      <Card>
        <CardHeader
          title="Latest Voting Activity"
          description="Recent persisted participant votes across your workspace polls"
        />
        <CardContent>
          {loading ? (
            <div className="space-y-2">
              <TableRowSkeleton />
              <TableRowSkeleton />
            </div>
          ) : !stats.recentActivity || stats.recentActivity.length === 0 ? (
            <p className="text-xs text-[var(--pv-text-muted)]">
              No votes have been cast yet. Share an active poll link to collect real-time responses.
            </p>
          ) : (
            <div className="divide-y divide-[var(--pv-border-subtle)]">
              {stats.recentActivity.slice(0, 6).map((item) => (
                <div
                  key={item.voteId}
                  className="flex flex-col gap-1 py-2.5 sm:flex-row sm:items-center sm:justify-between"
                >
                  <div className="min-w-0 flex items-center gap-2.5">
                    <span className="h-2 w-2 shrink-0 rounded-full bg-emerald-500" aria-hidden="true" />
                    <Link
                      to={`/polls/${item.pollId}`}
                      className="truncate text-xs font-medium text-[var(--pv-text-primary)] hover:text-indigo-600 dark:hover:text-indigo-400"
                    >
                      {item.pollTitle}
                    </Link>
                    <Badge variant="outline">
                      {item.optionCount} {item.optionCount === 1 ? 'choice' : 'choices'}
                    </Badge>
                  </div>
                  <span className="text-[11px] tabular-nums text-[var(--pv-text-muted)]">
                    {formatTimestamp(item.submittedAt)}
                  </span>
                </div>
              ))}
            </div>
          )}
        </CardContent>
      </Card>

      <SharePollModal
        open={Boolean(sharePoll)}
        onClose={() => setSharePoll(null)}
        poll={sharePoll}
      />

      <ConfirmDialog
        open={Boolean(pollToClose)}
        onClose={() => setPollToClose(null)}
        onConfirm={handleClosePoll}
        loading={closing}
        title="Close poll?"
        description={
          pollToClose
            ? `Closing "${pollToClose.title}" will stop accepting responses and lock editing.`
            : ''
        }
        confirmLabel="Close Poll"
        variant="danger"
      />
    </div>
  )
}
