import { api } from '@/shared/api/client'
import type {
  AuditTask,
  ClientOption,
  CreateEngagementPayload,
  DocumentRequest,
  Engagement,
  TeamMember,
  UserOption,
} from '../types'

export const engagementsApi = {
  list: () => api.get<{ engagements: Engagement[] }>('/engagements'),
  get: (id: string) => api.get<{ engagement: Engagement }>(`/engagements/${id}`),
  create: (payload: CreateEngagementPayload) =>
    api.post<{ engagement: Engagement }>('/engagements', payload),
  assignTeam: (id: string, payload: { user_id: string; role_in_engagement: string }) =>
    api.post<{ member: TeamMember }>(`/engagements/${id}/team`, payload),
  updateStatus: (id: string, status: string) =>
    api.patch<{ engagement: Engagement }>(`/engagements/${id}/status`, { status }),
  listDocuments: (id: string) =>
    api.get<{ documents: DocumentRequest[] }>(`/engagements/${id}/documents`),
  listTasks: (id: string) => api.get<{ tasks: AuditTask[] }>(`/engagements/${id}/tasks`),
  createTask: (
    engagementId: string,
    payload: { title: string; description?: string; assigned_to?: string; due_date?: string; priority?: string },
  ) => api.post<{ task: AuditTask }>(`/engagements/${engagementId}/tasks`, payload),
  updateTask: (
    engagementId: string,
    taskId: string,
    payload: { assigned_to?: string; due_date?: string; priority: string; status: string },
  ) => api.patch<{ task: AuditTask }>(`/engagements/${engagementId}/tasks/${taskId}`, payload),

  // Dropdown data, reusing existing firm-scoped endpoints.
  listClients: () => api.get<{ clients: ClientOption[] }>('/clients'),
  listUsers: () => api.get<{ users: UserOption[] }>('/users'),
}
