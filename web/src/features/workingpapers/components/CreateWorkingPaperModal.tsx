import { useState, type FormEvent } from 'react'

import { ApiError } from '@/shared/api/client'
import { Alert, Button, Input } from '@/shared/ui'
import { workingPapersApi } from '../api/workingPapersApi'
import type { WorkingPaper } from '../types'

interface CreateWorkingPaperModalProps {
  engagementId: string
  onClose: () => void
  onCreated: (wp: WorkingPaper) => void
}

export function CreateWorkingPaperModal({ engagementId, onClose, onCreated }: CreateWorkingPaperModalProps) {
  const [reference, setReference] = useState('')
  const [title, setTitle] = useState('')
  const [error, setError] = useState<string | null>(null)
  const [submitting, setSubmitting] = useState(false)

  async function handleSubmit(event: FormEvent) {
    event.preventDefault()
    setError(null)
    setSubmitting(true)
    try {
      const { working_paper } = await workingPapersApi.create({
        engagement_id: engagementId,
        reference,
        title,
      })
      onCreated(working_paper)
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
        <h2 className="text-lg font-bold text-slate-900">New working paper</h2>
        <p className="mt-1 text-sm text-slate-500">You can fill in the details after creating it.</p>

        <form onSubmit={handleSubmit} className="mt-5 flex flex-col gap-4" noValidate>
          {error && <Alert>{error}</Alert>}
          <Input
            label="Reference"
            value={reference}
            onChange={(e) => setReference(e.target.value)}
            placeholder="B100"
          />
          <Input
            label="Title"
            required
            value={title}
            onChange={(e) => setTitle(e.target.value)}
            placeholder="Cash & Bank"
          />
          <div className="mt-2 flex justify-end gap-2">
            <Button type="button" variant="secondary" onClick={onClose}>
              Cancel
            </Button>
            <Button type="submit" isLoading={submitting}>
              Create
            </Button>
          </div>
        </form>
      </div>
    </div>
  )
}
