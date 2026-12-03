import { useCallback, useEffect, useRef, useState } from 'react'
import { registerUnauthorizedHandler } from '../services/apiClient'
import {
  getCurrentUser,
  loginUser,
  logoutUser,
  registerUser,
} from '../services/authService'
import { AuthContext } from './authContextInstance'

export function AuthProvider({ children }) {
  const [user, setUser] = useState(null)
  const [isLoading, setIsLoading] = useState(true)
  const [sessionExpiredMessage, setSessionExpiredMessage] = useState('')
  const hadActiveSessionRef = useRef(false)

  useEffect(() => {
    hadActiveSessionRef.current = Boolean(user)
  }, [user])

  useEffect(() => {
    registerUnauthorizedHandler((serverMessage) => {
      if (hadActiveSessionRef.current) {
        setUser(null)
        setSessionExpiredMessage(
          serverMessage || 'Your session has expired. Please sign in again.'
        )
      }
    })

    return () => registerUnauthorizedHandler(null)
  }, [])

  useEffect(() => {
    let active = true

    getCurrentUser()
      .then((currentUser) => {
        if (!active) return
        setUser(currentUser || null)
      })
      .catch(() => {
        if (!active) return
        setUser(null)
      })
      .finally(() => {
        if (active) setIsLoading(false)
      })

    return () => {
      active = false
    }
  }, [])

  const login = useCallback(async (credentials) => {
    const loggedInUser = await loginUser(credentials)
    setUser(loggedInUser)
    setSessionExpiredMessage('')
    return loggedInUser
  }, [])

  const register = useCallback(async (payload) => {
    const createdUser = await registerUser(payload)
    setUser(createdUser)
    setSessionExpiredMessage('')
    return createdUser
  }, [])

  const logout = useCallback(async () => {
    try {
      await logoutUser()
    } finally {
      setUser(null)
      setSessionExpiredMessage('')
    }
  }, [])

  const refreshUser = useCallback(async () => {
    const currentUser = await getCurrentUser()
    setUser(currentUser || null)
    return currentUser
  }, [])

  const clearSessionExpiredMessage = useCallback(() => {
    setSessionExpiredMessage('')
  }, [])

  return (
    <AuthContext.Provider
      value={{
        user,
        isAuthenticated: Boolean(user),
        isLoading,
        sessionExpiredMessage,
        clearSessionExpiredMessage,
        login,
        register,
        logout,
        refreshUser,
      }}
    >
      {children}
    </AuthContext.Provider>
  )
}
