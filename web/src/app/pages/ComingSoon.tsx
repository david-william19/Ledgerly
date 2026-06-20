/** Placeholder for sidebar sections that don't have a feature built yet. */
export function ComingSoon({ title }: { title: string }) {
  return (
    <div className="mx-auto max-w-6xl">
      <h1 className="text-2xl font-bold tracking-tight text-slate-900">{title}</h1>
      <div className="mt-6 rounded-2xl border border-dashed border-slate-300 bg-white p-12 text-center text-sm text-slate-400">
        {title} — coming soon.
      </div>
    </div>
  )
}
