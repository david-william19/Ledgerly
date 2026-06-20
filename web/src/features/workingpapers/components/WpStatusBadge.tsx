import { cn } from '@/shared/lib/cn'

const statusStyles: Record<string, string> = {
  draft: 'bg-slate-100 text-slate-600',
  prepared: 'bg-blue-100 text-blue-700',
  in_review: 'bg-indigo-100 text-indigo-700',
  review_notes: 'bg-amber-100 text-amber-700',
  revised: 'bg-cyan-100 text-cyan-700',
  reviewed: 'bg-green-100 text-green-700',
  locked: 'bg-slate-800 text-white',
}

export function WpStatusBadge({ status }: { status: string }) {
  return (
    <span
      className={cn(
        'rounded-full px-2.5 py-0.5 text-xs font-medium capitalize',
        statusStyles[status] ?? 'bg-slate-100 text-slate-600',
      )}
    >
      {status.replace(/_/g, ' ')}
    </span>
  )
}
