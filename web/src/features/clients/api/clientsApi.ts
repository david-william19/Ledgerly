import { api } from '@/shared/api/client'
import type { Client, CreateClientPayload } from '../types'

export const clientsApi = {
  /** GET /api/clients — clients in the current firm. */
  list: () => api.get<{ clients: Client[] }>('/clients'),

  /** POST /api/clients — create a client. */
  create: (payload: CreateClientPayload) => api.post<{ client: Client }>('/clients', payload),
}
