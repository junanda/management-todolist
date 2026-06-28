import { createContext, useContext, useEffect, useState, type ReactNode } from 'react'
import { setAccessToken, setOnAuthFailure, refreshAccessToken } from '@/lib/axios'
import type { User } from '@/types'
import { authApi } from './api'

interface AuthContextValue {
  user: User | null
  loading: boolean
  isAuthenticated: boolean
  login: (email: string, password: string) => Promise<void>
  register: (email: string, name: string, password: string) => Promise<void>
  logout: () => Promise<void>
}

const AuthContext = createContext<AuthContextValue | undefined>(undefined)

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<User | null>(null)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    // Clear session if a refresh ultimately fails mid-session.
    setOnAuthFailure(() => setUser(null))

    // Try to restore the session on load using the refresh cookie.
    void (async () => {
      const token = await refreshAccessToken()
      if (token) {
        try {
          setUser(await authApi.me())
        } catch {
          setUser(null)
        }
      }
      setLoading(false)
    })()

    return () => setOnAuthFailure(null)
  }, [])

  const login = async (email: string, password: string) => {
    const res = await authApi.login(email, password)
    setAccessToken(res.access_token)
    setUser(res.user)
  }

  const register = async (email: string, name: string, password: string) => {
    const res = await authApi.register(email, name, password)
    setAccessToken(res.access_token)
    setUser(res.user)
  }

  const logout = async () => {
    try {
      await authApi.logout()
    } finally {
      setAccessToken(null)
      setUser(null)
    }
  }

  return (
    <AuthContext.Provider
      value={{ user, loading, isAuthenticated: user !== null, login, register, logout }}
    >
      {children}
    </AuthContext.Provider>
  )
}

// eslint-disable-next-line react-refresh/only-export-components
export function useAuth() {
  const ctx = useContext(AuthContext)
  if (!ctx) throw new Error('useAuth must be used within AuthProvider')
  return ctx
}
