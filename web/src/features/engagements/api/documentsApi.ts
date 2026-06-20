import { ApiError, api } from '@/shared/api/client'
import type { DocumentFile } from '../types'

const BASE_URL = import.meta.env.VITE_API_BASE_URL ?? '/api'

export const documentsApi = {
  listFiles: (requestId: string) =>
    api.get<{ files: DocumentFile[] }>(`/documents/${requestId}/files`),

  updateStatus: (requestId: string, status: string) =>
    api.patch<{ status: string }>(`/documents/${requestId}/status`, { status }),

  /** Multipart upload — uses raw fetch since the body is FormData, not JSON. */
  upload: async (requestId: string, file: File): Promise<{ file: DocumentFile }> => {
    const form = new FormData()
    form.append('file', file)
    const res = await fetch(`${BASE_URL}/documents/${requestId}/files`, {
      method: 'POST',
      credentials: 'include',
      body: form,
    })
    const isJson = res.headers.get('content-type')?.includes('application/json')
    const body = isJson ? await res.json() : null
    if (!res.ok) {
      throw new ApiError(res.status, body?.message ?? 'Upload failed')
    }
    return body as { file: DocumentFile }
  },

  downloadUrl: (fileId: string) => `${BASE_URL}/files/${fileId}/download`,
}
