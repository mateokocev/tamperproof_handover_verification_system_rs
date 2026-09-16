import { cn } from "@/lib/utils"
import {
  LayoutDashboard,
  Users,
  Package,
  Store,
  Truck,
  Bell,
  Link2,
  type LucideIcon,
} from "lucide-react"

export type TabKey =
  | "dashboard"
  | "registry"
  | "oms"
  | "webshop"
  | "courier"
  | "notification"
  | "audit"

type Item = {
  key: TabKey
  label: string
  sub: string
  icon: LucideIcon
}

const items: Item[] = [
  { key: "dashboard", label: "Overview", sub: "system", icon: LayoutDashboard },
  { key: "registry", label: "Registry", sub: "parties", icon: Users },
  { key: "webshop", label: "Webshop", sub: "orders", icon: Store },
  { key: "oms", label: "OMS", sub: "shipments", icon: Package },
  { key: "courier", label: "Courier", sub: "custody", icon: Truck },
  { key: "notification", label: "Notify", sub: "alerts", icon: Bell },
  { key: "audit", label: "Audit Chain", sub: "on-chain", icon: Link2 },
]

const PORTS: [string, number][] = [
  ["registry", 8081],
  ["oms", 8082],
  ["audit", 8083],
  ["webshop", 8084],
  ["courier", 8085],
  ["notify", 8086],
]

export const TAB_KEYS: TabKey[] = items.map((it) => it.key)

export function Sidebar({ active }: { active: TabKey }) {
  return (
    <aside className="flex w-60 shrink-0 flex-col border-r bg-sidebar">
      <div className="border-b px-4 py-4">
        <div className="text-sm font-semibold tracking-tight">handover_verification</div>
        <div className="text-xs text-muted-foreground">proof-of-concept console</div>
      </div>
      <nav className="flex-1 space-y-1 p-2">
        {items.map((it) => (
          <a
            key={it.key}
            href={`#${it.key}`}
            aria-current={active === it.key ? "page" : undefined}
            className={cn(
              "flex w-full items-center gap-2 rounded-md px-3 py-2 text-left text-sm transition-colors",
              active === it.key
                ? "bg-sidebar-accent text-sidebar-accent-foreground"
                : "text-muted-foreground hover:bg-sidebar-accent/50",
            )}
          >
            <it.icon className="size-4 shrink-0" aria-hidden="true" />
            <span className="flex-1 truncate">{it.label}</span>
            <span className="text-xs uppercase tracking-wide text-muted-foreground">{it.sub}</span>
          </a>
        ))}
      </nav>
      <div className="border-t p-3 text-xs text-muted-foreground">
        <div className="mb-1 uppercase tracking-wide">Service ports</div>
        <div className="grid grid-cols-2 gap-x-4 gap-y-0.5">
          {PORTS.map(([service, port]) => (
            <div key={service} className="flex justify-between whitespace-nowrap">
              <span>{service}</span>
              <span className="tabular-nums">:{port}</span>
            </div>
          ))}
        </div>
      </div>
    </aside>
  )
}
