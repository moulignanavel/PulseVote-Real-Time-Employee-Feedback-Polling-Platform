import { apiClient } from './apiClient'

export async function createPoll(payload) {
  const response = await apiClient.post('/polls', payload)
  return response.data?.data?.poll
}

export async function listPolls({ status = 'all', q = '', sort = 'newest', page = 1, limit = 10 } = {}) {
  const params = { status, sort, page, limit }
  if (q.trim()) params.q = q.trim()
  const response = await apiClient.get('/polls', { params })
  return response.data?.data
}

export async function getPollStats() {
  const response = await apiClient.get('/polls/stats')
  return response.data?.data?.stats
}

export async function getPollById(id) {
  const response = await apiClient.get(`/polls/${id}`)
  return response.data?.data?.poll
}

export async function updatePoll(id, payload) {
  const response = await apiClient.put(`/polls/${id}`, payload)
  return response.data?.data?.poll
}

export async function deletePoll(id) {
  const response = await apiClient.delete(`/polls/${id}`)
  return response.data
}

export async function closePoll(id) {
  const response = await apiClient.post(`/polls/${id}/close`)
  return response.data?.data?.poll
}

export async function activatePoll(id) {
  const response = await apiClient.post(`/polls/${id}/activate`)
  return response.data?.data?.poll
}

export async function getPublicPoll(shareId) {
  const response = await apiClient.get(`/public/polls/${encodeURIComponent(shareId)}`)
  return response.data?.data
}

export async function getPublicPollResults(shareId) {
  const response = await apiClient.get(`/public/polls/${encodeURIComponent(shareId)}/results`)
  return response.data?.data
}

export async function castPublicVote(shareId, optionIds) {
  const response = await apiClient.post(
    `/public/polls/${encodeURIComponent(shareId)}/vote`,
    { optionIds }
  )
  return response.data?.data
}

const PUBLIC_ORIGIN_STORAGE_KEY = 'pulsevote_public_origin'

export function normalizeOriginUrl(raw) {
  const trimmed = String(raw || '').trim()
  if (!trimmed) return ''
  try {
    const parsed = new URL(trimmed)
    if (parsed.protocol !== 'http:' && parsed.protocol !== 'https:') return ''
    return parsed.origin
  } catch {
    return ''
  }
}

export function getSavedPublicOrigin() {
  try {
    return normalizeOriginUrl(window.localStorage.getItem(PUBLIC_ORIGIN_STORAGE_KEY) || '')
  } catch {
    return ''
  }
}

export function savePublicOrigin(raw) {
  const normalized = normalizeOriginUrl(raw)
  try {
    if (normalized) {
      window.localStorage.setItem(PUBLIC_ORIGIN_STORAGE_KEY, normalized)
    } else {
      window.localStorage.removeItem(PUBLIC_ORIGIN_STORAGE_KEY)
    }
  } catch {
    // ignore storage errors
  }
  return normalized
}

export function getLanOrigin() {
  return normalizeOriginUrl(import.meta.env.VITE_LAN_ORIGIN || '')
}

export function getConfiguredPublicOrigin() {
  return getSavedPublicOrigin() || normalizeOriginUrl(import.meta.env.VITE_PUBLIC_APP_URL || '')
}

export function buildPublicPollUrl(shareId, baseOrigin) {
  if (!shareId) return ''
  const origin =
    normalizeOriginUrl(baseOrigin) ||
    getConfiguredPublicOrigin() ||
    (window.location.hostname !== 'localhost' && window.location.hostname !== '127.0.0.1'
      ? window.location.origin
      : getLanOrigin() || window.location.origin)
  return `${origin}/p/${shareId}`
}

export function buildScannablePollUrl(shareId, target = 'vote') {
  if (!shareId) return ''
  const host = window.location.hostname
  const configuredPublic = getConfiguredPublicOrigin()
  const lanOrigin = getLanOrigin()
  const origin =
    configuredPublic ||
    (host !== 'localhost' && host !== '127.0.0.1' ? window.location.origin : '') ||
    lanOrigin ||
    window.location.origin
  const path = target === 'results' ? `/poll/${shareId}/results` : `/p/${shareId}`
  return `${origin}${path}`
}

export function buildPublicResultsUrl(shareId, baseOrigin) {
  if (!shareId) return ''
  const origin =
    normalizeOriginUrl(baseOrigin) ||
    getConfiguredPublicOrigin() ||
    (window.location.hostname !== 'localhost' && window.location.hostname !== '127.0.0.1'
      ? window.location.origin
      : getLanOrigin() || window.location.origin)
  return `${origin}/poll/${shareId}/results`
}

export function buildPollWebSocketUrl(shareId) {
  if (!shareId) return ''
  const envWsBase = import.meta.env.VITE_WS_BASE_URL
  if (envWsBase) {
    return `${envWsBase.replace(/\/$/, '')}/polls/${encodeURIComponent(shareId)}`
  }
  const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
  return `${protocol}//${window.location.host}/ws/polls/${encodeURIComponent(shareId)}`
}

export const POLL_TYPE_LABELS = {
  single_choice: 'Single Choice',
  multiple_choice: 'Multiple Choice',
  feedback: 'Employee Feedback',
}

export const POLL_STATUS_META = {
  active: { label: 'Active', variant: 'emerald', dot: true },
  draft: { label: 'Draft', variant: 'amber', dot: true },
  closed: { label: 'Closed', variant: 'neutral', dot: false },
}
