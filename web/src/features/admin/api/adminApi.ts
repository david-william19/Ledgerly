import { api } from '@/shared/api/client'
import type { CreateFirmPayload, CreateFirmUserPayload, Firm, FirmUser } from '../types'

export const adminApi = {
  /** GET /api/admin/firms — every firm + employee count. */
  listFirms: () => api.get<{ firms: Firm[] }>('/admin/firms'),

  /** POST /api/admin/firms — create a new (empty) firm. */
  createFirm: (payload: CreateFirmPayload) => api.post<{ firm: Firm }>('/admin/firms', payload),

  /** GET /api/admin/firms/:id/users — a firm's employees. */
  listFirmUsers: (firmId: string) => api.get<{ users: FirmUser[] }>(`/admin/firms/${firmId}/users`),

  /** POST /api/admin/firms/:id/users — add an employee to a firm. */
  createFirmUser: (firmId: string, payload: CreateFirmUserPayload) =>
    api.post<{ user: FirmUser }>(`/admin/firms/${firmId}/users`, payload),
}
