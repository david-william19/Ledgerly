import { Navigate } from 'react-router-dom'

import { useAuth } from '@/features/auth'

/** Index route: superadmins land in the platform panel, everyone else the dashboard. */
export function HomeRedirect() {
  const { isSuperAdmin } = useAuth()
  return <Navigate to={isSuperAdmin ? '/admin/firms' : '/dashboard'} replace />
}
