import {
  AlertCircle,
  BarChart3,
  CheckCircle2,
  Clock,
  EyeOff,
  Lock,
  Moon,
  ShieldCheck,
  Sun,
} from 'lucide-react'
import { useCallback, useEffect, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { BrandLogo } from '../components/navigation/BrandLogo'
import { LiveResultsChart } from '../components/polls/LiveResultsChart'
import { Badge } from '../components/ui/Badge'
import { Button } from '../components/ui/Button'
import { Card, CardContent, CardFooter, CardHeader } from '../components/ui/Card'
import { Skeleton } from '../components/ui/Skeleton'
import { useApp } from '../hooks/useApp'
import { usePollWebSocket } from '../hooks/usePollWebSocket'
import { useToast } from '../hooks/useToast'
import { extractApiError } from '../services/authService'
import { POLL_TYPE_LABELS, castPublicVote, getPublicPoll } from '../services/pollService'
import { cn } from '../utils/cn'

export function PublicPollPage() {
  const { shareId } = useParams()
  return <PublicPollContent key={shareId} shareId={shareId} />
}

function PublicPollContent({ shareId }) {
  const { theme, toggleTheme } = useApp()
  const toast = useToast()

  const [poll, setPoll] = useState(null)
  const [results, setResults] = useState(null)
  const [resultsHidden, setResultsHidden] = useState(false)
  const [recentActivity, setRecentActivity] = useState([])
  const [hasVoted, setHasVoted] = useState(false)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [voteError, setVoteError] = useState('')
  const [selectedIds, setSelectedIds] = useState([])
  const [submitting, setSubmitting] = useState(false)

  useEffect(() => {
    let active = true

    getPublicPoll(shareId)
      .then((payload) => {
        if (!active) return
        setPoll(payload?.poll || null)
        setResults(payload?.results || null)
        setResultsHidden(Boolean(payload?.resultsHidden || payload?.results?.resultsHidden))
        setHasVoted(Boolean(payload?.hasVoted))
        setError('')
        setVoteError('')
        setSelectedIds([])
      })
      .catch((err) => {
        if (active) {
          setError(extractApiError(err, 'This public poll link is invalid or no longer available.'))
        }
      })
      .finally(() => {
        if (active) setLoading(false)
      })

    return () => {
      active = false
    }
  }, [shareId])

  const handleResultsUpdate = useCallback((snapshot) => {
    const hidden = Boolean(snapshot?.resultsHidden)
    setResultsHidden(hidden)
    setResults((prev) => {
      if (prev?.updatedAt && snapshot?.updatedAt) {
        const prevMs = Date.parse(prev.updatedAt)
        const nextMs = Date.parse(snapshot.updatedAt)
        if (!Number.isNaN(prevMs) && !Number.isNaN(nextMs) && nextMs < prevMs) {
          return prev
        }
      }
      if (!hidden && prev && !prev.resultsHidden && snapshot.totalVotes > prev.totalVotes) {
        const delta = snapshot.totalVotes - prev.totalVotes
        setRecentActivity((actPrev) => [
          {
            id: `pub-${snapshot.updatedAt}-${snapshot.totalVotes}`,
            label:
              delta === 1
                ? 'New anonymous vote recorded'
                : `${delta} new anonymous votes recorded`,
            submittedAt: snapshot.updatedAt || new Date().toISOString(),
          },
          ...actPrev,
        ].slice(0, 4))
      }
      return snapshot
    })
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
  }, [])

  const isLiveSocketActive = Boolean(poll && poll.status !== 'closed' && !poll.isExpired)

  const handleReconnectSync = useCallback(async () => {
    const payload = await getPublicPoll(shareId)
    if (payload?.poll) {
      setPoll(payload.poll)
    }
    if (payload?.results) {
      setResults(payload.results)
    }
    setResultsHidden(Boolean(payload?.resultsHidden || payload?.results?.resultsHidden))
    if (typeof payload?.hasVoted === 'boolean') {
      setHasVoted(payload.hasVoted)
    }
  }, [shareId])

  const { connectionStatus } = usePollWebSocket(
    shareId,
    isLiveSocketActive,
    handleResultsUpdate,
    handleReconnectSync
  )

  const isVotingOpen = Boolean(poll?.isVotingOpen)
  const allowMultiple = Boolean(poll?.allowMultiple)

  const handleToggleOption = (optionId) => {
    if (!isVotingOpen || hasVoted || submitting) return
    setVoteError('')

    if (allowMultiple) {
      setSelectedIds((prev) =>
        prev.includes(optionId) ? prev.filter((id) => id !== optionId) : [...prev, optionId]
      )
    } else {
      setSelectedIds([optionId])
    }
  }

  const handleSubmitVote = async (e) => {
    e.preventDefault()
    if (!isVotingOpen || hasVoted || submitting) return

    if (selectedIds.length === 0) {
      const msg = 'Please choose at least one option before submitting.'
      setVoteError(msg)
      toast.warning('Selection required', msg)
      return
    }

    setSubmitting(true)
    setVoteError('')
    try {
      const data = await castPublicVote(shareId, selectedIds)
      if (typeof data?.resultsHidden === 'boolean') {
        setResultsHidden(data.resultsHidden)
      }
      if (data?.results) {
        handleResultsUpdate(data.results)
      }
      setHasVoted(true)
      toast.success('Vote recorded', 'Your vote was saved and broadcast live.')
    } catch (err) {
      const msg = extractApiError(err, 'Unable to record your vote. Please try again.')
      setVoteError(msg)
      if (err?.response?.status === 409 && err?.response?.data?.error === 'already_voted') {
        setHasVoted(true)
      }
      toast.error('Vote rejected', msg)
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <div className="min-h-screen bg-[var(--pv-bg-canvas)] text-[var(--pv-text-primary)]">
      <header className="border-b border-[var(--pv-border-subtle)] bg-[var(--pv-bg-surface)]/90 px-4 py-3.5 backdrop-blur-md sm:px-6">
        <div className="mx-auto flex max-w-2xl items-center justify-between">
          <div aria-label="PulseVote">
            <BrandLogo />
          </div>

          <button
            type="button"
            onClick={toggleTheme}
            aria-label={theme === 'dark' ? 'Switch to light theme' : 'Switch to dark theme'}
            className="flex h-8 w-8 items-center justify-center rounded-lg border border-[var(--pv-border-subtle)] bg-[var(--pv-bg-surface)] text-[var(--pv-text-secondary)] hover:bg-[var(--pv-bg-subtle)] focus-visible:outline-2 focus-visible:outline-indigo-600 cursor-pointer"
          >
            {theme === 'dark' ? <Sun className="h-4 w-4" /> : <Moon className="h-4 w-4" />}
          </button>
        </div>
      </header>

      <main className="mx-auto max-w-2xl space-y-6 px-4 py-8 sm:px-6 sm:py-10">
        {loading ? (
          <Card>
            <CardContent className="space-y-4 p-6">
              <Skeleton className="h-5 w-32" />
              <Skeleton className="h-7 w-3/4" />
              <Skeleton className="h-12 w-full" />
              <Skeleton className="h-12 w-full" />
            </CardContent>
          </Card>
        ) : error || !poll ? (
          <Card>
            <CardContent className="space-y-4 p-8 text-center">
              <div className="mx-auto flex h-12 w-12 items-center justify-center rounded-xl bg-rose-50 text-rose-600 dark:bg-rose-500/15 dark:text-rose-400">
                <AlertCircle className="h-6 w-6" />
              </div>
              <h1 className="text-lg font-semibold text-[var(--pv-text-primary)]">
                Poll unavailable
              </h1>
              <p className="mx-auto max-w-md text-sm text-[var(--pv-text-muted)]">
                {error || 'We could not find an active poll for this link.'}
              </p>
            </CardContent>
          </Card>
        ) : (
          <>
            <form onSubmit={handleSubmitVote}>
              <Card>
                <CardHeader
                  title={poll.title}
                  description={poll.description || undefined}
                  action={
                    <div className="flex flex-wrap items-center gap-1.5">
                      <Badge variant="indigo">
                        {POLL_TYPE_LABELS[poll.pollType] || poll.pollType}
                      </Badge>
                      <Badge variant="outline">{poll.department}</Badge>
                    </div>
                  }
                />

                <CardContent className="space-y-5 p-6">
                  {!isVotingOpen && (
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
                              : 'This poll is not open yet'}
                        </p>
                        <p className="mt-0.5 opacity-85">
                          {poll.statusReason === 'scheduled' && poll.startAt
                            ? `Scheduled to open on ${new Date(poll.startAt).toLocaleString()}.`
                            : poll.expiresAt
                              ? `Voting window ended on ${new Date(poll.expiresAt).toLocaleString()}.`
                              : 'Responses are currently disabled.'}
                        </p>
                      </div>
                    </div>
                  )}

                  {hasVoted && (
                    <div
                      role="status"
                      className="flex items-start gap-2.5 rounded-lg border border-emerald-200 bg-emerald-50 px-4 py-3 text-xs text-emerald-900 dark:border-emerald-500/30 dark:bg-emerald-500/10 dark:text-emerald-200"
                    >
                      <CheckCircle2 className="mt-0.5 h-4 w-4 shrink-0 text-emerald-600 dark:text-emerald-400" />
                      <div>
                        <p className="font-semibold">Your vote has been recorded</p>
                        <p className="mt-0.5 opacity-85">
                          Live results below update automatically as other participants vote.
                        </p>
                      </div>
                    </div>
                  )}

                  {voteError && (
                    <div
                      role="alert"
                      className="flex items-start gap-2.5 rounded-lg border border-rose-200 bg-rose-50 px-4 py-3 text-xs text-rose-800 dark:border-rose-500/30 dark:bg-rose-500/10 dark:text-rose-200"
                    >
                      <AlertCircle className="mt-0.5 h-4 w-4 shrink-0 text-rose-600 dark:text-rose-400" />
                      <span>{voteError}</span>
                    </div>
                  )}

                  <div>
                    <h1 className="text-lg font-semibold tracking-tight text-[var(--pv-text-primary)]">
                      {poll.question}
                    </h1>
                    {!hasVoted && isVotingOpen && (
                      <p className="mt-1 text-xs text-[var(--pv-text-muted)]">
                        {allowMultiple ? 'Choose one or more options.' : 'Choose one option.'}
                      </p>
                    )}
                  </div>

                  {!hasVoted && (
                    <div
                      role={allowMultiple ? 'group' : 'radiogroup'}
                      aria-label={poll.question}
                      className="space-y-2.5"
                    >
                      {poll.options?.map((opt) => {
                        const selected = selectedIds.includes(opt.id)
                        return (
                          <button
                            key={opt.id}
                            type="button"
                            role={allowMultiple ? undefined : 'radio'}
                            aria-checked={allowMultiple ? undefined : selected}
                            aria-pressed={allowMultiple ? selected : undefined}
                            disabled={!isVotingOpen || submitting}
                            onClick={() => handleToggleOption(opt.id)}
                            className={cn(
                              'flex w-full items-center justify-between gap-3 rounded-xl border px-4 py-3 text-left text-sm font-medium transition-all focus-visible:outline-2 focus-visible:outline-indigo-600',
                              isVotingOpen && !submitting
                                ? 'cursor-pointer'
                                : 'cursor-not-allowed opacity-65',
                              selected
                                ? 'border-indigo-600 bg-indigo-50/75 text-indigo-950 ring-1 ring-indigo-600/20 dark:border-indigo-400 dark:bg-indigo-500/15 dark:text-indigo-100'
                                : 'border-[var(--pv-border-subtle)] bg-[var(--pv-bg-surface)] text-[var(--pv-text-primary)] hover:border-[var(--pv-border-default)] hover:bg-[var(--pv-bg-subtle)]/40'
                            )}
                          >
                            <span>{opt.text}</span>
                            <span
                              className={cn(
                                'flex h-4 w-4 shrink-0 items-center justify-center border',
                                allowMultiple ? 'rounded' : 'rounded-full',
                                selected
                                  ? 'border-indigo-600 bg-indigo-600 dark:border-indigo-400 dark:bg-indigo-400'
                                  : 'border-[var(--pv-border-default)]'
                              )}
                            >
                              {selected && <span className="h-1.5 w-1.5 rounded-full bg-white" />}
                            </span>
                          </button>
                        )
                      })}
                    </div>
                  )}
                </CardContent>

                <CardFooter>
                  <span className="inline-flex items-center gap-1.5 text-xs text-[var(--pv-text-muted)]">
                    <ShieldCheck className="h-3.5 w-3.5 text-indigo-600 dark:text-indigo-400" />
                    <span>
                      {poll.anonymousVoting
                        ? 'Anonymous response · No login required'
                        : 'No login required'}
                    </span>
                  </span>

                  {!hasVoted && (
                    <Button
                      type="submit"
                      variant="primary"
                      size="md"
                      loading={submitting}
                      disabled={!isVotingOpen || submitting}
                    >
                      {submitting
                        ? 'Submitting...'
                        : isVotingOpen
                          ? 'Submit Vote'
                          : 'Voting Unavailable'}
                    </Button>
                  )}
                </CardFooter>
              </Card>
            </form>

            {resultsHidden ? (
              <Card>
                <CardContent className="flex flex-col items-start justify-between gap-4 p-6 sm:flex-row sm:items-center">
                  <div className="flex items-start gap-3">
                    <div className="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-slate-100 text-slate-600 dark:bg-slate-800 dark:text-slate-300">
                      <EyeOff className="h-5 w-5" />
                    </div>
                    <div>
                      <h2 className="text-sm font-semibold text-[var(--pv-text-primary)]">
                        Results are hidden until this poll closes
                      </h2>
                      <p className="mt-1 text-xs text-[var(--pv-text-muted)]">
                        To prevent bias while voting is open, live percentages will be revealed automatically once the poll ends.
                      </p>
                    </div>
                  </div>
                  <Link
                    to={`/poll/${shareId}/results`}
                    className="inline-flex shrink-0 items-center gap-1.5 rounded-lg border border-[var(--pv-border-subtle)] bg-[var(--pv-bg-surface)] px-3 py-2 text-xs font-medium text-[var(--pv-text-primary)] transition hover:bg-[var(--pv-bg-subtle)]"
                  >
                    <BarChart3 className="h-3.5 w-3.5 text-indigo-600 dark:text-indigo-400" />
                    Live Results Page
                  </Link>
                </CardContent>
              </Card>
            ) : (
              <div className="space-y-3">
                <LiveResultsChart
                  results={results}
                  connectionStatus={connectionStatus}
                  title="Live Poll Results"
                  recentActivity={recentActivity}
                />
                <div className="flex justify-end">
                  <Link
                    to={`/poll/${shareId}/results`}
                    className="inline-flex items-center gap-1.5 text-xs font-medium text-indigo-600 hover:text-indigo-700 dark:text-indigo-400 dark:hover:text-indigo-300"
                  >
                    <BarChart3 className="h-3.5 w-3.5" />
                    Open full live results page
                  </Link>
                </div>
              </div>
            )}
          </>
        )}
      </main>
    </div>
  )
}
