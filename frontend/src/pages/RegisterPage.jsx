import { AlertCircle, Building2, Eye, EyeOff, Lock, Mail, User } from 'lucide-react'
import { useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { GoogleSignInButton } from '../components/auth/GoogleSignInButton'
import { Button } from '../components/ui/Button'
import { Card, CardContent } from '../components/ui/Card'
import { Input } from '../components/ui/Input'
import { useAuth } from '../hooks/useAuth'
import { useToast } from '../hooks/useToast'
import { extractApiError } from '../services/authService'

export function RegisterPage() {
  const navigate = useNavigate()
  const toast = useToast()
  const { register } = useAuth()

  const [form, setForm] = useState({
    fullName: '',
    workspaceName: '',
    email: '',
    password: '',
  })
  const [showPassword, setShowPassword] = useState(false)
  const [errors, setErrors] = useState({})
  const [serverError, setServerError] = useState('')
  const [submitting, setSubmitting] = useState(false)

  const updateField = (field, value) => {
    setForm((prev) => ({ ...prev, [field]: value }))
    if (errors[field]) setErrors((prev) => ({ ...prev, [field]: undefined }))
  }

  const handleSubmit = async (e) => {
    e.preventDefault()
    setServerError('')

    const nextErrors = {}
    const trimmedName = form.fullName.trim()
    const trimmedWorkspace = form.workspaceName.trim()
    const normalizedEmail = form.email.trim().toLowerCase()

    if (trimmedName.length < 2 || trimmedName.length > 80) {
      nextErrors.fullName = 'Full name must be between 2 and 80 characters.'
    }
    if (trimmedWorkspace.length < 2 || trimmedWorkspace.length > 80) {
      nextErrors.workspaceName = 'Workspace name must be between 2 and 80 characters.'
    }
    if (!normalizedEmail || !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(normalizedEmail)) {
      nextErrors.email = 'Enter a valid work email address.'
    }
    if (!form.password || form.password.length < 8) {
      nextErrors.password = 'Use at least 8 characters for your password.'
    } else if (form.password.length > 72) {
      nextErrors.password = 'Password must not exceed 72 characters.'
    }

    setErrors(nextErrors)
    if (Object.keys(nextErrors).length > 0) return

    setSubmitting(true)
    try {
      const createdUser = await register({
        fullName: trimmedName,
        workspaceName: trimmedWorkspace,
        email: normalizedEmail,
        password: form.password,
      })
      toast.success('Workspace created', `Welcome to PulseVote, ${createdUser.fullName}!`)
      navigate('/dashboard', { replace: true })
    } catch (err) {
      const msg = extractApiError(err, 'Unable to create account. Please try again.')
      setServerError(msg)
      toast.error('Registration failed', msg)
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <Card>
      <CardContent className="space-y-5 p-6">
        <div>
          <h1 className="text-lg font-semibold tracking-tight text-[var(--pv-text-primary)]">
            Create your workspace
          </h1>
          <p className="mt-1 text-xs text-[var(--pv-text-muted)]">
            Set up PulseVote for real-time team polls and feedback.
          </p>
        </div>

        {serverError && (
          <div
            role="alert"
            className="flex items-start gap-2.5 rounded-lg border border-rose-200 bg-rose-50 px-3.5 py-2.5 text-xs text-rose-800 dark:border-rose-500/30 dark:bg-rose-500/10 dark:text-rose-200"
          >
            <AlertCircle className="mt-0.5 h-4 w-4 shrink-0 text-rose-600 dark:text-rose-400" />
            <span>{serverError}</span>
          </div>
        )}

        <div className="space-y-2">
          <GoogleSignInButton
            label="Continue with Google"
            nextPath="/dashboard"
            disabled={submitting}
          />
          <p className="text-center text-[11px] text-[var(--pv-text-muted)]">
            Sign up quickly with Google Workspace or Gmail.
          </p>
        </div>

        <div className="relative flex items-center py-1">
          <div className="flex-grow border-t border-[var(--pv-border-subtle)]" />
          <span className="mx-3 shrink-0 text-[11px] font-medium uppercase tracking-wider text-[var(--pv-text-muted)]">
            or register with email
          </span>
          <div className="flex-grow border-t border-[var(--pv-border-subtle)]" />
        </div>

        <form onSubmit={handleSubmit} noValidate className="space-y-3.5">
          <Input
            label="Full Name"
            required
            autoComplete="name"
            leftIcon={User}
            placeholder="Alex Morgan"
            value={form.fullName}
            onChange={(e) => updateField('fullName', e.target.value)}
            error={errors.fullName}
            disabled={submitting}
          />

          <Input
            label="Organization / Workspace"
            required
            autoComplete="organization"
            leftIcon={Building2}
            placeholder="Acme Engineering"
            value={form.workspaceName}
            onChange={(e) => updateField('workspaceName', e.target.value)}
            error={errors.workspaceName}
            disabled={submitting}
          />

          <Input
            label="Work Email"
            type="email"
            required
            autoComplete="email"
            leftIcon={Mail}
            placeholder="alex@company.com"
            value={form.email}
            onChange={(e) => updateField('email', e.target.value)}
            error={errors.email}
            disabled={submitting}
          />

          <Input
            label="Password"
            type={showPassword ? 'text' : 'password'}
            required
            autoComplete="new-password"
            leftIcon={Lock}
            placeholder="Minimum 8 characters"
            value={form.password}
            onChange={(e) => updateField('password', e.target.value)}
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
            className="w-full mt-1"
          >
            {submitting ? 'Creating workspace...' : 'Create Workspace with Email'}
          </Button>
        </form>

        <div className="flex items-center justify-between border-t border-[var(--pv-border-subtle)] pt-4 text-xs">
          <span className="text-[var(--pv-text-muted)]">Already registered?</span>

          <Link
            to="/login"
            className="font-semibold text-indigo-600 hover:text-indigo-700 dark:text-indigo-400"
          >
            Sign in instead
          </Link>
        </div>
      </CardContent>
    </Card>
  )
}
