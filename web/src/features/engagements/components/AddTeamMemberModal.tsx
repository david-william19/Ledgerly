import { useEffect, useState, type FormEvent } from 'react'

import { ApiError } from '@/shared/api/client'
import { Alert, Button } from '@/shared/ui'
import { engagementsApi } from '../api/engagementsApi'
import { TEAM_ROLES, type TeamMember, type UserOption } from '../types'

interface AddTeamMemberModalProps {
  engagementId: string
  onClose: () => void
  onAdded: (member: TeamMember) => void
}

const selectClass =
  'h-11 rounded-lg border border-slate-300 bg-white px-3 text-sm text-slate-900 focus:border-brand-500 focus:outline-none focus:ring-2 focus:ring-brand-200'

export function AddTeamMemberModal({ engagementId, onClose, onAdded }: AddTeamMemberModalProps) {
  const [users, setUsers] = useState<UserOption[]>([])
  const [userId, setUserId] = useState('')
  const [role, setRole] = useState<string>('senior')
  const [error, setError] = useState<string | null>(null)
  const [submitting, setSubmitting] = useState(false)

  useEffect(() => {
    engagementsApi
      .listUsers()
      .then((u) => setUsers(u.users))
      .catch((err: unknown) => {
        setError(err instanceof ApiError ? err.message : 'Failed to load users.')
      })
  }, [])

  async function handleSubmit(event: FormEvent) {
    event.preventDefault()
    setError(null)
    setSubmitting(true)
    try {
      const { member } = await engagementsApi.assignTeam(engagementId, {
        user_id: userId,
        role_in_engagement: role,
      })
      onAdded(member)
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Something went wrong. Please try again.')
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <div
      className="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/40 p-4"
      onClick={onClose}
    >
      <div
        className="w-full max-w-md rounded-2xl bg-white p-6 shadow-xl"
        onClick={(event) => event.stopPropagation()}
      >
        <h2 className="text-lg font-bold text-slate-900">Add team member</h2>
        <p className="mt-1 text-sm text-slate-500">Assign a firm user to this engagement.</p>

        <form onSubmit={handleSubmit} className="mt-5 flex flex-col gap-4" noValidate>
          {error && <Alert>{error}</Alert>}

          <div className="flex flex-col gap-1.5">
            <label htmlFor="member" className="text-sm font-medium text-slate-700">
              User
            </label>
            <select
              id="member"
              required
              value={userId}
              onChange={(e) => setUserId(e.target.value)}
              className={selectClass}
            >
              <option value="" disabled>
                Select a user…
              </option>
              {users.map((u) => (
                <option key={u.id} value={u.id}>
                  {u.name} ({u.email})
                </option>
              ))}
            </select>
          </div>

          <div className="flex flex-col gap-1.5">
            <label htmlFor="teamrole" className="text-sm font-medium text-slate-700">
              Role on engagement
            </label>
            <select
              id="teamrole"
              value={role}
              onChange={(e) => setRole(e.target.value)}
              className={selectClass}
            >
              {TEAM_ROLES.map((r) => (
                <option key={r} value={r}>
                  {r}
                </option>
              ))}
            </select>
          </div>

          <div className="mt-2 flex justify-end gap-2">
            <Button type="button" variant="secondary" onClick={onClose}>
              Cancel
            </Button>
            <Button type="submit" isLoading={submitting} disabled={!userId}>
              Add member
            </Button>
          </div>
        </form>
      </div>
    </div>
  )
}
