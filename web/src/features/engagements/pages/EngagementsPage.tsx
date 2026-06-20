import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'

import { ApiError } from '@/shared/api/client'
import { Alert, Button } from '@/shared/ui'
import { engagementsApi } from '../api/engagementsApi'
import type { Engagement } from '../types'
import { CreateEngagementModal } from '../components/CreateEngagementModal'
import { StatusBadge } from '../components/StatusBadge'

export function EngagementsPage() {
  const [engagements, setEngagements] = useState<Engagement[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [modalOpen, setModalOpen] = useState(false)

  useEffect(() => {
    let active = true
    setLoading(true)
    engagementsApi
      .list()
      .then(({ engagements }) => {
        if (active) setEngagements(engagements)
      })
      .catch((err: unknown) => {
        if (active) setError(err instanceof ApiError ? err.message : 'Failed to load engagements.')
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
          <h1 className="text-2xl font-bold tracking-tight text-slate-900">Engagements</h1>
          <p className="mt-1 text-sm text-slate-500">Audit engagements across your firm's clients.</p>
        </div>
        <Button onClick={() => setModalOpen(true)}>New engagement</Button>
      </div>

      {error && <Alert className="mb-4">{error}</Alert>}

      <div className="overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-sm">
        <table className="w-full text-left text-sm">
          <thead className="border-b border-slate-200 bg-slate-50 text-xs uppercase tracking-wide text-slate-500">
            <tr>
              <th className="px-5 py-3 font-medium">Engagement</th>
              <th className="px-5 py-3 font-medium">Client</th>
              <th className="px-5 py-3 font-medium">Status</th>
              <th className="px-5 py-3 font-medium">Team</th>
              <th className="px-5 py-3" />
            </tr>
          </thead>
          <tbody className="divide-y divide-slate-100">
            {loading ? (
              <tr>
                <td colSpan={5} className="px-5 py-10 text-center text-slate-400">
                  Loading…
                </td>
              </tr>
            ) : engagements.length === 0 ? (
              <tr>
                <td colSpan={5} className="px-5 py-10 text-center text-slate-400">
                  No engagements yet.
                </td>
              </tr>
            ) : (
              engagements.map((e) => (
                <tr key={e.id} className="hover:bg-slate-50">
                  <td className="px-5 py-3">
                    <div className="font-medium text-slate-900">{e.name}</div>
                    {e.fiscal_year && <div className="text-xs text-slate-400">FY {e.fiscal_year}</div>}
                  </td>
                  <td className="px-5 py-3 text-slate-600">{e.client_name}</td>
                  <td className="px-5 py-3">
                    <StatusBadge status={e.status} />
                  </td>
                  <td className="px-5 py-3 text-slate-600">{e.team_count}</td>
                  <td className="px-5 py-3 text-right">
                    <Link
                      to={`/engagements/${e.id}`}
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
        <CreateEngagementModal
          onClose={() => setModalOpen(false)}
          onCreated={(engagement) => {
            setEngagements((prev) => [engagement, ...prev])
            setModalOpen(false)
          }}
        />
      )}
    </div>
  )
}
