import {
  createContext,
  useCallback,
  useContext,
  useMemo,
  useState,
  type ReactNode,
} from 'react'

import { authApi } from '../api/authApi'
import type { AuthUser, LoginCredentials, RegisterPayload } from '../types'

const STORAGE_KEY = 'ledgerly.auth.user'

interface AuthContextValue {
  user: AuthUser | null
  isSuperAdmin: boolean
  login: (credentials: LoginCredentials) => Promise<void>
  register: (payload: RegisterPayload) => Promise<void>
  logout: () => void
}

const AuthContext = createContext<AuthContextValue | null>(null)

// The API may return roles as null; always store a real array.
function normalizeUser(user: AuthUser): AuthUser {
  return { ...user, roles: user.roles ?? [] }
}

function readStoredUser(): AuthUser | null {
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    return raw ? normalizeUser(JSON.parse(raw) as AuthUser) : null
  } catch {
    return null
  }
}

export function AuthProvider({ children }: { children: ReactNode }) {
  // The httpOnly session cookie is the real credential; this is just the UI's
  // view of "who is signed in", persisted so a refresh doesn't bounce to login.
  const [user, setUser] = useState<AuthUser | null>(readStoredUser)

  const persist = useCallback((next: AuthUser | null) => {
    const normalized = next ? normalizeUser(next) : null
    setUser(normalized)
    if (normalized) {
      localStorage.setItem(STORAGE_KEY, JSON.stringify(normalized))
    } else {
      localStorage.removeItem(STORAGE_KEY)
    }
  }, [])

  const login = useCallback(
    async (credentials: LoginCredentials) => {
      const { user: authedUser } = await authApi.login(credentials)
      persist(authedUser)
    },
    [persist],
  )

  const register = useCallback(
    async (payload: RegisterPayload) => {
      const { user: authedUser } = await authApi.register(payload)
      persist(authedUser)
    },
    [persist],
  )

  const logout = useCallback(() => {
    persist(null)
  }, [persist])

  const value = useMemo<AuthContextValue>(
    () => ({
      user,
      isSuperAdmin: user?.roles?.includes('SuperAdmin') ?? false,
      login,
      register,
      logout,
    }),
    [user, login, register, logout],
  )

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}

// eslint-disable-next-line react-refresh/only-export-components
export function useAuth(): AuthContextValue {
  const ctx = useContext(AuthContext)
  if (!ctx) {
    throw new Error('useAuth must be used within an AuthProvider')
  }
  return ctx
}
