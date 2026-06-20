export interface Client {
  id: string
  name: string
  legal_name: string
  tax_id: string
  industry: string
  contact_person: string
  contact_email: string
  contact_phone: string
  status: string
  created_at: string
}

export interface CreateClientPayload {
  name: string
  legal_name?: string
  industry?: string
  contact_person?: string
  contact_email?: string
  contact_phone?: string
}
