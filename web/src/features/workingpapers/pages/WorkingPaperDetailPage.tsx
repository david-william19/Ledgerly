import { useEffect, useRef, useState, type FormEvent } from 'react'
import { Link, useParams } from 'react-router-dom'

import { ApiError } from '@/shared/api/client'
import { Alert, Button, Input } from '@/shared/ui'
import { workingPapersApi } from '../api/workingPapersApi'
import { WP_STATUSES, type WorkingPaper } from '../types'
import { WpStatusBadge } from '../components/WpStatusBadge'

const textareaClass =
  'min-h-24 rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 focus:border-brand-500 focus:outline-none focus:ring-2 focus:ring-brand-200 disabled:bg-slate-50 disabled:text-slate-500'

function formatSize(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
  return `${(bytes / 1024 / 1024).toFixed(1)} MB`
}

const emptyForm = { reference: '', title: '', objective: '', procedure: '', finding: '', conclusion: '' }

export function WorkingPaperDetailPage() {
  const { id = '' } = useParams()
  const [wp, setWp] = useState<WorkingPaper | null>(null)
  const [form, setForm] = useState(emptyForm)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [saving, setSaving] = useState(false)
  const [uploading, setUploading] = useState(false)
  const fileRef = useRef<HTMLInputElement>(null)

  function load() {
    workingPapersApi
      .get(id)
      .then(({ working_paper }) => {
        setWp(working_paper)
        setForm({
          reference: working_paper.reference,
          title: working_paper.title,
          objective: working_paper.objective,
          procedure: working_paper.procedure,
          finding: working_paper.finding,
          conclusion: working_paper.conclusion,
        })
      })
      .catch((err: unknown) => setError(err instanceof ApiError ? err.message : 'Failed to load.'))
      .finally(() => setLoading(false))
  }

  useEffect(() => {
    setLoading(true)
    load()
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [id])

  const locked = wp?.status === 'locked'

  function setField(key: keyof typeof emptyForm, value: string) {
    setForm((prev) => ({ ...prev, [key]: value }))
  }

  async function handleSave(event: FormEvent) {
    event.preventDefault()
    setSaving(true)
    setError(null)
    try {
      const { working_paper } = await workingPapersApi.update(id, form)
      setWp(working_paper)
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Failed to save.')
    } finally {
      setSaving(false)
    }
  }

  async function handleStatus(status: string) {
    setError(null)
    try {
      const { working_paper } = await workingPapersApi.updateStatus(id, status)
      setWp(working_paper)
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Failed to update status.')
    }
  }

  async function handleUpload(event: FormEvent) {
    event.preventDefault()
    const file = fileRef.current?.files?.[0]
    if (!file) return
    setUploading(true)
    setError(null)
    try {
      await workingPapersApi.upload(id, file)
      if (fileRef.current) fileRef.current.value = ''
      load()
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Upload failed.')
    } finally {
      setUploading(false)
    }
  }

  if (loading) {
    return <div className="mx-auto max-w-4xl text-sm text-slate-400">Loading…</div>
  }
  if (!wp) {
    return (
      <div className="mx-auto max-w-4xl">
        <Link to="/working-papers" className="text-sm font-medium text-slate-500 hover:text-slate-700">
          ← Working papers
        </Link>
        <Alert className="mt-4">{error ?? 'Working paper not found.'}</Alert>
      </div>
    )
  }

  return (
    <div className="mx-auto max-w-4xl">
      <Link
        to={`/engagements/${wp.engagement_id}`}
        className="text-sm font-medium text-slate-500 hover:text-slate-700"
      >
        ← {wp.engagement_name}
      </Link>

      <div className="mb-6 mt-2 flex items-start justify-between">
        <div>
          <div className="flex items-center gap-3">
            <h1 className="text-2xl font-bold tracking-tight text-slate-900">
              {wp.reference ? `${wp.reference} · ` : ''}
              {wp.title}
            </h1>
            <WpStatusBadge status={wp.status} />
          </div>
          <p className="mt-1 text-xs text-slate-400">
            {wp.prepared_by && `Prepared by ${wp.prepared_by}`}
            {wp.reviewed_by && ` · Reviewed by ${wp.reviewed_by}`}
          </p>
        </div>
        <div className="flex flex-col items-end gap-1.5">
          <label htmlFor="wpstatus" className="text-xs uppercase tracking-wide text-slate-400">
            Status
          </label>
          <select
            id="wpstatus"
            value={wp.status}
            disabled={locked}
            onChange={(e) => handleStatus(e.target.value)}
            className="h-10 rounded-lg border border-slate-300 bg-white px-3 text-sm capitalize text-slate-900 focus:border-brand-500 focus:outline-none focus:ring-2 focus:ring-brand-200 disabled:bg-slate-50"
          >
            {WP_STATUSES.map((s) => (
              <option key={s} value={s}>
                {s.replace(/_/g, ' ')}
              </option>
            ))}
          </select>
        </div>
      </div>

      {error && <Alert className="mb-4">{error}</Alert>}
      {locked && (
        <Alert variant="info" className="mb-4">
          This working paper is locked and can no longer be edited.
        </Alert>
      )}

      <form
        onSubmit={handleSave}
        className="flex flex-col gap-4 rounded-2xl border border-slate-200 bg-white p-6 shadow-sm"
      >
        <div className="grid grid-cols-3 gap-4">
          <Input
            label="Reference"
            value={form.reference}
            disabled={locked}
            onChange={(e) => setField('reference', e.target.value)}
          />
          <div className="col-span-2">
            <Input
              label="Title"
              required
              value={form.title}
              disabled={locked}
              onChange={(e) => setField('title', e.target.value)}
            />
          </div>
        </div>

        {(['objective', 'procedure', 'finding', 'conclusion'] as const).map((field) => (
          <div key={field} className="flex flex-col gap-1.5">
            <label htmlFor={field} className="text-sm font-medium capitalize text-slate-700">
              {field}
            </label>
            <textarea
              id={field}
              value={form[field]}
              disabled={locked}
              onChange={(e) => setField(field, e.target.value)}
              className={textareaClass}
            />
          </div>
        ))}

        {!locked && (
          <div className="flex justify-end">
            <Button type="submit" isLoading={saving}>
              Save
            </Button>
          </div>
        )}
      </form>

      <div className="mb-3 mt-8 flex items-center justify-between">
        <h2 className="text-lg font-semibold text-slate-900">
          Evidence{' '}
          <span className="text-sm font-normal text-slate-400">({wp.attachments?.length ?? 0})</span>
        </h2>
      </div>

      {!locked && (
        <form onSubmit={handleUpload} className="mb-4 flex items-end gap-3">
          <input
            ref={fileRef}
            type="file"
            required
            className="text-sm text-slate-600 file:mr-3 file:rounded-lg file:border-0 file:bg-slate-100 file:px-3 file:py-2 file:text-sm file:font-medium file:text-slate-700 hover:file:bg-slate-200"
          />
          <Button type="submit" isLoading={uploading}>
            Attach
          </Button>
        </form>
      )}

      <div className="overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-sm">
        <table className="w-full text-left text-sm">
          <tbody className="divide-y divide-slate-100">
            {!wp.attachments || wp.attachments.length === 0 ? (
              <tr>
                <td className="px-5 py-8 text-center text-slate-400">No evidence attached.</td>
              </tr>
            ) : (
              wp.attachments.map((a) => (
                <tr key={a.id}>
                  <td className="px-5 py-3 font-medium text-slate-900">{a.file_name}</td>
                  <td className="px-5 py-3 text-slate-400">{formatSize(a.size_bytes)}</td>
                  <td className="px-5 py-3 text-right">
                    <a
                      href={workingPapersApi.downloadUrl(wp.id, a.id)}
                      className="text-sm font-semibold text-brand-600 hover:text-brand-700"
                    >
                      Download
                    </a>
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
