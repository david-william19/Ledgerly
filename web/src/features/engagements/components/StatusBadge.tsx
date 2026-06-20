import { cn } from '@/shared/lib/cn'

const statusStyles: Record<string, string> = {
  draft: 'bg-slate-100 text-slate-600',
  planning: 'bg-blue-100 text-blue-700',
  fieldwork: 'bg-indigo-100 text-indigo-700',
  review: 'bg-purple-100 text-purple-700',
  finalization: 'bg-amber-100 text-amber-700',
  completed: 'bg-green-100 text-green-700',
  archived: 'bg-slate-200 text-slate-500',
}

export function StatusBadge({ status }: { status: string }) {
  return (
    <span
      className={cn(
        'rounded-full px-2.5 py-0.5 text-xs font-medium capitalize',
        statusStyles[status] ?? 'bg-slate-100 text-slate-600',
      )}
    >
      {status}
    </span>
  )
}
