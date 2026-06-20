export interface Firm {
  id: string
  name: string
  status: string
  user_count: number
  created_at: string
}

export interface FirmUser {
  id: string
  name: string
  email: string
  role: string
  status: string
  last_login_at: string | null
  created_at: string
}

export interface CreateFirmPayload {
  name: string
}

export interface CreateFirmUserPayload {
  name: string
  email: string
  password: string
  role: string
}

export const ROLES = ['AdminFirm', 'Partner', 'Manager', 'Senior', 'Junior'] as const
