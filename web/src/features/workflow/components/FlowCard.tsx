import type { FlowStep } from '../flow'

/** A single step card: colored top accent, title, role — per the design system. */
export function FlowCard({ step }: { step: FlowStep }) {
  return (
    <div
      className="flex min-h-20 w-44 shrink-0 flex-col rounded-xl border border-t-4 border-slate-200 bg-white px-4 py-3.5 shadow-sm"
      style={{ borderTopColor: step.accent }}
    >
      <p className="text-sm font-semibold leading-snug text-slate-900">{step.title}</p>
      <p className="mt-1 text-xs text-slate-400">{step.role}</p>
    </div>
  )
}
