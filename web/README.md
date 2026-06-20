# Ledgerly Web

React + TypeScript + Vite + Tailwind v4 frontend, built **feature-based** and
shipped as a **monolith with the Go API** (the Go binary embeds this app's
production build and serves it).

## Structure

```
src/
  app/                 # composition root: App, router, ProtectedRoute
  features/            # one folder per feature (vertical slices)
    auth/
      api/             # authApi → POST /api/auth/login, /register
      components/      # LoginForm, RegisterForm, AuthShell
      context/         # AuthProvider + useAuth
      pages/           # LoginPage, RegisterPage
      types.ts
      index.ts         # public surface of the feature
    dashboard/         # protected landing page
  shared/              # cross-feature building blocks
    api/client.ts      # fetch wrapper (credentials: include, /api base)
    ui/                # Button, Input, Alert (Tailwind primitives)
    lib/cn.ts
  styles/index.css     # Tailwind v4 entry + @theme design tokens
```

Import rule of thumb: features import from `shared/`, never from each other's
internals — only via a feature's `index.ts` barrel.

## Develop (two processes, hot reload)

```bash
# terminal 1 — Go API on :8080
go run ./cmd/api

# terminal 2 — Vite dev server on :5173 (proxies /api → :8080)
cd web && npm install && npm run dev
```

Open http://localhost:5173. The Vite proxy (see `vite.config.ts`) forwards
`/api/*` to the Go server, so everything is same-origin and the session cookie
flows.

## Build the monolith (single binary)

```bash
cd web && npm run build      # → web/dist (embedded by Go)
cd .. && go build ./cmd/api  # binary now contains the React app
./api                        # serves UI + API on :8080
```

`web/embed.go` embeds `web/dist`; `cmd/api/static.go` serves it with SPA
fallback. **Build order matters** — `npm run build` must run before `go build`
so `dist/` exists.

## Design tokens

`src/styles/index.css` holds the Tailwind `@theme` (brand palette, fonts).
These are placeholders until the Figma design is readable — change them there
and every component updates.
