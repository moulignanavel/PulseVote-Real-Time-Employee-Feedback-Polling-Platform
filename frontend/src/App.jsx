import { BrowserRouter, Route, Routes } from 'react-router-dom'
import { ProtectedRoute, PublicOnlyRoute } from './components/auth/RouteGuards'
import { ToastProvider } from './components/ui/Toast'
import { AppProvider } from './context/AppContext'
import { AuthProvider } from './context/AuthContext'
import { AppLayout } from './layouts/AppLayout'
import { AuthLayout } from './layouts/AuthLayout'
import { AnalyticsPage } from './pages/AnalyticsPage'
import { CreatePollPage } from './pages/CreatePollPage'
import { DashboardPage } from './pages/DashboardPage'
import { LandingPage } from './pages/LandingPage'
import { LoginPage } from './pages/LoginPage'
import { NotFoundPage } from './pages/NotFoundPage'
import { PollDetailsPage } from './pages/PollDetailsPage'
import { PollsPage } from './pages/PollsPage'
import { PublicPollPage } from './pages/PublicPollPage'
import { PublicResultsPage } from './pages/PublicResultsPage'
import { RegisterPage } from './pages/RegisterPage'
import { SettingsPage } from './pages/SettingsPage'
import { TeamPage } from './pages/TeamPage'

export default function App() {
  return (
    <AppProvider>
      <ToastProvider>
        <AuthProvider>
          <BrowserRouter>
            <Routes>
              <Route path="/" element={<LandingPage />} />

              {/* Publicly shareable voting & live results pages (accessible without signing in) */}
              <Route path="/p/:shareId" element={<PublicPollPage />} />
              <Route path="/poll/:shareId" element={<PublicPollPage />} />
              <Route path="/poll/:shareId/results" element={<PublicResultsPage />} />

              <Route element={<ProtectedRoute />}>
                <Route element={<AppLayout />}>
                  <Route path="/dashboard" element={<DashboardPage />} />
                  <Route path="/polls" element={<PollsPage key="all" />} />
                  <Route path="/polls/active" element={<PollsPage key="active" presetStatus="active" />} />
                  <Route path="/polls/closed" element={<PollsPage key="closed" presetStatus="closed" />} />
                  <Route path="/polls/create" element={<CreatePollPage />} />
                  <Route path="/polls/:id" element={<PollDetailsPage />} />
                  <Route path="/polls/:id/results" element={<PollDetailsPage />} />
                  <Route path="/polls/:id/edit" element={<CreatePollPage />} />
                  <Route path="/analytics" element={<AnalyticsPage />} />
                  <Route path="/team" element={<TeamPage />} />
                  <Route path="/settings" element={<SettingsPage />} />
                </Route>
              </Route>

              <Route element={<PublicOnlyRoute />}>
                <Route element={<AuthLayout />}>
                  <Route path="/login" element={<LoginPage />} />
                  <Route path="/register" element={<RegisterPage />} />
                </Route>
              </Route>

              <Route path="*" element={<NotFoundPage />} />
            </Routes>
          </BrowserRouter>
        </AuthProvider>
      </ToastProvider>
    </AppProvider>
  )
}
