import { useEffect, useState, type FormEvent } from 'react'

import { ApiError } from '@/shared/api/client'
import { Alert, Button, Input } from '@/shared/ui'
import { engagementsApi } from '../api/engagementsApi'
import { TASK_PRIORITIES, TASK_STATUSES, type AuditTask, type UserOption } from '../types'

interface TaskModalProps {
  engagementId: string
  task?: AuditTask // present → edit, absent → create
  onClose: () => void
  onSaved: (task: AuditTask) => void
}

const selectClass =
  'h-11 rounded-lg border border-slate-300 bg-white px-3 text-sm capitalize text-slate-900 focus:border-brand-500 focus:outline-none focus:ring-2 focus:ring-brand-200'

export function TaskModal({ engagementId, task, onClose, onSaved }: TaskModalProps) {
  const editing = Boolean(task)
  const [users, setUsers] = useState<UserOption[]>([])
  const [title, setTitle] = useState(task?.title ?? '')
  const [assignedTo, setAssignedTo] = useState(task?.assigned_to ?? '')
  const [dueDate, setDueDate] = useState(task?.due_date ?? '')
  const [priority, setPriority] = useState(task?.priority ?? 'medium')
  const [status, setStatus] = useState(task?.status ?? 'todo')
  const [error, setError] = useState<string | null>(null)
  const [submitting, setSubmitting] = useState(false)

  useEffect(() => {
    engagementsApi
      .listUsers()
      .then((u) => setUsers(u.users))
      .catch((err: unknown) => setError(err instanceof ApiError ? err.message : 'Failed to load users.'))
  }, [])

  async function handleSubmit(event: FormEvent) {
    event.preventDefault()
    setError(null)
    setSubmitting(true)
    try {
      if (editing && task) {
        const { task: updated } = await engagementsApi.updateTask(engagementId, task.id, {
          assigned_to: assignedTo,
          due_date: dueDate,
          priority,
          status,
        })
        onSaved(updated)
      } else {
        const { task: created } = await engagementsApi.createTask(engagementId, {
          title,
          assigned_to: assignedTo,
          due_date: dueDate,
          priority,
        })
        onSaved(created)
      }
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
        <h2 className="text-lg font-bold text-slate-900">{editing ? 'Edit task' : 'New task'}</h2>
        {editing && <p className="mt-1 text-sm text-slate-500">{task?.title}</p>}

        <form onSubmit={handleSubmit} className="mt-5 flex flex-col gap-4" noValidate>
          {error && <Alert>{error}</Alert>}

          {!editing && (
            <Input
              label="Title"
              required
              value={title}
              onChange={(e) => setTitle(e.target.value)}
              placeholder="Review related-party transactions"
            />
          )}

          <div className="flex flex-col gap-1.5">
            <label htmlFor="assignee" className="text-sm font-medium text-slate-700">
              Assignee
            </label>
            <select
              id="assignee"
              value={assignedTo}
              onChange={(e) => setAssignedTo(e.target.value)}
              className={selectClass}
            >
              <option value="">Unassigned</option>
              {users.map((u) => (
                <option key={u.id} value={u.id}>
                  {u.name}
                </option>
              ))}
            </select>
          </div>

          <div className="grid grid-cols-2 gap-4">
            <Input
              label="Due date"
              type="date"
              value={dueDate}
              onChange={(e) => setDueDate(e.target.value)}
            />
            <div className="flex flex-col gap-1.5">
              <label htmlFor="priority" className="text-sm font-medium text-slate-700">
                Priority
              </label>
              <select
                id="priority"
                value={priority}
                onChange={(e) => setPriority(e.target.value)}
                className={selectClass}
              >
                {TASK_PRIORITIES.map((p) => (
                  <option key={p} value={p}>
                    {p}
                  </option>
                ))}
              </select>
            </div>
          </div>

          {editing && (
            <div className="flex flex-col gap-1.5">
              <label htmlFor="taskstatus" className="text-sm font-medium text-slate-700">
                Status
              </label>
              <select
                id="taskstatus"
                value={status}
                onChange={(e) => setStatus(e.target.value)}
                className={selectClass}
              >
                {TASK_STATUSES.map((s) => (
                  <option key={s} value={s}>
                    {s.replace(/_/g, ' ')}
                  </option>
                ))}
              </select>
            </div>
          )}

          <div className="mt-2 flex justify-end gap-2">
            <Button type="button" variant="secondary" onClick={onClose}>
              Cancel
            </Button>
            <Button type="submit" isLoading={submitting}>
              {editing ? 'Save' : 'Create task'}
            </Button>
          </div>
        </form>
      </div>
    </div>
  )
}
