export interface TeamMember {
  user_id: string
  name: string
  email: string
  role_in_engagement: string
}

export interface Engagement {
  id: string
  name: string
  client_id: string
  client_name: string
  status: string
  fiscal_year: number | null
  period_start: string | null
  period_end: string | null
  partner_name: string
  manager_name: string
  team_count: number
  team?: TeamMember[]
  created_at: string
}

export interface CreateEngagementPayload {
  client_id: string
  name: string
  fiscal_year?: number | null
  period_start?: string
  period_end?: string
  partner_id?: string
  manager_id?: string
}

export interface ClientOption {
  id: string
  name: string
}

export interface UserOption {
  id: string
  name: string
  email: string
}

export interface DocumentRequest {
  id: string
  title: string
  description: string
  status: string
  created_at: string
}

export interface AuditTask {
  id: string
  title: string
  description: string
  status: string
  priority: string
  assigned_to: string | null
  assigned_name: string
  due_date: string | null
  created_at: string
}

export interface DocumentFile {
  id: string
  version: number
  file_name: string
  mime_type: string
  size_bytes: number
  created_at: string
}

export const DOC_STATUSES = [
  'not_requested',
  'requested',
  'uploaded',
  'need_revision',
  'accepted',
  'waived',
] as const

export const STATUSES = [
  'draft',
  'planning',
  'fieldwork',
  'review',
  'finalization',
  'completed',
  'archived',
] as const

export const TEAM_ROLES = ['partner', 'manager', 'senior', 'junior'] as const

export const TASK_STATUSES = ['todo', 'in_progress', 'blocked', 'done'] as const
export const TASK_PRIORITIES = ['low', 'medium', 'high'] as const
