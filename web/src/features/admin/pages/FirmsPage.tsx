import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'

import { ApiError } from '@/shared/api/client'
import { Alert, Button } from '@/shared/ui'
import { adminApi } from '../api/adminApi'
import type { Firm } from '../types'
import { CreateFirmModal } from '../components/CreateFirmModal'

export function FirmsPage() {
  const [firms, setFirms] = useState<Firm[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [modalOpen, setModalOpen] = useState(false)

  useEffect(() => {
    let active = true
    setLoading(true)
    adminApi
      .listFirms()
      .then(({ firms }) => {
        if (active) setFirms(firms)
      })
      .catch((err: unknown) => {
        if (active) setError(err instanceof ApiError ? err.message : 'Failed to load firms.')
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
          <h1 className="text-2xl font-bold tracking-tight text-slate-900">Firms</h1>
          <p className="mt-1 text-sm text-slate-500">
            Every firm on the platform. Open one to manage its employees.
          </p>
        </div>
        <Button onClick={() => setModalOpen(true)}>New firm</Button>
      </div>

      {error && <Alert className="mb-4">{error}</Alert>}

      <div className="overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-sm">
        <table className="w-full text-left text-sm">
          <thead className="border-b border-slate-200 bg-slate-50 text-xs uppercase tracking-wide text-slate-500">
            <tr>
              <th className="px-5 py-3 font-medium">Firm</th>
              <th className="px-5 py-3 font-medium">Status</th>
              <th className="px-5 py-3 font-medium">Employees</th>
              <th className="px-5 py-3" />
            </tr>
          </thead>
          <tbody className="divide-y divide-slate-100">
            {loading ? (
              <tr>
                <td colSpan={4} className="px-5 py-10 text-center text-slate-400">
                  Loading…
                </td>
              </tr>
            ) : firms.length === 0 ? (
              <tr>
                <td colSpan={4} className="px-5 py-10 text-center text-slate-400">
                  No firms yet.
                </td>
              </tr>
            ) : (
              firms.map((firm) => (
                <tr key={firm.id} className="hover:bg-slate-50">
                  <td className="px-5 py-3 font-medium text-slate-900">{firm.name}</td>
                  <td className="px-5 py-3">
                    <span className="rounded-full bg-green-100 px-2.5 py-0.5 text-xs font-medium capitalize text-green-700">
                      {firm.status}
                    </span>
                  </td>
                  <td className="px-5 py-3 text-slate-600">{firm.user_count}</td>
                  <td className="px-5 py-3 text-right">
                    <Link
                      to={`/admin/firms/${firm.id}`}
                      className="text-sm font-semibold text-brand-600 hover:text-brand-700"
                    >
                      Manage →
                    </Link>
                  </td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>

      {modalOpen && (
        <CreateFirmModal
          onClose={() => setModalOpen(false)}
          onCreated={(firm) => {
            setFirms((prev) => [{ ...firm, user_count: 0 }, ...prev])
            setModalOpen(false)
          }}
        />
      )}
    </div>
  )
}
