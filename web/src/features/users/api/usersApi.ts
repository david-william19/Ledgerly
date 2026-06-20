import { api } from '@/shared/api/client'
import type { CreateUserPayload, User } from '../types'

export const usersApi = {
  /** GET /api/users — users in the current firm. */
  list: () => api.get<{ users: User[] }>('/users'),

  /** POST /api/users — create a user with a role. */
  create: (payload: CreateUserPayload) => api.post<{ user: User }>('/users', payload),
}
