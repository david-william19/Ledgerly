export interface User {
  id: string
  name: string
  email: string
  role: string
  status: string
  last_login_at: string | null
  created_at: string
}

export interface CreateUserPayload {
  name: string
  email: string
  password: string
  role: string
}

/** MVP roles (MVP §6) — must match the backend's allowed roles. */
export const ROLES = ['AdminFirm', 'Partner', 'Manager', 'Senior', 'Junior'] as const
