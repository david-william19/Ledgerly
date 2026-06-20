import { createBrowserRouter, Navigate } from 'react-router-dom'

import { FirmDetailPage, FirmsPage } from '@/features/admin'
import { LoginPage, RegisterPage } from '@/features/auth'
import { ClientsPage } from '@/features/clients'
import { DashboardPage } from '@/features/dashboard'
import { EngagementDetailPage, EngagementsPage } from '@/features/engagements'
import { WorkingPaperDetailPage, WorkingPapersPage } from '@/features/workingpapers'
import { UsersPage } from '@/features/users'
import { WorkflowPage } from '@/features/workflow'
import { HomeRedirect } from './HomeRedirect'
import { AppLayout } from './layout/AppLayout'
import { ComingSoon } from './pages/ComingSoon'
import { ProtectedRoute } from './ProtectedRoute'
import { RequireSuperAdmin } from './RequireSuperAdmin'

export const router = createBrowserRouter([
  {
    path: '/login',
    element: <LoginPage />,
  },
  {
    path: '/register',
    element: <RegisterPage />,
  },
  {
    // Authenticated area: gate, then wrap in the sidebar shell.
    element: <ProtectedRoute />,
    children: [
      {
        element: <AppLayout />,
        children: [
          // Index routes by role: superadmin → platform panel, else dashboard.
          { path: '/', element: <HomeRedirect /> },

          // Firm-user area.
          { path: '/dashboard', element: <DashboardPage /> },
          { path: '/workflow', element: <WorkflowPage /> },
          { path: '/clients', element: <ClientsPage /> },
          { path: '/engagements', element: <EngagementsPage /> },
          { path: '/engagements/:id', element: <EngagementDetailPage /> },
          { path: '/tasks', element: <ComingSoon title="My Tasks" /> },
          { path: '/pbc-documents', element: <ComingSoon title="PBC Documents" /> },
          { path: '/working-papers', element: <WorkingPapersPage /> },
          { path: '/working-papers/:id', element: <WorkingPaperDetailPage /> },
          { path: '/review-notes', element: <ComingSoon title="Review Notes" /> },
          { path: '/templates', element: <ComingSoon title="Templates" /> },
          { path: '/users', element: <UsersPage /> },
          { path: '/settings', element: <ComingSoon title="Settings" /> },

          // Platform-admin area (SuperAdmin only).
          {
            element: <RequireSuperAdmin />,
            children: [
              { path: '/admin/firms', element: <FirmsPage /> },
              { path: '/admin/firms/:firmId', element: <FirmDetailPage /> },
            ],
          },
        ],
      },
    ],
  },
  {
    path: '*',
    element: <Navigate to="/" replace />,
  },
])
