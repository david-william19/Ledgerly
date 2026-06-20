import { useEffect, useState } from 'react'

import { ApiError } from '@/shared/api/client'
import { cn } from '@/shared/lib/cn'
import { Alert, Button } from '@/shared/ui'
import { usersApi } from '../api/usersApi'
import type { User } from '../types'
import { CreateUserModal } from '../components/CreateUserModal'

const roleStyles: Record<string, string> = {
  AdminFirm: 'bg-slate-100 text-slate-700',
  Partner: 'bg-purple-100 text-purple-700',
  Manager: 'bg-blue-100 text-blue-700',
  Senior: 'bg-teal-100 text-teal-700',
  Junior: 'bg-amber-100 text-amber-700',
}

function RoleBadge({ role }: { role: string }) {
  if (!role) return <span className="text-slate-400">—</span>
  return (
    <span
      className={cn(
        'rounded-full px-2.5 py-0.5 text-xs font-medium',
        roleStyles[role] ?? 'bg-slate-100 text-slate-700',
      )}
    >
      {role}
    </span>
  )
}

function StatusBadge({ status }: { status: string }) {
  const style =
    status === 'active'
      ? 'bg-green-100 text-green-700'
      : status === 'invited'
        ? 'bg-amber-100 text-amber-700'
        : 'bg-slate-100 text-slate-600'
  return (
    <span className={cn('rounded-full px-2.5 py-0.5 text-xs font-medium capitalize', style)}>
      {status}
    </span>
  )
}

export function UsersPage() {
  const [users, setUsers] = useState<User[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [modalOpen, setModalOpen] = useState(false)

  useEffect(() => {
    let active = true
    setLoading(true)
    usersApi
      .list()
      .then(({ users }) => {
        if (active) setUsers(users)
      })
      .catch((err: unknown) => {
        if (active) {
          setError(err instanceof ApiError ? err.message : 'Failed to load users.')
        }
      })
      .finally(() => {
        if (active) setLoading(false)
      })
    return () => {
      active = false
    }
  }, [])

  return (
    <div className="mx-auto max-w-5xl">
      <div className="mb-6 flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold tracking-tight text-slate-900">Users</h1>
          <p className="mt-1 text-sm text-slate-500">
            Manage who has access to your firm&apos;s workspace.
          </p>
        </div>
        <Button onClick={() => setModalOpen(true)}>New user</Button>
      </div>

      {error && <Alert className="mb-4">{error}</Alert>}

      <div className="overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-sm">
        <table className="w-full text-left text-sm">
          <thead className="border-b border-slate-200 bg-slate-50 text-xs uppercase tracking-wide text-slate-500">
            <tr>
              <th className="px-5 py-3 font-medium">Name</th>
              <th className="px-5 py-3 font-medium">Email</th>
              <th className="px-5 py-3 font-medium">Role</th>
              <th className="px-5 py-3 font-medium">Status</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-slate-100">
            {loading ? (
              <tr>
                <td colSpan={4} className="px-5 py-10 text-center text-slate-400">
                  Loading…
                </td>
              </tr>
            ) : users.length === 0 ? (
              <tr>
                <td colSpan={4} className="px-5 py-10 text-center text-slate-400">
                  No users yet.
                </td>
              </tr>
            ) : (
              users.map((u) => (
                <tr key={u.id} className="hover:bg-slate-50">
                  <td className="px-5 py-3 font-medium text-slate-900">{u.name}</td>
                  <td className="px-5 py-3 text-slate-600">{u.email}</td>
                  <td className="px-5 py-3">
                    <RoleBadge role={u.role} />
                  </td>
                  <td className="px-5 py-3">
                    <StatusBadge status={u.status} />
                  </td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>

      {modalOpen && (
        <CreateUserModal
          onClose={() => setModalOpen(false)}
          onCreated={(user) => {
            setUsers((prev) => [user, ...prev])
            setModalOpen(false)
          }}
        />
      )}
    </div>
  )
}
