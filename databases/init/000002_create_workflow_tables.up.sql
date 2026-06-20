-- Workflow MVP schema (engagements → documents → audit program → working papers
-- → review → finalization + audit trail + templates). Builds on 000001
-- (firms, users, roles, user_roles, sessions, clients). Mirrors IMPLEMENTATION_PLAN.md §5
-- and the status enums in §12.

-- ── Roles seed (the 5 MVP roles; 000001 created the table but left it empty) ──
INSERT INTO roles (name, description) VALUES
    ('AdminFirm', 'Firm administrator — manages users and firm settings'),
    ('Partner',   'Engagement partner — final review and approval'),
    ('Manager',   'Engagement manager — setup, assignment, review'),
    ('Senior',    'Senior auditor — prepares and reviews working papers'),
    ('Junior',    'Junior auditor — prepares working papers and documents')
ON CONFLICT (name) DO NOTHING;

-- ── Engagements ──────────────────────────────────────────────────────────────
CREATE TABLE engagements (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    firm_id   UUID NOT NULL REFERENCES firms(id) ON DELETE CASCADE,
    client_id UUID NOT NULL REFERENCES clients(id) ON DELETE CASCADE,

    name         TEXT NOT NULL,
    period_start DATE,
    period_end   DATE,
    fiscal_year  INT,

    status TEXT NOT NULL DEFAULT 'draft',
    -- draft, planning, fieldwork, review, finalization, completed, archived

    partner_id UUID REFERENCES users(id) ON DELETE SET NULL,
    manager_id UUID REFERENCES users(id) ON DELETE SET NULL,

    locked_at  TIMESTAMPTZ,
    created_by UUID REFERENCES users(id) ON DELETE SET NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_engagements_firm_id ON engagements(firm_id);
CREATE INDEX idx_engagements_client_id ON engagements(client_id);
CREATE INDEX idx_engagements_status ON engagements(status);

CREATE TABLE engagement_team (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    engagement_id UUID NOT NULL REFERENCES engagements(id) ON DELETE CASCADE,
    user_id       UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,

    role_in_engagement TEXT NOT NULL,
    -- partner, manager, senior, junior

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE (engagement_id, user_id)
);

CREATE INDEX idx_engagement_team_engagement_id ON engagement_team(engagement_id);
CREATE INDEX idx_engagement_team_user_id ON engagement_team(user_id);

-- ── Documents (PBC) ──────────────────────────────────────────────────────────
CREATE TABLE document_categories (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    firm_id UUID NOT NULL REFERENCES firms(id) ON DELETE CASCADE,
    name    TEXT NOT NULL,
    sort_order INT NOT NULL DEFAULT 0,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_document_categories_firm_id ON document_categories(firm_id);

CREATE TABLE document_requests (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    engagement_id UUID NOT NULL REFERENCES engagements(id) ON DELETE CASCADE,
    category_id   UUID REFERENCES document_categories(id) ON DELETE SET NULL,

    title       TEXT NOT NULL,
    description TEXT,

    status TEXT NOT NULL DEFAULT 'not_requested',
    -- not_requested, requested, uploaded, need_revision, accepted, waived

    assigned_to UUID REFERENCES users(id) ON DELETE SET NULL,
    due_date    DATE,
    created_by  UUID REFERENCES users(id) ON DELETE SET NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_document_requests_engagement_id ON document_requests(engagement_id);
CREATE INDEX idx_document_requests_status ON document_requests(status);

CREATE TABLE document_files (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    document_request_id UUID NOT NULL REFERENCES document_requests(id) ON DELETE CASCADE,

    version     INT NOT NULL DEFAULT 1, -- never overwrite; increment per upload (§17.2)
    file_name   TEXT NOT NULL,
    storage_key TEXT NOT NULL,
    mime_type   TEXT,
    size_bytes  BIGINT,

    uploaded_by UUID REFERENCES users(id) ON DELETE SET NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE (document_request_id, version)
);

CREATE INDEX idx_document_files_request_id ON document_files(document_request_id);

-- ── Audit program (seedable area/procedure templates + per-engagement tasks) ──
CREATE TABLE audit_areas (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    firm_id UUID NOT NULL REFERENCES firms(id) ON DELETE CASCADE,
    code    TEXT,
    name    TEXT NOT NULL,
    sort_order INT NOT NULL DEFAULT 0,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_audit_areas_firm_id ON audit_areas(firm_id);

CREATE TABLE audit_procedures (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    audit_area_id UUID NOT NULL REFERENCES audit_areas(id) ON DELETE CASCADE,
    code          TEXT,
    description   TEXT NOT NULL,
    sort_order    INT NOT NULL DEFAULT 0,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_audit_procedures_area_id ON audit_procedures(audit_area_id);

CREATE TABLE engagement_audit_tasks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    engagement_id     UUID NOT NULL REFERENCES engagements(id) ON DELETE CASCADE,
    audit_area_id     UUID REFERENCES audit_areas(id) ON DELETE SET NULL,
    audit_procedure_id UUID REFERENCES audit_procedures(id) ON DELETE SET NULL,

    title       TEXT NOT NULL,
    description TEXT,

    assigned_to UUID REFERENCES users(id) ON DELETE SET NULL,
    due_date    DATE,

    priority TEXT NOT NULL DEFAULT 'medium', -- low, medium, high
    status   TEXT NOT NULL DEFAULT 'todo',   -- todo, in_progress, blocked, done

    created_by UUID REFERENCES users(id) ON DELETE SET NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_engagement_audit_tasks_engagement_id ON engagement_audit_tasks(engagement_id);
CREATE INDEX idx_engagement_audit_tasks_assigned_to ON engagement_audit_tasks(assigned_to);
CREATE INDEX idx_engagement_audit_tasks_status ON engagement_audit_tasks(status);

-- ── Working papers ───────────────────────────────────────────────────────────
CREATE TABLE working_papers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    engagement_id UUID NOT NULL REFERENCES engagements(id) ON DELETE CASCADE,
    audit_area_id UUID REFERENCES audit_areas(id) ON DELETE SET NULL,

    reference  TEXT, -- WP code, e.g. B100
    title      TEXT NOT NULL,
    objective  TEXT,
    procedure  TEXT,
    finding    TEXT,
    conclusion TEXT,

    status TEXT NOT NULL DEFAULT 'draft',
    -- draft, prepared, in_review, review_notes, revised, reviewed, locked

    prepared_by UUID REFERENCES users(id) ON DELETE SET NULL,
    prepared_at TIMESTAMPTZ,
    reviewed_by UUID REFERENCES users(id) ON DELETE SET NULL,
    reviewed_at TIMESTAMPTZ,
    locked_at   TIMESTAMPTZ,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_working_papers_engagement_id ON working_papers(engagement_id);
CREATE INDEX idx_working_papers_status ON working_papers(status);

CREATE TABLE working_paper_attachments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    working_paper_id UUID NOT NULL REFERENCES working_papers(id) ON DELETE CASCADE,

    file_name   TEXT NOT NULL,
    storage_key TEXT NOT NULL,
    mime_type   TEXT,
    size_bytes  BIGINT,

    uploaded_by UUID REFERENCES users(id) ON DELETE SET NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_working_paper_attachments_wp_id ON working_paper_attachments(working_paper_id);

-- ── Review notes (+ replies) ─────────────────────────────────────────────────
CREATE TABLE review_notes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    working_paper_id UUID NOT NULL REFERENCES working_papers(id) ON DELETE CASCADE,

    raised_by   UUID REFERENCES users(id) ON DELETE SET NULL,
    assigned_to UUID REFERENCES users(id) ON DELETE SET NULL,

    note TEXT NOT NULL,

    status TEXT NOT NULL DEFAULT 'open',
    -- open, answered, resolved, reopened

    resolved_at TIMESTAMPTZ,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_review_notes_wp_id ON review_notes(working_paper_id);
CREATE INDEX idx_review_notes_status ON review_notes(status);

CREATE TABLE review_replies (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    review_note_id UUID NOT NULL REFERENCES review_notes(id) ON DELETE CASCADE,
    author_id      UUID REFERENCES users(id) ON DELETE SET NULL,

    body TEXT NOT NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_review_replies_note_id ON review_replies(review_note_id);

-- ── Audit trail ──────────────────────────────────────────────────────────────
CREATE TABLE activity_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    firm_id       UUID NOT NULL REFERENCES firms(id) ON DELETE CASCADE,
    engagement_id UUID REFERENCES engagements(id) ON DELETE CASCADE,
    actor_id      UUID REFERENCES users(id) ON DELETE SET NULL,

    action      TEXT NOT NULL, -- e.g. document.uploaded, working_paper.locked
    entity_type TEXT,
    entity_id   UUID,
    metadata    JSONB,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_activity_logs_firm_id ON activity_logs(firm_id);
CREATE INDEX idx_activity_logs_engagement_id ON activity_logs(engagement_id);
CREATE INDEX idx_activity_logs_created_at ON activity_logs(created_at);

-- ── Templates (auto-seed PBC requests + audit program on engagement create) ──
CREATE TABLE pbc_templates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    firm_id     UUID NOT NULL REFERENCES firms(id) ON DELETE CASCADE,
    category    TEXT,
    title       TEXT NOT NULL,
    description TEXT,
    sort_order  INT NOT NULL DEFAULT 0,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_pbc_templates_firm_id ON pbc_templates(firm_id);

CREATE TABLE audit_program_templates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    firm_id    UUID NOT NULL REFERENCES firms(id) ON DELETE CASCADE,
    audit_area TEXT NOT NULL,
    procedure  TEXT NOT NULL,
    sort_order INT NOT NULL DEFAULT 0,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_audit_program_templates_firm_id ON audit_program_templates(firm_id);
