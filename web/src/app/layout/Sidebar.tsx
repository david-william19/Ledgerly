import { NavLink } from "react-router-dom";

import { useAuth } from "@/features/auth";
import { cn } from "@/shared/lib/cn";

interface NavItem {
  label: string;
  to: string;
}

const FIRM_NAV: NavItem[] = [
  { label: "Dashboard", to: "/dashboard" },
  { label: "Workflow", to: "/workflow" },
  { label: "Clients", to: "/clients" },
  { label: "Engagements", to: "/engagements" },
  { label: "My Tasks", to: "/tasks" },
  { label: "PBC Documents", to: "/pbc-documents" },
  { label: "Working Papers", to: "/working-papers" },
  { label: "Review Notes", to: "/review-notes" },
  { label: "Templates", to: "/templates" },
  { label: "Users", to: "/users" },
  { label: "Settings", to: "/settings" },
];

const ADMIN_NAV: NavItem[] = [{ label: "Firms", to: "/admin/firms" }];

export function Sidebar() {
  const { isSuperAdmin } = useAuth();
  const items = isSuperAdmin ? ADMIN_NAV : FIRM_NAV;
  const subtitle = isSuperAdmin
    ? "Platform administration"
    : "Audit workflow platform";

  return (
    <aside className="flex h-full w-60 shrink-0 flex-col bg-sidebar">
      <div className="px-6 pb-6 pt-7">
        <h1 className="text-2xl font-bold tracking-tight text-white">
          Ledgerly
        </h1>
        <p className="mt-1 text-xs text-slate-400">{subtitle}</p>
      </div>

      <nav className="flex flex-1 flex-col gap-1 px-3 pb-6">
        {items.map((item) => (
          <NavLink
            key={item.to}
            to={item.to}
            className={({ isActive }) =>
              cn(
                "rounded-lg px-3 py-2.5 text-sm transition-colors",
                isActive
                  ? "bg-sidebar-active font-semibold text-white shadow-sm"
                  : "font-medium text-slate-300 hover:bg-white/5 hover:text-white",
              )
            }
          >
            {item.label}
          </NavLink>
        ))}
      </nav>
    </aside>
  );
}
