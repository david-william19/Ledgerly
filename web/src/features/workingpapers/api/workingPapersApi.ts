import { ApiError, api } from '@/shared/api/client'
import type {
  CreateWorkingPaperPayload,
  UpdateWorkingPaperPayload,
  WorkingPaper,
  WorkingPaperAttachment,
} from '../types'

const BASE_URL = import.meta.env.VITE_API_BASE_URL ?? '/api'

export const workingPapersApi = {
  list: (engagementId?: string) =>
    api.get<{ working_papers: WorkingPaper[] }>(
      `/working-papers${engagementId ? `?engagement_id=${engagementId}` : ''}`,
    ),
  get: (id: string) => api.get<{ working_paper: WorkingPaper }>(`/working-papers/${id}`),
  create: (payload: CreateWorkingPaperPayload) =>
    api.post<{ working_paper: WorkingPaper }>('/working-papers', payload),
  update: (id: string, payload: UpdateWorkingPaperPayload) =>
    api.patch<{ working_paper: WorkingPaper }>(`/working-papers/${id}`, payload),
  updateStatus: (id: string, status: string) =>
    api.patch<{ working_paper: WorkingPaper }>(`/working-papers/${id}/status`, { status }),

  upload: async (id: string, file: File): Promise<{ attachment: WorkingPaperAttachment }> => {
    const form = new FormData()
    form.append('file', file)
    const res = await fetch(`${BASE_URL}/working-papers/${id}/attachments`, {
      method: 'POST',
      credentials: 'include',
      body: form,
    })
    const isJson = res.headers.get('content-type')?.includes('application/json')
    const body = isJson ? await res.json() : null
    if (!res.ok) {
      throw new ApiError(res.status, body?.message ?? 'Upload failed')
    }
    return body as { attachment: WorkingPaperAttachment }
  },

  downloadUrl: (id: string, attachmentId: string) =>
    `${BASE_URL}/working-papers/${id}/attachments/${attachmentId}/download`,
}
