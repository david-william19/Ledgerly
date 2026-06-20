import { useState, type FormEvent } from 'react'

import { ApiError } from '@/shared/api/client'
import { Alert, Button, Input } from '@/shared/ui'
import { clientsApi } from '../api/clientsApi'
import type { Client } from '../types'

interface CreateClientModalProps {
  onClose: () => void
  onCreated: (client: Client) => void
}

export function CreateClientModal({ onClose, onCreated }: CreateClientModalProps) {
  const [name, setName] = useState('')
  const [legalName, setLegalName] = useState('')
  const [industry, setIndustry] = useState('')
  const [contactPerson, setContactPerson] = useState('')
  const [contactEmail, setContactEmail] = useState('')
  const [contactPhone, setContactPhone] = useState('')
  const [error, setError] = useState<string | null>(null)
  const [submitting, setSubmitting] = useState(false)

  async function handleSubmit(event: FormEvent) {
    event.preventDefault()
    setError(null)
    setSubmitting(true)
    try {
      const { client } = await clientsApi.create({
        name,
        legal_name: legalName,
        industry,
        contact_person: contactPerson,
        contact_email: contactEmail,
        contact_phone: contactPhone,
      })
      onCreated(client)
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
        <h2 className="text-lg font-bold text-slate-900">New client</h2>
        <p className="mt-1 text-sm text-slate-500">Add an audit client to your firm.</p>

        <form onSubmit={handleSubmit} className="mt-5 flex flex-col gap-4" noValidate>
          {error && <Alert>{error}</Alert>}
          <Input
            label="Client name"
            required
            value={name}
            onChange={(e) => setName(e.target.value)}
            placeholder="PT ABC"
          />
          <div className="grid grid-cols-2 gap-4">
            <Input
              label="Legal name"
              value={legalName}
              onChange={(e) => setLegalName(e.target.value)}
              placeholder="PT ABC Tbk"
            />
            <Input
              label="Industry"
              value={industry}
              onChange={(e) => setIndustry(e.target.value)}
              placeholder="Manufacturing"
            />
          </div>
          <Input
            label="Contact person"
            value={contactPerson}
            onChange={(e) => setContactPerson(e.target.value)}
            placeholder="Budi Santoso"
          />
          <div className="grid grid-cols-2 gap-4">
            <Input
              label="Contact email"
              type="email"
              value={contactEmail}
              onChange={(e) => setContactEmail(e.target.value)}
              placeholder="finance@abc.com"
            />
            <Input
              label="Contact phone"
              value={contactPhone}
              onChange={(e) => setContactPhone(e.target.value)}
              placeholder="+62…"
            />
          </div>

          <div className="mt-2 flex justify-end gap-2">
            <Button type="button" variant="secondary" onClick={onClose}>
              Cancel
            </Button>
            <Button type="submit" isLoading={submitting}>
              Create client
            </Button>
          </div>
        </form>
      </div>
    </div>
  )
}
