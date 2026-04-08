import { createContext, useContext, useState, useEffect, useCallback, type ReactNode } from 'react'
import { setTokens, clearTokens, getAccessToken } from '../api/client'
import type { User } from '../types'

interface AuthContextValue {
  user: User | null
  loading: boolean
  logout: () => void
}

const AuthContext = createContext<AuthContextValue>({
  user: null,
  loading: true,
  logout: () => {},
})

export function useAuth() {
  return useContext(AuthContext)
}

function decodeJwtPayload(token: string): Record<string, unknown> {
  try {
    const payload = token.split('.')[1]
    const decoded = atob(payload.replace(/-/g, '+').replace(/_/g, '/'))
    return JSON.parse(decoded)
  } catch {
    return {}
  }
}

function userFromToken(token: string): User | null {
  const payload = decodeJwtPayload(token)
  const uid = (payload.uid || payload.sub) as string
  if (!uid) return null
  return {
    id: uid,
    email: (payload.email as string) || '',
    name: (payload.name as string) || (payload.email as string) || '',
    avatar_url: (payload.avatar_url as string) || '',
  }
}

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<User | null>(null)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    // Check URL params for OAuth callback tokens
    const params = new URLSearchParams(window.location.search)
    const accessToken = params.get('access_token')
    const refreshTokenParam = params.get('refresh_token')

    if (accessToken && refreshTokenParam) {
      setTokens(accessToken, refreshTokenParam)
      // Clean URL
      window.history.replaceState({}, '', window.location.pathname)
    }

    // Try to get user from stored token
    const token = getAccessToken()
    if (token) {
      const u = userFromToken(token)
      setUser(u)
    }
    setLoading(false)
  }, [])

  const logout = useCallback(() => {
    clearTokens()
    setUser(null)
  }, [])

  return (
    <AuthContext.Provider value={{ user, loading, logout }}>
      {children}
    </AuthContext.Provider>
  )
}
