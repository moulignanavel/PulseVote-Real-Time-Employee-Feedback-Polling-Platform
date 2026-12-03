import {
  AlertCircle,
  ArrowDown,
  ArrowLeft,
  ArrowUp,
  BarChart2,
  Calendar,
  CheckCircle2,
  ExternalLink,
  LayoutDashboard,
  ListChecks,
  Plus,
  Send,
  ShieldCheck,
  Trash2,
} from 'lucide-react'
import { useEffect, useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'
import { PageHeader } from '../components/navigation/PageHeader'
import { PollQRCodeCard } from '../components/polls/PollQRCodeCard'
import { Badge } from '../components/ui/Badge'
import { Button } from '../components/ui/Button'
import { Card, CardContent, CardFooter, CardHeader } from '../components/ui/Card'
import { Input } from '../components/ui/Input'
import { Select } from '../components/ui/Select'
import { Skeleton } from '../components/ui/Skeleton'
import { Textarea } from '../components/ui/Textarea'
import { useToast } from '../hooks/useToast'
import { extractApiError } from '../services/authService'
import { createPoll, getPollById, updatePoll } from '../services/pollService'

const POLL_TYPE_OPTIONS = [
  { value: 'single_choice', label: 'Single-Choice Voting' },
  { value: 'multiple_choice', label: 'Multiple-Choice Voting' },
  { value: 'feedback', label: 'Employee Feedback Poll' },
]

const DEPARTMENT_OPTIONS = [
  { value: 'All Teams', label: 'All Teams' },
  { value: 'Engineering', label: 'Engineering' },
  { value: 'Product', label: 'Product' },
  { value: 'Design', label: 'Design' },
  { value: 'People Ops', label: 'People Ops' },
  { value: 'Customer Success', label: 'Customer Success' },
  { value: 'Sales & Marketing', label: 'Sales & Marketing' },
]

const VISIBILITY_OPTIONS = [
  { value: 'live', label: 'Show live results immediately' },
  { value: 'after_close', label: 'Hide public results until poll closes' },
]

function toLocalDateTimeInput(isoString) {
  if (!isoString) return ''
  const date = new Date(isoString)
  if (Number.isNaN(date.getTime())) return ''
  const pad = (n) => String(n).padStart(2, '0')
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}T${pad(date.getHours())}:${pad(date.getMinutes())}`
}

function toISOStringOrNull(localValue) {
  if (!localValue) return null
  const parsed = new Date(localValue)
  if (Number.isNaN(parsed.getTime())) return null
  return parsed.toISOString()
}

export function CreatePollPage() {
  const { id } = useParams()
  const [formEpoch, setFormEpoch] = useState(0)
  return (
    <CreatePollContent
      key={`${id || 'create'}:${formEpoch}`}
      id={id}
      onResetNew={() => setFormEpoch((n) => n + 1)}
    />
  )
}

function CreatePollContent({ id, onResetNew }) {
  const isEditMode = Boolean(id)
  const navigate = useNavigate()
  const toast = useToast()

  const [loadingPoll, setLoadingPoll] = useState(isEditMode)
  const [loadFailed, setLoadFailed] = useState(false)
  const [pollStatus, setPollStatus] = useState('draft')
  const [title, setTitle] = useState('')
  const [description, setDescription] = useState('')
  const [question, setQuestion] = useState('')
  const [pollType, setPollType] = useState('single_choice')
  const [department, setDepartment] = useState('All Teams')
  const [resultsVisibility, setResultsVisibility] = useState('live')
  const [anonymousVoting, setAnonymousVoting] = useState(true)
  const [allowMultiple, setAllowMultiple] = useState(false)
  const [startAt, setStartAt] = useState('')
  const [expiresAt, setExpiresAt] = useState('')
  const [options, setOptions] = useState(['', ''])
  const [errors, setErrors] = useState({})
  const [serverError, setServerError] = useState('')
  const [submittingMode, setSubmittingMode] = useState(null)
  const [publishedPoll, setPublishedPoll] = useState(null)

  useEffect(() => {
    if (!isEditMode) return undefined
    let active = true

    getPollById(id)
      .then((poll) => {
        if (!active || !poll) return
        setPollStatus(poll.status)
        setTitle(poll.title || '')
        setDescription(poll.description || '')
        setQuestion(poll.question || '')
        setPollType(poll.pollType || 'single_choice')
        setDepartment(poll.department || 'All Teams')
        setResultsVisibility(poll.resultsVisibility || 'live')
        setAnonymousVoting(Boolean(poll.anonymousVoting))
        setAllowMultiple(Boolean(poll.allowMultiple))
        setStartAt(toLocalDateTimeInput(poll.startAt))
        setExpiresAt(toLocalDateTimeInput(poll.expiresAt))
        setOptions(
          Array.isArray(poll.options) && poll.options.length >= 2
            ? poll.options.map((opt) => opt.text)
            : ['', '']
        )
      })
      .catch((err) => {
        if (!active) return
        setLoadFailed(true)
        setServerError(extractApiError(err, 'Failed to load poll for editing.'))
      })
      .finally(() => {
        if (active) setLoadingPoll(false)
      })

    return () => {
      active = false
    }
  }, [id, isEditMode])

  const handlePollTypeChange = (nextType) => {
    setPollType(nextType)
    if (nextType === 'single_choice') {
      setAllowMultiple(false)
    } else if (nextType === 'multiple_choice') {
      setAllowMultiple(true)
    }
  }

  const handleOptionChange = (index, value) => {
    setOptions((prev) => prev.map((opt, i) => (i === index ? value : opt)))
    if (errors.options) {
      setErrors((prev) => ({ ...prev, options: undefined }))
    }
  }

  const handleAddOption = () => {
    if (options.length >= 12) {
      toast.warning('Option limit reached', 'A poll supports up to 12 options.')
      return
    }
    setOptions((prev) => [...prev, ''])
  }

  const handleRemoveOption = (index) => {
    if (options.length <= 2) return
    setOptions((prev) => prev.filter((_, i) => i !== index))
    if (errors.options) {
      setErrors((prev) => ({ ...prev, options: undefined }))
    }
  }

  const handleMoveOption = (index, direction) => {
    const targetIndex = index + direction
    if (targetIndex < 0 || targetIndex >= options.length) return
    setOptions((prev) => {
      const next = [...prev]
      const temp = next[index]
      next[index] = next[targetIndex]
      next[targetIndex] = temp
      return next
    })
  }

  const validate = (isPublishing) => {
    const nextErrors = {}
    const trimmedTitle = title.trim()
    const trimmedQuestion = question.trim()

    if (trimmedTitle.length < 3 || trimmedTitle.length > 120) {
      nextErrors.title = 'Poll title must be between 3 and 120 characters.'
    }
    if (trimmedQuestion.length < 5 || trimmedQuestion.length > 240) {
      nextErrors.question = 'Question must be between 5 and 240 characters.'
    }

    const cleanedOptions = options.map((opt) => opt.trim())
    if (cleanedOptions.length < 2) {
      nextErrors.options = 'At least two valid answer options are required.'
    } else if (cleanedOptions.some((opt) => !opt)) {
      nextErrors.options = 'All option fields must have text (remove unused empty options).'
    } else {
      const unique = new Set(cleanedOptions.map((opt) => opt.toLowerCase()))
      if (unique.size !== cleanedOptions.length) {
        nextErrors.options = 'Duplicate poll options are not allowed.'
      }
    }

    const startISO = toISOStringOrNull(startAt)
    const endISO = toISOStringOrNull(expiresAt)
    if (startISO && endISO && new Date(endISO) <= new Date(startISO)) {
      nextErrors.expiresAt = 'Expiration date must be after the start date.'
    } else if (isPublishing && endISO && new Date(endISO) <= new Date()) {
      nextErrors.expiresAt = 'Expiration date must be in the future to publish.'
    }

    setErrors(nextErrors)
    return Object.keys(nextErrors).length === 0
  }

  const handleSubmit = async (publishFlag) => {
    if (submittingMode) return
    setServerError('')
    const shouldCheckFuture = isEditMode ? pollStatus === 'active' : publishFlag
    if (!validate(shouldCheckFuture)) {
      toast.error('Please review highlighted fields', 'Fix validation errors before continuing.')
      return
    }

    const modeKey = isEditMode ? 'save' : publishFlag ? 'publish' : 'draft'
    setSubmittingMode(modeKey)

    const payload = {
      title: title.trim(),
      description: description.trim(),
      question: question.trim(),
      pollType,
      options: options.map((opt) => opt.trim()),
      department,
      resultsVisibility,
      anonymousVoting,
      allowMultiple:
        pollType === 'single_choice'
          ? false
          : pollType === 'multiple_choice'
            ? true
            : allowMultiple,
      startAt: toISOStringOrNull(startAt),
      expiresAt: toISOStringOrNull(expiresAt),
    }

    try {
      if (isEditMode) {
        const updated = await updatePoll(id, payload)
        toast.success('Poll updated', `"${updated.title}" saved cleanly.`)
        navigate(`/polls/${updated.id}`)
      } else {
        const created = await createPoll({ ...payload, publish: publishFlag })
        if (publishFlag) {
          toast.success('Poll published', `"${created.title}" is live and ready to share.`)
          setPublishedPoll(created)
        } else {
          toast.success('Draft saved', `"${created.title}" saved as a draft.`)
          navigate(`/polls/${created.id}`)
        }
      }
    } catch (err) {
      const msg = extractApiError(err, 'Unable to save poll.')
      setServerError(msg)
      toast.error('Action failed', msg)
    } finally {
      setSubmittingMode(null)
    }
  }

  if (loadingPoll) {
    return (
      <div className="space-y-6">
        <Skeleton className="h-10 w-64" />
        <Card>
          <CardContent className="space-y-4">
            <Skeleton className="h-9 w-full" />
            <Skeleton className="h-24 w-full" />
            <Skeleton className="h-9 w-2/3" />
          </CardContent>
        </Card>
      </div>
    )
  }

  if (isEditMode && pollStatus === 'closed') {
    return (
      <div className="space-y-6">
        <PageHeader
          title="Edit Poll"
          description="Closed polls are locked to preserve response integrity."
          actions={
            <Link to={`/polls/${id}`}>
              <Button variant="secondary">Back to Poll Details</Button>
            </Link>
          }
        />
        <Card>
          <CardContent className="flex items-center gap-3 p-6 text-sm text-[var(--pv-text-secondary)]">
            <AlertCircle className="h-5 w-5 shrink-0 text-amber-500" />
            <p>This poll has been closed and can no longer be edited.</p>
          </CardContent>
        </Card>
      </div>
    )
  }

  // Published Sharing Success Screen
  if (publishedPoll) {
    return (
      <div className="mx-auto max-w-4xl space-y-6">
        <PageHeader
          title="Poll Published"
          description="Your poll is live and accepting participant votes."
          badge={<Badge variant="emerald" dot>Live</Badge>}
          actions={
            <>
              <Button variant="secondary" size="md" onClick={onResetNew}>
                <Plus className="h-4 w-4" />
                <span>Create Another Poll</span>
              </Button>
              <Link to="/dashboard">
                <Button variant="ghost" size="md">
                  <LayoutDashboard className="h-4 w-4" />
                  <span>Return to Dashboard</span>
                </Button>
              </Link>
            </>
          }
        />

        <div className="flex items-start gap-3 rounded-xl border border-emerald-200 bg-emerald-50/80 px-4 py-3.5 text-xs text-emerald-900 dark:border-emerald-500/30 dark:bg-emerald-500/10 dark:text-emerald-200">
          <CheckCircle2 className="mt-0.5 h-4 w-4 shrink-0 text-emerald-600 dark:text-emerald-400" />
          <div>
            <p className="font-semibold">Successfully published “{publishedPoll.title}”</p>
            <p className="mt-0.5 opacity-85">
              Share the public link or QR code below. Connected viewers see results update live as votes arrive.
            </p>
          </div>
        </div>

        <div className="grid grid-cols-1 gap-6 md:grid-cols-12">
          <div className="space-y-4 md:col-span-6">
            <Card className="h-full flex flex-col justify-between">
              <CardHeader
                title={publishedPoll.title}
                description={publishedPoll.question}
                action={<Badge variant="outline">{publishedPoll.department}</Badge>}
              />
              <CardContent className="space-y-3 text-xs text-[var(--pv-text-secondary)]">
                <p>
                  <strong className="text-[var(--pv-text-primary)]">Options:</strong>{' '}
                  {(publishedPoll.options || []).map((o) => o.text).join(' · ')}
                </p>
                <p>
                  <strong className="text-[var(--pv-text-primary)]">Anonymity:</strong>{' '}
                  {publishedPoll.anonymousVoting ? 'Anonymous voting' : 'Workspace session'}
                </p>
                {publishedPoll.expiresAt && (
                  <p>
                    <strong className="text-[var(--pv-text-primary)]">Closes at:</strong>{' '}
                    {new Date(publishedPoll.expiresAt).toLocaleString()}
                  </p>
                )}
              </CardContent>
              <CardFooter className="flex flex-col items-stretch gap-2.5 sm:flex-row sm:items-center">
                <Link to={`/polls/${publishedPoll.id}/results`} className="flex-1">
                  <Button variant="primary" size="md" className="w-full">
                    <BarChart2 className="h-4 w-4" />
                    <span>View Live Results</span>
                  </Button>
                </Link>
                <a
                  href={`/p/${publishedPoll.shareId}`}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="flex-1"
                >
                  <Button variant="secondary" size="md" className="w-full">
                    <ExternalLink className="h-4 w-4" />
                    <span>Open Public Poll</span>
                  </Button>
                </a>
              </CardFooter>
            </Card>
          </div>

          <div className="md:col-span-6">
            <Card>
              <CardHeader
                title="Share Public Link & QR Code"
                description="No login required for participants"
              />
              <CardContent>
                <PollQRCodeCard
                  shareId={publishedPoll.shareId}
                  pollTitle={publishedPoll.title}
                />
              </CardContent>
            </Card>
          </div>
        </div>
      </div>
    )
  }

  const effectiveMultiple =
    pollType === 'multiple_choice' || (pollType === 'feedback' && allowMultiple)

  return (
    <div className="space-y-6">
      <PageHeader
        title={isEditMode ? 'Edit Poll' : 'Create a Poll'}
        description={
          isEditMode
            ? 'Update your poll details, answer options, or expiration schedule.'
            : 'Design your poll, preview the participant ballot, and publish cleanly in seconds.'
        }
        badge={
          <Badge variant={isEditMode ? 'amber' : 'indigo'}>
            {isEditMode ? `Editing (${pollStatus})` : 'Poll Builder'}
          </Badge>
        }
        actions={
          <div className="flex flex-wrap items-center gap-2">
            <Link to={isEditMode ? `/polls/${id}` : '/polls'}>
              <Button variant="ghost" size="md" disabled={Boolean(submittingMode)}>
                <ArrowLeft className="h-4 w-4" />
                <span>{isEditMode ? 'Back to Poll Details' : 'Back to My Polls'}</span>
              </Button>
            </Link>
            {isEditMode ? (
              <Button
                variant="primary"
                size="md"
                loading={submittingMode === 'save'}
                disabled={Boolean(submittingMode) || loadingPoll || loadFailed}
                onClick={() => handleSubmit(pollStatus === 'active')}
              >
                <CheckCircle2 className="h-4 w-4" />
                <span>Save Changes</span>
              </Button>
            ) : (
              <>
                <Button
                  variant="secondary"
                  size="md"
                  loading={submittingMode === 'draft'}
                  disabled={Boolean(submittingMode)}
                  onClick={() => handleSubmit(false)}
                >
                  <span>Save Draft</span>
                </Button>
                <Button
                  variant="primary"
                  size="md"
                  loading={submittingMode === 'publish'}
                  disabled={Boolean(submittingMode)}
                  onClick={() => handleSubmit(true)}
                >
                  <Send className="h-4 w-4" />
                  <span>Publish Poll</span>
                </Button>
              </>
            )}
          </div>
        }
      />

      {serverError && (
        <div
          role="alert"
          className="flex items-start gap-2.5 rounded-xl border border-rose-200 bg-rose-50 px-4 py-3 text-xs text-rose-800 dark:border-rose-500/30 dark:bg-rose-500/10 dark:text-rose-200"
        >
          <AlertCircle className="mt-0.5 h-4 w-4 shrink-0 text-rose-600 dark:text-rose-400" />
          <span>{serverError}</span>
        </div>
      )}

      <div className="grid grid-cols-1 gap-6 lg:grid-cols-12">
        {/* Main Content – Poll Builder */}
        <div className="space-y-6 lg:col-span-7">
          {/* Section 1: Basic Information */}
          <Card>
            <CardHeader
              title="1. Basic Information"
              description="Give your poll a clear title, optional context, and main question"
            />
            <CardContent className="space-y-4">
              <Input
                label="Poll Title"
                required
                placeholder="e.g. Q1 Engineering Sprint Cadence"
                value={title}
                onChange={(e) => {
                  setTitle(e.target.value)
                  if (errors.title) setErrors((prev) => ({ ...prev, title: undefined }))
                }}
                error={errors.title}
                disabled={Boolean(submittingMode)}
              />

              <Textarea
                label="Poll Description"
                rows={3}
                maxLength={500}
                placeholder="Optional context explaining why you are collecting this feedback..."
                value={description}
                onChange={(e) => setDescription(e.target.value)}
                disabled={Boolean(submittingMode)}
              />

              <Input
                label="Poll Question"
                required
                placeholder="e.g. Which meeting format works best for our weekly engineering sync?"
                value={question}
                onChange={(e) => {
                  setQuestion(e.target.value)
                  if (errors.question) setErrors((prev) => ({ ...prev, question: undefined }))
                }}
                error={errors.question}
                disabled={Boolean(submittingMode)}
              />
            </CardContent>
          </Card>

          {/* Section 2: Answer Options */}
          <Card>
            <CardHeader
              title="2. Answer Options"
              description="Add, edit, remove, or reorder between 2 and 12 unique choices"
              action={
                <Button
                  type="button"
                  variant="secondary"
                  size="sm"
                  onClick={handleAddOption}
                  disabled={Boolean(submittingMode) || options.length >= 12}
                >
                  <Plus className="h-3.5 w-3.5" />
                  <span>Add Option</span>
                </Button>
              }
            />
            <CardContent className="space-y-3">
              <div className="space-y-2.5">
                {options.map((opt, idx) => (
                  <div key={idx} className="flex items-center gap-1.5 sm:gap-2">
                    <span className="w-5 shrink-0 text-center text-[11px] font-semibold tabular-nums text-[var(--pv-text-muted)]">
                      {idx + 1}.
                    </span>
                    <Input
                      containerClassName="flex-1"
                      placeholder={`Option ${idx + 1}`}
                      value={opt}
                      onChange={(e) => handleOptionChange(idx, e.target.value)}
                      aria-label={`Option ${idx + 1}`}
                      disabled={Boolean(submittingMode)}
                    />
                    <div className="flex shrink-0 items-center gap-1">
                      <button
                        type="button"
                        onClick={() => handleMoveOption(idx, -1)}
                        disabled={Boolean(submittingMode) || idx === 0}
                        aria-label={`Move option ${idx + 1} up`}
                        title="Move up"
                        className="flex h-9 w-8 items-center justify-center rounded-lg border border-[var(--pv-border-subtle)] text-[var(--pv-text-muted)] hover:bg-[var(--pv-bg-subtle)] hover:text-[var(--pv-text-primary)] disabled:opacity-40 disabled:cursor-not-allowed cursor-pointer"
                      >
                        <ArrowUp className="h-3.5 w-3.5" />
                      </button>
                      <button
                        type="button"
                        onClick={() => handleMoveOption(idx, 1)}
                        disabled={Boolean(submittingMode) || idx === options.length - 1}
                        aria-label={`Move option ${idx + 1} down`}
                        title="Move down"
                        className="flex h-9 w-8 items-center justify-center rounded-lg border border-[var(--pv-border-subtle)] text-[var(--pv-text-muted)] hover:bg-[var(--pv-bg-subtle)] hover:text-[var(--pv-text-primary)] disabled:opacity-40 disabled:cursor-not-allowed cursor-pointer"
                      >
                        <ArrowDown className="h-3.5 w-3.5" />
                      </button>
                      {options.length > 2 && (
                        <button
                          type="button"
                          onClick={() => handleRemoveOption(idx)}
                          aria-label={`Remove option ${idx + 1}`}
                          title="Remove option"
                          disabled={Boolean(submittingMode)}
                          className="flex h-9 w-8 items-center justify-center rounded-lg border border-[var(--pv-border-subtle)] text-[var(--pv-text-muted)] hover:bg-rose-50 hover:text-rose-600 dark:hover:bg-rose-500/10 cursor-pointer"
                        >
                          <Trash2 className="h-3.5 w-3.5" />
                        </button>
                      )}
                    </div>
                  </div>
                ))}
              </div>

              {errors.options && (
                <p role="alert" className="text-xs text-rose-600 dark:text-rose-400">
                  {errors.options}
                </p>
              )}
            </CardContent>
          </Card>

          {/* Section 3: Poll Configuration */}
          <Card>
            <CardHeader
              title="3. Poll Configuration"
              description="Voting behavior, anonymity, target team, and schedule"
            />
            <CardContent className="space-y-4">
              <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                <Select
                  label="Voting Format"
                  value={pollType}
                  onChange={(e) => handlePollTypeChange(e.target.value)}
                  options={POLL_TYPE_OPTIONS}
                  disabled={Boolean(submittingMode)}
                />

                <Select
                  label="Team / Department"
                  value={department}
                  onChange={(e) => setDepartment(e.target.value)}
                  options={DEPARTMENT_OPTIONS}
                  disabled={Boolean(submittingMode)}
                />
              </div>

              <Select
                label="Results Visibility"
                value={resultsVisibility}
                onChange={(e) => setResultsVisibility(e.target.value)}
                options={VISIBILITY_OPTIONS}
                helperText="Control whether participants see live counts immediately or only after closing."
                disabled={Boolean(submittingMode)}
              />

              <div className="flex items-center justify-between gap-3 rounded-lg border border-[var(--pv-border-subtle)] bg-[var(--pv-bg-subtle)]/45 px-4 py-3">
                <div className="flex items-center gap-2.5">
                  <ShieldCheck className="h-4 w-4 text-indigo-600 dark:text-indigo-400" />
                  <div>
                    <p className="text-xs font-semibold text-[var(--pv-text-primary)]">
                      Anonymous Voting
                    </p>
                    <p className="text-[11px] text-[var(--pv-text-muted)]">
                      Participants vote without exposing their identity.
                    </p>
                  </div>
                </div>
                <button
                  type="button"
                  role="switch"
                  aria-label="Anonymous voting"
                  aria-checked={anonymousVoting}
                  onClick={() => setAnonymousVoting((prev) => !prev)}
                  className={
                    anonymousVoting
                      ? 'relative inline-flex h-5 w-9 shrink-0 items-center rounded-full bg-indigo-600 transition-colors focus-visible:outline-2 focus-visible:outline-indigo-600 cursor-pointer'
                      : 'relative inline-flex h-5 w-9 shrink-0 items-center rounded-full bg-slate-300 dark:bg-slate-700 transition-colors focus-visible:outline-2 focus-visible:outline-indigo-600 cursor-pointer'
                  }
                >
                  <span
                    className={
                      anonymousVoting
                        ? 'inline-block h-3.5 w-3.5 translate-x-4.5 rounded-full bg-white transition-transform'
                        : 'inline-block h-3.5 w-3.5 translate-x-1 rounded-full bg-white transition-transform'
                    }
                  />
                </button>
              </div>

              <div className="flex items-center justify-between gap-3 rounded-lg border border-[var(--pv-border-subtle)] bg-[var(--pv-bg-subtle)]/45 px-4 py-3">
                <div className="flex items-center gap-2.5">
                  <ListChecks className="h-4 w-4 text-indigo-600 dark:text-indigo-400" />
                  <div>
                    <p className="text-xs font-semibold text-[var(--pv-text-primary)]">
                      Multiple-Choice Selections
                    </p>
                    <p className="text-[11px] text-[var(--pv-text-muted)]">
                      {pollType === 'single_choice'
                        ? 'Single-choice voting only.'
                        : pollType === 'multiple_choice'
                          ? 'Participants can select multiple choices.'
                          : 'Let employees pick multiple feedback priorities.'}
                    </p>
                  </div>
                </div>
                <button
                  type="button"
                  role="switch"
                  aria-label="Allow multiple selections"
                  aria-checked={effectiveMultiple}
                  disabled={pollType !== 'feedback'}
                  onClick={() => setAllowMultiple((prev) => !prev)}
                  className={
                    effectiveMultiple
                      ? 'relative inline-flex h-5 w-9 shrink-0 items-center rounded-full bg-indigo-600 transition-colors focus-visible:outline-2 focus-visible:outline-indigo-600 cursor-pointer disabled:opacity-60 disabled:cursor-not-allowed'
                      : 'relative inline-flex h-5 w-9 shrink-0 items-center rounded-full bg-slate-300 dark:bg-slate-700 transition-colors focus-visible:outline-2 focus-visible:outline-indigo-600 cursor-pointer disabled:opacity-60 disabled:cursor-not-allowed'
                  }
                >
                  <span
                    className={
                      effectiveMultiple
                        ? 'inline-block h-3.5 w-3.5 translate-x-4.5 rounded-full bg-white transition-transform'
                        : 'inline-block h-3.5 w-3.5 translate-x-1 rounded-full bg-white transition-transform'
                    }
                  />
                </button>
              </div>

              <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                <Input
                  label="Start Date & Time (Optional)"
                  type="datetime-local"
                  leftIcon={Calendar}
                  value={startAt}
                  onChange={(e) => setStartAt(e.target.value)}
                  helperText="Leave empty to open immediately on publish."
                  disabled={Boolean(submittingMode)}
                />

                <Input
                  label="Expiration Date & Time (Optional)"
                  type="datetime-local"
                  leftIcon={Calendar}
                  value={expiresAt}
                  onChange={(e) => {
                    setExpiresAt(e.target.value)
                    if (errors.expiresAt) setErrors((prev) => ({ ...prev, expiresAt: undefined }))
                  }}
                  error={errors.expiresAt}
                  helperText="Voting locks automatically after expiration."
                  disabled={Boolean(submittingMode)}
                />
              </div>
            </CardContent>

            <CardFooter>
              <span className="text-xs text-[var(--pv-text-muted)]">
                {isEditMode ? 'Updates poll immediately' : 'Live results stream automatically when published'}
              </span>

              <div className="flex flex-wrap items-center gap-2.5">
                {isEditMode ? (
                  <Button
                    variant="primary"
                    size="md"
                    loading={submittingMode === 'save'}
                    disabled={Boolean(submittingMode) || loadingPoll || loadFailed}
                    onClick={() => handleSubmit(pollStatus === 'active')}
                  >
                    <CheckCircle2 className="h-4 w-4" />
                    <span>Save Changes</span>
                  </Button>
                ) : (
                  <>
                    <Button
                      variant="secondary"
                      size="md"
                      loading={submittingMode === 'draft'}
                      disabled={Boolean(submittingMode)}
                      onClick={() => handleSubmit(false)}
                    >
                      <span>Save Draft</span>
                    </Button>
                    <Button
                      variant="primary"
                      size="md"
                      loading={submittingMode === 'publish'}
                      disabled={Boolean(submittingMode)}
                      onClick={() => handleSubmit(true)}
                    >
                      <Send className="h-4 w-4" />
                      <span>Publish Poll</span>
                    </Button>
                  </>
                )}
              </div>
            </CardFooter>
          </Card>
        </div>

        {/* Section 4: Poll Preview */}
        <div className="lg:col-span-5">
          <div className="lg:sticky lg:top-22">
            <Card className="border-[var(--pv-border-default)]">
              <CardHeader
                title="4. Poll Preview"
                description="Draft simulation reflecting your current form values"
                action={<Badge variant="outline">Draft Preview · Not Published</Badge>}
              />
              <CardContent className="space-y-4">
                <div className="flex flex-wrap items-center gap-2">
                  <Badge variant="indigo">
                    {POLL_TYPE_OPTIONS.find((t) => t.value === pollType)?.label}
                  </Badge>
                  <Badge variant="outline">{department}</Badge>
                </div>

                <div>
                  <p className="text-xs font-medium text-indigo-600 dark:text-indigo-400">
                    {title.trim() || 'Untitled Poll'}
                  </p>
                  <h3 className="mt-1 text-base font-semibold text-[var(--pv-text-primary)]">
                    {question.trim() || 'Your poll question will appear here'}
                  </h3>
                  <p className="mt-1 text-xs leading-relaxed text-[var(--pv-text-muted)]">
                    {description.trim() || 'Optional context helps participants understand the goal.'}
                  </p>
                </div>

                <div className="space-y-2">
                  {options.map((opt, idx) => (
                    <div
                      key={idx}
                      className="flex items-center justify-between rounded-lg border border-[var(--pv-border-subtle)] bg-[var(--pv-bg-subtle)]/45 px-3.5 py-2.5 text-xs font-medium text-[var(--pv-text-primary)]"
                    >
                      <span>{opt.trim() || `Option ${idx + 1}`}</span>
                      <span
                        className={
                          effectiveMultiple
                            ? 'h-3.5 w-3.5 rounded border border-[var(--pv-border-default)]'
                            : 'h-3.5 w-3.5 rounded-full border border-[var(--pv-border-default)]'
                        }
                      />
                    </div>
                  ))}
                </div>

                {expiresAt && (
                  <p className="text-[11px] text-[var(--pv-text-muted)]">
                    Closes automatically: {new Date(expiresAt).toLocaleString()}
                  </p>
                )}

                <div className="flex items-center justify-between border-t border-[var(--pv-border-subtle)] pt-3 text-[11px] text-[var(--pv-text-muted)]">
                  <span>{effectiveMultiple ? 'Select multiple choices' : 'Select one choice'}</span>
                  <span>{anonymousVoting ? 'Anonymous voting' : 'Named response'}</span>
                </div>

                <Button type="button" variant="secondary" size="sm" disabled className="w-full">
                  Submit Vote (Preview Only)
                </Button>
              </CardContent>
            </Card>
          </div>
        </div>
      </div>
    </div>
  )
}
