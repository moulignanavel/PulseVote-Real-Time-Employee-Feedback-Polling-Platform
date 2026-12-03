import { ArrowLeft } from 'lucide-react'
import { Link } from 'react-router-dom'
import { Button } from '../components/ui/Button'
import { Card, CardContent } from '../components/ui/Card'
import { useAuth } from '../hooks/useAuth'

export function NotFoundPage() {
  const { user } = useAuth()
  const targetPath = user ? '/dashboard' : '/login'
  const targetLabel = user ? 'Return to Overview' : 'Go to Sign In'

  return (
    <div className="flex min-h-[60vh] items-center justify-center px-4 py-10">
      <Card className="w-full max-w-lg text-center">
        <CardContent className="space-y-4 py-12">
          <p className="text-xs font-semibold uppercase tracking-wider text-indigo-600 dark:text-indigo-400">
            404 · Not Found
          </p>
          <h1 className="text-2xl font-semibold tracking-tight text-[var(--pv-text-primary)]">
            Page not found
          </h1>
          <p className="text-sm text-[var(--pv-text-muted)]">
            The route you requested does not exist in PulseVote.
          </p>
          <div className="pt-2">
            <Link to={targetPath}>
              <Button variant="primary">
                <ArrowLeft className="h-4 w-4" />
                <span>{targetLabel}</span>
              </Button>
            </Link>
          </div>
        </CardContent>
      </Card>
    </div>
  )
}
