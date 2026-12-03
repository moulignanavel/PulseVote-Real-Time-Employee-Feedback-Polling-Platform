import {
  AlertCircle,
  ChevronLeft,
  ChevronRight,
  Edit3,
  Eye,
  MoreHorizontal,
  Play,
  Plus,
  Search,
  Share2,
  StopCircle,
  Trash2,
  Users,
  Vote,
} from 'lucide-react'
import { useCallback, useEffect, useState } from 'react'
import { Link, useNavigate, useSearchParams } from 'react-router-dom'
import { PageHeader } from '../components/navigation/PageHeader'
import { SharePollModal } from '../components/polls/SharePollModal'
import { Badge } from '../components/ui/Badge'
import { Button } from '../components/ui/Button'
import { Card } from '../components/ui/Card'
import { ConfirmDialog } from '../components/ui/ConfirmDialog'
import { Dropdown } from '../components/ui/Dropdown'
import { EmptyState } from '../components/ui/EmptyState'
import { Input } from '../components/ui/Input'
import { Select } from '../components/ui/Select'
import { TableRowSkeleton } from '../components/ui/Skeleton'
import { useToast } from '../hooks/useToast'
import { extractApiError } from '../services/authService'
import {
  POLL_STATUS_META,
  POLL_TYPE_LABELS,
  activatePoll,
  closePoll,
  deletePoll,
  listPolls,
} from '../services/pollService'
import { cn } from '../utils/cn'

const STATUS_TABS = [
  { key: 'all', label: 'All' },
  { key: 'active', label: 'Active' },
  { key: 'draft', label: 'Draft' },
  { key: 'closed', label: 'Closed' },
]

const SORT_OPTIONS = [
  { value: 'newest', label: 'Newest first' },
  { value: 'oldest', label: 'Oldest first' },
]

export function PollsPage({ presetStatus = 'all' }) {
  const [searchParams] = useSearchParams()
  const urlQuery = searchParams.get('q') || ''
  return (
    <PollsPageContent
      key={`${presetStatus}:${urlQuery}`}
      presetStatus={presetStatus}
      initialQuery={urlQuery}
    />
  )
}

function PollsPageContent({ presetStatus = 'all', initialQuery = '' }) {
  const navigate = useNavigate()
  const toast = useToast()

  const [polls, setPolls] = useState([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [activeTab, setActiveTab] = useState(presetStatus)
  const [sortOrder, setSortOrder] = useState('newest')
  const [search, setSearch] = useState(initialQuery)
  const [debouncedSearch, setDebouncedSearch] = useState(initialQuery)
  const [page, setPage] = useState(1)
  const [pagination, setPagination] = useState({ total: 0, totalPages: 1 })

  const [sharePoll, setSharePoll] = useState(null)
  const [confirmState, setConfirmState] = useState({ open: false, action: null, poll: null })
  const [actionLoading, setActionLoading] = useState(false)

  useEffect(() => {
    const timer = window.setTimeout(() => {
      setDebouncedSearch(search)
      setPage(1)
    }, 250)
    return () => window.clearTimeout(timer)
  }, [search])

  const [reloadNonce, setReloadNonce] = useState(0)

  const reloadPolls = useCallback(() => {
    setLoading(true)
    setReloadNonce((n) => n + 1)
  }, [])

  useEffect(() => {
    let active = true

    listPolls({
      status: activeTab,
      q: debouncedSearch,
      sort: sortOrder,
      page,
      limit: 8,
    })
      .then((result) => {
        if (!active) return
        setPolls(result?.polls || [])
        setPagination({
          total: result?.total || 0,
          totalPages: result?.totalPages || 1,
        })
        setError('')
      })
      .catch((err) => {
        if (!active) return
        setError(extractApiError(err, 'Unable to load polls.'))
      })
      .finally(() => {
        if (active) setLoading(false)
      })

    return () => {
      active = false
    }
  }, [activeTab, debouncedSearch, sortOrder, page, reloadNonce])

  const handleActivate = async (poll) => {
    try {
      await activatePoll(poll.id)
      toast.success('Poll activated', `"${poll.title}" is now active and shareable.`)
      reloadPolls()
    } catch (err) {
      toast.error('Activation failed', extractApiError(err))
    }
  }

  const handleConfirmedAction = async () => {
    const { action, poll } = confirmState
    if (!poll) return

    setActionLoading(true)
    try {
      if (action === 'close') {
        await closePoll(poll.id)
        toast.success('Poll closed', `"${poll.title}" is now closed.`)
      } else if (action === 'delete') {
        await deletePoll(poll.id)
        toast.success('Poll deleted', `"${poll.title}" was deleted permanently.`)
      }
      setConfirmState({ open: false, action: null, poll: null })
      reloadPolls()
    } catch (err) {
      toast.error('Action failed', extractApiError(err))
    } finally {
      setActionLoading(false)
    }
  }

  const pageTitle =
    presetStatus === 'active'
      ? 'Active Polls'
      : presetStatus === 'closed'
        ? 'Closed Polls'
        : 'My Polls'

  const pageDescription =
    presetStatus === 'active'
      ? 'Published employee polls currently accepting responses or scheduled.'
      : presetStatus === 'closed'
        ? 'Completed polls locked against edits and new responses.'
        : 'Create, edit, activate, close, and share employee polls with links or QR codes.'

  return (
    <div className="space-y-6">
      <PageHeader
        title={pageTitle}
        description={pageDescription}
        badge={<Badge variant="outline">{pagination.total} total</Badge>}
        actions={
          <Link to="/polls/create">
            <Button variant="primary" size="md">
              <Plus className="h-4 w-4" />
              <span>Create Poll</span>
            </Button>
          </Link>
        }
      />

      <Card>
        <div className="flex flex-col gap-3 border-b border-[var(--pv-border-subtle)] p-4 sm:flex-row sm:items-center sm:justify-between">
          <div className="flex flex-wrap items-center gap-1 rounded-lg bg-[var(--pv-bg-subtle)] p-1">
            {STATUS_TABS.map((tab) => (
              <button
                key={tab.key}
                type="button"
                onClick={() => {
                  setActiveTab(tab.key)
                  setPage(1)
                }}
                className={cn(
                  'rounded-md px-3 py-1.5 text-xs font-medium transition-colors cursor-pointer',
                  activeTab === tab.key
                    ? 'bg-[var(--pv-bg-surface)] text-[var(--pv-text-primary)] shadow-[var(--pv-shadow-xs)]'
                    : 'text-[var(--pv-text-muted)] hover:text-[var(--pv-text-primary)]'
                )}
              >
                {tab.label}
              </button>
            ))}
          </div>

          <div className="flex w-full flex-col gap-2 sm:w-auto sm:flex-row sm:items-center">
            <div className="w-full sm:w-64">
              <Input
                value={search}
                onChange={(e) => setSearch(e.target.value)}
                placeholder="Search title, question, team..."
                leftIcon={Search}
                aria-label="Search polls"
              />
            </div>
            <div className="w-full sm:w-40">
              <Select
                value={sortOrder}
                onChange={(e) => {
                  setSortOrder(e.target.value)
                  setPage(1)
                }}
                options={SORT_OPTIONS}
                aria-label="Sort polls by creation date"
              />
            </div>
          </div>
        </div>

        {loading ? (
          <div className="divide-y divide-[var(--pv-border-subtle)]">
            <TableRowSkeleton />
            <TableRowSkeleton />
            <TableRowSkeleton />
          </div>
        ) : error ? (
          <div className="p-6">
            <div className="flex items-center justify-between gap-4 rounded-xl border border-rose-200 bg-rose-50 px-4 py-3 text-xs text-rose-800 dark:border-rose-500/30 dark:bg-rose-500/10 dark:text-rose-200">
              <div className="flex items-center gap-2.5">
                <AlertCircle className="h-4 w-4 shrink-0" />
                <span>{error}</span>
              </div>
              <Button variant="secondary" size="sm" onClick={reloadPolls}>
                Retry
              </Button>
            </div>
          </div>
        ) : polls.length === 0 ? (
          <div className="p-6">
            <EmptyState
              icon={Vote}
              title={search || activeTab !== 'all' ? 'No matching polls found' : 'Create your first poll'}
              description={
                search || activeTab !== 'all'
                  ? 'Try clearing your search query or switching status tabs.'
                  : 'Launch an employee pulse poll or feedback board and share it via link or QR code.'
              }
              action={
                search || activeTab !== 'all' ? (
                  <Button
                    variant="secondary"
                    size="sm"
                    onClick={() => {
                      setSearch('')
                      setActiveTab('all')
                      setPage(1)
                    }}
                  >
                    Clear filters
                  </Button>
                ) : (
                  <Link to="/polls/create">
                    <Button variant="primary" size="sm">
                      <Plus className="h-4 w-4" />
                      <span>Create Poll</span>
                    </Button>
                  </Link>
                )
              }
            />
          </div>
        ) : (
          <>
            <div className="divide-y divide-[var(--pv-border-subtle)]">
              {polls.map((poll) => {
                const statusMeta = POLL_STATUS_META[poll.status] || POLL_STATUS_META.closed
                const typeLabel = POLL_TYPE_LABELS[poll.pollType] || poll.pollType

                return (
                  <div
                    key={poll.id}
                    className="flex flex-col gap-3 px-5 py-4 transition-colors hover:bg-[var(--pv-bg-subtle)]/35 sm:flex-row sm:items-center sm:justify-between"
                  >
                    <div className="min-w-0 flex-1">
                      <div className="flex flex-wrap items-center gap-2">
                        <Link
                          to={`/polls/${poll.id}`}
                          className="max-w-full truncate text-sm font-semibold text-[var(--pv-text-primary)] hover:text-indigo-600 dark:hover:text-indigo-400"
                        >
                          {poll.title}
                        </Link>
                        <Badge variant={statusMeta.variant} dot={statusMeta.dot}>
                          {statusMeta.label}
                        </Badge>
                        {poll.isExpired && poll.status === 'active' && (
                          <Badge variant="rose">Expired</Badge>
                        )}
                        {poll.isNotStarted && poll.status === 'active' && (
                          <Badge variant="indigo">Scheduled</Badge>
                        )}
                        <Badge variant="outline">{typeLabel}</Badge>
                      </div>

                      <p className="mt-1 truncate text-xs text-[var(--pv-text-secondary)]">
                        {poll.question}
                      </p>

                      <div className="mt-1.5 flex flex-wrap items-center gap-x-3 gap-y-1 text-[11px] text-[var(--pv-text-muted)]">
                        <span className="inline-flex items-center gap-1">
                          <Users className="h-3 w-3" />
                          {poll.department}
                        </span>
                        <span>·</span>
                        <span className="tabular-nums">{poll.totalVotes} votes</span>
                        <span>·</span>
                        <span>{poll.options?.length || 0} options</span>
                        <span>·</span>
                        <span>Created {new Date(poll.createdAt).toLocaleDateString()}</span>
                      </div>
                    </div>

                    <div className="flex items-center justify-between gap-2 sm:justify-end">
                      {poll.status === 'active' ? (
                        <Button
                          variant="secondary"
                          size="sm"
                          onClick={() => setSharePoll(poll)}
                        >
                          <Share2 className="h-3.5 w-3.5" />
                          <span>Share</span>
                        </Button>
                      ) : poll.status === 'draft' ? (
                        <Button
                          variant="outline"
                          size="sm"
                          onClick={() => handleActivate(poll)}
                        >
                          <Play className="h-3.5 w-3.5" />
                          <span>Activate</span>
                        </Button>
                      ) : null}

                      <Dropdown
                        items={[
                          {
                            id: 'details',
                            label: 'Poll Details',
                            icon: Eye,
                            onClick: () => navigate(`/polls/${poll.id}`),
                          },
                          {
                            id: 'edit',
                            label: 'Edit Poll',
                            icon: Edit3,
                            disabled: poll.status === 'closed',
                            onClick: () => navigate(`/polls/${poll.id}/edit`),
                          },
                          {
                            id: 'share',
                            label: 'Share & QR Code',
                            icon: Share2,
                            disabled: poll.status === 'draft',
                            onClick: () => setSharePoll(poll),
                          },
                          {
                            id: 'close',
                            label: 'Close Poll',
                            icon: StopCircle,
                            disabled: poll.status === 'closed',
                            onClick: () =>
                              setConfirmState({ open: true, action: 'close', poll }),
                          },
                          { divider: true },
                          {
                            id: 'delete',
                            label: 'Delete Poll',
                            icon: Trash2,
                            danger: true,
                            onClick: () =>
                              setConfirmState({ open: true, action: 'delete', poll }),
                          },
                        ]}
                        trigger={
                          <button
                            type="button"
                            aria-label={`Actions for ${poll.title}`}
                            className="rounded-lg p-1.5 text-[var(--pv-text-muted)] hover:bg-[var(--pv-bg-subtle)] hover:text-[var(--pv-text-primary)] cursor-pointer"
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

            {pagination.totalPages > 1 && (
              <div className="flex items-center justify-between border-t border-[var(--pv-border-subtle)] px-5 py-3 text-xs text-[var(--pv-text-muted)]">
                <span>
                  Page {page} of {pagination.totalPages}
                </span>
                <div className="flex items-center gap-2">
                  <Button
                    variant="secondary"
                    size="sm"
                    disabled={page <= 1}
                    onClick={() => setPage((p) => Math.max(1, p - 1))}
                  >
                    <ChevronLeft className="h-3.5 w-3.5" />
                    <span>Previous</span>
                  </Button>
                  <Button
                    variant="secondary"
                    size="sm"
                    disabled={page >= pagination.totalPages}
                    onClick={() => setPage((p) => p + 1)}
                  >
                    <span>Next</span>
                    <ChevronRight className="h-3.5 w-3.5" />
                  </Button>
                </div>
              </div>
            )}
          </>
        )}
      </Card>

      <SharePollModal
        open={Boolean(sharePoll)}
        onClose={() => setSharePoll(null)}
        poll={sharePoll}
      />

      <ConfirmDialog
        open={confirmState.open}
        onClose={() => setConfirmState({ open: false, action: null, poll: null })}
        onConfirm={handleConfirmedAction}
        loading={actionLoading}
        title={confirmState.action === 'delete' ? 'Delete poll permanently?' : 'Close poll?'}
        description={
          confirmState.action === 'delete'
            ? `Permanently delete "${confirmState.poll?.title}"? This action cannot be undone.`
            : `Closing "${confirmState.poll?.title}" will stop accepting responses and lock editing.`
        }
        confirmLabel={confirmState.action === 'delete' ? 'Delete Poll' : 'Close Poll'}
        variant="danger"
      />
    </div>
  )
}
