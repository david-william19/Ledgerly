import { useEffect, useState, type FormEvent } from 'react'

import { ApiError } from '@/shared/api/client'
import { Alert, Button, Input } from '@/shared/ui'
import { engagementsApi } from '../api/engagementsApi'
import type { ClientOption, Engagement, UserOption } from '../types'

interface CreateEngagementModalProps {
  onClose: () => void
  onCreated: (engagement: Engagement) => void
}

const selectClass =
  'h-11 rounded-lg border border-slate-300 bg-white px-3 text-sm text-slate-900 focus:border-brand-500 focus:outline-none focus:ring-2 focus:ring-brand-200'

export function CreateEngagementModal({ onClose, onCreated }: CreateEngagementModalProps) {
  const [clients, setClients] = useState<ClientOption[]>([])
  const [users, setUsers] = useState<UserOption[]>([])

  const [clientId, setClientId] = useState('')
  const [name, setName] = useState('')
  const [fiscalYear, setFiscalYear] = useState('')
  const [periodStart, setPeriodStart] = useState('')
  const [periodEnd, setPeriodEnd] = useState('')
  const [partnerId, setPartnerId] = useState('')
  const [managerId, setManagerId] = useState('')
  const [error, setError] = useState<string | null>(null)
  const [submitting, setSubmitting] = useState(false)

  useEffect(() => {
    Promise.all([engagementsApi.listClients(), engagementsApi.listUsers()])
      .then(([c, u]) => {
        setClients(c.clients)
        setUsers(u.users)
      })
      .catch((err: unknown) => {
        setError(err instanceof ApiError ? err.message : 'Failed to load form data.')
      })
  }, [])

  async function handleSubmit(event: FormEvent) {
    event.preventDefault()
    setError(null)
    setSubmitting(true)
    try {
      const { engagement } = await engagementsApi.create({
        client_id: clientId,
        name,
        fiscal_year: fiscalYear ? Number(fiscalYear) : null,
        period_start: periodStart,
        period_end: periodEnd,
        partner_id: partnerId,
        manager_id: managerId,
      })
      onCreated(engagement)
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
        className="w-full max-w-lg rounded-2xl bg-white p-6 shadow-xl"
        onClick={(event) => event.stopPropagation()}
      >
        <h2 className="text-lg font-bold text-slate-900">New engagement</h2>
        <p className="mt-1 text-sm text-slate-500">Set up an audit engagement for a client.</p>

        <form onSubmit={handleSubmit} className="mt-5 flex flex-col gap-4" noValidate>
          {error && <Alert>{error}</Alert>}

          <div className="flex flex-col gap-1.5">
            <label htmlFor="client" className="text-sm font-medium text-slate-700">
              Client
            </label>
            <select
              id="client"
              required
              value={clientId}
              onChange={(e) => setClientId(e.target.value)}
              className={selectClass}
            >
              <option value="" disabled>
                Select a client…
              </option>
              {clients.map((c) => (
                <option key={c.id} value={c.id}>
                  {c.name}
                </option>
              ))}
            </select>
          </div>

          <Input
            label="Engagement name"
            required
            value={name}
            onChange={(e) => setName(e.target.value)}
            placeholder="Audit PT ABC 2025"
          />

          <div className="grid grid-cols-3 gap-4">
            <Input
              label="Fiscal year"
              type="number"
              value={fiscalYear}
              onChange={(e) => setFiscalYear(e.target.value)}
              placeholder="2025"
            />
            <Input
              label="Period start"
              type="date"
              value={periodStart}
              onChange={(e) => setPeriodStart(e.target.value)}
            />
            <Input
              label="Period end"
              type="date"
              value={periodEnd}
              onChange={(e) => setPeriodEnd(e.target.value)}
            />
          </div>

          <div className="grid grid-cols-2 gap-4">
            <div className="flex flex-col gap-1.5">
              <label htmlFor="partner" className="text-sm font-medium text-slate-700">
                Partner
              </label>
              <select
                id="partner"
                value={partnerId}
                onChange={(e) => setPartnerId(e.target.value)}
                className={selectClass}
              >
                <option value="">—</option>
                {users.map((u) => (
                  <option key={u.id} value={u.id}>
                    {u.name}
                  </option>
                ))}
              </select>
            </div>
            <div className="flex flex-col gap-1.5">
              <label htmlFor="manager" className="text-sm font-medium text-slate-700">
                Manager
              </label>
              <select
                id="manager"
                value={managerId}
                onChange={(e) => setManagerId(e.target.value)}
                className={selectClass}
              >
                <option value="">—</option>
                {users.map((u) => (
                  <option key={u.id} value={u.id}>
                    {u.name}
                  </option>
                ))}
              </select>
            </div>
          </div>

          <div className="mt-2 flex justify-end gap-2">
            <Button type="button" variant="secondary" onClick={onClose}>
              Cancel
            </Button>
            <Button type="submit" isLoading={submitting} disabled={!clientId}>
              Create engagement
            </Button>
          </div>
        </form>
      </div>
    </div>
  )
}
