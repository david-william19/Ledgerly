import { useNavigate } from 'react-router-dom'

import { useAuth } from '@/features/auth'

function initialsFrom(value: string): string {
  const parts = value.trim().split(/\s+/)
  if (parts.length >= 2) {
    return (parts[0][0] + parts[1][0]).toUpperCase()
  }
  return value.slice(0, 2).toUpperCase()
}

/** App-level top bar: global search + user avatar (click to sign out). */
export function Topbar() {
  const { user, logout } = useAuth()
  const navigate = useNavigate()

  const initials = user ? initialsFrom(user.name || user.email) : '?'

  function handleLogout() {
    logout()
    navigate('/login', { replace: true })
  }

  return (
    <header className="flex h-16 shrink-0 items-center gap-4 border-b border-slate-200 bg-white px-8">
      <input
        type="search"
        placeholder="Search engagements, files..."
        className="ml-auto h-10 w-full max-w-sm rounded-lg border border-slate-200 bg-slate-50 px-4 text-sm text-slate-700 placeholder:text-slate-400 focus:border-brand-400 focus:bg-white focus:outline-none focus:ring-2 focus:ring-brand-100"
      />
      <button
        type="button"
        onClick={handleLogout}
        title="Sign out"
        className="flex size-10 shrink-0 items-center justify-center rounded-full bg-brand-50 text-sm font-semibold text-brand-700 ring-1 ring-brand-100 transition hover:bg-brand-100"
      >
        {initials}
      </button>
    </header>
  )
}
