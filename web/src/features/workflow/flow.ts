export interface FlowStep {
  title: string
  role: string
  /** Top-border accent color (hex), matching the design. */
  accent: string
}

/** Main sequence: setup → fieldwork → review (flow steps 1-10). */
export const FLOW_STEPS: FlowStep[] = [
  { title: 'Create Users', role: 'Admin', accent: '#0f172a' },
  { title: 'Create Client', role: 'Manager', accent: '#2563eb' },
  { title: 'Create Engagement', role: 'Manager', accent: '#4f46e5' },
  { title: 'Assign Team', role: 'Manager', accent: '#0d9488' },
  { title: 'Generate PBC + Audit Program', role: 'System', accent: '#7c3aed' },
  { title: 'Upload Documents', role: 'Auditor / Client', accent: '#d97706' },
  { title: 'Assign Audit Tasks', role: 'Manager', accent: '#4f46e5' },
  { title: 'Prepare Working Paper', role: 'Auditor', accent: '#0d9488' },
  { title: 'Review Working Paper', role: 'Senior / Manager', accent: '#7c3aed' },
  { title: 'Resolve Review Notes', role: 'Auditor + Reviewer', accent: '#d97706' },
]

/** Finalization sequence, entered once all review notes are resolved (steps 11-13). */
export const FINALIZATION_STEPS: FlowStep[] = [
  { title: 'Partner Final Review', role: 'Partner', accent: '#0f172a' },
  { title: 'Approve Completion', role: 'Partner', accent: '#16a34a' },
  { title: 'Lock Engagement', role: 'System', accent: '#dc2626' },
]
