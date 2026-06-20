/** Mirrors the Go `UserResponse` DTO returned by the auth endpoints. */
export interface AuthUser {
  id: string
  firm_id: string
  email: string
  name: string
  roles: string[]
}

export interface LoginCredentials {
  email: string
  password: string
}

/**
 * Registration creates a firm + its first user (the DB requires users.firm_id),
 * so the form collects an organization name alongside the user fields.
 */
export interface RegisterPayload {
  firm_name: string
  name: string
  email: string
  password: string
}
