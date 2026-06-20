import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router-dom'

import { ApiError } from '@/shared/api/client'
import { cn } from '@/shared/lib/cn'
import { Alert, Button } from '@/shared/ui'
import { engagementsApi } from '../api/engagementsApi'
import { STATUSES, type AuditTask, type DocumentRequest, type Engagement } from '../types'
import {
  CreateWorkingPaperModal,
  WpStatusBadge,
  workingPapersApi,
  type WorkingPaper,
} from '@/features/workingpapers'
import { AddTeamMemberModal } from '../components/AddTeamMemberModal'
import { DocumentModal } from '../components/DocumentModal'
import { StatusBadge } from '../components/StatusBadge'
import { TaskModal } from '../components/TaskModal'

function Field({ label, value }: { label: string; value: string }) {
  return (
    <div>
      <dt className="text-xs uppercase tracking-wide text-slate-400">{label}</dt>
      <dd className="mt-0.5 text-sm text-slate-900">{value || '—'}</dd>
    </div>
  )
}

const tone: Record<string, string> = {
  accepted: 'bg-green-100 text-green-700',
  done: 'bg-green-100 text-green-700',
  need_revision: 'bg-red-100 text-red-700',
  blocked: 'bg-red-100 text-red-700',
  uploaded: 'bg-blue-100 text-blue-700',
  in_progress: 'bg-blue-100 text-blue-700',
  requested: 'bg-amber-100 text-amber-700',
  high: 'bg-red-100 text-red-700',
  medium: 'bg-amber-100 text-amber-700',
}

function Pill({ value }: { value: string }) {
  return (
    <span
      className={cn(
        'rounded-full px-2.5 py-0.5 text-xs font-medium capitalize',
        tone[value] ?? 'bg-slate-100 text-slate-600',
      )}
    >
      {value.replace(/_/g, ' ')}
    </span>
  )
}

export function EngagementDetailPage() {
  const { id = '' } = useParams()
  const [engagement, setEngagement] = useState<Engagement | null>(null)
  const [documents, setDocuments] = useState<DocumentRequest[]>([])
  const [tasks, setTasks] = useState<AuditTask[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [modalOpen, setModalOpen] = useState(false)
  const [selectedDoc, setSelectedDoc] = useState<DocumentRequest | null>(null)
  const [taskModal, setTaskModal] = useState<{ mode: 'create' } | { mode: 'edit'; task: AuditTask } | null>(
    null,
  )
  const [workingPapers, setWorkingPapers] = useState<WorkingPaper[]>([])
  const [wpModalOpen, setWpModalOpen] = useState(false)

  useEffect(() => {
    let active = true
    setLoading(true)
    Promise.all([
      engagementsApi.get(id),
      engagementsApi.listDocuments(id),
      engagementsApi.listTasks(id),
      workingPapersApi.list(id),
    ])
      .then(([e, d, t, w]) => {
        if (!active) return
        setEngagement(e.engagement)
        setDocuments(d.documents)
        setTasks(t.tasks)
        setWorkingPapers(w.working_papers)
      })
      .catch((err: unknown) => {
        if (active) setError(err instanceof ApiError ? err.message : 'Failed to load engagement.')
      })
      .finally(() => {
        if (active) setLoading(false)
      })
    return () => {
      active = false
    }
  }, [id])

  async function changeStatus(status: string) {
    setError(null)
    try {
      const { engagement } = await engagementsApi.updateStatus(id, status)
      setEngagement((prev) => (prev ? { ...prev, status: engagement.status } : prev))
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Failed to update status.')
    }
  }

  if (loading) {
    return <div className="mx-auto max-w-5xl text-sm text-slate-400">Loading…</div>
  }

  if (!engagement) {
    return (
      <div className="mx-auto max-w-5xl">
        <Link to="/engagements" className="text-sm font-medium text-slate-500 hover:text-slate-700">
          ← Engagements
        </Link>
        <Alert className="mt-4">{error ?? 'Engagement not found.'}</Alert>
      </div>
    )
  }

  return (
    <div className="mx-auto max-w-5xl">
      <Link to="/engagements" className="text-sm font-medium text-slate-500 hover:text-slate-700">
        ← Engagements
      </Link>

      <div className="mb-6 mt-2 flex items-start justify-between">
        <div>
          <div className="flex items-center gap-3">
            <h1 className="text-2xl font-bold tracking-tight text-slate-900">{engagement.name}</h1>
            <StatusBadge status={engagement.status} />
          </div>
          <p className="mt-1 text-sm text-slate-500">{engagement.client_name}</p>
        </div>
        <div className="flex flex-col items-end gap-1.5">
          <label htmlFor="status" className="text-xs uppercase tracking-wide text-slate-400">
            Status
          </label>
          <select
            id="status"
            value={engagement.status}
            onChange={(e) => changeStatus(e.target.value)}
            className="h-10 rounded-lg border border-slate-300 bg-white px-3 text-sm capitalize text-slate-900 focus:border-brand-500 focus:outline-none focus:ring-2 focus:ring-brand-200"
          >
            {STATUSES.map((s) => (
              <option key={s} value={s}>
                {s}
              </option>
            ))}
          </select>
        </div>
      </div>

      {error && <Alert className="mb-4">{error}</Alert>}

      <dl className="mb-8 grid grid-cols-2 gap-5 rounded-2xl border border-slate-200 bg-white p-6 shadow-sm sm:grid-cols-4">
        <Field label="Fiscal year" value={engagement.fiscal_year ? String(engagement.fiscal_year) : ''} />
        <Field label="Period" value={[engagement.period_start, engagement.period_end].filter(Boolean).join(' → ')} />
        <Field label="Partner" value={engagement.partner_name} />
        <Field label="Manager" value={engagement.manager_name} />
      </dl>

      {/* Team */}
      <div className="mb-3 flex items-center justify-between">
        <h2 className="text-lg font-semibold text-slate-900">Team</h2>
        <Button onClick={() => setModalOpen(true)} className="h-9 px-3 text-xs">
          Add member
        </Button>
      </div>
      <div className="mb-8 overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-sm">
        <table className="w-full text-left text-sm">
          <thead className="border-b border-slate-200 bg-slate-50 text-xs uppercase tracking-wide text-slate-500">
            <tr>
              <th className="px-5 py-3 font-medium">Name</th>
              <th className="px-5 py-3 font-medium">Email</th>
              <th className="px-5 py-3 font-medium">Role</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-slate-100">
            {!engagement.team || engagement.team.length === 0 ? (
              <tr>
                <td colSpan={3} className="px-5 py-8 text-center text-slate-400">
                  No team members yet.
                </td>
              </tr>
            ) : (
              engagement.team.map((m) => (
                <tr key={m.user_id} className="hover:bg-slate-50">
                  <td className="px-5 py-3 font-medium text-slate-900">{m.name}</td>
                  <td className="px-5 py-3 text-slate-600">{m.email}</td>
                  <td className="px-5 py-3 capitalize text-slate-600">{m.role_in_engagement}</td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>

      {/* PBC documents (auto-generated) */}
      <h2 className="mb-3 text-lg font-semibold text-slate-900">
        PBC Documents <span className="text-sm font-normal text-slate-400">({documents.length})</span>
      </h2>
      <div className="mb-8 overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-sm">
        <table className="w-full text-left text-sm">
          <thead className="border-b border-slate-200 bg-slate-50 text-xs uppercase tracking-wide text-slate-500">
            <tr>
              <th className="px-5 py-3 font-medium">Document</th>
              <th className="px-5 py-3 font-medium">Status</th>
              <th className="px-5 py-3" />
            </tr>
          </thead>
          <tbody className="divide-y divide-slate-100">
            {documents.length === 0 ? (
              <tr>
                <td colSpan={3} className="px-5 py-8 text-center text-slate-400">
                  No documents.
                </td>
              </tr>
            ) : (
              documents.map((d) => (
                <tr key={d.id} className="hover:bg-slate-50">
                  <td className="px-5 py-3 font-medium text-slate-900">{d.title}</td>
                  <td className="px-5 py-3">
                    <Pill value={d.status} />
                  </td>
                  <td className="px-5 py-3 text-right">
                    <button
                      type="button"
                      onClick={() => setSelectedDoc(d)}
                      className="text-sm font-semibold text-brand-600 hover:text-brand-700"
                    >
                      Manage
                    </button>
                  </td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>

      {/* Audit tasks */}
      <div className="mb-3 flex items-center justify-between">
        <h2 className="text-lg font-semibold text-slate-900">
          Audit Tasks <span className="text-sm font-normal text-slate-400">({tasks.length})</span>
        </h2>
        <Button onClick={() => setTaskModal({ mode: 'create' })} className="h-9 px-3 text-xs">
          New task
        </Button>
      </div>
      <div className="overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-sm">
        <table className="w-full text-left text-sm">
          <thead className="border-b border-slate-200 bg-slate-50 text-xs uppercase tracking-wide text-slate-500">
            <tr>
              <th className="px-5 py-3 font-medium">Task</th>
              <th className="px-5 py-3 font-medium">Assignee</th>
              <th className="px-5 py-3 font-medium">Priority</th>
              <th className="px-5 py-3 font-medium">Status</th>
              <th className="px-5 py-3" />
            </tr>
          </thead>
          <tbody className="divide-y divide-slate-100">
            {tasks.length === 0 ? (
              <tr>
                <td colSpan={5} className="px-5 py-8 text-center text-slate-400">
                  No tasks.
                </td>
              </tr>
            ) : (
              tasks.map((t) => (
                <tr key={t.id} className="hover:bg-slate-50">
                  <td className="px-5 py-3 font-medium text-slate-900">
                    {t.title}
                    {t.description && <div className="text-xs text-slate-400">{t.description}</div>}
                  </td>
                  <td className="px-5 py-3 text-slate-600">{t.assigned_name || '—'}</td>
                  <td className="px-5 py-3">
                    <Pill value={t.priority} />
                  </td>
                  <td className="px-5 py-3">
                    <Pill value={t.status} />
                  </td>
                  <td className="px-5 py-3 text-right">
                    <button
                      type="button"
                      onClick={() => setTaskModal({ mode: 'edit', task: t })}
                      className="text-sm font-semibold text-brand-600 hover:text-brand-700"
                    >
                      Edit
                    </button>
                  </td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>

      {/* Working papers */}
      <div className="mb-3 mt-8 flex items-center justify-between">
        <h2 className="text-lg font-semibold text-slate-900">
          Working Papers{' '}
          <span className="text-sm font-normal text-slate-400">({workingPapers.length})</span>
        </h2>
        <Button onClick={() => setWpModalOpen(true)} className="h-9 px-3 text-xs">
          New working paper
        </Button>
      </div>
      <div className="overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-sm">
        <table className="w-full text-left text-sm">
          <thead className="border-b border-slate-200 bg-slate-50 text-xs uppercase tracking-wide text-slate-500">
            <tr>
              <th className="px-5 py-3 font-medium">Ref</th>
              <th className="px-5 py-3 font-medium">Title</th>
              <th className="px-5 py-3 font-medium">Status</th>
              <th className="px-5 py-3" />
            </tr>
          </thead>
          <tbody className="divide-y divide-slate-100">
            {workingPapers.length === 0 ? (
              <tr>
                <td colSpan={4} className="px-5 py-8 text-center text-slate-400">
                  No working papers yet.
                </td>
              </tr>
            ) : (
              workingPapers.map((wp) => (
                <tr key={wp.id} className="hover:bg-slate-50">
                  <td className="px-5 py-3 text-slate-500">{wp.reference || '—'}</td>
                  <td className="px-5 py-3 font-medium text-slate-900">{wp.title}</td>
                  <td className="px-5 py-3">
                    <WpStatusBadge status={wp.status} />
                  </td>
                  <td className="px-5 py-3 text-right">
                    <Link
                      to={`/working-papers/${wp.id}`}
                      className="text-sm font-semibold text-brand-600 hover:text-brand-700"
                    >
                      Open →
                    </Link>
                  </td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>

      {modalOpen && (
        <AddTeamMemberModal
          engagementId={id}
          onClose={() => setModalOpen(false)}
          onAdded={(member) => {
            setEngagement((prev) => {
              if (!prev) return prev
              const others = (prev.team ?? []).filter((m) => m.user_id !== member.user_id)
              return { ...prev, team: [...others, member], team_count: others.length + 1 }
            })
            setModalOpen(false)
          }}
        />
      )}

      {selectedDoc && (
        <DocumentModal
          requestId={selectedDoc.id}
          title={selectedDoc.title}
          initialStatus={selectedDoc.status}
          onClose={() => setSelectedDoc(null)}
          onStatusChange={(status) =>
            setDocuments((prev) =>
              prev.map((d) => (d.id === selectedDoc.id ? { ...d, status } : d)),
            )
          }
        />
      )}

      {taskModal && (
        <TaskModal
          engagementId={id}
          task={taskModal.mode === 'edit' ? taskModal.task : undefined}
          onClose={() => setTaskModal(null)}
          onSaved={(saved) => {
            setTasks((prev) => {
              const exists = prev.some((t) => t.id === saved.id)
              return exists ? prev.map((t) => (t.id === saved.id ? saved : t)) : [...prev, saved]
            })
            setTaskModal(null)
          }}
        />
      )}

      {wpModalOpen && (
        <CreateWorkingPaperModal
          engagementId={id}
          onClose={() => setWpModalOpen(false)}
          onCreated={(wp) => {
            setWorkingPapers((prev) => [wp, ...prev])
            setWpModalOpen(false)
          }}
        />
      )}
    </div>
  )
}
