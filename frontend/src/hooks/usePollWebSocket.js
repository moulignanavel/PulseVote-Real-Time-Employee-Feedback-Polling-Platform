import { useEffect, useRef, useState } from 'react'
import { buildPollWebSocketUrl } from '../services/pollService'

/**
 * Maintains a resilient WebSocket subscription to a poll's live results room
 * with ping heartbeat, exponential backoff reconnection, and authoritative
 * HTTP re-sync on reconnect before resuming live frames.
 */
export function usePollWebSocket(shareId, enabled, onSnapshot, onReconnectSync) {
  const [connectionStatus, setConnectionStatus] = useState(
    enabled && shareId ? 'connecting' : 'disconnected'
  )
  const onSnapshotRef = useRef(onSnapshot)
  const onReconnectRef = useRef(onReconnectSync)

  useEffect(() => {
    onSnapshotRef.current = onSnapshot
  }, [onSnapshot])

  useEffect(() => {
    onReconnectRef.current = onReconnectSync
  }, [onReconnectSync])

  useEffect(() => {
    if (!enabled || !shareId) {
      return undefined
    }

    let disposed = false
    let socket = null
    let didOpen = false
    let reconnectTimer = null
    let pingTimer = null
    let attempt = 0

    const clearTimers = () => {
      if (reconnectTimer) {
        window.clearTimeout(reconnectTimer)
        reconnectTimer = null
      }
      if (pingTimer) {
        window.clearInterval(pingTimer)
        pingTimer = null
      }
    }

    const connect = async () => {
      if (disposed) return
      const wsUrl = buildPollWebSocketUrl(shareId)
      if (!wsUrl) return

      setConnectionStatus(attempt === 0 ? 'connecting' : 'reconnecting')

      if (attempt > 0 && onReconnectRef.current) {
        try {
          await onReconnectRef.current()
        } catch {
          // WebSocket initial results_snapshot will still synchronize once connected.
        }
        if (disposed) return
      }

      didOpen = false
      const ws = new WebSocket(wsUrl)
      socket = ws

      ws.onopen = () => {
        didOpen = true
        if (disposed) {
          ws.close(1000, 'component unmounted')
          return
        }
        attempt = 0
        setConnectionStatus('connected')

        pingTimer = window.setInterval(() => {
          if (ws.readyState === WebSocket.OPEN) {
            ws.send(JSON.stringify({ type: 'ping' }))
          }
        }, 25000)
      }

      ws.onmessage = (event) => {
        try {
          const message = JSON.parse(event.data)
          if (
            (message.type === 'results_snapshot' || message.type === 'poll_update') &&
            message.data
          ) {
            onSnapshotRef.current?.(message.data)
          }
        } catch {
          // Ignore malformed non-JSON frames.
        }
      }

      ws.onerror = () => {
        // Close triggers reconnect cleanly via onclose.
      }

      ws.onclose = (event) => {
        clearTimers()
        if (disposed || event.code === 1000) {
          if (!disposed) {
            setConnectionStatus('disconnected')
          }
          return
        }
        setConnectionStatus('reconnecting')
        const delayMs = Math.min(1000 * Math.pow(2, attempt), 15000)
        attempt += 1
        reconnectTimer = window.setTimeout(() => {
          void connect()
        }, delayMs)
      }
    }

    void connect()

    return () => {
      disposed = true
      clearTimers()
      if (socket && didOpen && socket.readyState === WebSocket.OPEN) {
        socket.close(1000, 'component unmounted')
      }
    }
  }, [shareId, enabled])

  return {
    connectionStatus: enabled && shareId ? connectionStatus : 'disconnected',
  }
}
