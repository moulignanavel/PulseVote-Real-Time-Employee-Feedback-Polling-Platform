import {
  ArrowRight,
  BarChart3,
  CheckCircle2,
  Cpu,
  Database,
  Layers,
  Menu,
  Moon,
  PlusCircle,
  Radio,
  Share2,
  Sun,
  Vote,
  X,
  Zap,
} from 'lucide-react'
import { useState } from 'react'
import { Link } from 'react-router-dom'
import { BrandLogo } from '../components/navigation/BrandLogo'
import { LiveResultsChart } from '../components/polls/LiveResultsChart'
import { Badge } from '../components/ui/Badge'
import { Button } from '../components/ui/Button'
import { Card, CardContent, CardHeader } from '../components/ui/Card'
import { useApp } from '../hooks/useApp'
import { useAuth } from '../hooks/useAuth'
import { cn } from '../utils/cn'

const BENEFITS = [
  {
    icon: PlusCircle,
    title: 'Create Polls',
    description: 'Build and publish polls in seconds with single-choice, multiple-choice, and feedback formats.',
  },
  {
    icon: Share2,
    title: 'Share Anywhere',
    description: 'Share a public link or QR code with participants across Slack, Teams, email, or presentations.',
  },
  {
    icon: Vote,
    title: 'Instant Voting',
    description: 'Let audiences vote immediately from any desktop or mobile browser without creating accounts.',
  },
  {
    icon: BarChart3,
    title: 'Live Results',
    description: 'Watch vote counts and percentages update smoothly in real time across every connected screen.',
  },
]

const WORKFLOW_STEPS = [
  {
    step: '01',
    icon: PlusCircle,
    title: 'Create',
    description: 'Write your question, configure choices, and set an optional schedule or expiration.',
  },
  {
    step: '02',
    icon: Share2,
    title: 'Share',
    description: 'Publish to generate a secure public URL and downloadable QR code.',
  },
  {
    step: '03',
    icon: Vote,
    title: 'Vote',
    description: 'Participants pick options in one click with server-enforced duplicate protection.',
  },
  {
    step: '04',
    icon: Radio,
    title: 'See Results',
    description: 'Viewers receive automatic live updates without reloading the browser.',
  },
]

const TECH_STACK = [
  {
    name: 'React',
    icon: Layers,
    role: 'Responsive SaaS dashboard, interactive public ballot, and real-time result visualizations.',
  },
  {
    name: 'Go + Gin',
    icon: Cpu,
    role: 'High-concurrency REST API handling validation, JWT/Google OAuth, and poll lifecycle rules.',
  },
  {
    name: 'MongoDB',
    icon: Database,
    role: 'Durable source of truth for user accounts, poll definitions, and unique vote records.',
  },
  {
    name: 'Redis',
    icon: Zap,
    role: 'Atomic Lua vote counters and Pub/Sub event distribution across active poll rooms.',
  },
  {
    name: 'WebSockets',
    icon: Radio,
    role: 'Bidirectional real-time streaming delivering instant vote updates without polling.',
  },
]

const SAMPLE_PREVIEW_RESULTS = {
  shareId: 'preview',
  totalVotes: 42,
  options: [
    { id: 'opt_1', text: 'Async weekly pulse check-ins', votes: 22, percentage: 52.4 },
    { id: 'opt_2', text: 'Bi-weekly engineering retro poll', votes: 14, percentage: 33.3 },
    { id: 'opt_3', text: 'Monthly town-hall Q&A prioritization', votes: 6, percentage: 14.3 },
  ],
}

const SAMPLE_PREVIEW_ACTIVITY = [
  { id: 'prev-1', label: 'Anonymous response recorded (Sample)', submittedAt: '2026-12-03T10:14:22Z' },
  { id: 'prev-2', label: 'Anonymous response recorded (Sample)', submittedAt: '2026-12-03T10:14:09Z' },
]

export function LandingPage() {
  const { theme, toggleTheme } = useApp()
  const { isAuthenticated } = useAuth()
  const [mobileMenuOpen, setMobileMenuOpen] = useState(false)

  const githubUrl = import.meta.env.VITE_GITHUB_URL || ''
  const getStartedTo = isAuthenticated ? '/dashboard' : '/register'
  const createFirstPollTo = isAuthenticated ? '/polls/create' : '/register'

  return (
    <div id="top" className="min-h-screen bg-[var(--pv-bg-surface)] text-[var(--pv-text-primary)]">
      {/* Sticky Navigation Bar */}
      <header className="sticky top-0 z-30 border-b border-[var(--pv-border-subtle)] bg-[var(--pv-bg-surface)]/95 backdrop-blur-sm">
        <div className="mx-auto flex h-16 max-w-6xl items-center justify-between gap-4 px-4 sm:px-6">
          <a href="#top" aria-label="PulseVote Home" className="shrink-0">
            <BrandLogo />
          </a>

          <nav aria-label="Landing navigation" className="hidden items-center gap-7 md:flex">
            <a
              href="#features"
              className="text-xs font-medium text-[var(--pv-text-secondary)] transition-colors hover:text-[var(--pv-text-primary)]"
            >
              Features
            </a>
            <a
              href="#how-it-works"
              className="text-xs font-medium text-[var(--pv-text-secondary)] transition-colors hover:text-[var(--pv-text-primary)]"
            >
              How It Works
            </a>
            <a
              href="#live-results"
              className="text-xs font-medium text-[var(--pv-text-secondary)] transition-colors hover:text-[var(--pv-text-primary)]"
            >
              Live Results
            </a>
          </nav>

          <div className="flex items-center gap-2 sm:gap-2.5">
            <button
              type="button"
              onClick={toggleTheme}
              aria-label={theme === 'dark' ? 'Switch to light theme' : 'Switch to dark theme'}
              className="flex h-8 w-8 items-center justify-center rounded-lg border border-[var(--pv-border-subtle)] bg-[var(--pv-bg-surface)] text-[var(--pv-text-secondary)] transition-colors hover:bg-[var(--pv-bg-subtle)] focus-visible:outline-2 focus-visible:outline-indigo-600 cursor-pointer"
            >
              {theme === 'dark' ? <Sun className="h-4 w-4" /> : <Moon className="h-4 w-4" />}
            </button>

            <div className="hidden items-center gap-2 sm:flex">
              {!isAuthenticated && (
                <Link to="/login">
                  <Button variant="ghost" size="sm">
                    Login
                  </Button>
                </Link>
              )}
              <Link to={getStartedTo}>
                <Button variant="primary" size="sm">
                  <span>{isAuthenticated ? 'Go to Dashboard' : 'Get Started'}</span>
                  <ArrowRight className="h-3.5 w-3.5" />
                </Button>
              </Link>
            </div>

            <button
              type="button"
              onClick={() => setMobileMenuOpen((prev) => !prev)}
              aria-label={mobileMenuOpen ? 'Close menu' : 'Open menu'}
              aria-expanded={mobileMenuOpen}
              className="flex h-8 w-8 items-center justify-center rounded-lg border border-[var(--pv-border-subtle)] text-[var(--pv-text-secondary)] hover:bg-[var(--pv-bg-subtle)] md:hidden cursor-pointer"
            >
              {mobileMenuOpen ? <X className="h-4 w-4" /> : <Menu className="h-4 w-4" />}
            </button>
          </div>
        </div>

        {mobileMenuOpen && (
          <div className="border-t border-[var(--pv-border-subtle)] bg-[var(--pv-bg-surface)] px-4 py-4 md:hidden">
            <div className="flex flex-col space-y-2.5">
              <a
                href="#features"
                onClick={() => setMobileMenuOpen(false)}
                className="rounded-lg px-2.5 py-1.5 text-sm font-medium text-[var(--pv-text-secondary)] hover:bg-[var(--pv-bg-subtle)]"
              >
                Features
              </a>
              <a
                href="#how-it-works"
                onClick={() => setMobileMenuOpen(false)}
                className="rounded-lg px-2.5 py-1.5 text-sm font-medium text-[var(--pv-text-secondary)] hover:bg-[var(--pv-bg-subtle)]"
              >
                How It Works
              </a>
              <a
                href="#live-results"
                onClick={() => setMobileMenuOpen(false)}
                className="rounded-lg px-2.5 py-1.5 text-sm font-medium text-[var(--pv-text-secondary)] hover:bg-[var(--pv-bg-subtle)]"
              >
                Live Results
              </a>
              <div className="flex items-center gap-2 border-t border-[var(--pv-border-subtle)] pt-3">
                {!isAuthenticated && (
                  <Link to="/login" onClick={() => setMobileMenuOpen(false)} className="flex-1">
                    <Button variant="secondary" size="sm" className="w-full">
                      Login
                    </Button>
                  </Link>
                )}
                <Link to={getStartedTo} onClick={() => setMobileMenuOpen(false)} className="flex-1">
                  <Button variant="primary" size="sm" className="w-full">
                    {isAuthenticated ? 'Dashboard' : 'Get Started'}
                  </Button>
                </Link>
              </div>
            </div>
          </div>
        )}
      </header>

      <main>
        {/* Hero Section */}
        <section className="border-b border-[var(--pv-border-subtle)] bg-[var(--pv-bg-surface)] py-16 sm:py-24">
          <div className="mx-auto max-w-6xl px-4 sm:px-6">
            <div className="mx-auto max-w-3xl text-center space-y-6">
              <Badge variant="indigo">Real-Time Employee Polling Platform</Badge>

              <h1 className="text-3xl font-semibold tracking-tight text-[var(--pv-text-primary)] sm:text-5xl sm:leading-[1.12]">
                Make Every Vote Count. See Every Result Live.
              </h1>

              <p className="mx-auto max-w-2xl text-base leading-relaxed text-[var(--pv-text-secondary)] sm:text-lg">
                Create polls, share a link, collect votes and watch results update instantly. No
                refresh. No waiting. Just real-time decisions.
              </p>

              <div className="flex flex-col items-center justify-center gap-3 pt-2 sm:flex-row">
                <Link to={createFirstPollTo} className="w-full sm:w-auto">
                  <Button variant="primary" size="lg" className="w-full sm:w-auto">
                    <span>Create Your First Poll</span>
                    <ArrowRight className="h-4 w-4" />
                  </Button>
                </Link>
                <a href="#how-it-works" className="w-full sm:w-auto">
                  <Button variant="secondary" size="lg" className="w-full sm:w-auto">
                    Explore How It Works
                  </Button>
                </a>
              </div>
            </div>

            {/* Clean Static Product Interface Preview */}
            <div className="mx-auto mt-14 max-w-4xl">
              <Card className="overflow-hidden border-[var(--pv-border-default)] shadow-[var(--pv-shadow-lg)]">
                <div className="flex items-center justify-between border-b border-[var(--pv-border-subtle)] bg-[var(--pv-bg-subtle)]/75 px-4 py-2.5">
                  <div className="flex items-center gap-2">
                    <span className="h-2.5 w-2.5 rounded-full bg-slate-300 dark:bg-slate-600" />
                    <span className="h-2.5 w-2.5 rounded-full bg-slate-300 dark:bg-slate-600" />
                    <span className="h-2.5 w-2.5 rounded-full bg-slate-300 dark:bg-slate-600" />
                    <span className="ml-2 text-[11px] font-medium text-[var(--pv-text-muted)]">
                      PulseVote · Live Poll Workspace
                    </span>
                  </div>
                  <Badge variant="outline">Product Preview (Sample Data)</Badge>
                </div>

                <div className="grid grid-cols-1 gap-6 bg-[var(--pv-bg-canvas)] p-5 sm:p-6 md:grid-cols-12">
                  <div className="space-y-3 md:col-span-5">
                    <p className="text-xs font-semibold uppercase tracking-wider text-indigo-600 dark:text-indigo-400">
                      Public Ballot View
                    </p>
                    <p className="text-sm font-semibold text-[var(--pv-text-primary)]">
                      How should Engineering structure team feedback sessions?
                    </p>
                    <div className="space-y-2 pt-1">
                      {SAMPLE_PREVIEW_RESULTS.options.map((opt, index) => (
                        <div
                          key={opt.id}
                          className={cn(
                            'flex items-center justify-between rounded-lg border px-3 py-2 text-xs',
                            index === 0
                              ? 'border-indigo-500 bg-indigo-50/70 font-medium text-indigo-950 dark:border-indigo-400 dark:bg-indigo-500/15 dark:text-indigo-100'
                              : 'border-[var(--pv-border-subtle)] bg-[var(--pv-bg-surface)] text-[var(--pv-text-secondary)]'
                          )}
                        >
                          <span className="truncate">{opt.text}</span>
                          <span
                            className={cn(
                              'ml-2 h-3.5 w-3.5 shrink-0 rounded-full border',
                              index === 0
                                ? 'border-indigo-600 bg-indigo-600 dark:border-indigo-400 dark:bg-indigo-400'
                                : 'border-[var(--pv-border-default)]'
                            )}
                          />
                        </div>
                      ))}
                    </div>
                  </div>

                  <div className="md:col-span-7">
                    <LiveResultsChart
                      results={SAMPLE_PREVIEW_RESULTS}
                      connectionStatus="connected"
                      title="Live Tally (Sample Preview)"
                    />
                  </div>
                </div>
              </Card>
            </div>
          </div>
        </section>

        {/* Product Benefits */}
        <section id="features" className="scroll-mt-16 border-b border-[var(--pv-border-subtle)] bg-[var(--pv-bg-canvas)] py-16 sm:py-20">
          <div className="mx-auto max-w-6xl px-4 sm:px-6">
            <div className="max-w-2xl space-y-2">
              <p className="text-xs font-semibold uppercase tracking-wider text-indigo-600 dark:text-indigo-400">
                Features
              </p>
              <h2 className="text-2xl font-semibold tracking-tight text-[var(--pv-text-primary)] sm:text-3xl">
                Everything teams need to run trustworthy live polls
              </h2>
              <p className="text-sm text-[var(--pv-text-secondary)]">
                Built for speed, clean participation, and accurate real-time reporting.
              </p>
            </div>

            <div className="mt-10 grid grid-cols-1 gap-5 sm:grid-cols-2 lg:grid-cols-4">
              {BENEFITS.map(({ icon: Icon, title, description }) => (
                <Card
                  key={title}
                  className="transition-all duration-150 hover:border-[var(--pv-border-default)] hover:shadow-[var(--pv-shadow-md)]"
                >
                  <CardContent className="space-y-3 p-6">
                    <div className="flex h-10 w-10 items-center justify-center rounded-xl bg-[var(--pv-accent-soft)] text-indigo-600 dark:text-indigo-400">
                      <Icon className="h-5 w-5" />
                    </div>
                    <h3 className="text-sm font-semibold text-[var(--pv-text-primary)]">{title}</h3>
                    <p className="text-xs leading-relaxed text-[var(--pv-text-muted)]">
                      {description}
                    </p>
                  </CardContent>
                </Card>
              ))}
            </div>
          </div>
        </section>

        {/* How It Works */}
        <section id="how-it-works" className="scroll-mt-16 border-b border-[var(--pv-border-subtle)] bg-[var(--pv-bg-surface)] py-16 sm:py-20">
          <div className="mx-auto max-w-6xl px-4 sm:px-6">
            <div className="max-w-2xl space-y-2">
              <p className="text-xs font-semibold uppercase tracking-wider text-indigo-600 dark:text-indigo-400">
                How It Works
              </p>
              <h2 className="text-2xl font-semibold tracking-tight text-[var(--pv-text-primary)] sm:text-3xl">
                From question to live consensus in four steps
              </h2>
            </div>

            <div className="mt-10 grid grid-cols-1 gap-5 sm:grid-cols-2 lg:grid-cols-4">
              {WORKFLOW_STEPS.map(({ step, icon: Icon, title, description }) => (
                <Card key={step} className="relative">
                  <CardContent className="space-y-3 p-6">
                    <div className="flex items-center justify-between">
                      <span className="flex h-9 w-9 items-center justify-center rounded-lg bg-[var(--pv-bg-subtle)] text-indigo-600 dark:text-indigo-400">
                        <Icon className="h-4.5 w-4.5" />
                      </span>
                      <span className="text-xs font-semibold tabular-nums text-[var(--pv-text-muted)]">
                        {step}
                      </span>
                    </div>
                    <h3 className="text-sm font-semibold text-[var(--pv-text-primary)]">{title}</h3>
                    <p className="text-xs leading-relaxed text-[var(--pv-text-muted)]">
                      {description}
                    </p>
                  </CardContent>
                </Card>
              ))}
            </div>
          </div>
        </section>

        {/* Live Results Preview */}
        <section id="live-results" className="scroll-mt-16 border-b border-[var(--pv-border-subtle)] bg-[var(--pv-bg-canvas)] py-16 sm:py-20">
          <div className="mx-auto max-w-6xl px-4 sm:px-6">
            <div className="grid grid-cols-1 items-center gap-10 lg:grid-cols-12">
              <div className="space-y-4 lg:col-span-5">
                <Badge variant="outline">UI Preview · Sample Values</Badge>
                <h2 className="text-2xl font-semibold tracking-tight text-[var(--pv-text-primary)] sm:text-3xl">
                  Watch responses tally across every viewer instantly
                </h2>
                <p className="text-sm leading-relaxed text-[var(--pv-text-secondary)]">
                  Every connected creator and participant sees accurate totals, percentages, and
                  animated bars synchronized from server state without refreshing the page.
                </p>
                <ul className="space-y-2.5 pt-1 text-xs text-[var(--pv-text-secondary)]">
                  <li className="flex items-center gap-2">
                    <CheckCircle2 className="h-4 w-4 shrink-0 text-emerald-600 dark:text-emerald-400" />
                    <span>Clear Connecting, Live, Reconnecting, and Disconnected indicators</span>
                  </li>
                  <li className="flex items-center gap-2">
                    <CheckCircle2 className="h-4 w-4 shrink-0 text-emerald-600 dark:text-emerald-400" />
                    <span>Automatic resynchronization when network connections recover</span>
                  </li>
                  <li className="flex items-center gap-2">
                    <CheckCircle2 className="h-4 w-4 shrink-0 text-emerald-600 dark:text-emerald-400" />
                    <span>Anonymous recent vote timestamps with zero participant exposure</span>
                  </li>
                </ul>
              </div>

              <div className="lg:col-span-7">
                <Card className="border-[var(--pv-border-default)]">
                  <CardHeader
                    title="Sample Live Results Preview"
                    description="Static UI illustration using sample numbers — real polls stream live from your backend"
                    action={<Badge variant="indigo">Preview Only</Badge>}
                  />
                  <CardContent>
                    <LiveResultsChart
                      results={SAMPLE_PREVIEW_RESULTS}
                      connectionStatus="connected"
                      title="How should Engineering structure team feedback sessions?"
                      recentActivity={SAMPLE_PREVIEW_ACTIVITY}
                    />
                  </CardContent>
                </Card>
              </div>
            </div>
          </div>
        </section>

        {/* Technology Architecture Section */}
        <section className="border-b border-[var(--pv-border-subtle)] bg-[var(--pv-bg-surface)] py-16 sm:py-20">
          <div className="mx-auto max-w-6xl px-4 sm:px-6">
            <div className="max-w-2xl space-y-2">
              <p className="text-xs font-semibold uppercase tracking-wider text-indigo-600 dark:text-indigo-400">
                Architecture
              </p>
              <h2 className="text-2xl font-semibold tracking-tight text-[var(--pv-text-primary)] sm:text-3xl">
                Built on a proven real-time stack
              </h2>
            </div>

            <div className="mt-10 grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-5">
              {TECH_STACK.map(({ name, icon: Icon, role }) => (
                <Card key={name}>
                  <CardContent className="space-y-2.5 p-5">
                    <div className="flex h-8 w-8 items-center justify-center rounded-lg bg-[var(--pv-bg-subtle)] text-indigo-600 dark:text-indigo-400">
                      <Icon className="h-4 w-4" />
                    </div>
                    <h3 className="text-sm font-semibold text-[var(--pv-text-primary)]">{name}</h3>
                    <p className="text-xs leading-relaxed text-[var(--pv-text-muted)]">{role}</p>
                  </CardContent>
                </Card>
              ))}
            </div>
          </div>
        </section>

        {/* Final CTA */}
        <section className="bg-[var(--pv-bg-canvas)] py-16 sm:py-20">
          <div className="mx-auto max-w-4xl px-4 text-center sm:px-6">
            <Card className="border-[var(--pv-border-default)]">
              <CardContent className="space-y-5 px-6 py-12 sm:px-12">
                <h2 className="text-2xl font-semibold tracking-tight text-[var(--pv-text-primary)] sm:text-3xl">
                  Ready to Make Decisions in Real Time?
                </h2>
                <p className="mx-auto max-w-xl text-sm text-[var(--pv-text-secondary)]">
                  Create your PulseVote workspace and launch your first live poll in under a
                  minute.
                </p>
                <div className="flex flex-col items-center justify-center gap-3 pt-2 sm:flex-row">
                  <Link to={getStartedTo} className="w-full sm:w-auto">
                    <Button variant="primary" size="lg" className="w-full sm:w-auto">
                      <span>{isAuthenticated ? 'Open Dashboard' : 'Get Started'}</span>
                      <ArrowRight className="h-4 w-4" />
                    </Button>
                  </Link>
                  <Link to={isAuthenticated ? '/polls' : '/login'} className="w-full sm:w-auto">
                    <Button variant="secondary" size="lg" className="w-full sm:w-auto">
                      {isAuthenticated ? 'Manage Polls' : 'Sign In'}
                    </Button>
                  </Link>
                </div>
              </CardContent>
            </Card>
          </div>
        </section>
      </main>

      {/* Footer */}
      <footer className="border-t border-[var(--pv-border-subtle)] bg-[var(--pv-bg-surface)] py-8">
        <div className="mx-auto flex max-w-6xl flex-col items-center justify-between gap-4 px-4 text-xs text-[var(--pv-text-muted)] sm:flex-row sm:px-6">
          <div className="flex items-center gap-3">
            <BrandLogo compact />
            <span>PulseVote — Real-Time Employee Feedback & Polling Platform</span>
          </div>

          <nav aria-label="Footer navigation" className="flex flex-wrap items-center gap-5">
            <a href="#features" className="hover:text-[var(--pv-text-primary)]">
              Features
            </a>
            <a href="#how-it-works" className="hover:text-[var(--pv-text-primary)]">
              How It Works
            </a>
            <Link to="/login" className="hover:text-[var(--pv-text-primary)]">
              Login
            </Link>
            <Link to="/register" className="hover:text-[var(--pv-text-primary)]">
              Register
            </Link>
            {githubUrl && (
              <a
                href={githubUrl}
                target="_blank"
                rel="noopener noreferrer"
                className="hover:text-[var(--pv-text-primary)]"
              >
                GitHub
              </a>
            )}
          </nav>
        </div>
      </footer>
    </div>
  )
}
