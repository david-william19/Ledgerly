# Ledgerly

**Audit engagement management for public accounting firms.**

Ledgerly is a finance/audit workspace that brings a single audit *engagement* — one
client, one period — into one place: the documents requested from the client (PBC),
the audit program and tasks, the working papers and their evidence, review notes,
progress, and a complete audit trail.

It replaces the usual patchwork of **Excel + Google Drive + email + WhatsApp + paper**
that small and mid-sized firms (*firma akuntan publik*) use to run an engagement, and
puts it behind one role-aware, multi-tenant dashboard.

> ⚠️ **Status:** Ledgerly is an active MVP (v0.1.0). Core engagement, document, task,
> and working-paper workflows are implemented and API-tested; a few features below are
> in progress — see [Roadmap](#roadmap).

---

## Table of contents

- [What problem it solves](#what-problem-it-solves)
- [Features](#features)
- [How Ledgerly compares to competitors](#how-ledgerly-compares-to-competitors)
- [Tech stack](#tech-stack)
- [Getting started](#getting-started)
- [Project structure](#project-structure)
- [Tenancy, roles & responsibilities](#tenancy-roles--responsibilities)
- [Roadmap](#roadmap)
- [License & ownership](#license--ownership)

---

## What problem it solves

Running an audit is a **coordination problem**. A typical engagement spreads across:

- a Drive folder of client documents that nobody can tell are complete,
- an Excel checklist of audit procedures that lives on one senior's laptop,
- working papers emailed back and forth with "v2_final_FIX" filenames,
- review comments buried in chat threads, and
- no reliable record of *who changed what, when*.

Ledgerly centralizes all of it per engagement, enforces a **review and sign-off flow**,
versions every uploaded file, locks working papers once reviewed, and writes an
**audit trail** of activity — so the firm always knows the real status of the job and
can stand behind its documentation.

---

## Features

### 🏢 Multi-tenant firm & user management
Each firm is an isolated tenant. A platform **SuperAdmin** provisions firms; each firm's
**AdminFirm** manages its own users. Every record is firm-scoped — one tenant can never
see another's data.

### 👥 Client management
Maintain the firm's roster of audit clients, each owned by the firm and attributable to
the user who created it.

### 📁 Engagement management & team assignment
Create an engagement (one client, one period), assign a partner/manager and team members
with roles, and move it through a **7-stage status flow**:

```
draft → planning → fieldwork → review → finalization → completed → archived
```

### ✅ Auto-generated PBC list & audit program
On engagement creation, Ledgerly seeds the engagement from the firm's templates
(built-in defaults on first use) and **auto-generates** the *Prepared-By-Client* document
requests and the audit program tasks — so a new job starts pre-populated instead of blank.

### 📄 Document (PBC) management with versioning
Request documents from the client, track each through its status lifecycle
(*not requested → requested → uploaded → under review → accepted/rejected*), and upload
files that are **versioned, never overwritten**. Every file is downloadable and firm-scoped.

### 🗂️ Audit task checklist
A checklist of audit procedures per engagement — assign an owner, due date, and priority
(low/medium/high), and track status (*todo → in progress → blocked → done*).

### 📝 Working papers with evidence & sign-off
Document objective, procedure, findings, and conclusion for each area. Attach evidence
files, then move the paper through a **review and sign-off flow**
(*draft → prepared → reviewed → locked*) that stamps who prepared/reviewed it and when.
**A locked working paper is immutable** — no further edits, uploads, or status changes.

### 🔒 Role-based access control (RBAC)
Six roles from platform SuperAdmin down to Junior auditor, each with scoped permissions —
see [Tenancy, roles & responsibilities](#tenancy-roles--responsibilities).

### 🧾 Audit trail
An `activity_logs` table captures actions across the engagement for accountability and review.

### 📊 Dashboard & workflow view
A role-aware app shell with a dashboard and a visual workflow diagram of the engagement
lifecycle.

### 🗒️ Review notes *(in progress)*
Threaded review notes on working papers (*Open → Answered → Resolved → Reopened*) with an
"any open notes?" gate before final partner review.

---

## How Ledgerly compares to competitors

Ledgerly competes in the **audit engagement / working-paper management** space. The
incumbents are powerful but heavyweight, expensive, and built for large firms. Ledgerly
targets **small-to-mid public accounting firms** that need structure without enterprise
cost or complexity.

| Capability | **Ledgerly** | CaseWare Working Papers | TeamMate+ (Wolters Kluwer) | AuditFile | Suralink |
|---|:---:|:---:|:---:|:---:|:---:|
| Primary focus | Engagement + PBC + working papers | Working papers / financials | Internal-audit management | Cloud audit suite | PBC request management only |
| Target firm size | **Small–mid firms** | Mid–large | Large / internal audit | Small–mid (US) | Any (single-purpose) |
| Deployment | **Web, self-hostable monolith** | Desktop + cloud | Cloud / on-prem | Cloud (SaaS) | Cloud (SaaS) |
| Multi-tenant SaaS | ✅ Built-in | Partial | ✅ | ✅ | ✅ |
| PBC / document requests + versioning | ✅ | ✅ | ✅ | ✅ | ✅ (its whole product) |
| Auto-generated audit program | ✅ from templates | ✅ | ✅ | ✅ | ❌ |
| Working papers + review sign-off + lock | ✅ | ✅ | ✅ | ✅ | ❌ |
| Audit trail | ✅ | ✅ | ✅ | ✅ | ✅ |
| Modern web UI (React) | ✅ | ⚠️ legacy-feel | ⚠️ | ✅ | ✅ |
| Learning curve | **Low** | High | High | Medium | Low |
| Cost | **Low / self-host** | $$$ | $$$$ | $$ | $$ |
| Self-host / data ownership | ✅ | ❌ (mostly) | ❌ | ❌ | ❌ |

**Where Ledgerly wins:** it bundles the *whole* engagement lifecycle (not just PBC like
Suralink, and not just working papers) in one modern, low-cost, self-hostable app —
ideal for firms that find CaseWare/TeamMate+ overkill and email/Excel too chaotic.

**Where the incumbents still win today:** deep statutory/financial-statement tooling,
analytics and data extraction (e.g. DataSnipper), large template libraries, e-signature,
and established regulatory certifications. Ledgerly's MVP deliberately covers the
*workflow*, not the number-crunching.

> Comparison reflects general, publicly understood positioning of each product and
> Ledgerly's current MVP scope; it is not an exhaustive feature-by-feature benchmark.

---

## Tech stack

| Layer | Technology |
|---|---|
| Backend | **Go 1.26** + [Gin](https://github.com/gin-gonic/gin) |
| Database | **PostgreSQL** via [`pgx/v5`](https://github.com/jackc/pgx) (hand-written SQL) |
| Auth | DB-backed session tokens (SHA-256 hashed, `__host-session` cookie) + RBAC |
| Frontend | **React 19** + TypeScript + [Vite 6](https://vite.dev) + Tailwind CSS v4 + React Router 7 |
| Architecture | Feature-based vertical slices; React app embedded and served by the Go binary (single deployable monolith) |
| File storage | Pluggable `Storage` interface with a local-disk implementation |
| Infra (dev) | Docker Compose (PostgreSQL) |

---

## Getting started

### Prerequisites
- Go 1.26+
- Node.js 20+ (to build the frontend)
- Docker & Docker Compose (for PostgreSQL)

### 1. Configure environment
```bash
cp .env.example .env
# edit .env — set DATABASE_URL and SUPERADMIN_EMAIL / SUPERADMIN_PASSWORD
```

### 2. Start PostgreSQL
```bash
docker compose up -d
```
The DB schema in `databases/init/` is applied automatically on first start
(firms, users, roles, engagements, documents, working papers, … — 21 tables).

### 3. Build the frontend
```bash
cd web
npm install
npm run build      # outputs web/dist, which the Go binary embeds
cd ..
```

### 4. Run the API + app
```bash
go run ./cmd/api
```
The SuperAdmin account is bootstrapped at startup from
`SUPERADMIN_EMAIL` / `SUPERADMIN_PASSWORD`. Open the app, register a firm, and start an
engagement.

> 💡 If you change frontend code, re-run `npm run build` so the embedded `web/dist`
> stays in sync with the Go binary.

---

## Project structure

```
ledgerly-app/
├── cmd/api/              # composition root (main.go), static embed
├── internal/
│   ├── auth/             # sessions, login/register, RBAC middleware
│   ├── admin/            # platform SuperAdmin (firms & users)
│   ├── user/             # firm user management
│   ├── client/           # audit client management
│   ├── engagement/       # engagements, team, tasks, PBC/program generation
│   ├── document/         # PBC requests, file upload + versioning
│   ├── workingpaper/     # working papers, attachments, sign-off/lock
│   └── platform/         # shared infra (storage, etc.)
├── databases/init/       # SQL migrations / seed (applied by Docker on first run)
├── storage/              # uploaded files (gitignored)
├── web/                  # React 19 + Vite + Tailwind frontend (feature-based)
│   └── src/features/     # auth, admin, clients, engagements, users, workingpapers…
└── docker-compose.yml
```

Each backend module is a flat vertical slice:
`model · dto · repository · service · handler · routes`.

---

## Tenancy, roles & responsibilities

Ledgerly is **multi-tenant**: the platform hosts many firms, and each firm is a fully
isolated tenant. Data never crosses tenant boundaries — every client, engagement,
document, and working paper is scoped to the firm that owns it. The guidance below
defines what each party is responsible for.

### Platform vs. tenant

| | Responsibility |
|---|---|
| **Platform (SuperAdmin)** | Provisions and manages firms, bootstraps the platform, and oversees tenant accounts. Does **not** participate in any firm's audit work. |
| **Tenant (each firm)** | Owns its own data, users, clients, and engagements. Responsible for the accuracy, confidentiality, and retention of everything it stores, and for who it grants access to. |

### Roles & their responsibilities

| Role | Scope | Responsibilities |
|---|---|---|
| **SuperAdmin** | Platform | Create/manage firms and their users; platform administration. No access to engagement content. |
| **AdminFirm** | Firm | Manage the firm's users, roles, and settings; ensure least-privilege access within the tenant. |
| **Partner** | Engagement | Final review and approval; sign-off authority; accountable for the engagement's conclusions. Should clear all open review notes before finalizing. |
| **Manager** | Engagement | Engagement setup, team assignment, planning, and review of working papers prepared by the team. |
| **Senior** | Engagement | Prepares **and** reviews working papers; executes audit procedures; manages PBC follow-up. |
| **Junior** | Engagement | Prepares working papers and uploads client documents under supervision. |

### Tenant data responsibilities

By operating a firm tenant, the firm agrees to:

1. **Confidentiality** — keep client data (which may include sensitive financial
   information) confidential and grant access only on a need-to-know basis via the role
   model above.
2. **Accuracy & integrity** — maintain accurate engagement records; do **not** alter
   locked working papers or the audit trail (the system enforces immutability where it
   matters).
3. **Access control** — promptly remove users who leave, and assign the lowest role that
   lets a person do their job.
4. **Retention & ownership** — the firm owns and is responsible for retaining its audit
   documentation in line with the standards and regulations it operates under.
5. **Compliance** — Ledgerly is a workflow tool; it does **not** replace the firm's
   professional judgment or its obligations under applicable auditing standards and law.

---

## Roadmap

- [x] Multi-tenant firm & user management + RBAC
- [x] Client management
- [x] Engagement management + team assignment (7-stage flow)
- [x] Auto-generated PBC list & audit program from templates
- [x] Document/PBC upload + versioning
- [x] Audit task checklist
- [x] Working papers + evidence + review sign-off + lock
- [ ] **Review notes + resolve loop** (in progress)
- [ ] Assign AdminFirm role to the firm creator on register
- [ ] Server-side `/logout` endpoint
- [ ] Final UI restyle from Figma design

---

## License & ownership

Ledgerly is **not released under an open-source license**. All rights reserved.

This software and its source are proprietary. The platform operator and each tenant firm
hold the responsibilities described in
[Tenancy, roles & responsibilities](#tenancy-roles--responsibilities), which govern how
the application may be used and who is accountable for the data within it. Use of Ledgerly
is subject to those usage guidelines; it is not licensed for redistribution.

---

<p align="center"><sub>Ledgerly · audit engagement management · v0.1.0</sub></p>
