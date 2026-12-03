import { useMemo, useState } from 'react'
import { cn } from '../../utils/cn'
import { Card, CardContent, CardHeader } from '../ui/Card'

function buildDailyBuckets(polls, days) {
  const now = new Date()
  const buckets = []
  const byDayKey = new Map()

  for (let i = days - 1; i >= 0; i -= 1) {
    const d = new Date(now.getFullYear(), now.getMonth(), now.getDate() - i)
    const key = `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(
      d.getDate()
    ).padStart(2, '0')}`
    const label = d.toLocaleDateString(undefined, {
      month: days > 7 ? 'numeric' : 'short',
      day: 'numeric',
    })
    const bucket = { key, label, votes: 0, polls: 0 }
    buckets.push(bucket)
    byDayKey.set(key, bucket)
  }

  for (const poll of polls) {
    if (!poll?.createdAt) continue
    const created = new Date(poll.createdAt)
    if (Number.isNaN(created.getTime())) continue
    const key = `${created.getFullYear()}-${String(created.getMonth() + 1).padStart(2, '0')}-${String(
      created.getDate()
    ).padStart(2, '0')}`
    const bucket = byDayKey.get(key)
    if (bucket) {
      bucket.polls += 1
      bucket.votes += poll.totalVotes || 0
    }
  }

  return buckets
}

export function PollActivityChart({ polls = [] }) {
  const [range, setRange] = useState('7d')
  const [activeIndex, setActiveIndex] = useState(null)

  const dataset = useMemo(
    () => buildDailyBuckets(polls, range === '7d' ? 7 : 14),
    [polls, range]
  )

  const maxVotes = Math.max(...dataset.map((item) => item.votes), 1)
  const totalVotes = dataset.reduce((sum, item) => sum + item.votes, 0)

  return (
    <Card className="h-full flex flex-col">
      <CardHeader
        title="Poll Activity"
        description={`Votes collected on polls created in the last ${range === '7d' ? '7' : '14'} days (${totalVotes.toLocaleString()} total)`}
        action={
          <div className="inline-flex rounded-lg border border-[var(--pv-border-subtle)] bg-[var(--pv-bg-subtle)] p-0.5">
            {[
              { key: '7d', label: '7D' },
              { key: '14d', label: '14D' },
            ].map((option) => (
              <button
                key={option.key}
                type="button"
                onClick={() => setRange(option.key)}
                className={cn(
                  'rounded-md px-2.5 py-1 text-xs font-medium transition-colors focus-visible:outline-2 focus-visible:outline-indigo-600 cursor-pointer',
                  range === option.key
                    ? 'bg-[var(--pv-bg-surface)] text-[var(--pv-text-primary)] shadow-[var(--pv-shadow-xs)]'
                    : 'text-[var(--pv-text-muted)] hover:text-[var(--pv-text-primary)]'
                )}
              >
                {option.label}
              </button>
            ))}
          </div>
        }
      />

      <CardContent className="flex flex-1 flex-col justify-between">
        <div className="relative mt-2 h-52 w-full">
          <div className="pointer-events-none absolute inset-0 flex flex-col justify-between pb-7">
            {[100, 75, 50, 25, 0].map((tick) => (
              <div key={tick} className="flex items-center gap-2">
                <span className="w-8 text-right text-[10px] tabular-nums text-[var(--pv-text-muted)]">
                  {Math.round((maxVotes * tick) / 100)}
                </span>
                <div className="h-px flex-1 border-b border-dashed border-[var(--pv-border-subtle)]" />
              </div>
            ))}
          </div>

          <div className="relative z-10 flex h-full items-end gap-1 sm:gap-2 pl-10 pb-7 pt-2">
            {dataset.map((item, idx) => {
              const heightPercent = item.votes > 0 ? Math.max(Math.round((item.votes / maxVotes) * 100), 8) : 3
              const isHighlighted = activeIndex === idx
              const showLabel = range === '7d' || idx % 2 === 0 || idx === dataset.length - 1

              return (
                <button
                  key={item.key}
                  type="button"
                  aria-label={`${item.label}: ${item.votes} votes across ${item.polls} polls`}
                  onMouseEnter={() => setActiveIndex(idx)}
                  onMouseLeave={() => setActiveIndex(null)}
                  onFocus={() => setActiveIndex(idx)}
                  onBlur={() => setActiveIndex(null)}
                  className="group relative flex h-full flex-1 flex-col items-center justify-end focus-visible:outline-2 focus-visible:outline-indigo-600 rounded"
                >
                  {isHighlighted && (
                    <div
                      className={cn(
                        'pointer-events-none absolute -top-2 z-20 -translate-y-full rounded-lg border border-[var(--pv-border-subtle)] bg-[var(--pv-bg-surface)] px-2.5 py-1.5 text-center shadow-[var(--pv-shadow-md)] whitespace-nowrap',
                        idx <= 1 ? 'left-0' : idx >= dataset.length - 2 ? 'right-0' : 'left-1/2 -translate-x-1/2'
                      )}
                    >
                      <p className="text-[11px] font-semibold text-[var(--pv-text-primary)] tabular-nums">
                        {item.votes} votes
                      </p>
                      <p className="text-[10px] text-[var(--pv-text-muted)]">
                        {item.label} · {item.polls} {item.polls === 1 ? 'poll' : 'polls'}
                      </p>
                    </div>
                  )}

                  <div className="flex h-full w-full items-end justify-center">
                    <div
                      style={{ height: `${heightPercent}%` }}
                      className={cn(
                        'w-full max-w-[32px] rounded-t-md transition-all duration-200',
                        item.votes === 0
                          ? 'bg-[var(--pv-bg-muted)]'
                          : isHighlighted
                            ? 'bg-indigo-600 dark:bg-indigo-400'
                            : 'bg-indigo-500/80 dark:bg-indigo-500/70'
                      )}
                    />
                  </div>

                  {showLabel && (
                    <span className="absolute -bottom-6 text-[10px] font-medium text-[var(--pv-text-muted)] whitespace-nowrap">
                      {item.label}
                    </span>
                  )}
                </button>
              )
            })}
          </div>
        </div>
      </CardContent>
    </Card>
  )
}
