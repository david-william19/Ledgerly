import { Navigate, Outlet } from 'react-router-dom'

import { useAuth } from '@/features/auth'

/** Frontend guard for the platform-admin area. The backend enforces it too. */
export function RequireSuperAdmin() {
  const { isSuperAdmin } = useAuth()
  if (!isSuperAdmin) {
    return <Navigate to="/dashboard" replace />
  }
  return <Outlet />
}
