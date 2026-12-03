import { Check, Copy, Download, ExternalLink, Globe, QrCode } from 'lucide-react'
import QRCode from 'qrcode'
import { useEffect, useState } from 'react'
import { useToast } from '../../hooks/useToast'
import {
  buildPublicPollUrl,
  buildPublicResultsUrl,
  getConfiguredPublicOrigin,
  getLanOrigin,
  normalizeOriginUrl,
  savePublicOrigin,
} from '../../services/pollService'
import { Button } from '../ui/Button'
import { Skeleton } from '../ui/Skeleton'

export function PollQRCodeCard({ shareId, pollTitle, compact = false }) {
  const toast = useToast()
  const [qrDataUrl, setQrDataUrl] = useState('')
  const [copied, setCopied] = useState(false)
  const [qrTarget, setQrTarget] = useState('vote')

  const isLocalHost =
    window.location.hostname === 'localhost' || window.location.hostname === '127.0.0.1'
  const initialPublicOrigin = getConfiguredPublicOrigin()

  const [publicOrigin, setPublicOrigin] = useState(initialPublicOrigin)
  const [customOriginDraft, setCustomOriginDraft] = useState(initialPublicOrigin)
  const [showPublicInput, setShowPublicInput] = useState(false)

  const effectiveOrigin =
    publicOrigin ||
    (!isLocalHost ? window.location.origin : '') ||
    getLanOrigin() ||
    window.location.origin

  const activeUrl =
    qrTarget === 'results'
      ? buildPublicResultsUrl(shareId, effectiveOrigin)
      : buildPublicPollUrl(shareId, effectiveOrigin)

  useEffect(() => {
    let active = true
    if (!activeUrl) return undefined

    QRCode.toDataURL(activeUrl, {
      width: 240,
      margin: 3,
      errorCorrectionLevel: 'M',
      color: {
        dark: '#0f172a',
        light: '#ffffff',
      },
    })
      .then((url) => {
        if (active) setQrDataUrl(url)
      })
      .catch(() => {
        if (active) setQrDataUrl('')
      })

    return () => {
      active = false
    }
  }, [activeUrl])

  const handleCopy = async () => {
    if (!activeUrl) return
    try {
      await navigator.clipboard.writeText(activeUrl)
      setCopied(true)
      toast.success('Public link copied', 'Anyone can open this public link to participate.')
      window.setTimeout(() => setCopied(false), 2000)
    } catch {
      toast.error('Copy failed', 'Please copy the URL manually.')
    }
  }

  const handleSavePublicOrigin = (e) => {
    e.preventDefault()
    const normalized = normalizeOriginUrl(customOriginDraft)
    if (!normalized) {
      toast.error('Invalid URL', 'Enter a valid http:// or https:// public URL.')
      return
    }
    savePublicOrigin(normalized)
    setPublicOrigin(normalized)
    setCustomOriginDraft(normalized)
    setShowPublicInput(false)
    toast.success('Public QR URL updated', `QR codes now point to ${normalized}.`)
  }

  const handleResetPublicOrigin = () => {
    savePublicOrigin('')
    const envOrigin = normalizeOriginUrl(import.meta.env.VITE_PUBLIC_APP_URL || '')
    setPublicOrigin(envOrigin)
    setCustomOriginDraft(envOrigin)
    setShowPublicInput(false)
    toast.info('Public QR URL reset', 'Using default public server URL.')
  }

  const handleDownloadQR = () => {
    if (!qrDataUrl) return
    const link = document.createElement('a')
    link.href = qrDataUrl
    link.download = `pulsevote-${shareId}-${qrTarget}.png`
    link.click()
    toast.success('QR code downloaded', `Saved QR image for "${pollTitle || 'poll'}".`)
  }

  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div className="inline-flex rounded-lg border border-[var(--pv-border-subtle)] bg-[var(--pv-bg-subtle)] p-0.5 text-[11px]">
          <button
            type="button"
            onClick={() => setQrTarget('vote')}
            className={`rounded-md px-2.5 py-1 font-medium transition cursor-pointer ${
              qrTarget === 'vote'
                ? 'bg-[var(--pv-bg-surface)] text-indigo-600 shadow-xs dark:text-indigo-400'
                : 'text-[var(--pv-text-muted)] hover:text-[var(--pv-text-primary)]'
            }`}
          >
            Voting QR
          </button>
          <button
            type="button"
            onClick={() => setQrTarget('results')}
            className={`rounded-md px-2.5 py-1 font-medium transition cursor-pointer ${
              qrTarget === 'results'
                ? 'bg-[var(--pv-bg-surface)] text-indigo-600 shadow-xs dark:text-indigo-400'
                : 'text-[var(--pv-text-muted)] hover:text-[var(--pv-text-primary)]'
            }`}
          >
            Live Results QR
          </button>
        </div>

        <button
          type="button"
          onClick={() => setShowPublicInput((prev) => !prev)}
          className="inline-flex items-center gap-1 text-[11px] font-medium text-indigo-600 hover:text-indigo-700 dark:text-indigo-400 cursor-pointer"
        >
          <Globe className="h-3.5 w-3.5" />
          <span>Public URL</span>
        </button>
      </div>

      {showPublicInput && (
        <form
          onSubmit={handleSavePublicOrigin}
          className="space-y-2 rounded-lg border border-[var(--pv-border-subtle)] bg-[var(--pv-bg-subtle)]/50 p-3 text-xs"
        >
          <label className="block font-medium text-[var(--pv-text-primary)]">
            Public Base URL
          </label>
          <div className="flex flex-wrap gap-2">
            <input
              type="url"
              value={customOriginDraft}
              onChange={(e) => setCustomOriginDraft(e.target.value)}
              placeholder="https://your-public-domain.trycloudflare.com"
              className="min-w-0 flex-1 rounded-md border border-[var(--pv-border-default)] bg-[var(--pv-bg-surface)] px-2.5 py-1.5 text-xs text-[var(--pv-text-primary)] focus:border-indigo-500 focus:outline-none"
            />
            <Button type="submit" variant="primary" size="sm">
              Apply
            </Button>
            {publicOrigin && (
              <Button type="button" variant="ghost" size="sm" onClick={handleResetPublicOrigin}>
                Default
              </Button>
            )}
          </div>
        </form>
      )}

      <div className="flex flex-col items-center justify-center rounded-xl border border-[var(--pv-border-subtle)] bg-white p-4">
        {qrDataUrl ? (
          <img
            src={qrDataUrl}
            alt={`QR code for ${pollTitle || 'poll'}`}
            className={compact ? 'h-40 w-40' : 'h-48 w-48'}
          />
        ) : (
          <div className="flex h-44 w-44 flex-col items-center justify-center gap-2">
            <QrCode className="h-8 w-8 text-slate-300" />
            <Skeleton className="h-3 w-24" />
          </div>
        )}
        <p className="mt-2 text-center text-[11px] font-medium text-slate-500">
          {qrTarget === 'results'
            ? 'Scan with any mobile camera for live results'
            : 'Scan with any mobile camera to vote in real time'}
        </p>
      </div>

      <div className="flex items-center gap-2 rounded-lg border border-[var(--pv-border-subtle)] bg-[var(--pv-bg-subtle)]/60 p-2 focus-within:border-indigo-500 focus-within:ring-2 focus-within:ring-indigo-500/20">
        <input
          type="text"
          readOnly
          value={activeUrl}
          aria-label="Public poll URL"
          className="min-w-0 flex-1 bg-transparent px-1.5 text-xs text-[var(--pv-text-primary)] focus:outline-none"
        />
        <Button variant="secondary" size="sm" onClick={handleCopy}>
          {copied ? <Check className="h-3.5 w-3.5 text-emerald-600" /> : <Copy className="h-3.5 w-3.5" />}
          <span>{copied ? 'Copied' : 'Copy'}</span>
        </Button>
      </div>

      <div className="flex flex-wrap items-center gap-2">
        <Button
          variant="secondary"
          size="sm"
          onClick={handleDownloadQR}
          disabled={!qrDataUrl}
          className="flex-1"
        >
          <Download className="h-3.5 w-3.5" />
          <span>Download QR</span>
        </Button>

        <a
          href={activeUrl}
          target="_blank"
          rel="noopener noreferrer"
          className="flex-1"
        >
          <Button variant="outline" size="sm" className="w-full">
            <ExternalLink className="h-3.5 w-3.5" />
            <span>{qrTarget === 'results' ? 'Open Results' : 'Open Public Link'}</span>
          </Button>
        </a>
      </div>
    </div>
  )
}
