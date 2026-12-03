import { AlertCircle, Eye, EyeOff, Lock, Mail } from 'lucide-react'
import { useEffect, useState } from 'react'
import { Link, useLocation, useNavigate, useSearchParams } from 'react-router-dom'
import { GoogleSignInButton } from '../components/auth/GoogleSignInButton'
import { Button } from '../components/ui/Button'
import { Card, CardContent } from '../components/ui/Card'
import { Input } from '../components/ui/Input'
import { useAuth } from '../hooks/useAuth'
import { useToast } from '../hooks/useToast'
import { extractApiError } from '../services/authService'
import { getOAuthErrorMessage } from '../utils/oauthErrors'

export function LoginPage() {
  const navigate = useNavigate()
  const location = useLocation()
  const [searchParams, setSearchParams] = useSearchParams()
  const toast = useToast()
  const { login, sessionExpiredMessage, clearSessionExpiredMessage } = useAuth()

  const oauthErrorCode = searchParams.get('oauth_error')
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [showPassword, setShowPassword] = useState(false)
  const [errors, setErrors] = useState({})
  const [serverError, setServerError] = useState(() => getOAuthErrorMessage(oauthErrorCode))
  const [submitting, setSubmitting] = useState(false)

  useEffect(() => {
    if (oauthErrorCode) {
      const nextParams = new URLSearchParams(searchParams)
      nextParams.delete('oauth_error')
      setSearchParams(nextParams, { replace: true })
    }
  }, [oauthErrorCode, searchParams, setSearchParams])

  useEffect(() => {
    return () => clearSessionExpiredMessage()
  }, [clearSessionExpiredMessage])

  const redirectTo = location.state?.from?.pathname || '/dashboard'

  const handleSubmit = async (e) => {
    e.preventDefault()
    setServerError('')
    clearSessionExpiredMessage()

    const nextErrors = {}
    const normalizedEmail = email.trim().toLowerCase()
    if (!normalizedEmail || !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(normalizedEmail)) {
      nextErrors.email = 'Please enter a valid work email.'
    }
    if (!password) {
      nextErrors.password = 'Password is required.'
    }
    setErrors(nextErrors)
    if (Object.keys(nextErrors).length > 0) return

    setSubmitting(true)
    try {
      const signedInUser = await login({ email: normalizedEmail, password })
      toast.success('Welcome back', `Signed in as ${signedInUser.fullName}.`)
      navigate(redirectTo, { replace: true })
    } catch (err) {
      const msg = extractApiError(err, 'Unable to sign in. Please verify your credentials.')
      setServerError(msg)
      toast.error('Sign in failed', msg)
    } finally {
      setSubmitting(false)
    }
  }

  const bannerMessage = serverError || sessionExpiredMessage

  return (
    <Card>
      <CardContent className="space-y-5 p-6">
        <div>
          <h1 className="text-lg font-semibold tracking-tight text-[var(--pv-text-primary)]">
            Sign in to PulseVote
          </h1>
          <p className="mt-1 text-xs text-[var(--pv-text-muted)]">
            Access your organization’s live polling workspace.
          </p>
        </div>

        {bannerMessage && (
          <div
            role="alert"
            className="flex items-start gap-2.5 rounded-lg border border-rose-200 bg-rose-50 px-3.5 py-2.5 text-xs text-rose-800 dark:border-rose-500/30 dark:bg-rose-500/10 dark:text-rose-200"
          >
            <AlertCircle className="mt-0.5 h-4 w-4 shrink-0 text-rose-600 dark:text-rose-400" />
            <span>{bannerMessage}</span>
          </div>
        )}

        <div className="space-y-2">
          <GoogleSignInButton nextPath={redirectTo} disabled={submitting} />
          <p className="text-center text-[11px] text-[var(--pv-text-muted)]">
            Works with Google Workspace and personal Gmail accounts.
          </p>
        </div>

        <div className="relative flex items-center py-1">
          <div className="flex-grow border-t border-[var(--pv-border-subtle)]" />
          <span className="mx-3 shrink-0 text-[11px] font-medium uppercase tracking-wider text-[var(--pv-text-muted)]">
            or continue with email
          </span>
          <div className="flex-grow border-t border-[var(--pv-border-subtle)]" />
        </div>

        <form onSubmit={handleSubmit} noValidate className="space-y-4">
          <Input
            label="Work Email"
            type="email"
            required
            autoComplete="email"
            leftIcon={Mail}
            placeholder="alex@company.com"
            value={email}
            onChange={(e) => {
              setEmail(e.target.value)
              if (errors.email) setErrors((prev) => ({ ...prev, email: undefined }))
            }}
            error={errors.email}
            disabled={submitting}
          />

          <Input
            label="Password"
            type={showPassword ? 'text' : 'password'}
            required
            autoComplete="current-password"
            leftIcon={Lock}
            placeholder="Enter your password"
            value={password}
            onChange={(e) => {
              setPassword(e.target.value)
              if (errors.password) setErrors((prev) => ({ ...prev, password: undefined }))
            }}
            error={errors.password}
            disabled={submitting}
            rightSlot={
              <button
                type="button"
                onClick={() => setShowPassword((prev) => !prev)}
                aria-label={showPassword ? 'Hide password' : 'Show password'}
                className="rounded p-1 text-[var(--pv-text-muted)] hover:text-[var(--pv-text-primary)] cursor-pointer"
              >
                {showPassword ? <EyeOff className="h-4 w-4" /> : <Eye className="h-4 w-4" />}
              </button>
            }
          />

          <Button
            type="submit"
            variant="primary"
            size="lg"
            loading={submitting}
            className="w-full"
          >
            {submitting ? 'Signing in...' : 'Sign in with Email'}
          </Button>
        </form>

        <div className="flex items-center justify-between border-t border-[var(--pv-border-subtle)] pt-4 text-xs">
          <span className="text-[var(--pv-text-muted)]">New to PulseVote?</span>

          <Link
            to="/register"
            className="font-semibold text-indigo-600 hover:text-indigo-700 dark:text-indigo-400"
          >
            Create account
          </Link>
        </div>
      </CardContent>
    </Card>
  )
}
