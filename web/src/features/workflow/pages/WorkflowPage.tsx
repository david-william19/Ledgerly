import { FlowCard } from '../components/FlowCard'
import { FINALIZATION_STEPS, FLOW_STEPS, type FlowStep } from '../flow'

function FlowRow({ steps }: { steps: FlowStep[] }) {
  return (
    <div className="flex flex-wrap items-center gap-2">
      {steps.map((step, index) => (
        <div key={step.title} className="flex items-center gap-2">
          <FlowCard step={step} />
          {index < steps.length - 1 && (
            <span aria-hidden className="text-lg text-slate-300">
              →
            </span>
          )}
        </div>
      ))}
    </div>
  )
}

export function WorkflowPage() {
  return (
    <div className="mx-auto max-w-6xl">
      <header className="mb-8">
        <h1 className="text-2xl font-bold tracking-tight text-slate-900">Core User Flow</h1>
        <p className="mt-1 text-sm text-slate-500">
          End-to-end audit engagement flow from setup to locked archive.
        </p>
      </header>

      <FlowRow steps={FLOW_STEPS} />

      <p className="my-5 text-xs font-medium text-slate-400">↓ if all notes resolved</p>

      <div className="flex flex-wrap items-start gap-8">
        <FlowRow steps={FINALIZATION_STEPS} />
        <div className="w-64 rounded-xl border-2 border-dashed border-amber-300 bg-amber-50 px-4 py-3.5">
          <p className="text-sm font-semibold text-amber-900">Any Open Review Notes?</p>
          <p className="mt-1 text-xs leading-relaxed text-amber-700">
            Yes: return to resolve notes. No: continue finalization.
          </p>
        </div>
      </div>
    </div>
  )
}
