/**
 * Thin fetch wrapper around the Go API.
 *
 * - Base URL is `/api` so it's same-origin in dev (Vite proxy → :8080) and in
 *   prod (Go serves the SPA + API from one binary). Override with VITE_API_BASE_URL.
 * - `credentials: 'include'` so the session cookie set by the Go login handler
 *   is sent on every request.
 */
const BASE_URL = import.meta.env.VITE_API_BASE_URL ?? '/api'

export class ApiError extends Error {
  readonly status: number
  readonly details?: unknown

  constructor(status: number, message: string, details?: unknown) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.details = details
  }
}

interface ApiErrorBody {
  message?: string
  errors?: unknown
}

async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  let response: Response
  try {
    response = await fetch(`${BASE_URL}${path}`, {
      ...init,
      credentials: 'include',
      headers: {
        'Content-Type': 'application/json',
        ...init.headers,
      },
    })
  } catch {
    throw new ApiError(0, 'Network error — is the API running?')
  }

  const isJson = response.headers.get('content-type')?.includes('application/json')
  const body = (isJson ? await response.json() : null) as (T & ApiErrorBody) | null

  if (!response.ok) {
    const errBody = body as ApiErrorBody | null
    throw new ApiError(
      response.status,
      errBody?.message ?? response.statusText ?? 'Request failed',
      errBody?.errors,
    )
  }

  return body as T
}

export const api = {
  get: <T>(path: string) => request<T>(path, { method: 'GET' }),
  post: <T>(path: string, data?: unknown) =>
    request<T>(path, {
      method: 'POST',
      body: data === undefined ? undefined : JSON.stringify(data),
    }),
  patch: <T>(path: string, data?: unknown) =>
    request<T>(path, {
      method: 'PATCH',
      body: data === undefined ? undefined : JSON.stringify(data),
    }),
}
