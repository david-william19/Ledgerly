import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'

import { ApiError } from '@/shared/api/client'
import { Alert } from '@/shared/ui'
import { workingPapersApi } from '../api/workingPapersApi'
import type { WorkingPaper } from '../types'
import { WpStatusBadge } from '../components/WpStatusBadge'

export function WorkingPapersPage() {
  const [items, setItems] = useState<WorkingPaper[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    let active = true
    setLoading(true)
    workingPapersApi
      .list()
      .then(({ working_papers }) => {
        if (active) setItems(working_papers)
      })
      .catch((err: unknown) => {
        if (active) setError(err instanceof ApiError ? err.message : 'Failed to load working papers.')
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
      <div className="mb-6">
        <h1 className="text-2xl font-bold tracking-tight text-slate-900">Working Papers</h1>
        <p className="mt-1 text-sm text-slate-500">
          All working papers across your firm's engagements. Create them from an engagement.
        </p>
      </div>

      {error && <Alert className="mb-4">{error}</Alert>}

      <div className="overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-sm">
        <table className="w-full text-left text-sm">
          <thead className="border-b border-slate-200 bg-slate-50 text-xs uppercase tracking-wide text-slate-500">
            <tr>
              <th className="px-5 py-3 font-medium">Ref</th>
              <th className="px-5 py-3 font-medium">Title</th>
              <th className="px-5 py-3 font-medium">Engagement</th>
              <th className="px-5 py-3 font-medium">Status</th>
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
            ) : items.length === 0 ? (
              <tr>
                <td colSpan={5} className="px-5 py-10 text-center text-slate-400">
                  No working papers yet.
                </td>
              </tr>
            ) : (
              items.map((wp) => (
                <tr key={wp.id} className="hover:bg-slate-50">
                  <td className="px-5 py-3 text-slate-500">{wp.reference || '—'}</td>
                  <td className="px-5 py-3 font-medium text-slate-900">{wp.title}</td>
                  <td className="px-5 py-3 text-slate-600">{wp.engagement_name}</td>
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
    </div>
  )
}
