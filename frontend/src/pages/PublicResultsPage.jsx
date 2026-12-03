import {
  AlertCircle,
  ArrowLeft,
  Check,
  Clock,
  Copy,
  EyeOff,
  Lock,
  Moon,
  Radio,
  Sun,
  Vote,
} from 'lucide-react'
import { useCallback, useEffect, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { BrandLogo } from '../components/navigation/BrandLogo'
import { LiveResultsChart } from '../components/polls/LiveResultsChart'
import { Badge } from '../components/ui/Badge'
import { Button } from '../components/ui/Button'
import { Card, CardContent, CardHeader } from '../components/ui/Card'
import { Skeleton } from '../components/ui/Skeleton'
import { useApp } from '../hooks/useApp'
import { usePollWebSocket } from '../hooks/usePollWebSocket'
import { useToast } from '../hooks/useToast'
import { extractApiError } from '../services/authService'
import {
  POLL_TYPE_LABELS,
  buildPublicResultsUrl,
  getPublicPollResults,
} from '../services/pollService'
import { cn } from '../utils/cn'
import { formatTimestamp } from '../utils/formatters'

const SEGMENT_COLORS = [
  'bg-indigo-600 dark:bg-indigo-400',
  'bg-emerald-600 dark:bg-emerald-400',
  'bg-violet-600 dark:bg-violet-400',
  'bg-amber-500 dark:bg-amber-400',
  'bg-sky-600 dark:bg-sky-400',
  'bg-rose-500 dark:bg-rose-400',
]

const CONNECTION_BADGE = {
  connected: { label: 'Live', variant: 'emerald', dot: true },
  connecting: { label: 'Connecting', variant: 'indigo', dot: true },
  reconnecting: { label: 'Reconnecting', variant: 'amber', dot: true },
  disconnected: { label: 'Disconnected', variant: 'neutral', dot: false },
}

export function PublicResultsPage() {
  const { shareId } = useParams()
  return <PublicResultsContent key={shareId} shareId={shareId} />
}

function PublicResultsContent({ shareId }) {
  const { theme, toggleTheme } = useApp()
  const toast = useToast()

  const [poll, setPoll] = useState(null)
  const [results, setResults] = useState(null)
  const [resultsHidden, setResultsHidden] = useState(false)
  const [recentActivity, setRecentActivity] = useState([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [copied, setCopied] = useState(false)

  useEffect(() => {
    let active = true

    getPublicPollResults(shareId)
      .then((payload) => {
        if (!active) return
        setPoll(payload?.poll || null)
        setResultsHidden(Boolean(payload?.resultsHidden))
        setResults(payload?.results || null)
        setError('')
      })
      .catch((err) => {
        if (!active) return
        setError(extractApiError(err, 'Poll results are unavailable or this link is invalid.'))
      })
      .finally(() => {
        if (active) setLoading(false)
      })

    return () => {
      active = false
    }
  }, [shareId])

  const applySnapshot = useCallback(
    (snapshot) => {
      if (!snapshot || (snapshot.shareId && snapshot.shareId !== shareId)) return

      setPoll((prev) =>
        prev
          ? {
              ...prev,
              status: snapshot.status,
              isExpired: snapshot.isExpired,
              isNotStarted: snapshot.isNotStarted,
              isVotingOpen: snapshot.isVotingOpen,
              statusReason: snapshot.statusReason,
            }
          : prev
      )

      if (snapshot.resultsHidden) {
        setResultsHidden(true)
        setResults(null)
        return
      }

      setResultsHidden(false)
      setResults((prev) => {
        if (prev && snapshot.updatedAt && prev.updatedAt) {
          const prevTime = new Date(prev.updatedAt).getTime()
          const nextTime = new Date(snapshot.updatedAt).getTime()
          if (
            !Number.isNaN(prevTime) &&
            !Number.isNaN(nextTime) &&
            nextTime < prevTime &&
            snapshot.totalVotes <= prev.totalVotes
          ) {
            return prev
          }
        }
        if (prev && snapshot.totalVotes > prev.totalVotes) {
          const delta = snapshot.totalVotes - prev.totalVotes
          setRecentActivity((actPrev) => [
            {
              id: `res-${snapshot.updatedAt}-${snapshot.totalVotes}`,
              label:
                delta === 1
                  ? 'New anonymous vote recorded'
                  : `${delta} new anonymous votes recorded`,
              submittedAt: snapshot.updatedAt || new Date().toISOString(),
            },
            ...actPrev,
          ].slice(0, 5))
        }
        return snapshot
      })
    },
    [shareId]
  )

  const handleReconnectSync = useCallback(async () => {
    const payload = await getPublicPollResults(shareId)
    if (payload?.poll) {
      setPoll(payload.poll)
    }
    setResultsHidden(Boolean(payload?.resultsHidden))
    if (payload?.results) {
      setResults(payload.results)
    } else if (payload?.resultsHidden) {
      setResults(null)
    }
  }, [shareId])

  const isLiveSocketActive = Boolean(poll && poll.status !== 'closed' && !poll.isExpired)

  const { connectionStatus } = usePollWebSocket(
    shareId,
    isLiveSocketActive,
    applySnapshot,
    handleReconnectSync
  )

  const handleCopyResultsLink = async () => {
    const url = buildPublicResultsUrl(shareId)
    if (!url) return
    try {
      await navigator.clipboard.writeText(url)
      setCopied(true)
      toast.success('Results link copied', 'Share this link to let viewers watch live updates.')
      window.setTimeout(() => setCopied(false), 2000)
    } catch {
      toast.error('Copy failed', 'Please copy the URL from your browser address bar.')
    }
  }

  const connBadge = CONNECTION_BADGE[connectionStatus] || CONNECTION_BADGE.disconnected
  const totalVotes = results?.totalVotes ?? 0
  const options = results?.options || []
  const totalOptionSelections = options.reduce((sum, opt) => sum + (opt.votes || 0), 0)

  const pollStatus = poll?.status
  const pollExpired = Boolean(poll?.isExpired)
  const pollExpiresAt = poll?.expiresAt

  useEffect(() => {
    if (pollStatus !== 'active' || pollExpired || !pollExpiresAt) return undefined
    const expiresMs = Date.parse(pollExpiresAt)
    if (Number.isNaN(expiresMs)) return undefined
    const delayMs = expiresMs - Date.now()
    if (delayMs <= 0 || delayMs > 24 * 60 * 60 * 1000) return undefined

    const timer = window.setTimeout(() => {
      void handleReconnectSync()
    }, delayMs + 250)
    return () => window.clearTimeout(timer)
  }, [pollStatus, pollExpired, pollExpiresAt, handleReconnectSync])

  return (
    <div className="min-h-screen bg-[var(--pv-bg-canvas)] text-[var(--pv-text-primary)]">
      <header className="border-b border-[var(--pv-border-subtle)] bg-[var(--pv-bg-surface)]/92 px-4 py-3.5 backdrop-blur-md sm:px-6">
        <div className="mx-auto flex max-w-4xl items-center justify-between gap-3">
          <div className="flex items-center gap-3">
            <Link to="/" aria-label="PulseVote Home">
              <BrandLogo />
            </Link>
            <Badge variant={connBadge.variant} dot={connBadge.dot}>
              {connBadge.label}
            </Badge>
          </div>

          <div className="flex items-center gap-2">
            {poll?.isVotingOpen && (
              <Link to={`/poll/${shareId}`}>
                <Button variant="secondary" size="sm">
                  <ArrowLeft className="h-3.5 w-3.5" />
                  <span>Vote in Poll</span>
                </Button>
              </Link>
            )}

            <button
              type="button"
              onClick={toggleTheme}
              aria-label={theme === 'dark' ? 'Switch to light theme' : 'Switch to dark theme'}
              className="flex h-8 w-8 items-center justify-center rounded-lg border border-[var(--pv-border-subtle)] bg-[var(--pv-bg-surface)] text-[var(--pv-text-secondary)] hover:bg-[var(--pv-bg-subtle)] focus-visible:outline-2 focus-visible:outline-indigo-600 cursor-pointer"
            >
              {theme === 'dark' ? <Sun className="h-4 w-4" /> : <Moon className="h-4 w-4" />}
            </button>
          </div>
        </div>
      </header>

      <main className="mx-auto max-w-4xl space-y-6 px-4 py-8 sm:px-6 sm:py-10">
        {loading ? (
          <div className="space-y-4">
            <Card>
              <CardContent className="space-y-3 p-6">
                <Skeleton className="h-5 w-40" />
                <Skeleton className="h-7 w-3/4" />
                <Skeleton className="h-4 w-1/2" />
              </CardContent>
            </Card>
            <Card>
              <CardContent className="space-y-3 p-6">
                <Skeleton className="h-12 w-full" />
                <Skeleton className="h-12 w-full" />
                <Skeleton className="h-12 w-full" />
              </CardContent>
            </Card>
          </div>
        ) : error || !poll ? (
          <Card>
            <CardContent className="space-y-4 p-8 text-center">
              <div className="mx-auto flex h-12 w-12 items-center justify-center rounded-xl bg-rose-50 text-rose-600 dark:bg-rose-500/15 dark:text-rose-400">
                <AlertCircle className="h-6 w-6" />
              </div>
              <h1 className="text-lg font-semibold text-[var(--pv-text-primary)]">
                Results unavailable
              </h1>
              <p className="mx-auto max-w-md text-sm text-[var(--pv-text-muted)]">
                {error || 'We could not locate results for this poll link.'}
              </p>
              <div className="pt-1">
                <Link to="/">
                  <Button variant="secondary" size="sm">
                    Return Home
                  </Button>
                </Link>
              </div>
            </CardContent>
          </Card>
        ) : (
          <>
            {/* Poll Summary & Share Controls */}
            <Card>
              <CardContent className="space-y-4 p-6">
                <div className="flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
                  <div className="space-y-1.5 min-w-0">
                    <div className="flex flex-wrap items-center gap-2">
                      <Badge
                        variant={
                          poll.status === 'closed'
                            ? 'neutral'
                            : poll.isExpired
                              ? 'rose'
                              : 'emerald'
                        }
                        dot={poll.status === 'active' && !poll.isExpired}
                      >
                        {poll.status === 'closed'
                          ? 'Closed'
                          : poll.isExpired
                            ? 'Expired'
                            : poll.isNotStarted
                              ? 'Scheduled'
                              : 'Active Poll'}
                      </Badge>
                      <Badge variant="indigo">
                        {POLL_TYPE_LABELS[poll.pollType] || poll.pollType}
                      </Badge>
                      <Badge variant="outline">{poll.department}</Badge>
                    </div>

                    <h1 className="pt-1 text-xl font-semibold tracking-tight text-[var(--pv-text-primary)] sm:text-2xl">
                      {poll.question}
                    </h1>
                    {poll.description && (
                      <p className="text-sm text-[var(--pv-text-secondary)]">
                        {poll.description}
                      </p>
                    )}
                  </div>

                  <div className="flex shrink-0 flex-wrap items-center gap-2">
                    <Button variant="secondary" size="sm" onClick={handleCopyResultsLink}>
                      {copied ? (
                        <Check className="h-3.5 w-3.5 text-emerald-600" />
                      ) : (
                        <Copy className="h-3.5 w-3.5" />
                      )}
                      <span>{copied ? 'Link Copied' : 'Copy Results Link'}</span>
                    </Button>
                  </div>
                </div>

                {!poll.isVotingOpen && (
                  <div
                    role="status"
                    className="flex items-start gap-2.5 rounded-lg border border-amber-200 bg-amber-50 px-4 py-3 text-xs text-amber-900 dark:border-amber-500/30 dark:bg-amber-500/10 dark:text-amber-200"
                  >
                    {poll.statusReason === 'closed' ? (
                      <Lock className="mt-0.5 h-4 w-4 shrink-0" />
                    ) : (
                      <Clock className="mt-0.5 h-4 w-4 shrink-0" />
                    )}
                    <div>
                      <p className="font-semibold">
                        {poll.statusReason === 'closed'
                          ? 'This poll is closed'
                          : poll.statusReason === 'expired'
                            ? 'This poll has expired'
                            : 'This poll has not opened yet'}
                      </p>
                      <p className="mt-0.5 opacity-85">
                        {poll.statusReason === 'scheduled'
                          ? poll.startAt
                            ? `Voting opens on ${new Date(poll.startAt).toLocaleString()}.`
                            : 'Voting has not opened yet.'
                          : poll.expiresAt
                            ? `Voting window ended on ${new Date(poll.expiresAt).toLocaleString()}.`
                            : 'Final tally shown below.'}
                      </p>
                    </div>
                  </div>
                )}

                <div className="flex flex-wrap items-center gap-x-6 gap-y-2 border-t border-[var(--pv-border-subtle)] pt-3 text-xs text-[var(--pv-text-muted)]">
                  <span className="inline-flex items-center gap-1.5 font-medium text-[var(--pv-text-primary)] tabular-nums">
                    <Vote className="h-3.5 w-3.5 text-indigo-600 dark:text-indigo-400" />
                    {resultsHidden
                      ? 'Results hidden until close'
                      : `${totalVotes.toLocaleString()} total ${totalVotes === 1 ? 'vote' : 'votes'}`}
                  </span>
                  <span className="inline-flex items-center gap-1.5 tabular-nums">
                    <Radio className="h-3.5 w-3.5 text-emerald-600 dark:text-emerald-400" />
                    Last updated: {results?.updatedAt ? formatTimestamp(results.updatedAt) : '—'}
                  </span>
                </div>
              </CardContent>
            </Card>

            {resultsHidden ? (
              <Card>
                <CardContent className="space-y-3 p-8 text-center">
                  <div className="mx-auto flex h-12 w-12 items-center justify-center rounded-xl bg-indigo-50 text-indigo-600 dark:bg-indigo-500/15 dark:text-indigo-400">
                    <EyeOff className="h-6 w-6" />
                  </div>
                  <h2 className="text-base font-semibold text-[var(--pv-text-primary)]">
                    Live results are hidden until this poll closes
                  </h2>
                  <p className="mx-auto max-w-md text-xs leading-relaxed text-[var(--pv-text-muted)]">
                    The poll organizer configured results to unlock automatically once voting closes.
                    Keep this page open and results will appear immediately when the poll concludes.
                  </p>
                  {poll.isVotingOpen && (
                    <div className="pt-2">
                      <Link to={`/poll/${shareId}`}>
                        <Button variant="primary" size="sm">
                          Cast Your Vote
                        </Button>
                      </Link>
                    </div>
                  )}
                </CardContent>
              </Card>
            ) : (
              <div className="grid grid-cols-1 gap-6 lg:grid-cols-12">
                <div className="lg:col-span-7">
                  <LiveResultsChart
                    results={results}
                    connectionStatus={isLiveSocketActive ? connectionStatus : 'disconnected'}
                    title="Live Results Breakdown"
                    recentActivity={recentActivity}
                  />
                </div>

                {/* Proportional Share Chart Visualization */}
                <div className="lg:col-span-5">
                  <Card className="h-full">
                    <CardHeader
                      title="Vote Distribution"
                      description="Proportional share across all answer choices"
                    />
                    <CardContent className="space-y-4">
                      {options.length === 0 ? (
                        <p className="text-xs text-[var(--pv-text-muted)]">
                          No options to visualize.
                        </p>
                      ) : totalVotes === 0 ? (
                        <div className="rounded-lg border border-dashed border-[var(--pv-border-default)] p-6 text-center text-xs text-[var(--pv-text-muted)]">
                          Share distribution chart updates as soon as the first vote arrives.
                        </div>
                      ) : (
                        <>
                          <div
                            className="flex h-4 w-full overflow-hidden rounded-full bg-[var(--pv-bg-muted)]"
                            role="img"
                            aria-label="Proportional vote distribution bar"
                          >
                            {options.map((opt, idx) => {
                              const sharePct =
                                totalOptionSelections > 0
                                  ? ((opt.votes || 0) / totalOptionSelections) * 100
                                  : 0
                              return (
                                <div
                                  key={opt.id}
                                  style={{ width: `${Math.max(sharePct, 0)}%` }}
                                  className={cn(
                                    'h-full transition-all duration-500 ease-out',
                                    SEGMENT_COLORS[idx % SEGMENT_COLORS.length]
                                  )}
                                  title={`${opt.text}: ${(opt.percentage || 0).toFixed(1)}% (${opt.votes})`}
                                />
                              )
                            })}
                          </div>

                          <div className="space-y-2.5 pt-1">
                            {options.map((opt, idx) => (
                              <div
                                key={opt.id}
                                className="flex items-center justify-between gap-3 text-xs"
                              >
                                <div className="flex min-w-0 items-center gap-2">
                                  <span
                                    className={cn(
                                      'h-2.5 w-2.5 shrink-0 rounded-sm',
                                      SEGMENT_COLORS[idx % SEGMENT_COLORS.length]
                                    )}
                                    aria-hidden="true"
                                  />
                                  <span className="truncate font-medium text-[var(--pv-text-primary)]">
                                    {opt.text}
                                  </span>
                                </div>
                                <span className="shrink-0 tabular-nums text-[var(--pv-text-muted)]">
                                  <strong className="font-semibold text-[var(--pv-text-primary)]">
                                    {(opt.percentage || 0).toFixed(1)}%
                                  </strong>{' '}
                                  ({opt.votes})
                                </span>
                              </div>
                            ))}
                          </div>
                        </>
                      )}
                    </CardContent>
                  </Card>
                </div>
              </div>
            )}
          </>
        )}
      </main>
    </div>
  )
}
