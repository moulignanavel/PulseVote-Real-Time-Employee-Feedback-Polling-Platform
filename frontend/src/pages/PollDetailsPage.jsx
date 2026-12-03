import {
  AlertCircle,
  ArrowLeft,
  Calendar,
  Edit3,
  Play,
  ShieldCheck,
  StopCircle,
  Trash2,
  Users,
} from 'lucide-react'
import { useCallback, useEffect, useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'
import { PageHeader } from '../components/navigation/PageHeader'
import { LiveResultsChart } from '../components/polls/LiveResultsChart'
import { PollQRCodeCard } from '../components/polls/PollQRCodeCard'
import { Badge } from '../components/ui/Badge'
import { Button } from '../components/ui/Button'
import { Card, CardContent, CardHeader } from '../components/ui/Card'
import { ConfirmDialog } from '../components/ui/ConfirmDialog'
import { Skeleton } from '../components/ui/Skeleton'
import { usePollWebSocket } from '../hooks/usePollWebSocket'
import { useToast } from '../hooks/useToast'
import { extractApiError } from '../services/authService'
import {
  POLL_STATUS_META,
  POLL_TYPE_LABELS,
  activatePoll,
  closePoll,
  deletePoll,
  getPollById,
  getPollStats,
} from '../services/pollService'

function formatDateTime(value) {
  if (!value) return 'Not scheduled'
  const d = new Date(value)
  if (Number.isNaN(d.getTime())) return '—'
  return d.toLocaleString()
}

export function PollDetailsPage() {
  const { id } = useParams()
  return <PollDetailsContent key={id} id={id} />
}

function PollDetailsContent({ id }) {
  const navigate = useNavigate()
  const toast = useToast()

  const [poll, setPoll] = useState(null)
  const [liveResults, setLiveResults] = useState(null)
  const [recentActivity, setRecentActivity] = useState([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [confirmAction, setConfirmAction] = useState(null)
  const [submitting, setSubmitting] = useState(false)

  useEffect(() => {
    let active = true

    Promise.all([getPollById(id), getPollStats().catch(() => null)])
      .then(([data, statsData]) => {
        if (!active) return
        setPoll(data)
        if (statsData?.recentActivity) {
          setRecentActivity(
            statsData.recentActivity
              .filter((item) => item.pollId === id)
              .slice(0, 5)
              .map((item) => ({
                id: item.voteId,
                label: `Anonymous response recorded (${item.optionCount} ${item.optionCount === 1 ? 'selection' : 'selections'})`,
                submittedAt: item.submittedAt,
              }))
          )
        }
        setError('')
      })
      .catch((err) => {
        if (!active) return
        setError(extractApiError(err, 'Unable to load poll details.'))
      })
      .finally(() => {
        if (active) setLoading(false)
      })

    return () => {
      active = false
    }
  }, [id])

  const applyOwnerPollSnapshot = useCallback((fresh) => {
    if (!fresh) return
    const totalVotes = Number(fresh.totalVotes || 0)
    const ownerSnapshot = {
      shareId: fresh.shareId,
      pollId: fresh.id,
      totalVotes,
      options: (fresh.options || []).map((opt) => ({
        id: opt.id,
        text: opt.text,
        votes: opt.votes,
        percentage: totalVotes > 0 ? Math.round((opt.votes * 10000) / totalVotes) / 100 : 0,
      })),
      status: fresh.status,
      isExpired: fresh.isExpired,
      isNotStarted: fresh.isNotStarted,
      isVotingOpen: fresh.isVotingOpen,
      statusReason: fresh.statusReason,
      updatedAt: new Date().toISOString(),
    }
    setLiveResults((prev) => {
      if (prev && ownerSnapshot.totalVotes > prev.totalVotes) {
        const delta = ownerSnapshot.totalVotes - prev.totalVotes
        setRecentActivity((actPrev) => [
          {
            id: `live-${ownerSnapshot.updatedAt}-${ownerSnapshot.totalVotes}`,
            label:
              delta === 1
                ? 'New anonymous vote recorded'
                : `${delta} new anonymous votes recorded`,
            submittedAt: ownerSnapshot.updatedAt,
          },
          ...actPrev,
        ].slice(0, 5))
      }
      return ownerSnapshot
    })
    setPoll(fresh)
  }, [])

  const handleSnapshot = useCallback((snapshot) => {
    if (snapshot?.resultsHidden) {
      setPoll((prev) =>
        prev
          ? {
              ...prev,
              status: snapshot.status,
              isExpired: snapshot.isExpired,
              isVotingOpen: snapshot.isVotingOpen,
            }
          : prev
      )
      getPollById(id)
        .then((fresh) => applyOwnerPollSnapshot(fresh))
        .catch(() => {})
      return
    }
    setLiveResults((prev) => {
      if (prev && snapshot.totalVotes > prev.totalVotes) {
        const delta = snapshot.totalVotes - prev.totalVotes
        setRecentActivity((actPrev) => [
          {
            id: `live-${snapshot.updatedAt}-${snapshot.totalVotes}`,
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
    setPoll((prev) =>
      prev
        ? {
            ...prev,
            totalVotes: snapshot.totalVotes,
            status: snapshot.status,
            isExpired: snapshot.isExpired,
            isVotingOpen: snapshot.isVotingOpen,
          }
        : prev
    )
  }, [applyOwnerPollSnapshot, id])

  const pollShareId = poll?.shareId
  const isLiveSocketActive = Boolean(poll && poll.status === 'active' && !poll.isExpired)

  const handleReconnectSync = useCallback(async () => {
    const fresh = await getPollById(id)
    applyOwnerPollSnapshot(fresh)
  }, [applyOwnerPollSnapshot, id])

  const { connectionStatus } = usePollWebSocket(
    pollShareId,
    isLiveSocketActive,
    handleSnapshot,
    handleReconnectSync
  )

  const handleActivate = async () => {
    if (!poll) return
    setSubmitting(true)
    try {
      const updated = await activatePoll(poll.id)
      setPoll(updated)
      toast.success('Poll activated', 'Your poll is live and ready to share.')
    } catch (err) {
      toast.error('Activation failed', extractApiError(err))
    } finally {
      setSubmitting(false)
    }
  }

  const handleConfirm = async () => {
    if (!poll || !confirmAction) return
    setSubmitting(true)
    try {
      if (confirmAction === 'close') {
        const updated = await closePoll(poll.id)
        setPoll(updated)
        toast.success('Poll closed', 'Poll is now closed.')
        setConfirmAction(null)
      } else if (confirmAction === 'delete') {
        await deletePoll(poll.id)
        toast.success('Poll deleted', `"${poll.title}" removed.`)
        navigate('/polls', { replace: true })
      }
    } catch (err) {
      toast.error('Action failed', extractApiError(err))
    } finally {
      setSubmitting(false)
    }
  }

  if (loading) {
    return (
      <div className="space-y-6">
        <Skeleton className="h-10 w-72" />
        <div className="grid grid-cols-1 gap-6 lg:grid-cols-12">
          <Card className="lg:col-span-7">
            <CardContent className="space-y-4">
              <Skeleton className="h-6 w-3/4" />
              <Skeleton className="h-20 w-full" />
              <Skeleton className="h-10 w-full" />
            </CardContent>
          </Card>
          <Card className="lg:col-span-5">
            <CardContent className="space-y-4">
              <Skeleton className="mx-auto h-48 w-48" />
            </CardContent>
          </Card>
        </div>
      </div>
    )
  }

  if (error || !poll) {
    return (
      <div className="space-y-4">
        <Link to="/polls">
          <Button variant="secondary" size="sm">
            <ArrowLeft className="h-3.5 w-3.5" />
            <span>Back to My Polls</span>
          </Button>
        </Link>
        <Card>
          <CardContent className="flex items-center gap-3 p-6 text-sm text-rose-700 dark:text-rose-300">
            <AlertCircle className="h-5 w-5 shrink-0" />
            <span>{error || 'Poll not found.'}</span>
          </CardContent>
        </Card>
      </div>
    )
  }

  const statusMeta = POLL_STATUS_META[poll.status] || POLL_STATUS_META.closed

  const fallbackResults = {
    shareId: poll.shareId,
    totalVotes: poll.totalVotes || 0,
    options: (poll.options || []).map((opt) => ({
      id: opt.id,
      text: opt.text,
      votes: opt.votes || 0,
      percentage:
        poll.totalVotes > 0 ? Math.round(((opt.votes || 0) / poll.totalVotes) * 1000) / 10 : 0,
    })),
  }

  return (
    <div className="space-y-6">
      <PageHeader
        title={poll.title}
        description={poll.description || 'Poll details, live results, and public sharing tools.'}
        badge={
          <div className="flex flex-wrap items-center gap-2">
            <Badge variant={statusMeta.variant} dot={statusMeta.dot}>
              {statusMeta.label}
            </Badge>
            {poll.isExpired && poll.status === 'active' && (
              <Badge variant="rose">Expired</Badge>
            )}
            <Badge variant="indigo">
              {POLL_TYPE_LABELS[poll.pollType] || poll.pollType}
            </Badge>
          </div>
        }
        actions={
          <>
            <Link to="/polls">
              <Button variant="secondary" size="sm">
                <ArrowLeft className="h-3.5 w-3.5" />
                <span>All Polls</span>
              </Button>
            </Link>

            {poll.status !== 'closed' && (
              <Link to={`/polls/${poll.id}/edit`}>
                <Button variant="secondary" size="sm">
                  <Edit3 className="h-3.5 w-3.5" />
                  <span>Edit</span>
                </Button>
              </Link>
            )}

            {poll.status === 'draft' && (
              <Button
                variant="primary"
                size="sm"
                loading={submitting}
                onClick={handleActivate}
              >
                <Play className="h-3.5 w-3.5" />
                <span>Activate</span>
              </Button>
            )}

            {poll.status !== 'closed' && (
              <Button
                variant="outline"
                size="sm"
                onClick={() => setConfirmAction('close')}
              >
                <StopCircle className="h-3.5 w-3.5" />
                <span>Close Poll</span>
              </Button>
            )}

            <Button
              variant="danger"
              size="sm"
              onClick={() => setConfirmAction('delete')}
            >
              <Trash2 className="h-3.5 w-3.5" />
              <span>Delete</span>
            </Button>
          </>
        }
      />

      <div className="grid grid-cols-1 gap-6 lg:grid-cols-12">
        {/* Left: Live Results & Metadata */}
        <div className="space-y-6 lg:col-span-7">
          <LiveResultsChart
            results={liveResults?.shareId === poll.shareId ? liveResults : fallbackResults}
            connectionStatus={isLiveSocketActive ? connectionStatus : 'disconnected'}
            title={poll.question}
            recentActivity={recentActivity}
          />

          <Card>
            <CardHeader title="Configuration & Timeline" />
            <CardContent>
              <dl className="grid grid-cols-1 gap-4 text-xs sm:grid-cols-2">
                <div className="rounded-lg border border-[var(--pv-border-subtle)] p-3.5">
                  <dt className="flex items-center gap-1.5 text-[var(--pv-text-muted)]">
                    <Users className="h-3.5 w-3.5" />
                    Department
                  </dt>
                  <dd className="mt-1 font-semibold text-[var(--pv-text-primary)]">
                    {poll.department}
                  </dd>
                </div>

                <div className="rounded-lg border border-[var(--pv-border-subtle)] p-3.5">
                  <dt className="flex items-center gap-1.5 text-[var(--pv-text-muted)]">
                    <ShieldCheck className="h-3.5 w-3.5" />
                    Voting Mode
                  </dt>
                  <dd className="mt-1 font-semibold text-[var(--pv-text-primary)]">
                    {poll.anonymousVoting ? 'Anonymous' : 'Identified'} ·{' '}
                    {poll.allowMultiple ? 'Multi-select' : 'Single-select'}
                  </dd>
                </div>

                <div className="rounded-lg border border-[var(--pv-border-subtle)] p-3.5">
                  <dt className="flex items-center gap-1.5 text-[var(--pv-text-muted)]">
                    <Calendar className="h-3.5 w-3.5" />
                    Created At
                  </dt>
                  <dd className="mt-1 font-semibold text-[var(--pv-text-primary)]">
                    {formatDateTime(poll.createdAt)}
                  </dd>
                </div>

                <div className="rounded-lg border border-[var(--pv-border-subtle)] p-3.5">
                  <dt className="flex items-center gap-1.5 text-[var(--pv-text-muted)]">
                    <Calendar className="h-3.5 w-3.5" />
                    Expiration Date
                  </dt>
                  <dd className="mt-1 font-semibold text-[var(--pv-text-primary)]">
                    {poll.expiresAt ? formatDateTime(poll.expiresAt) : 'No expiration set'}
                  </dd>
                </div>
              </dl>
            </CardContent>
          </Card>
        </div>

        {/* Right: Public Share Link & QR Code */}
        <div className="lg:col-span-5">
          <Card>
            <CardHeader
              title="Share & QR Code"
              description="Share without requiring participants to sign in"
            />
            <CardContent>
              {poll.status === 'draft' ? (
                <div className="space-y-4 rounded-xl border border-amber-200/80 bg-amber-50/70 p-4 text-xs text-amber-900 dark:border-amber-500/30 dark:bg-amber-500/10 dark:text-amber-200">
                  <p className="font-semibold">This poll is currently a draft.</p>
                  <p>
                    Draft polls are private and cannot be opened via public links until you activate them.
                  </p>
                  <Button
                    variant="primary"
                    size="sm"
                    loading={submitting}
                    onClick={handleActivate}
                  >
                    <Play className="h-3.5 w-3.5" />
                    <span>Activate Poll to Share</span>
                  </Button>
                </div>
              ) : (
                <PollQRCodeCard shareId={poll.shareId} pollTitle={poll.title} />
              )}
            </CardContent>
          </Card>
        </div>
      </div>

      <ConfirmDialog
        open={Boolean(confirmAction)}
        onClose={() => setConfirmAction(null)}
        onConfirm={handleConfirm}
        loading={submitting}
        title={confirmAction === 'delete' ? 'Delete poll permanently?' : 'Close this poll?'}
        description={
          confirmAction === 'delete'
            ? `Permanently delete "${poll.title}"? This action cannot be undone.`
            : `Closing "${poll.title}" prevents further voting and locks editing.`
        }
        confirmLabel={confirmAction === 'delete' ? 'Delete Poll' : 'Close Poll'}
        variant="danger"
      />
    </div>
  )
}
