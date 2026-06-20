export interface WorkingPaperAttachment {
  id: string
  file_name: string
  mime_type: string
  size_bytes: number
  created_at: string
}

export interface WorkingPaper {
  id: string
  engagement_id: string
  engagement_name: string
  reference: string
  title: string
  objective: string
  procedure: string
  finding: string
  conclusion: string
  status: string
  prepared_by: string
  prepared_at: string | null
  reviewed_by: string
  reviewed_at: string | null
  locked_at: string | null
  created_at: string
  attachments?: WorkingPaperAttachment[]
}

export interface CreateWorkingPaperPayload {
  engagement_id: string
  reference?: string
  title: string
}

export interface UpdateWorkingPaperPayload {
  reference: string
  title: string
  objective: string
  procedure: string
  finding: string
  conclusion: string
}

export const WP_STATUSES = [
  'draft',
  'prepared',
  'in_review',
  'review_notes',
  'revised',
  'reviewed',
  'locked',
] as const
