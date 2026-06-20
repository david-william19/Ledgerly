import { Navigate, Outlet, useLocation } from 'react-router-dom'

import { useAuth } from '@/features/auth'

/**
 * Guards nested routes: unauthenticated users are bounced to /login, with the
 * attempted path preserved in location state so we can return there after login.
 */
export function ProtectedRoute() {
  const { user } = useAuth()
  const location = useLocation()

  if (!user) {
    return <Navigate to="/login" replace state={{ from: location.pathname }} />
  }

  return <Outlet />
}
