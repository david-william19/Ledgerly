import { useEffect, useState } from 'react'

import { ApiError } from '@/shared/api/client'
import { cn } from '@/shared/lib/cn'
import { Alert, Button } from '@/shared/ui'
import { clientsApi } from '../api/clientsApi'
import type { Client } from '../types'
import { CreateClientModal } from '../components/CreateClientModal'

function StatusBadge({ status }: { status: string }) {
  const style =
    status === 'active'
      ? 'bg-green-100 text-green-700'
      : status === 'archived'
        ? 'bg-amber-100 text-amber-700'
        : 'bg-slate-100 text-slate-600'
  return (
    <span className={cn('rounded-full px-2.5 py-0.5 text-xs font-medium capitalize', style)}>
      {status}
    </span>
  )
}

export function ClientsPage() {
  const [clients, setClients] = useState<Client[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [modalOpen, setModalOpen] = useState(false)

  useEffect(() => {
    let active = true
    setLoading(true)
    clientsApi
      .list()
      .then(({ clients }) => {
        if (active) setClients(clients)
      })
      .catch((err: unknown) => {
        if (active) setError(err instanceof ApiError ? err.message : 'Failed to load clients.')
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
          <h1 className="text-2xl font-bold tracking-tight text-slate-900">Clients</h1>
          <p className="mt-1 text-sm text-slate-500">Audit clients managed by your firm.</p>
        </div>
        <Button onClick={() => setModalOpen(true)}>New client</Button>
      </div>

      {error && <Alert className="mb-4">{error}</Alert>}

      <div className="overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-sm">
        <table className="w-full text-left text-sm">
          <thead className="border-b border-slate-200 bg-slate-50 text-xs uppercase tracking-wide text-slate-500">
            <tr>
              <th className="px-5 py-3 font-medium">Client</th>
              <th className="px-5 py-3 font-medium">Industry</th>
              <th className="px-5 py-3 font-medium">Contact</th>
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
            ) : clients.length === 0 ? (
              <tr>
                <td colSpan={4} className="px-5 py-10 text-center text-slate-400">
                  No clients yet.
                </td>
              </tr>
            ) : (
              clients.map((client) => (
                <tr key={client.id} className="hover:bg-slate-50">
                  <td className="px-5 py-3">
                    <div className="font-medium text-slate-900">{client.name}</div>
                    {client.legal_name && (
                      <div className="text-xs text-slate-400">{client.legal_name}</div>
                    )}
                  </td>
                  <td className="px-5 py-3 text-slate-600">{client.industry || '—'}</td>
                  <td className="px-5 py-3 text-slate-600">
                    {client.contact_person || client.contact_email ? (
                      <div>
                        <div>{client.contact_person || '—'}</div>
                        {client.contact_email && (
                          <div className="text-xs text-slate-400">{client.contact_email}</div>
                        )}
                      </div>
                    ) : (
                      '—'
                    )}
                  </td>
                  <td className="px-5 py-3">
                    <StatusBadge status={client.status} />
                  </td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>

      {modalOpen && (
        <CreateClientModal
          onClose={() => setModalOpen(false)}
          onCreated={(client) => {
            setClients((prev) => [client, ...prev])
            setModalOpen(false)
          }}
        />
      )}
    </div>
  )
}
