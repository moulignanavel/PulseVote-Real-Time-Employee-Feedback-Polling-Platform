import { Moon, Sun } from 'lucide-react'
import { Link, Outlet } from 'react-router-dom'
import { BrandLogo } from '../components/navigation/BrandLogo'
import { useApp } from '../hooks/useApp'

export function AuthLayout() {
  const { theme, toggleTheme } = useApp()

  return (
    <div className="relative flex min-h-screen flex-col justify-center bg-[var(--pv-bg-canvas)] px-4 py-12 sm:px-6 lg:px-8">
      <div className="absolute top-4 right-4 sm:top-6 sm:right-6">
        <button
          type="button"
          onClick={toggleTheme}
          aria-label={theme === 'dark' ? 'Switch to light theme' : 'Switch to dark theme'}
          className="flex h-9 w-9 items-center justify-center rounded-lg border border-[var(--pv-border-subtle)] bg-[var(--pv-bg-surface)] text-[var(--pv-text-secondary)] shadow-[var(--pv-shadow-xs)] transition-colors hover:bg-[var(--pv-bg-subtle)] cursor-pointer"
        >
          {theme === 'dark' ? <Sun className="h-4 w-4" /> : <Moon className="h-4 w-4" />}
        </button>
      </div>

      <div className="mx-auto w-full max-w-md">
        <Link to="/" className="mb-8 flex justify-center">
          <BrandLogo />
        </Link>
        <Outlet />
      </div>
    </div>
  )
}
