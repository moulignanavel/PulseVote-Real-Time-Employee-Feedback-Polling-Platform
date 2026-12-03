import { BarChart3, Download, ListChecks, RefreshCw, Vote } from 'lucide-react'
import { useCallback, useEffect, useMemo, useState } from 'react'
import { Link } from 'react-router-dom'
import { PollActivityChart } from '../components/dashboard/PollActivityChart'
import { PageHeader } from '../components/navigation/PageHeader'
import { Badge } from '../components/ui/Badge'
import { Button } from '../components/ui/Button'
import { Card, CardContent, CardHeader } from '../components/ui/Card'
import { EmptyState } from '../components/ui/EmptyState'
import { StatCardSkeleton } from '../components/ui/Skeleton'
import { StatCard } from '../components/ui/StatCard'
import { useToast } from '../hooks/useToast'
import { extractApiError } from '../services/authService'
import { getPollStats, listPolls } from '../services/pollService'

export function AnalyticsPage() {
  const toast = useToast()
  const [polls, setPolls] = useState([])
  const [workspaceStats, setWorkspaceStats] = useState(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [reloadNonce, setReloadNonce] = useState(0)

  const refreshAnalytics = useCallback(() => {
    setLoading(true)
    setError('')
    setReloadNonce((n) => n + 1)
  }, [])

  useEffect(() => {
    let active = true
    Promise.all([listPolls({ status: 'all', page: 1, limit: 50 }), getPollStats()])
      .then(([res, statsRes]) => {
        if (!active) return
        setPolls(res?.polls || [])
        setWorkspaceStats(statsRes || null)
        setError('')
      })
      .catch((err) => {
        if (!active) return
        setError(extractApiError(err, 'Unable to load workspace analytics.'))
      })
      .finally(() => {
        if (active) setLoading(false)
      })

    return () => {
      active = false
    }
  }, [reloadNonce])

  const stats = useMemo(() => {
    const totalPolls = workspaceStats?.totalPolls ?? polls.length
    const activeCount =
      workspaceStats?.activePolls ?? polls.filter((p) => p.status === 'active').length
    const totalVotes =
      workspaceStats?.totalVotes ?? polls.reduce((sum, p) => sum + (p.totalVotes || 0), 0)

    const rawDepartments =
      workspaceStats?.departments?.length
        ? workspaceStats.departments.map((d) => ({
            department: d.department,
            polls: d.polls,
            responses: d.votes,
          }))
        : []

    const maxDeptResponses = Math.max(...rawDepartments.map((d) => d.responses), 1)
    const departmentsWithShare = rawDepartments.map((d) => ({
      ...d,
      barPercent:
        d.responses > 0 ? Math.max(Math.round((d.responses / maxDeptResponses) * 100), 6) : 0,
    }))

    return {
      totalPolls,
      activeCount,
      totalVotes,
      departments: departmentsWithShare,
    }
  }, [polls, workspaceStats])

  const handleExportCSV = () => {
    if (polls.length === 0) {
      toast.info('Nothing to export', 'Create and run polls before exporting an analytics CSV.')
      return
    }

    const escapeCsv = (val) => `"${String(val ?? '').replaceAll('"', '""')}"`
    const header = ['Title', 'Department', 'Status', 'Type', 'Total Votes', 'Created At'].join(',')
    const rows = polls.map((p) =>
      [
        escapeCsv(p.title),
        escapeCsv(p.department || 'All Teams'),
        escapeCsv(p.status),
        escapeCsv(p.pollType),
        p.totalVotes || 0,
        escapeCsv(p.createdAt),
      ].join(',')
    )

    const blob = new Blob([[header, ...rows].join('\n')], { type: 'text/csv;charset=utf-8;' })
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = 'pulsevote-analytics.csv'
    document.body.appendChild(link)
    link.click()
    link.remove()
    URL.revokeObjectURL(url)
    toast.success('Report exported', `Exported ${polls.length} poll records to CSV.`)
  }

  return (
    <div className="space-y-6">
      <PageHeader
        title="Analytics"
        description="Live participation metrics and department breakdowns derived from your workspace polls."
        badge={<Badge variant="emerald" dot>Live Data</Badge>}
        actions={
          <Button variant="secondary" size="md" onClick={handleExportCSV} disabled={loading || polls.length === 0}>
            <Download className="h-4 w-4" />
            <span>Export CSV</span>
          </Button>
        }
      />

      {error && (
        <Card>
          <CardContent className="flex flex-col items-start justify-between gap-3 p-4 sm:flex-row sm:items-center">
            <p className="text-xs font-medium text-rose-700 dark:text-rose-300">{error}</p>
            <Button variant="secondary" size="sm" onClick={refreshAnalytics}>
              <RefreshCw className="h-3.5 w-3.5" />
              <span>Retry</span>
            </Button>
          </CardContent>
        </Card>
      )}

      {loading ? (
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-3">
          <StatCardSkeleton />
          <StatCardSkeleton />
          <StatCardSkeleton />
        </div>
      ) : (
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-3">
          <StatCard
            title="Total Polls"
            value={String(stats.totalPolls)}
            subtitle="Across your workspace"
            icon={ListChecks}
            accent="indigo"
          />
          <StatCard
            title="Total Votes Cast"
            value={stats.totalVotes.toLocaleString()}
            subtitle="Verified durable responses"
            icon={Vote}
            accent="emerald"
          />
          <StatCard
            title="Active Polls"
            value={String(stats.activeCount)}
            subtitle="Currently open or published"
            icon={BarChart3}
            accent="violet"
          />
        </div>
      )}

      <div className="grid grid-cols-1 gap-6 lg:grid-cols-12">
        <div className="lg:col-span-7">
          <PollActivityChart polls={polls} />
        </div>

        <div className="lg:col-span-5">
          <Card className="h-full">
            <CardHeader
              title="Department Participation"
              description="Share of recorded votes grouped by target department"
            />
            <CardContent className="space-y-4">
              {loading ? (
                <p className="text-xs text-[var(--pv-text-muted)]">Loading department metrics...</p>
              ) : stats.departments.length === 0 ? (
                <EmptyState
                  icon={BarChart3}
                  title="No analytics data yet"
                  description="Create and publish a poll to inspect real participation breakdowns."
                  action={
                    <Link to="/polls/create">
                      <Button variant="primary" size="sm">Create Poll</Button>
                    </Link>
                  }
                />
              ) : (
                stats.departments.map((row) => (
                  <div key={row.department} className="space-y-1.5">
                    <div className="flex items-center justify-between gap-2 text-xs">
                      <span className="truncate font-medium text-[var(--pv-text-primary)]">
                        {row.department}
                      </span>
                      <span className="shrink-0 tabular-nums text-[var(--pv-text-muted)]">
                        <strong className="font-semibold text-[var(--pv-text-primary)]">
                          {row.responses.toLocaleString()}
                        </strong>{' '}
                        {row.responses === 1 ? 'vote' : 'votes'} · {row.polls} {row.polls === 1 ? 'poll' : 'polls'}
                      </span>
                    </div>
                    <div className="h-2 w-full overflow-hidden rounded-full bg-[var(--pv-bg-muted)]">
                      <div
                        className="h-full rounded-full bg-indigo-600 dark:bg-indigo-400 transition-all duration-300"
                        style={{ width: `${row.barPercent}%` }}
                      />
                    </div>
                  </div>
                ))
              )}
            </CardContent>
          </Card>
        </div>
      </div>
    </div>
  )
}
