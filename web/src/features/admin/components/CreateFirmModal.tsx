import { useState, type FormEvent } from 'react'

import { ApiError } from '@/shared/api/client'
import { Alert, Button, Input } from '@/shared/ui'
import { adminApi } from '../api/adminApi'
import type { Firm } from '../types'

interface CreateFirmModalProps {
  onClose: () => void
  onCreated: (firm: Firm) => void
}

export function CreateFirmModal({ onClose, onCreated }: CreateFirmModalProps) {
  const [name, setName] = useState('')
  const [error, setError] = useState<string | null>(null)
  const [submitting, setSubmitting] = useState(false)

  async function handleSubmit(event: FormEvent) {
    event.preventDefault()
    setError(null)
    setSubmitting(true)
    try {
      const { firm } = await adminApi.createFirm({ name })
      onCreated(firm)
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
        <h2 className="text-lg font-bold text-slate-900">New firm</h2>
        <p className="mt-1 text-sm text-slate-500">Create a new audit firm (tenant).</p>

        <form onSubmit={handleSubmit} className="mt-5 flex flex-col gap-4" noValidate>
          {error && <Alert>{error}</Alert>}
          <Input
            label="Firm name"
            required
            value={name}
            onChange={(e) => setName(e.target.value)}
            placeholder="Acme Audit Partners"
          />
          <div className="mt-2 flex justify-end gap-2">
            <Button type="button" variant="secondary" onClick={onClose}>
              Cancel
            </Button>
            <Button type="submit" isLoading={submitting}>
              Create firm
            </Button>
          </div>
        </form>
      </div>
    </div>
  )
}
