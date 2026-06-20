import { useEffect, useRef, useState, type FormEvent } from 'react'

import { ApiError } from '@/shared/api/client'
import { Alert, Button } from '@/shared/ui'
import { documentsApi } from '../api/documentsApi'
import { DOC_STATUSES, type DocumentFile } from '../types'

interface DocumentModalProps {
  requestId: string
  title: string
  initialStatus: string
  onClose: () => void
  onStatusChange: (status: string) => void
}

const selectClass =
  'h-10 rounded-lg border border-slate-300 bg-white px-3 text-sm capitalize text-slate-900 focus:border-brand-500 focus:outline-none focus:ring-2 focus:ring-brand-200'

function formatSize(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
  return `${(bytes / 1024 / 1024).toFixed(1)} MB`
}

export function DocumentModal({
  requestId,
  title,
  initialStatus,
  onClose,
  onStatusChange,
}: DocumentModalProps) {
  const [files, setFiles] = useState<DocumentFile[]>([])
  const [status, setStatus] = useState(initialStatus)
  const [error, setError] = useState<string | null>(null)
  const [uploading, setUploading] = useState(false)
  const fileRef = useRef<HTMLInputElement>(null)

  function loadFiles() {
    documentsApi
      .listFiles(requestId)
      .then(({ files }) => setFiles(files))
      .catch((err: unknown) =>
        setError(err instanceof ApiError ? err.message : 'Failed to load files.'),
      )
  }

  useEffect(loadFiles, [requestId])

  async function handleStatus(next: string) {
    setError(null)
    try {
      await documentsApi.updateStatus(requestId, next)
      setStatus(next)
      onStatusChange(next)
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
      await documentsApi.upload(requestId, file)
      if (fileRef.current) fileRef.current.value = ''
      loadFiles()
      setStatus('uploaded')
      onStatusChange('uploaded')
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Upload failed.')
    } finally {
      setUploading(false)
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
        <h2 className="text-lg font-bold text-slate-900">{title}</h2>
        <p className="mt-1 text-sm text-slate-500">PBC document request</p>

        {error && <Alert className="mt-4">{error}</Alert>}

        <div className="mt-5 flex items-center gap-3">
          <label htmlFor="docstatus" className="text-sm font-medium text-slate-700">
            Status
          </label>
          <select
            id="docstatus"
            value={status}
            onChange={(e) => handleStatus(e.target.value)}
            className={selectClass}
          >
            {DOC_STATUSES.map((s) => (
              <option key={s} value={s}>
                {s.replace(/_/g, ' ')}
              </option>
            ))}
          </select>
        </div>

        <form onSubmit={handleUpload} className="mt-5 flex items-end gap-3">
          <div className="flex flex-1 flex-col gap-1.5">
            <label htmlFor="file" className="text-sm font-medium text-slate-700">
              Upload a new version
            </label>
            <input
              id="file"
              ref={fileRef}
              type="file"
              required
              className="text-sm text-slate-600 file:mr-3 file:rounded-lg file:border-0 file:bg-slate-100 file:px-3 file:py-2 file:text-sm file:font-medium file:text-slate-700 hover:file:bg-slate-200"
            />
          </div>
          <Button type="submit" isLoading={uploading}>
            Upload
          </Button>
        </form>

        <h3 className="mt-6 mb-2 text-sm font-semibold text-slate-900">
          Versions <span className="font-normal text-slate-400">({files.length})</span>
        </h3>
        <div className="max-h-56 overflow-y-auto rounded-lg border border-slate-200">
          <table className="w-full text-left text-sm">
            <tbody className="divide-y divide-slate-100">
              {files.length === 0 ? (
                <tr>
                  <td className="px-4 py-6 text-center text-slate-400">No files uploaded yet.</td>
                </tr>
              ) : (
                files.map((f) => (
                  <tr key={f.id}>
                    <td className="px-4 py-2.5 text-slate-500">v{f.version}</td>
                    <td className="px-4 py-2.5 font-medium text-slate-900">{f.file_name}</td>
                    <td className="px-4 py-2.5 text-slate-400">{formatSize(f.size_bytes)}</td>
                    <td className="px-4 py-2.5 text-right">
                      <a
                        href={documentsApi.downloadUrl(f.id)}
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

        <div className="mt-6 flex justify-end">
          <Button variant="secondary" onClick={onClose}>
            Close
          </Button>
        </div>
      </div>
    </div>
  )
}
