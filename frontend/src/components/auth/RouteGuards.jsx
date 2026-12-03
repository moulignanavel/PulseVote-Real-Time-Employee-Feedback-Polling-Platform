import { Navigate, Outlet, useLocation } from 'react-router-dom'
import { useAuth } from '../../hooks/useAuth'
import { BrandLogo } from '../navigation/BrandLogo'
import { Skeleton } from '../ui/Skeleton'

function AuthLoadingScreen() {
  return (
    <div className="flex min-h-screen flex-col items-center justify-center bg-[var(--pv-bg-canvas)] px-4">
      <div className="w-full max-w-xs space-y-4 rounded-xl border border-[var(--pv-border-subtle)] bg-[var(--pv-bg-surface)] p-6 text-center shadow-[var(--pv-shadow-sm)]">
        <div className="flex justify-center">
          <BrandLogo />
        </div>
        <div className="space-y-2 pt-2">
          <Skeleton className="mx-auto h-3 w-40" />
          <Skeleton className="mx-auto h-3 w-28" />
        </div>
        <p className="text-xs text-[var(--pv-text-muted)]">
          Verifying workspace session...
        </p>
      </div>
    </div>
  )
}

export function ProtectedRoute() {
  const { isAuthenticated, isLoading } = useAuth()
  const location = useLocation()

  if (isLoading) {
    return <AuthLoadingScreen />
  }

  if (!isAuthenticated) {
    return <Navigate to="/login" state={{ from: location }} replace />
  }

  return <Outlet />
}

export function PublicOnlyRoute() {
  const { isAuthenticated, isLoading } = useAuth()

  if (isLoading) {
    return <AuthLoadingScreen />
  }

  if (isAuthenticated) {
    return <Navigate to="/dashboard" replace />
  }

  return <Outlet />
}
