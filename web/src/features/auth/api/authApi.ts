import { api } from '@/shared/api/client'
import type { AuthUser, LoginCredentials, RegisterPayload } from '../types'

interface UserEnvelope {
  user: AuthUser
}

export const authApi = {
  /** POST /api/auth/login → sets the session cookie, returns the user. */
  login: (credentials: LoginCredentials) =>
    api.post<UserEnvelope>('/auth/login', credentials),

  /** POST /api/auth/register → creates firm + user, returns the user. */
  register: (payload: RegisterPayload) =>
    api.post<UserEnvelope>('/auth/register', payload),
}
