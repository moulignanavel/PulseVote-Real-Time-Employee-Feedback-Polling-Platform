import { Radio } from 'lucide-react'
import { cn } from '../../utils/cn'
import { formatTimestamp } from '../../utils/formatters'
import { Badge } from '../ui/Badge'
import { Card, CardContent, CardHeader } from '../ui/Card'

const CONNECTION_META = {
  connected: { label: 'Live', variant: 'emerald', dot: true },
  connecting: { label: 'Connecting', variant: 'indigo', dot: true },
  reconnecting: { label: 'Reconnecting', variant: 'amber', dot: true },
  disconnected: { label: 'Disconnected', variant: 'neutral', dot: false },
}

export function LiveResultsChart({
  results,
  connectionStatus = 'disconnected',
  title = 'Live Results',
  recentActivity = [],
}) {
  const conn = CONNECTION_META[connectionStatus] || CONNECTION_META.disconnected
  const totalVotes = results?.totalVotes ?? 0
  const options = results?.options || []
  const maxVotes = Math.max(...options.map((opt) => opt.votes || 0), 0)
  const leaderCount =
    totalVotes > 0 ? options.filter((opt) => (opt.votes || 0) === maxVotes).length : 0

  return (
    <Card>
      <CardHeader
        title={title}
        description={
          results?.updatedAt
            ? `Updated at ${formatTimestamp(results.updatedAt)}`
            : 'Real-time results update automatically as votes arrive'
        }
        action={
          <div className="flex items-center gap-2">
            <span className="inline-flex items-center gap-1.5 rounded-full bg-[var(--pv-bg-subtle)] px-2.5 py-0.5 text-xs font-semibold tabular-nums text-[var(--pv-text-primary)]">
              <Radio className="h-3 w-3 text-indigo-600 dark:text-indigo-400" />
              {totalVotes} {totalVotes === 1 ? 'vote' : 'votes'}
            </span>
            <Badge variant={conn.variant} dot={conn.dot}>
              {conn.label}
            </Badge>
          </div>
        }
      />

      <CardContent className="space-y-3.5">
        {options.length === 0 ? (
          <p className="text-xs text-[var(--pv-text-muted)]">No options available.</p>
        ) : (
          options.map((opt) => {
            const pct = typeof opt.percentage === 'number' ? opt.percentage : 0
            const isLeader = totalVotes > 0 && opt.votes === maxVotes

            return (
              <div
                key={opt.id}
                className={cn(
                  'rounded-lg border p-3 transition-colors',
                  isLeader
                    ? 'border-indigo-200 bg-indigo-50/40 dark:border-indigo-500/30 dark:bg-indigo-500/10'
                    : 'border-[var(--pv-border-subtle)] bg-[var(--pv-bg-subtle)]/30'
                )}
              >
                <div className="flex items-center justify-between gap-3 text-xs">
                  <div className="flex min-w-0 items-center gap-2">
                    <span className="truncate font-medium text-[var(--pv-text-primary)]">
                      {opt.text}
                    </span>
                    {isLeader && (
                      <Badge variant="indigo">
                        {leaderCount > 1 ? 'Tied' : 'Leading'}
                      </Badge>
                    )}
                  </div>
                  <span className="shrink-0 font-semibold tabular-nums text-[var(--pv-text-secondary)]">
                    {pct.toFixed(1)}% ({opt.votes})
                  </span>
                </div>

                <div className="mt-2 h-2 w-full overflow-hidden rounded-full bg-[var(--pv-bg-muted)]">
                  <div
                    className={cn(
                      'h-full rounded-full transition-all duration-500 ease-out',
                      isLeader
                        ? 'bg-indigo-600 dark:bg-indigo-400'
                        : 'bg-slate-400 dark:bg-slate-500'
                    )}
                    style={{ width: `${Math.min(Math.max(pct, 0), 100)}%` }}
                  />
                </div>
              </div>
            )
          })
        )}

        {totalVotes === 0 && (
          <p className="pt-1 text-center text-xs text-[var(--pv-text-muted)]">
            No votes cast yet. Results update automatically as votes arrive.
          </p>
        )}

        {recentActivity.length > 0 && (
          <div className="border-t border-[var(--pv-border-subtle)] pt-3">
            <p className="mb-2 text-[11px] font-semibold uppercase tracking-wider text-[var(--pv-text-muted)]">
              Recent Anonymous Vote Activity
            </p>
            <div className="space-y-1.5">
              {recentActivity.slice(0, 4).map((entry) => (
                <div
                  key={entry.id}
                  className="flex items-center justify-between text-xs text-[var(--pv-text-secondary)]"
                >
                  <span className="inline-flex items-center gap-2">
                    <span className="h-1.5 w-1.5 rounded-full bg-emerald-500" aria-hidden="true" />
                    {entry.label}
                  </span>
                  <span className="tabular-nums text-[11px] text-[var(--pv-text-muted)]">
                    {formatTimestamp(entry.submittedAt)}
                  </span>
                </div>
              ))}
            </div>
          </div>
        )}
      </CardContent>
    </Card>
  )
}
